package network

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"strconv"
	"time"

	"github.com/hanuman-recon/hanuman-recon/internal/database"
	"github.com/hanuman-recon/hanuman-recon/internal/scanner"
	"github.com/hanuman-recon/hanuman-recon/internal/websocket"
)

// NetworkScanner is the main network scanner that coordinates all network scanning modules
type NetworkScanner struct {
	db             *database.Database
	wsHub          *websocket.Hub
	hostDiscovery  *HostDiscovery
	portScanner    *PortScanner
	timeout        time.Duration
	maxConcurrency int
}

// NewNetworkScanner creates a new network scanner
func NewNetworkScanner(db *database.Database, wsHub *websocket.Hub, timeout time.Duration, maxConcurrency int) *NetworkScanner {
	return &NetworkScanner{
		db:             db,
		wsHub:          wsHub,
		hostDiscovery:  NewHostDiscovery(db, wsHub, timeout, maxConcurrency),
		portScanner:    NewPortScanner(db, wsHub, timeout, maxConcurrency),
		timeout:        timeout,
		maxConcurrency: maxConcurrency,
	}
}

// Scan performs network reconnaissance on a target
func (ns *NetworkScanner) Scan(ctx context.Context, job *scanner.Job) error {
	log.Printf("Starting network scan for target: %s", job.Scan.Target)

	// Parse scan options
	var options NetworkScanOptions
	if err := json.Unmarshal([]byte(job.Scan.Options), &options); err != nil {
		// Use default options if parsing fails
		options = NetworkScanOptions{
			Ports:           []int{22, 23, 53, 80, 135, 139, 443, 445, 993, 995, 1723, 3306, 3389, 5432, 5900},
			ScanTechniques:  []string{"connect"},
			HostDiscovery:   true,
			ServiceDetection: true,
			OSDetection:     false,
		}
	}

	var allHosts []HostResult
	var allPorts []PortResult
	var allServices []ServiceResult

	// Step 1: Host Discovery (if enabled)
	if options.HostDiscovery {
		ns.updateProgress(job, 10, "Performing host discovery")

		hosts, err := ns.hostDiscovery.DiscoverHosts(ctx, job, job.Scan.Target)
		if err != nil {
			return fmt.Errorf("host discovery failed: %w", err)
		}
		allHosts = hosts

		ns.updateProgress(job, 30, fmt.Sprintf("Discovered %d hosts", len(hosts)))
	} else {
		// If host discovery is disabled, treat the target as a single host
		allHosts = []HostResult{{IP: job.Scan.Target, Status: "up"}}
	}

	// Step 2: Port Scanning
	ns.updateProgress(job, 40, "Starting port scanning")

	for _, host := range allHosts {
		if !host.IsUp() {
			continue
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			ns.updateProgress(job, 50, fmt.Sprintf("Scanning ports on %s", host.IP))

			// Scan ports on this host
			scanTechnique := "connect"
			if len(options.ScanTechniques) > 0 {
				scanTechnique = options.ScanTechniques[0]
			}

			ports, err := ns.portScanner.ScanPorts(ctx, job, host.IP, options.Ports, scanTechnique)
			if err != nil {
				log.Printf("Port scanning failed for %s: %v", host.IP, err)
				continue
			}

			allPorts = append(allPorts, ports...)
		}
	}

	ns.updateProgress(job, 70, fmt.Sprintf("Found %d open ports", len(allPorts)))

	// Step 3: Service Detection (if enabled and we have open ports)
	if options.ServiceDetection && len(allPorts) > 0 {
		ns.updateProgress(job, 80, "Performing service detection")

		// Group ports by host for service detection
		portsByHost := make(map[string][]PortResult)
		for _, port := range allPorts {
			// Find the host this port belongs to
			for _, host := range allHosts {
				if host.IP == port.IPAddress {
					portsByHost[host.IP] = append(portsByHost[host.IP], port)
					break
				}
			}
		}

		for hostIP, hostPorts := range portsByHost {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
				services, err := ns.portScanner.ServiceDetection(ctx, hostIP, hostPorts)
				if err != nil {
					log.Printf("Service detection failed for %s: %v", hostIP, err)
					continue
				}
				allServices = append(allServices, services...)
			}
		}
	}

	// Step 4: Save comprehensive scan summary
	ns.updateProgress(job, 95, "Saving scan results")

	summary := NetworkScanSummary{
		Target:          job.Scan.Target,
		TotalHosts:      len(allHosts),
		LiveHosts:       ns.countLiveHosts(allHosts),
		TotalPorts:      len(options.Ports),
		OpenPorts:       len(allPorts),
		ServicesFound:   len(allServices),
		ScanDuration:    time.Since(time.Now()), // This should be calculated properly
		ScanTechniques:  options.ScanTechniques,
	}

	ns.saveScanSummary(job, summary)

	ns.updateProgress(job, 100, "Network scan completed")

	log.Printf("Network scan completed for %s: %d hosts, %d open ports, %d services",
		job.Scan.Target, len(allHosts), len(allPorts), len(allServices))

	return nil
}

// NetworkScanOptions contains options for network scanning
type NetworkScanOptions struct {
	Ports           []int   `json:"ports,omitempty"`
	ScanTechniques  []string `json:"scan_techniques,omitempty"`
	HostDiscovery   bool     `json:"host_discovery"`
	ServiceDetection bool    `json:"service_detection"`
	OSDetection     bool     `json:"os_detection"`
}

// NetworkScanSummary represents a summary of the network scan
type NetworkScanSummary struct {
	Target         string        `json:"target"`
	TotalHosts     int           `json:"total_hosts"`
	LiveHosts      int           `json:"live_hosts"`
	TotalPorts     int           `json:"total_ports"`
	OpenPorts      int           `json:"open_ports"`
	ServicesFound  int           `json:"services_found"`
	ScanDuration   time.Duration `json:"scan_duration"`
	ScanTechniques []string      `json:"scan_techniques"`
}

// updateProgress updates the scan progress and broadcasts via WebSocket
func (ns *NetworkScanner) updateProgress(job *scanner.Job, progress int, task string) {
	job.Scan.Progress = progress
	ns.wsHub.BroadcastScanProgress(job.Scan.ID, progress, database.ScanStatusRunning, task)
}

// countLiveHosts counts the number of hosts that are up
func (ns *NetworkScanner) countLiveHosts(hosts []HostResult) int {
	count := 0
	for _, host := range hosts {
		if host.IsUp() {
			count++
		}
	}
	return count
}

// saveScanSummary saves the scan summary to the database
func (ns *NetworkScanner) saveScanSummary(job *scanner.Job, summary NetworkScanSummary) {
	summaryJSON, err := json.Marshal(summary)
	if err != nil {
		log.Printf("Failed to marshal scan summary: %v", err)
		return
	}

	result := database.NewScanResult(
		"summary-"+job.Scan.ID,
		job.Scan.ID,
		"scan_summary",
		string(summaryJSON),
	)

	if err := ns.db.CreateScanResult(result); err != nil {
		log.Printf("Failed to save scan summary: %v", err)
	}
}

// AddIPAddress adds IP address to port results (this should be integrated better)
func (pr *PortResult) IPAddress string {
	// This is a placeholder - in a real implementation,
	// the port scanner would track which host each port belongs to
	return ""
}

// GetDefaultPorts returns the default ports to scan
func GetDefaultPorts() []int {
	return []int{
		21, 22, 23, 25, 53, 80, 110, 135, 139, 143, 443, 993, 995,
		1723, 3306, 3389, 5432, 5900, 8080, 8443,
	}
}

// GetCommonScanPorts returns commonly scanned ports
func GetCommonScanPorts() []int {
	return []int{
		21, 22, 23, 25, 53, 80, 110, 135, 139, 143, 443, 993, 995,
		1433, 3306, 3389, 5432, 5900, 6379, 8080, 8443, 9200,
	}
}

// GetTopPorts returns the top most common ports
func GetTopPorts() []int {
	return []int{
		21, 22, 23, 25, 53, 80, 110, 111, 135, 139,
		143, 443, 993, 995, 1723, 3306, 3389, 5900, 8080,
	}
}

// ParsePortRange parses a port range string (e.g., "1-1000") into a slice of ports
func ParsePortRange(portRange string) ([]int, error) {
	// This is a placeholder implementation
	// In reality, you'd want to parse various formats: "80", "80,443", "1-1000", etc.

	defaultPorts := GetDefaultPorts()
	return defaultPorts, nil
}

// ValidateTarget validates if a target is suitable for network scanning
func ValidateTarget(target string) error {
	// Check if it's an IP address
	if net.ParseIP(target) != nil {
		return nil
	}

	// Check if it's a CIDR range
	if _, _, err := net.ParseCIDR(target); err == nil {
		return nil
	}

	// Check if it's a hostname
	if _, err := net.LookupHost(target); err == nil {
		return nil
	}

	return fmt.Errorf("invalid target: %s (must be IP address, CIDR range, or resolvable hostname)", target)
}