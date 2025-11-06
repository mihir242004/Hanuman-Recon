package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/hanuman-recon/hanuman-recon/internal/database"
)

// CreateScanRequest represents the request to create a new scan
type CreateScanRequest struct {
	Target  string                 `json:"target" binding:"required"`
	Type    string                 `json:"type" binding:"required,oneof=network web domain"`
	Options map[string]interface{} `json:"options"`
}

// UpdateScanRequest represents the request to update a scan
type UpdateScanRequest struct {
	Status       *string `json:"status"`
	Progress     *int    `json:"progress"`
	ErrorMessage *string `json:"error_message"`
}

// ScanResponse represents the response for scan data
type ScanResponse struct {
	*database.Scan
	Duration *string `json:"duration,omitempty"`
}

// createScan creates a new scan
func (s *Server) createScan(c *gin.Context) {
	var req CreateScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Generate scan ID
	scanID := uuid.New().String()

	// Convert options to JSON string
	optionsJSON := "{}"
	if req.Options != nil {
		// In a real implementation, we'd marshal this to JSON
		// For now, we'll keep it simple
	}

	// Create scan
	scan := database.NewScan(scanID, req.Target, req.Type, optionsJSON)

	if err := s.database.CreateScan(scan); err != nil {
		s.logger.Errorf("Failed to create scan: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create scan",
		})
		return
	}

	s.logger.Infof("Created new scan: %s (%s) for target: %s", scanID, req.Type, req.Target)

	// Broadcast scan started notification
	s.wsHub.BroadcastScanStarted(scanID, req.Target, req.Type)

	c.JSON(http.StatusCreated, gin.H{
		"scan_id": scanID,
		"status":  "queued",
		"message": "Scan created successfully",
	})
}

// listScans retrieves a list of scans with pagination and filtering
func (s *Server) listScans(c *gin.Context) {
	// Parse query parameters
	limitStr := c.DefaultQuery("limit", "20")
	offsetStr := c.DefaultQuery("offset", "0")
	scanType := c.Query("type")
	status := c.Query("status")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > 100 {
		limit = 20
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	// Get scans from database
	scans, total, err := s.database.ListScans(limit, offset, scanType, status)
	if err != nil {
		s.logger.Errorf("Failed to list scans: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve scans",
		})
		return
	}

	// Convert to response format
	var scanResponses []*ScanResponse
	for _, scan := range scans {
		response := &ScanResponse{Scan: scan}

		// Add duration if available
		if duration := scan.Duration(); duration != nil {
			durationStr := duration.String()
			response.Duration = &durationStr
		}

		scanResponses = append(scanResponses, response)
	}

	c.JSON(http.StatusOK, gin.H{
		"scans":  scanResponses,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// getScan retrieves a specific scan by ID
func (s *Server) getScan(c *gin.Context) {
	scanID := c.Param("id")

	scan, err := s.database.GetScan(scanID)
	if err != nil {
		if err.Error() == "scan not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Scan not found",
			})
			return
		}

		s.logger.Errorf("Failed to get scan: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve scan",
		})
		return
	}

	// Convert to response format
	response := &ScanResponse{Scan: scan}
	if duration := scan.Duration(); duration != nil {
		durationStr := duration.String()
		response.Duration = &durationStr
	}

	c.JSON(http.StatusOK, response)
}

// updateScan updates an existing scan
func (s *Server) updateScan(c *gin.Context) {
	scanID := c.Param("id")

	var req UpdateScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Get existing scan
	scan, err := s.database.GetScan(scanID)
	if err != nil {
		if err.Error() == "scan not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Scan not found",
			})
			return
		}

		s.logger.Errorf("Failed to get scan: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve scan",
		})
		return
	}

	// Update fields if provided
	now := time.Now()
	if req.Status != nil {
		scan.Status = *req.Status

		// Update timestamps based on status
		if *req.Status == database.ScanStatusRunning && scan.StartedAt == nil {
			scan.StartedAt = &now
		} else if *req.Status == database.ScanStatusCompleted && scan.CompletedAt == nil {
			scan.CompletedAt = &now
			scan.Progress = 100
		} else if *req.Status == database.ScanStatusFailed && scan.CompletedAt == nil {
			scan.CompletedAt = &now
		}
	}

	if req.Progress != nil {
		scan.Progress = *req.Progress
	}

	if req.ErrorMessage != nil {
		scan.ErrorMessage = req.ErrorMessage
	}

	// Update scan in database
	if err := s.database.UpdateScan(scan); err != nil {
		s.logger.Errorf("Failed to update scan: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update scan",
		})
		return
	}

	// Broadcast progress update if status changed
	if req.Status != nil {
		currentTask := ""
		if scan.Status == database.ScanStatusRunning {
			currentTask = "Processing scan"
		}
		s.wsHub.BroadcastScanProgress(scanID, scan.Progress, scan.Status, currentTask)

		// Broadcast completion or error
		if scan.Status == database.ScanStatusCompleted {
			// Get results count
			results, _ := s.database.GetScanResults(scanID, "")
			s.wsHub.BroadcastScanCompleted(scan, len(results))
		} else if scan.Status == database.ScanStatusFailed && scan.ErrorMessage != nil {
			s.wsHub.BroadcastScanError(scanID, *scan.ErrorMessage)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Scan updated successfully",
		"scan":    scan,
	})
}

// deleteScan deletes a scan and all its results
func (s *Server) deleteScan(c *gin.Context) {
	scanID := c.Param("id")

	if err := s.database.DeleteScan(scanID); err != nil {
		if err.Error() == "scan not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Scan not found",
			})
			return
		}

		s.logger.Errorf("Failed to delete scan: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete scan",
		})
		return
	}

	s.logger.Infof("Deleted scan: %s", scanID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Scan deleted successfully",
	})
}

// getScanResults retrieves all results for a specific scan
func (s *Server) getScanResults(c *gin.Context) {
	scanID := c.Param("id")
	resultType := c.Query("type")

	// Check if scan exists
	_, err := s.database.GetScan(scanID)
	if err != nil {
		if err.Error() == "scan not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Scan not found",
			})
			return
		}

		s.logger.Errorf("Failed to get scan: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve scan",
		})
		return
	}

	// Get results
	results, err := s.database.GetScanResults(scanID, resultType)
	if err != nil {
		s.logger.Errorf("Failed to get scan results: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve scan results",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"scan_id": scanID,
		"results": results,
		"count":   len(results),
	})
}

// exportScanResults exports scan results in specified format
func (s *Server) exportScanResults(c *gin.Context) {
	scanID := c.Param("id")
	format := c.DefaultQuery("format", "json")

	if format != "json" && format != "csv" && format != "xml" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid format. Supported formats: json, csv, xml",
		})
		return
	}

	// Check if scan exists
	_, err := s.database.GetScan(scanID)
	if err != nil {
		if err.Error() == "scan not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Scan not found",
			})
			return
		}

		s.logger.Errorf("Failed to get scan: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve scan",
		})
		return
	}

	// Get all results
	results, err := s.database.GetScanResults(scanID, "")
	if err != nil {
		s.logger.Errorf("Failed to get scan results for export: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve scan results",
		})
		return
	}

	// For now, return JSON format
	// TODO: Implement proper export functionality for different formats
	switch format {
	case "json":
		c.Header("Content-Disposition", "attachment; filename=scan_"+scanID+".json")
		c.Header("Content-Type", "application/json")
		c.JSON(http.StatusOK, gin.H{
			"scan_id":    scanID,
			"exported_at": time.Now().UTC(),
			"format":     format,
			"results":    results,
		})
	default:
		// Placeholder for other formats
		c.JSON(http.StatusNotImplemented, gin.H{
			"error": "Export format not yet implemented",
			"format": format,
		})
	}
}