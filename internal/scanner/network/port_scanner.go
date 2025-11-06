package network

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hanuman-recon/hanuman-recon/internal/database"
	"github.com/hanuman-recon/hanuman-recon/internal/scanner"
	"github.com/hanuman-recon/hanuman-recon/internal/websocket"
)

// PortScanner handles port scanning functionality
type PortScanner struct {
	db            *database.Database
	wsHub         *websocket.Hub
	timeout       time.Duration
	maxConcurrency int
}

// NewPortScanner creates a new port scanner
func NewPortScanner(db *database.Database, wsHub *websocket.Hub, timeout time.Duration, maxConcurrency int) *PortScanner {
	return &PortScanner{
		db:            db,
		wsHub:         wsHub,
		timeout:       timeout,
		maxConcurrency: maxConcurrency,
	}
}

// ScanPorts scans a list of ports on a target host
func (ps *PortScanner) ScanPorts(ctx context.Context, job *scanner.Job, target string, ports []int, scanTechnique string) ([]PortResult, error) {
	if len(ports) == 0 {
		return nil, fmt.Errorf("no ports to scan")
	}

	var results []PortResult
	var mu sync.Mutex

	// Create channel for ports to scan
	portChan := make(chan int, len(ports))
	for _, port := range ports {
		portChan <- port
	}
	close(portChan)

	// Create semaphore for concurrency control
	semaphore := make(chan struct{}, ps.maxConcurrency)
	var wg sync.WaitGroup

	// Scan ports concurrently
	for i := 0; i < len(ports); i++ {
		select {
		case <-ctx.Done():
			return results, ctx.Err()
		default:
			wg.Add(1)
			go func(portNum int) {
				defer wg.Done()

				// Acquire semaphore
				semaphore <- struct{}{}
				defer func() { <-semaphore }()

				// Scan port
				result := ps.scanPort(ctx, target, portNum, scanTechnique)

				// Add result if port is open
				if result.IsOpen {
					mu.Lock()
					results = append(results, result)
					mu.Unlock()

					// Broadcast result via WebSocket
					ps.broadcastPortResult(job, result)
				}
			}(<-portChan)
		}
	}

	wg.Wait()
	return results, nil
}

// scanPort scans a single port using the specified technique
func (ps *PortScanner) scanPort(ctx context.Context, target string, port int, technique string) PortResult {
	result := PortResult{
		IPAddress: target,
		Port:      port,
		Protocol:  "tcp",
		State:     "closed",
	}

	targetAddr := fmt.Sprintf("%s:%d", target, port)

	switch technique {
	case "connect":
		result = ps.connectScan(ctx, targetAddr, port)
	case "syn":
		result = ps.synScan(ctx, target, port)
	default:
		result = ps.connectScan(ctx, targetAddr, port)
	}

	return result
}

// connectScan performs a full TCP connect scan
func (ps *PortScanner) connectScan(ctx context.Context, targetAddr string, port int) PortResult {
	// Extract IP from targetAddr
	host, _, _ := net.SplitHostPort(targetAddr)

	result := PortResult{
		IPAddress: host,
		Port:      port,
		Protocol:  "tcp",
		State:     "closed",
	}

	dialer := &net.Dialer{
		Timeout: ps.timeout,
	}

	conn, err := dialer.DialContext(ctx, "tcp", targetAddr)
	if err != nil {
		// Check if it's a timeout or connection refused
		if strings.Contains(err.Error(), "timeout") {
			result.State = "filtered"
		} else if strings.Contains(err.Error(), "refused") {
			result.State = "closed"
		} else {
			result.State = "filtered"
		}
		return result
	}
	defer conn.Close()

	result.State = "open"
	result.Service = ps.guessService(port)
	result.ResponseTime = time.Since(time.Now())

	return result
}

// synScan performs a SYN scan (placeholder - would require raw sockets)
func (ps *PortScanner) synScan(ctx context.Context, target string, port int) PortResult {
	// Placeholder implementation
	// Real SYN scan would require raw sockets and privileged access
	// For now, fall back to connect scan
	targetAddr := fmt.Sprintf("%s:%d", target, port)
	return ps.connectScan(ctx, targetAddr, port)
}

// guessService attempts to guess the service based on port number
func (ps *PortScanner) guessService(port int) string {
	services := map[int]string{
		21:   "ftp",
		22:   "ssh",
		23:   "telnet",
		25:   "smtp",
		53:   "dns",
		80:   "http",
		110:  "pop3",
		143:  "imap",
		443:  "https",
		993:  "imaps",
		995:  "pop3s",
		3306: "mysql",
		3389: "rdp",
		5432: "postgresql",
		5900: "vnc",
		8080: "http-alt",
	}

	if service, exists := services[port]; exists {
		return service
	}
	return "unknown"
}

// broadcastPortResult broadcasts a port scan result via WebSocket
func (ps *PortScanner) broadcastPortResult(job *scanner.Job, result PortResult) {
	portData := map[string]interface{}{
		"port":          result.Port,
		"protocol":      result.Protocol,
		"state":         result.State,
		"service":       result.Service,
		"response_time": result.ResponseTime.String(),
		"banner":        result.Banner,
	}

	ps.wsHub.BroadcastResult(job.Scan.ID, "port-"+strconv.Itoa(result.Port), database.NetworkResultPort, portData)
}

// PortResult represents the result of a port scan
type PortResult struct {
	IPAddress    string        `json:"ip_address"`
	Port         int           `json:"port"`
	Protocol     string        `json:"protocol"`
	State        string        `json:"state"` // "open", "closed", "filtered"
	Service      string        `json:"service"`
	ResponseTime time.Duration `json:"response_time"`
	Banner       string        `json:"banner,omitempty"`
}

// IsOpen returns true if the port is open
func (pr *PortResult) IsOpen() bool {
	return pr.State == "open"
}

// ServiceDetection performs basic service detection on open ports
func (ps *PortScanner) ServiceDetection(ctx context.Context, target string, openPorts []PortResult) ([]ServiceResult, error) {
	var services []ServiceResult

	for _, portResult := range openPorts {
		if !portResult.IsOpen() {
			continue
		}

		select {
		case <-ctx.Done():
			return services, ctx.Err()
		default:
			service := ps.detectService(ctx, target, portResult)
			if service != nil {
				services = append(services, *service)
			}
		}
	}

	return services, nil
}

// detectService performs service detection on a specific port
func (ps *PortScanner) detectService(ctx context.Context, target string, portResult PortResult) *ServiceResult {
	targetAddr := fmt.Sprintf("%s:%d", target, portResult.Port)

	// Try to connect and grab banner
	dialer := &net.Dialer{
		Timeout: ps.timeout,
	}

	conn, err := dialer.DialContext(ctx, "tcp", targetAddr)
	if err != nil {
		return nil
	}
	defer conn.Close()

	// Set read deadline
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	// Try to read banner
	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		// No banner available
		return &ServiceResult{
			Port:    portResult.Port,
			Service: portResult.Service,
			Product: "unknown",
			Version: "unknown",
			State:   "open",
		}
	}

	banner := string(buffer[:n])

	// Parse banner for service details
	product, version := ps.parseBanner(banner, portResult.Service)

	return &ServiceResult{
		Port:    portResult.Port,
		Service: portResult.Service,
		Product: product,
		Version: version,
		Banner:  banner,
		State:   "open",
	}
}

// parseBanner attempts to parse service information from banner
func (ps *PortScanner) parseBanner(banner, expectedService string) (product, version string) {
	banner = strings.TrimSpace(banner)

	// Common service patterns
	patterns := map[string][]string{
		"ssh": {
			"SSH-(\\d+\\.\\d+)-(.+)",
		},
		"http": {
			"Server: (.+)",
			"HTTP/(\\d+\\.\\d+)\\s+(.+)",
		},
		"ftp": {
			"220\\s+(.+)",
		},
		"smtp": {
			"220\\s+(.+)",
		},
		"mysql": {
			"(\\d+\\.\\d+\\.\\d+)",
		},
	}

	if servicePatterns, exists := patterns[expectedService]; exists {
		for _, pattern := range servicePatterns {
			// Simple pattern matching (in real implementation, use regex)
			if strings.Contains(banner, "Apache") {
				return "Apache", ps.extractVersion(banner, "Apache")
			}
			if strings.Contains(banner, "nginx") {
				return "nginx", ps.extractVersion(banner, "nginx")
			}
			if strings.Contains(banner, "OpenSSH") {
				return "OpenSSH", ps.extractVersion(banner, "OpenSSH")
			}
		}
	}

	// Default extraction
	product = expectedService
	version = "unknown"

	return product, version
}

// extractVersion attempts to extract version from banner text
func (ps *PortScanner) extractVersion(banner, product string) string {
	// Simple version extraction
	words := strings.Fields(banner)
	for _, word := range words {
		if strings.Contains(word, ".") &&
			(word[0] >= '0' && word[0] <= '9' || strings.HasPrefix(word, "v")) {
			return strings.Trim(word, "vV")
		}
	}
	return "unknown"
}

// ServiceResult represents the result of service detection
type ServiceResult struct {
	Port    int    `json:"port"`
	Service string `json:"service"`
	Product string `json:"product"`
	Version string `json:"version"`
	Banner  string `json:"banner,omitempty"`
	State   string `json:"state"`
}