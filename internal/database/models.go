package database

import "time"

// Scan represents a reconnaissance scan
type Scan struct {
	ID          string     `json:"id" db:"id"`
	Target      string     `json:"target" db:"target"`
	Type        string     `json:"type" db:"type"` // "network", "web", "domain"
	Status      string     `json:"status" db:"status"` // "queued", "running", "completed", "failed", "cancelled"
	Progress    int        `json:"progress" db:"progress"` // 0-100
	Options     string     `json:"options" db:"options"` // JSON configuration options
	StartedAt   *time.Time `json:"started_at,omitempty" db:"started_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty" db:"completed_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	ErrorMessage *string   `json:"error_message,omitempty" db:"error_message"`
}

// ScanResult represents a result from a scan
type ScanResult struct {
	ID         string    `json:"id" db:"id"`
	ScanID     string    `json:"scan_id" db:"scan_id"`
	ResultType string    `json:"result_type" db:"result_type"` // "host", "port", "subdomain", "dns_record", "service", etc.
	Data       string    `json:"data" db:"data"` // JSON data
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// Tag represents a tag for organizing scans
type Tag struct {
	ID        int       `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// ScanTag represents the relationship between scans and tags
type ScanTag struct {
	ScanID string `json:"scan_id" db:"scan_id"`
	TagID  int    `json:"tag_id" db:"tag_id"`
}

// SavedSearch represents a saved search query
type SavedSearch struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Query     string    `json:"query" db:"query"` // JSON representation of search criteria
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Network scan result types
const (
	NetworkResultHost    = "host"
	NetworkResultPort    = "port"
	NetworkResultService = "service"
	NetworkResultBanner  = "banner"
	NetworkResultOS      = "os"
)

// Web scan result types
const (
	WebResultSubdomain       = "subdomain"
	WebResultTechnology      = "technology"
	WebResultDirectory       = "directory"
	WebResultFile            = "file"
	WebResultHeader          = "header"
	WebResultSSLInfo         = "ssl_info"
	WebResultScreenshot      = "screenshot"
	WebResultVulnerability   = "vulnerability"
)

// Domain scan result types
const (
	DomainResultDNSRecord   = "dns_record"
	DomainResultWhois       = "whois"
	DomainResultEmail       = "email"
	DomainResultSocialMedia = "social_media"
	DomainResultHistory     = "history"
)

// Scan status constants
const (
	ScanStatusQueued    = "queued"
	ScanStatusRunning   = "running"
	ScanStatusCompleted = "completed"
	ScanStatusFailed    = "failed"
	ScanStatusCancelled = "cancelled"
)

// Scan type constants
const (
	ScanTypeNetwork = "network"
	ScanTypeWeb     = "web"
	ScanTypeDomain  = "domain"
)

// NewScan creates a new scan with default values
func NewScan(id, target, scanType, options string) *Scan {
	return &Scan{
		ID:       id,
		Target:   target,
		Type:     scanType,
		Status:   ScanStatusQueued,
		Progress: 0,
		Options:  options,
	}
}

// NewScanResult creates a new scan result
func NewScanResult(id, scanID, resultType, data string) *ScanResult {
	return &ScanResult{
		ID:         id,
		ScanID:     scanID,
		ResultType: resultType,
		Data:       data,
	}
}

// IsCompleted returns true if the scan is in a completed state
func (s *Scan) IsCompleted() bool {
	return s.Status == ScanStatusCompleted || s.Status == ScanStatusFailed || s.Status == ScanStatusCancelled
}

// IsRunning returns true if the scan is currently running
func (s *Scan) IsRunning() bool {
	return s.Status == ScanStatusRunning
}

// Duration returns the duration of the scan if it has completed
func (s *Scan) Duration() *time.Duration {
	if s.StartedAt == nil {
		return nil
	}

	endTime := time.Now()
	if s.CompletedAt != nil {
		endTime = *s.CompletedAt
	}

	duration := endTime.Sub(*s.StartedAt)
	return &duration
}