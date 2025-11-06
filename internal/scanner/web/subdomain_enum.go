package web

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/hanuman-recon/hanuman-recon/internal/database"
	"github.com/hanuman-recon/hanuman-recon/internal/scanner"
	"github.com/hanuman-recon/hanuman-recon/internal/websocket"
)

// SubdomainEnumerator handles subdomain enumeration
type SubdomainEnumerator struct {
	db            *database.Database
	wsHub         *websocket.Hub
	timeout       time.Duration
	maxConcurrency int
}

// NewSubdomainEnumerator creates a new subdomain enumerator
func NewSubdomainEnumerator(db *database.Database, wsHub *websocket.Hub, timeout time.Duration, maxConcurrency int) *SubdomainEnumerator {
	return &SubdomainEnumerator{
		db:            db,
		wsHub:         wsHub,
		timeout:       timeout,
		maxConcurrency: maxConcurrency,
	}
}

// EnumerateSubdomains performs subdomain enumeration using multiple techniques
func (se *SubdomainEnumerator) EnumerateSubdomains(ctx context.Context, job *scanner.Job, domain string) ([]SubdomainResult, error) {
	var allSubdomains []SubdomainResult
	var mu sync.Mutex

	// Techniques to use
	techniques := []func(context.Context, string) ([]SubdomainResult, error){
		se.dnsBruteForce,
		se.certificateTransparency,
		se.searchEngineEnumeration,
	}

	// Run techniques concurrently
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, se.maxConcurrency)

	for _, technique := range techniques {
		select {
		case <-ctx.Done():
			return allSubdomains, ctx.Err()
		default:
			wg.Add(1)
			go func(techniqueFunc func(context.Context, string) ([]SubdomainResult, error)) {
				defer wg.Done()

				// Acquire semaphore
				semaphore <- struct{}{}
				defer func() { <-semaphore }()

				// Run technique
				results, err := techniqueFunc(ctx, domain)
				if err != nil {
					return
				}

				// Add results and broadcast via WebSocket
				mu.Lock()
				for _, result := range results {
					allSubdomains = append(allSubdomains, result)
					se.broadcastSubdomainResult(job, result)
				}
				mu.Unlock()
			}(technique)
		}
	}

	wg.Wait()

	// Remove duplicates
	uniqueSubdomains := se.removeDuplicates(allSubdomains)

	return uniqueSubdomains, nil
}

// dnsBruteForce performs DNS brute force enumeration
func (se *SubdomainEnumerator) dnsBruteForce(ctx context.Context, domain string) ([]SubdomainResult, error) {
	// Common subdomain wordlist
	wordlist := []string{
		"www", "mail", "ftp", "admin", "api", "dev", "test", "staging",
		"blog", "shop", "support", "help", "docs", "wiki", "forum",
		"news", "media", "static", "assets", "cdn", "img", "images",
		"video", "files", "download", "upload", "secure", "vpn",
		"remote", "citrix", "owa", "webmail", "mail2", "smtp",
		"pop", "imap", "ns1", "ns2", "mx", "dns", "ns",
		"db", "database", "sql", "mysql", "postgres", "oracle",
		"backup", "old", "new", "beta", "alpha", "demo",
		"m", "mobile", "app", "apps", "mobile-app", "api2",
		"v1", "v2", "v3", "version1", "version2",
		"stage", "production", "prod", "dev1", "dev2",
		"internal", "intranet", "extranet", "portal",
		"auth", "login", "sso", "oauth", "identity",
		"monitoring", "metrics", "logs", "stats", "analytics",
		"git", "gitlab", "github", "bitbucket", "ci", "cd",
		"jenkins", "docker", "k8s", "kubernetes", "nomad",
		"elastic", "elasticsearch", "kibana", "logstash",
		"redis", "memcache", "cache", "queue",
	}

	var results []SubdomainResult
	var mu sync.Mutex

	// Check subdomains concurrently
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 20) // Limit concurrent DNS queries

	for _, word := range wordlist {
		select {
		case <-ctx.Done():
			return results, ctx.Err()
		default:
			wg.Add(1)
			go func(subdomain string) {
				defer wg.Done()

				// Acquire semaphore
				semaphore <- struct{}{}
				defer func() { <-semaphore }()

				// Check subdomain
				if result := se.checkSubdomain(ctx, subdomain+"."+domain); result != nil {
					mu.Lock()
					results = append(results, *result)
					mu.Unlock()
				}
			}(word)
		}
	}

	wg.Wait()
	return results, nil
}

// certificateTransparency performs certificate transparency log search
func (se *SubdomainEnumerator) certificateTransparency(ctx context.Context, domain string) ([]SubdomainResult, error) {
	// Placeholder implementation
	// In reality, you would query Certificate Transparency logs via APIs
	// like crt.sh, Facebook CT API, or other CT log search services

	// Simulate finding some subdomains
	mockSubdomains := []string{
		"www." + domain,
		"mail." + domain,
		"api." + domain,
	}

	var results []SubdomainResult
	for _, subdomain := range mockSubdomains {
		if result := se.checkSubdomain(ctx, subdomain); result != nil {
			results = append(results, *result)
		}
	}

	return results, nil
}

// searchEngineEnumeration performs search engine enumeration
func (se *SubdomainEnumerator) searchEngineEnumeration(ctx context.Context, domain string) ([]SubdomainResult, error) {
	// Placeholder implementation
	// In reality, you would use search engine APIs or scraping
	// to find subdomains mentioned in search results

	// Simulate finding some subdomains
	mockSubdomains := []string{
		"blog." + domain,
		"shop." + domain,
		"support." + domain,
	}

	var results []SubdomainResult
	for _, subdomain := range mockSubdomains {
		if result := se.checkSubdomain(ctx, subdomain); result != nil {
			results = append(results, *result)
		}
	}

	return results, nil
}

// checkSubdomain checks if a subdomain exists and returns its details
func (se *SubdomainEnumerator) checkSubdomain(ctx context.Context, subdomain string) *SubdomainResult {
	// DNS resolution with timeout
	resolver := &net.Resolver{
		Timeout: se.timeout,
	}

	// Try to resolve A record
	ips, err := resolver.LookupHost(ctx, subdomain)
	if err != nil {
		return nil
	}

	if len(ips) == 0 {
		return nil
	}

	// Try to get additional information
	cname, _ := resolver.LookupCNAME(ctx, subdomain)
	mxRecords, _ := resolver.LookupMX(ctx, subdomain)
	txtRecords, _ := resolver.LookupTXT(ctx, subdomain)

	result := SubdomainResult{
		Subdomain: subdomain,
		IPs:       ips,
		CNAME:     cname,
		Source:    "dns_brute_force",
	}

	// Add MX records
	if len(mxRecords) > 0 {
		var mx []string
		for _, mxRecord := range mxRecords {
			mx = append(mx, mxRecord.Host)
		}
		result.MX = mx
	}

	// Add TXT records
	if len(txtRecords) > 0 {
		result.TXT = txtRecords
	}

	return &result
}

// removeDuplicates removes duplicate subdomains from results
func (se *SubdomainEnumerator) removeDuplicates(subdomains []SubdomainResult) []SubdomainResult {
	seen := make(map[string]bool)
	var unique []SubdomainResult

	for _, subdomain := range subdomains {
		if !seen[subdomain.Subdomain] {
			seen[subdomain.Subdomain] = true
			unique = append(unique, subdomain)
		}
	}

	return unique
}

// broadcastSubdomainResult broadcasts a subdomain result via WebSocket
func (se *SubdomainEnumerator) broadcastSubdomainResult(job *scanner.Job, result SubdomainResult) {
	subdomainData := map[string]interface{}{
		"subdomain": result.Subdomain,
		"ips":       result.IPs,
		"cname":     result.CNAME,
		"mx":        result.MX,
		"txt":       result.TXT,
		"source":    result.Source,
	}

	se.wsHub.BroadcastResult(job.Scan.ID, "subdomain-"+result.Subdomain, database.WebResultSubdomain, subdomainData)
}

// SubdomainResult represents a discovered subdomain
type SubdomainResult struct {
	Subdomain string   `json:"subdomain"`
	IPs       []string `json:"ips"`
	CNAME     string   `json:"cname,omitempty"`
	MX        []string `json:"mx,omitempty"`
	TXT       []string `json:"txt,omitempty"`
	Source    string   `json:"source"` // "dns_brute_force", "certificate_transparency", "search_engine"
}

// GetCommonSubdomains returns a list of common subdomains to check
func GetCommonSubdomains() []string {
	return []string{
		"www", "mail", "ftp", "admin", "api", "dev", "test", "staging",
		"blog", "shop", "support", "help", "docs", "wiki", "forum",
		"news", "media", "static", "assets", "cdn", "img", "images",
		"video", "files", "download", "upload", "secure", "vpn",
		"remote", "citrix", "owa", "webmail", "mail2", "smtp",
		"pop", "imap", "ns1", "ns2", "mx", "dns", "ns",
		"db", "database", "sql", "mysql", "postgres", "oracle",
		"backup", "old", "new", "beta", "alpha", "demo",
		"m", "mobile", "app", "apps", "mobile-app", "api2",
		"v1", "v2", "v3", "version1", "version2",
		"stage", "production", "prod", "dev1", "dev2",
		"internal", "intranet", "extranet", "portal",
		"auth", "login", "sso", "oauth", "identity",
		"monitoring", "metrics", "logs", "stats", "analytics",
		"git", "gitlab", "github", "bitbucket", "ci", "cd",
		"jenkins", "docker", "k8s", "kubernetes", "nomad",
		"elastic", "elasticsearch", "kibana", "logstash",
		"redis", "memcache", "cache", "queue",
	}
}

// GenerateCustomWordlist generates a custom wordlist based on the target domain
func GenerateCustomWordlist(domain string) []string {
	// Extract potential words from domain name
	words := strings.Split(strings.ToLower(domain), ".")
	if len(words) > 1 {
		words = words[:len(words)-1] // Remove TLD
	}

	// Add variations
	var wordlist []string
	for _, word := range words {
		wordlist = append(wordlist, word)
		wordlist = append(wordlist, word+"-dev")
		wordlist = append(wordlist, word+"-test")
		wordlist = append(wordlist, word+"-staging")
		wordlist = append(wordlist, word+"-prod")
	}

	// Add common prefixes and suffixes
	commonPrefixes := []string{"", "www", "mail", "ftp", "admin", "api", "dev", "test"}
	commonSuffixes := []string{"", "-dev", "-test", "-staging", "-prod"}

	for _, prefix := range commonPrefixes {
		for _, suffix := range commonSuffixes {
			if prefix != "" || suffix != "" {
				wordlist = append(wordlist, prefix+domain+suffix)
			}
		}
	}

	return wordlist
}