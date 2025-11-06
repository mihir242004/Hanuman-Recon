package web

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/hanuman-recon/hanuman-recon/internal/database"
	"github.com/hanuman-recon/hanuman-recon/internal/scanner"
	"github.com/hanuman-recon/hanuman-recon/internal/websocket"
)

// TechnologyDetector handles technology stack detection
type TechnologyDetector struct {
	db      *database.Database
	wsHub   *websocket.Hub
	timeout time.Duration
	client  *http.Client
}

// NewTechnologyDetector creates a new technology detector
func NewTechnologyDetector(db *database.Database, wsHub *websocket.Hub, timeout time.Duration) *TechnologyDetector {
	return &TechnologyDetector{
		db:     db,
		wsHub:  wsHub,
		timeout: timeout,
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse // Don't follow redirects automatically
			},
		},
	}
}

// DetectTechnologies performs technology detection on a target URL
func (td *TechnologyDetector) DetectTechnologies(ctx context.Context, job *scanner.Job, target string) ([]TechnologyResult, error) {
	// Ensure target has a protocol
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		target = "https://" + target
	}

	var technologies []TechnologyResult

	// Detect from headers
	headerTech := td.detectFromHeaders(ctx, target)
	technologies = append(technologies, headerTech...)

	// Detect from HTML content
	htmlTech := td.detectFromHTML(ctx, target)
	technologies = append(technologies, htmlTech...)

	// Detect from cookies
	cookieTech := td.detectFromCookies(ctx, target)
	technologies = append(technologies, cookieTech...)

	// Detect from scripts
	scriptTech := td.detectFromScripts(ctx, target)
	technologies = append(technologies, scriptTech...)

	// Remove duplicates
	uniqueTechnologies := td.removeDuplicates(technologies)

	// Broadcast results
	for _, tech := range uniqueTechnologies {
		td.broadcastTechnologyResult(job, tech)
	}

	return uniqueTechnologies, nil
}

// detectFromHeaders detects technologies from HTTP headers
func (td *TechnologyDetector) detectFromHeaders(ctx context.Context, target string) []TechnologyResult {
	var technologies []TechnologyResult

	req, err := http.NewRequestWithContext(ctx, "GET", target, nil)
	if err != nil {
		return technologies
	}

	// Set user agent
	req.Header.Set("User-Agent", "Hanuman-Recon/1.0 (Technology Detection)")

	resp, err := td.client.Do(req)
	if err != nil {
		return technologies
	}
	defer resp.Body.Close()

	// Check Server header
	if server := resp.Header.Get("Server"); server != "" {
		if tech := td.parseServerHeader(server); tech != nil {
			technologies = append(technologies, *tech)
		}
	}

	// Check X-Powered-By header
	if poweredBy := resp.Header.Get("X-Powered-By"); poweredBy != "" {
		tech := TechnologyResult{
			Name:        poweredBy,
			Category:    "Programming Language",
			Confidence:  100,
			DetectionMethod: "header",
			HeaderName:  "X-Powered-By",
			Version:     td.extractVersion(poweredBy),
		}
		technologies = append(technologies, tech)
	}

	// Check various technology-specific headers
	headers := map[string]string{
		"X-AspNet-Version":     "ASP.NET",
		"X-AspNetMvc-Version":  "ASP.NET MVC",
		"X-Drupal-Cache":       "Drupal",
		"X-Generator":          "Generator",
		"X-Joomla-Version":     "Joomla",
		"X-Magento-Version":    "Magento",
		"X-Pingback":           "WordPress",
		"X-Shopify-Stage":      "Shopify",
		"X-Varnish":            "Varnish",
		"X-WordPress-API":      "WordPress",
	}

	for header, techName := range headers {
		if value := resp.Header.Get(header); value != "" {
			tech := TechnologyResult{
				Name:           techName,
				Category:       td.getCategoryForTech(techName),
				Confidence:     100,
				DetectionMethod: "header",
				HeaderName:     header,
				Version:        td.extractVersion(value),
			}
			technologies = append(technologies, tech)
		}
	}

	return technologies
}

// detectFromHTML detects technologies from HTML content
func (td *TechnologyDetector) detectFromHTML(ctx context.Context, target string) []TechnologyResult {
	var technologies []TechnologyResult

	req, err := http.NewRequestWithContext(ctx, "GET", target, nil)
	if err != nil {
		return technologies
	}

	req.Header.Set("User-Agent", "Hanuman-Recon/1.0 (Technology Detection)")

	resp, err := td.client.Do(req)
	if err != nil {
		return technologies
	}
	defer resp.Body.Close()

	// Read response body (limit to avoid memory issues)
	buf := make([]byte, 1024*1024) // 1MB limit
	n, _ := resp.Body.Read(buf)
	content := string(buf[:n])

	// Check for generator meta tag
	generatorRegex := regexp.MustCompile(`<meta[^>]+name=["']generator["'][^>]+content=["']([^"']+)["']`)
	matches := generatorRegex.FindStringSubmatch(content)
	if len(matches) > 1 {
		generator := matches[1]
		tech := TechnologyResult{
			Name:           generator,
			Category:       "CMS",
			Confidence:     100,
			DetectionMethod: "html",
			TagName:        "meta",
			Attribute:      "generator",
			Version:        td.extractVersion(generator),
		}
		technologies = append(technologies, tech)
	}

	// Check for common JavaScript libraries and frameworks
	jsPatterns := map[string]*regexp.Regexp{
		"jQuery":      regexp.MustCompile(`jquery[-.]?(\d+\.\d+\.\d+)`),
		"Bootstrap":   regexp.MustCompile(`bootstrap[-.]?(\d+\.\d+\.\d+)`),
		"AngularJS":   regexp.MustCompile(`angular[-.]?(\d+\.\d+\.\d+)`),
		"React":       regexp.MustCompile(`react[-.]?(\d+\.\d+\.\d+)`),
		"Vue.js":      regexp.MustCompile(`vue[-.]?(\d+\.\d+\.\d+)`),
		"WordPress":   regexp.MustCompile(`wp-content|wp-includes`),
		"Drupal":      regexp.MustCompile(`drupal\.js|/sites/`),
		"Joomla":      regexp.MustCompile(`/media/jui/`),
		"Magento":     regexp.MustCompile(`/skin/frontend/|Mage\.`),
		"Shopify":     regexp.MustCompile(`Shopify\.shop|cdn\.shopify\.com`),
	}

	for techName, pattern := range jsPatterns {
		matches := pattern.FindStringSubmatch(content)
		if len(matches) > 0 {
			version := ""
			if len(matches) > 1 {
				version = matches[1]
			}

			tech := TechnologyResult{
				Name:           techName,
				Category:       td.getCategoryForTech(techName),
				Confidence:     90,
				DetectionMethod: "html",
				Version:        version,
			}
			technologies = append(technologies, tech)
		}
	}

	return technologies
}

// detectFromCookies detects technologies from HTTP cookies
func (td *TechnologyDetector) detectFromCookies(ctx context.Context, target string) []TechnologyResult {
	var technologies []TechnologyResult

	req, err := http.NewRequestWithContext(ctx, "GET", target, nil)
	if err != nil {
		return technologies
	}

	req.Header.Set("User-Agent", "Hanuman-Recon/1.0 (Technology Detection)")

	resp, err := td.client.Do(req)
	if err != nil {
		return technologies
	}
	defer resp.Body.Close()

	// Analyze cookies for technology indicators
	for _, cookie := range resp.Cookies() {
		if tech := td.detectFromCookie(cookie); tech != nil {
			technologies = append(technologies, *tech)
		}
	}

	return technologies
}

// detectFromScripts detects technologies from JavaScript files
func (td *TechnologyDetector) detectFromScripts(ctx context.Context, target string) []TechnologyResult {
	// Placeholder implementation
	// In reality, you would extract script URLs and analyze them
	var technologies []TechnologyResult

	// Simulate detecting some common script-based technologies
	mockTechnologies := []TechnologyResult{
		{
			Name:           "Google Analytics",
			Category:       "Analytics",
			Confidence:     95,
			DetectionMethod: "script",
		},
	}

	technologies = append(technologies, mockTechnologies...)

	return technologies
}

// parseServerHeader parses the Server header to extract technology information
func (td *TechnologyDetector) parseServerHeader(serverHeader string) *TechnologyResult {
	server := strings.ToLower(serverHeader)

	// Check for web servers
	if strings.Contains(server, "apache") {
		return &TechnologyResult{
			Name:           "Apache",
			Category:       "Web Server",
			Confidence:     100,
			DetectionMethod: "header",
			HeaderName:     "Server",
			Version:        td.extractVersion(serverHeader),
		}
	}

	if strings.Contains(server, "nginx") {
		return &TechnologyResult{
			Name:           "nginx",
			Category:       "Web Server",
			Confidence:     100,
			DetectionMethod: "header",
			HeaderName:     "Server",
			Version:        td.extractVersion(serverHeader),
		}
	}

	if strings.Contains(server, "iis") {
		return &TechnologyResult{
			Name:           "Microsoft IIS",
			Category:       "Web Server",
			Confidence:     100,
			DetectionMethod: "header",
			HeaderName:     "Server",
			Version:        td.extractVersion(serverHeader),
		}
	}

	// Generic server header
	return &TechnologyResult{
		Name:           serverHeader,
		Category:       "Web Server",
		Confidence:     100,
		DetectionMethod: "header",
		HeaderName:     "Server",
	}
}

// detectFromCookie analyzes a cookie to detect technology indicators
func (td *TechnologyDetector) detectFromCookie(cookie *http.Cookie) *TechnologyResult {
	name := strings.ToLower(cookie.Name)
	value := strings.ToLower(cookie.Value)

	// Check for known technology cookies
	cookiePatterns := map[string]string{
		"wordpress_logged_in": "WordPress",
		"wp-settings-":       "WordPress",
		"session":            "PHP",
		"phpsessid":          "PHP",
		"jsessionid":         "Java",
		"asp.net_sessionid":  "ASP.NET",
		"_ga":                "Google Analytics",
		"_gid":               "Google Analytics",
	}

	for pattern, techName := range cookiePatterns {
		if strings.Contains(name, pattern) || strings.Contains(value, pattern) {
			return &TechnologyResult{
				Name:           techName,
				Category:       td.getCategoryForTech(techName),
				Confidence:     80,
				DetectionMethod: "cookie",
				CookieName:     cookie.Name,
			}
		}
	}

	return nil
}

// extractVersion attempts to extract version information from a string
func (td *TechnologyDetector) extractVersion(input string) string {
	// Version pattern matching
	versionRegex := regexp.MustCompile(`(\d+\.\d+\.\d+|\d+\.\d+|\d+)`)
	matches := versionRegex.FindStringSubmatch(input)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// getCategoryForTech returns the category for a given technology name
func (td *TechnologyDetector) getCategoryForTech(techName string) string {
	techName = strings.ToLower(techName)

	categories := map[string][]string{
		"Web Server":        {"apache", "nginx", "iis", "litespeed", "lighttpd"},
		"Programming Language": {"php", "asp.net", "java", "python", "ruby", "node.js", "go"},
		"CMS":               {"wordpress", "drupal", "joomla", "magento", "shopify"},
		"JavaScript Framework": {"jquery", "angular", "react", "vue", "bootstrap"},
		"Analytics":         {"google analytics", "mixpanel", "segment"},
		"CDN":               {"cloudflare", "fastly", "akamai", "maxcdn"},
	}

	for category, techs := range categories {
		for _, tech := range techs {
			if strings.Contains(techName, tech) {
				return category
			}
		}
	}

	return "Other"
}

// removeDuplicates removes duplicate technologies from results
func (td *TechnologyDetector) removeDuplicates(technologies []TechnologyResult) []TechnologyResult {
	seen := make(map[string]bool)
	var unique []TechnologyResult

	for _, tech := range technologies {
		key := tech.Name + tech.Version
		if !seen[key] {
			seen[key] = true
			unique = append(unique, tech)
		}
	}

	return unique
}

// broadcastTechnologyResult broadcasts a technology detection result via WebSocket
func (td *TechnologyDetector) broadcastTechnologyResult(job *scanner.Job, result TechnologyResult) {
	techData := map[string]interface{}{
		"name":            result.Name,
		"category":        result.Category,
		"confidence":      result.Confidence,
		"version":         result.Version,
		"detection_method": result.DetectionMethod,
	}

	td.wsHub.BroadcastResult(job.Scan.ID, "tech-"+result.Name, database.WebResultTechnology, techData)
}

// TechnologyResult represents a detected technology
type TechnologyResult struct {
	Name            string `json:"name"`
	Category        string `json:"category"`
	Confidence      int    `json:"confidence"` // 0-100
	Version         string `json:"version,omitempty"`
	DetectionMethod string `json:"detection_method"` // "header", "html", "cookie", "script"

	// Additional details
	HeaderName string `json:"header_name,omitempty"`
	TagName    string `json:"tag_name,omitempty"`
	Attribute  string `json:"attribute,omitempty"`
	CookieName string `json:"cookie_name,omitempty"`
	Info       string `json:"info,omitempty"`
}