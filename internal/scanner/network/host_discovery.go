package network

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/hanuman-recon/hanuman-recon/internal/database"
	"github.com/hanuman-recon/hanuman-recon/internal/scanner"
	"github.com/hanuman-recon/hanuman-recon/internal/websocket"
)

// HostDiscovery handles host discovery functionality
type HostDiscovery struct {
	db            *database.Database
	wsHub         *websocket.Hub
	timeout       time.Duration
	maxConcurrency int
}

// NewHostDiscovery creates a new host discovery instance
func NewHostDiscovery(db *database.Database, wsHub *websocket.Hub, timeout time.Duration, maxConcurrency int) *HostDiscovery {
	return &HostDiscovery{
		db:            db,
		wsHub:         wsHub,
		timeout:       timeout,
		maxConcurrency: maxConcurrency,
	}
}

// DiscoverHosts discovers active hosts in a network range
func (hd *HostDiscovery) DiscoverHosts(ctx context.Context, job *scanner.Job, target string) ([]HostResult, error) {
	// Parse target to determine discovery method
	if strings.Contains(target, "/") {
		// CIDR notation - ping sweep
		return hd.pingSweep(ctx, job, target)
	} else {
		// Single host - just check if it's up
		return hd.checkSingleHost(ctx, job, target)
	}
}

// pingSweep performs a ping sweep across a network range
func (hd *HostDiscovery) pingSweep(ctx context.Context, job *scanner.Job, cidr string) ([]HostResult, error) {
	ip, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("invalid CIDR notation: %w", err)
	}

	var results []HostResult
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Calculate number of hosts
	ips := hd.generateIPList(ip, ipnet)

	// Create semaphore for concurrency control
	semaphore := make(chan struct{}, hd.maxConcurrency)

	for _, targetIP := range ips {
		select {
		case <-ctx.Done():
			return results, ctx.Err()
		default:
			wg.Add(1)
			go func(ipAddr string) {
				defer wg.Done()

				// Acquire semaphore
				semaphore <- struct{}{}
				defer func() { <-semaphore }()

				// Check host
				result := hd.checkHost(ctx, ipAddr)
				if result.IsUp {
					mu.Lock()
					results = append(results, result)
					mu.Unlock()

					// Broadcast result via WebSocket
					hd.broadcastHostResult(job, result)
				}
			}(targetIP)
		}
	}

	wg.Wait()
	return results, nil
}

// checkSingleHost checks if a single host is up
func (hd *HostDiscovery) checkSingleHost(ctx context.Context, job *scanner.Job, target string) ([]HostResult, error) {
	result := hd.checkHost(ctx, target)
	var results []HostResult

	if result.IsUp {
		results = append(results, result)
		hd.broadcastHostResult(job, result)
	}

	return results, nil
}

// checkHost checks if a host is up using multiple methods
func (hd *HostDiscovery) checkHost(ctx context.Context, target string) HostResult {
	result := HostResult{
		IP:     target,
		Status: "down",
	}

	// Try different discovery methods
	methods := []func(context.Context, string) bool{
		hd.pingHost,
		hd.tcpConnectCheck,
		hd.arpCheck, // This would be more complex in reality
	}

	for _, method := range methods {
		select {
		case <-ctx.Done():
			return result
		default:
			if method(ctx, target) {
				result.Status = "up"
				result.ResponseTime = time.Since(time.Now())
				result.DiscoveryMethod = method.Name()
				break
			}
		}
	}

	// Try to resolve hostname
	if hostname, err := hd.resolveHostname(target); err == nil {
		result.Hostname = hostname
	}

	return result
}

// pingHost performs an ICMP ping (simplified implementation)
func (hd *HostDiscovery) pingHost(ctx context.Context, target string) bool {
	// In a real implementation, this would use raw sockets for ICMP
	// For now, we'll use a TCP connect check on common ports as a substitute
	return hd.tcpConnectCheck(ctx, target)
}

// tcpConnectCheck checks if a host is up by attempting TCP connections
func (hd *HostDiscovery) tcpConnectCheck(ctx context.Context, target string) bool {
	// Common ports that are likely to be open on active hosts
	commonPorts := []int{22, 23, 53, 80, 135, 139, 443, 445, 993, 995}

	for _, port := range commonPorts {
		targetAddr := fmt.Sprintf("%s:%d", target, port)

		dialer := &net.Dialer{
			Timeout: 2 * time.Second, // Short timeout for discovery
		}

		conn, err := dialer.DialContext(ctx, "tcp", targetAddr)
		if err == nil {
			conn.Close()
			return true
		}

		// Check if connection refused (host is up but port closed)
		if strings.Contains(err.Error(), "refused") {
			return true
		}
	}

	return false
}

// arpCheck performs ARP check (placeholder implementation)
func (hd *HostDiscovery) arpCheck(ctx context.Context, target string) bool {
	// ARP check would require raw sockets and system-level access
	// This is a placeholder - in reality you'd use system calls or libraries
	return false
}

// resolveHostname attempts to resolve the hostname for an IP address
func (hd *HostDiscovery) resolveHostname(ip string) (string, error) {
	names, err := net.LookupAddr(ip)
	if err != nil || len(names) == 0 {
		return "", err
	}
	return names[0], nil
}

// generateIPList generates a list of IP addresses from CIDR
func (hd *HostDiscovery) generateIPList(ip net.IP, ipnet *net.IPNet) []string {
	var ips []string
	for ip := ip.Mask(ipnet.Mask); ipnet.Contains(ip); hd.incrementIP(ip) {
		// Skip network and broadcast addresses
		if ipnet.Contains(ip) && !ip.Equal(ipnet.IP) && !hd.isLastIP(ip, ipnet) {
			ips = append(ips, ip.String())
		}
		if len(ips) >= 254 { // Reasonable limit for /24 networks
			break
		}
	}
	return ips
}

// incrementIP increments an IP address
func (hd *HostDiscovery) incrementIP(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}

// isLastIP checks if this is the last IP in the subnet
func (hd *HostDiscovery) isLastIP(ip net.IP, ipnet *net.IPNet) bool {
	lastIP := make(net.IP, len(ipnet.IP))
	copy(lastIP, ipnet.IP)

	for j := range lastIP {
		lastIP[j] |= ^ipnet.Mask[j]
	}

	return ip.Equal(lastIP)
}

// broadcastHostResult broadcasts a host discovery result via WebSocket
func (hd *HostDiscovery) broadcastHostResult(job *scanner.Job, result HostResult) {
	hostData := map[string]interface{}{
		"ip":              result.IP,
		"hostname":        result.Hostname,
		"status":          result.Status,
		"response_time":   result.ResponseTime.String(),
		"discovery_method": result.DiscoveryMethod,
	}

	hd.wsHub.BroadcastResult(job.Scan.ID, "host-"+result.IP, database.NetworkResultHost, hostData)
}

// HostResult represents the result of host discovery
type HostResult struct {
	IP              string        `json:"ip"`
	Hostname        string        `json:"hostname,omitempty"`
	Status          string        `json:"status"` // "up", "down"
	ResponseTime    time.Duration `json:"response_time"`
	DiscoveryMethod string        `json:"discovery_method"`
}

// IsUp returns true if the host is up
func (hr *HostResult) IsUp() bool {
	return hr.Status == "up"
}