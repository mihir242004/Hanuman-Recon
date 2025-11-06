package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/hanuman-recon/hanuman-recon/internal/database"
	"github.com/hanuman-recon/hanuman-recon/internal/websocket"
)

// JobManager manages background scanning jobs
type JobManager struct {
	db        *database.Database
	wsHub     *websocket.Hub
	jobs      map[string]*Job
	jobQueue  chan *Job
	mutex     sync.RWMutex
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	maxJobs   int
}

// Job represents a scanning job
type Job struct {
	ID       string
	Scan     *database.Scan
	Options  ScanOptions
	Context  context.Context
	Cancel   context.CancelFunc
	Scanner  Scanner
}

// ScanOptions contains options for a scan
type ScanOptions struct {
	// Network scanning options
	Network NetworkScanOptions `json:"network,omitempty"`

	// Web scanning options
	Web WebScanOptions `json:"web,omitempty"`

	// Domain intelligence options
	Domain DomainScanOptions `json:"domain,omitempty"`
}

// NetworkScanOptions contains options for network scanning
type NetworkScanOptions struct {
	Ports           []int   `json:"ports,omitempty"`
	ScanTechniques  []string `json:"scan_techniques,omitempty"`
	HostDiscovery   bool     `json:"host_discovery"`
	ServiceDetection bool    `json:"service_detection"`
	OSDetection     bool     `json:"os_detection"`
}

// WebScanOptions contains options for web scanning
type WebScanOptions struct {
	SubdomainEnumeration bool     `json:"subdomain_enumeration"`
	TechnologyDetection  bool     `json:"technology_detection"`
	DirectoryScanning    bool     `json:"directory_scanning"`
	SSLAnalysis          bool     `json:"ssl_analysis"`
	ScreenshotCapture    bool     `json:"screenshot_capture"`
	MaxDepth             int      `json:"max_depth"`
	UserAgent            string   `json:"user_agent,omitempty"`
}

// DomainScanOptions contains options for domain intelligence
type DomainScanOptions struct {
	DNSEnumeration   bool     `json:"dns_enumeration"`
	WHOISLookup      bool     `json:"whois_lookup"`
	EmailHarvesting  bool     `json:"email_harvesting"`
	SocialDiscovery  bool     `json:"social_discovery"`
	DeepScan         bool     `json:"deep_scan"`
}

// Scanner interface for different types of scanners
type Scanner interface {
	Scan(ctx context.Context, job *Job) error
	GetType() string
}

// NewJobManager creates a new job manager
func NewJobManager(db *database.Database, wsHub *websocket.Hub, maxJobs int) *JobManager {
	ctx, cancel := context.WithCancel(context.Background())

	return &JobManager{
		db:       db,
		wsHub:    wsHub,
		jobs:     make(map[string]*Job),
		jobQueue: make(chan *Job, 100), // Buffered channel for job queue
		ctx:      ctx,
		cancel:   cancel,
		maxJobs:  maxJobs,
	}
}

// Start starts the job manager workers
func (jm *JobManager) Start(workerCount int) {
	for i := 0; i < workerCount; i++ {
		jm.wg.Add(1)
		go jm.worker(i)
	}
	log.Printf("Started %d job manager workers", workerCount)
}

// Stop stops the job manager and waits for all jobs to complete
func (jm *JobManager) Stop() {
	log.Println("Stopping job manager...")
	jm.cancel()
	close(jm.jobQueue)
	jm.wg.Wait()
	log.Println("Job manager stopped")
}

// worker processes jobs from the queue
func (jm *JobManager) worker(id int) {
	defer jm.wg.Done()

	for {
		select {
		case job := <-jm.jobQueue:
			if job == nil {
				return // Channel closed
			}
			jm.processJob(job)
		case <-jm.ctx.Done():
			return
		}
	}
}

// processJob executes a scanning job
func (jm *JobManager) processJob(job *Job) {
	log.Printf("Worker processing job %s (%s)", job.ID, job.Scan.Type)

	// Update scan status to running
	jm.updateScanStatus(job.Scan.ID, database.ScanStatusRunning, 0, "Starting scan")

	// Execute the scan
	err := job.Scanner.Scan(job.Context, job)

	// Handle completion
	if err != nil {
		log.Printf("Job %s failed: %v", job.ID, err)
		errorMsg := err.Error()
		jm.updateScanStatus(job.Scan.ID, database.ScanStatusFailed, job.Scan.Progress, &errorMsg)
		jm.wsHub.BroadcastScanError(job.Scan.ID, errorMsg)
	} else {
		log.Printf("Job %s completed successfully", job.ID)
		jm.updateScanStatus(job.Scan.ID, database.ScanStatusCompleted, 100, nil)

		// Get results count and broadcast completion
		results, _ := jm.db.GetScanResults(job.Scan.ID, "")
		jm.wsHub.BroadcastScanCompleted(job.Scan, len(results))
	}

	// Remove job from active jobs
	jm.mutex.Lock()
	delete(jm.jobs, job.ID)
	jm.mutex.Unlock()
}

// SubmitJob submits a new scanning job
func (jm *JobManager) SubmitJob(scan *database.Scan, optionsJSON string) (*Job, error) {
	// Parse scan options
	var options ScanOptions
	if err := json.Unmarshal([]byte(optionsJSON), &options); err != nil {
		return nil, fmt.Errorf("failed to parse scan options: %w", err)
	}

	// Create appropriate scanner based on scan type
	var scanner Scanner
	switch scan.Type {
	case database.ScanTypeNetwork:
		scanner = NewNetworkScanner(jm.db, jm.wsHub)
	case database.ScanTypeWeb:
		scanner = NewWebScanner(jm.db, jm.wsHub)
	case database.ScanTypeDomain:
		scanner = NewDomainScanner(jm.db, jm.wsHub)
	default:
		return nil, fmt.Errorf("unsupported scan type: %s", scan.Type)
	}

	// Create job context
	ctx, cancel := context.WithCancel(jm.ctx)

	job := &Job{
		ID:      uuid.New().String(),
		Scan:    scan,
		Options: options,
		Context: ctx,
		Cancel:  cancel,
		Scanner: scanner,
	}

	// Add to active jobs
	jm.mutex.Lock()
	if len(jm.jobs) >= jm.maxJobs {
		jm.mutex.Unlock()
		cancel()
		return nil, fmt.Errorf("maximum concurrent jobs reached (%d)", jm.maxJobs)
	}
	jm.jobs[job.ID] = job
	jm.mutex.Unlock()

	// Queue the job
	select {
	case jm.jobQueue <- job:
		log.Printf("Job %s queued successfully", job.ID)
	default:
		// Queue is full
		jm.mutex.Lock()
		delete(jm.jobs, job.ID)
		jm.mutex.Unlock()
		cancel()
		return nil, fmt.Errorf("job queue is full")
	}

	return job, nil
}

// CancelJob cancels a running job
func (jm *JobManager) CancelJob(jobID string) error {
	jm.mutex.Lock()
	defer jm.mutex.Unlock()

	job, exists := jm.jobs[jobID]
	if !exists {
		return fmt.Errorf("job not found: %s", jobID)
	}

	// Cancel the job context
	job.Cancel()

	// Update scan status
	jm.updateScanStatus(job.Scan.ID, database.ScanStatusCancelled, job.Scan.Progress, nil)

	// Remove from active jobs
	delete(jm.jobs, jobID)

	return nil
}

// GetJobStatus returns the status of a job
func (jm *JobManager) GetJobStatus(jobID string) (*Job, bool) {
	jm.mutex.RLock()
	defer jm.mutex.RUnlock()

	job, exists := jm.jobs[jobID]
	if !exists {
		return nil, false
	}

	return job, true
}

// GetActiveJobs returns all active jobs
func (jm *JobManager) GetActiveJobs() map[string]*Job {
	jm.mutex.RLock()
	defer jm.mutex.RUnlock()

	// Return a copy to avoid concurrent access issues
	jobs := make(map[string]*Job)
	for id, job := range jm.jobs {
		jobs[id] = job
	}
	return jobs
}

// GetJobCount returns the number of active jobs
func (jm *JobManager) GetJobCount() int {
	jm.mutex.RLock()
	defer jm.mutex.RUnlock()
	return len(jm.jobs)
}

// updateScanStatus updates the scan status in the database and broadcasts via WebSocket
func (jm *JobManager) updateScanStatus(scanID, status string, progress int, errorMessage *string) {
	// Get scan from database
	scan, err := jm.db.GetScan(scanID)
	if err != nil {
		log.Printf("Failed to get scan %s: %v", scanID, err)
		return
	}

	// Update scan fields
	now := time.Now()
	scan.Status = status
	scan.Progress = progress

	if status == database.ScanStatusRunning && scan.StartedAt == nil {
		scan.StartedAt = &now
	} else if scan.IsCompleted() && scan.CompletedAt == nil {
		scan.CompletedAt = &now
	}

	if errorMessage != nil {
		scan.ErrorMessage = errorMessage
	}

	// Update in database
	if err := jm.db.UpdateScan(scan); err != nil {
		log.Printf("Failed to update scan %s: %v", scanID, err)
		return
	}

	// Broadcast progress update
	currentTask := ""
	switch status {
	case database.ScanStatusRunning:
		currentTask = fmt.Sprintf("Running %s scan", scan.Type)
	case database.ScanStatusCompleted:
		currentTask = "Scan completed"
	case database.ScanStatusFailed:
		currentTask = "Scan failed"
	case database.ScanStatusCancelled:
		currentTask = "Scan cancelled"
	}

	jm.wsHub.BroadcastScanProgress(scanID, progress, status, currentTask)
}

// UpdateProgress updates the progress of a job
func (jm *JobManager) UpdateProgress(jobID string, progress int, currentTask string) {
	jm.mutex.RLock()
	job, exists := jm.jobs[jobID]
	jm.mutex.RUnlock()

	if !exists {
		return
	}

	// Update scan progress
	jm.updateScanStatus(job.Scan.ID, database.ScanStatusRunning, progress, nil)

	// Broadcast detailed progress with current task
	jm.wsHub.BroadcastScanProgress(job.Scan.ID, progress, database.ScanStatusRunning, currentTask)
}

// AddResult adds a scan result to the database and broadcasts it
func (jm *JobManager) AddResult(jobID, resultType string, data interface{}) error {
	jm.mutex.RLock()
	job, exists := jm.jobs[jobID]
	jm.mutex.RUnlock()

	if !exists {
		return fmt.Errorf("job not found: %s", jobID)
	}

	// Marshal data to JSON
	dataJSON, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal result data: %w", err)
	}

	// Create result
	result := database.NewScanResult(uuid.New().String(), job.Scan.ID, resultType, string(dataJSON))

	// Save to database
	if err := jm.db.CreateScanResult(result); err != nil {
		return fmt.Errorf("failed to create scan result: %w", err)
	}

	// Broadcast result
	jm.wsHub.BroadcastResult(job.Scan.ID, result.ID, resultType, data)

	return nil
}