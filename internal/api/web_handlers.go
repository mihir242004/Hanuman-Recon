package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// getConfig returns the current configuration
func (s *Server) getConfig(c *gin.Context) {
	// Return sanitized configuration (no sensitive data)
	config := gin.H{
		"server": gin.H{
			"host":  s.config.Server.Host,
			"port":  s.config.Server.Port,
			"debug": s.config.Server.Debug,
		},
		"scanner": gin.H{
			"concurrent_scans":  s.config.Scanner.ConcurrentScans,
			"timeout_network":   s.config.Scanner.TimeoutNetwork,
			"timeout_web":       s.config.Scanner.TimeoutWeb,
			"timeout_domain":    s.config.Scanner.TimeoutDomain,
			"network": gin.H{
				"default_ports":    s.config.Scanner.Network.DefaultPorts,
				"scan_techniques":  s.config.Scanner.Network.ScanTechniques,
			},
			"web": gin.H{
				"max_redirects": s.config.Scanner.Web.MaxRedirects,
				"verify_ssl":    s.config.Scanner.Web.VerifySSL,
			},
			"domain": gin.H{
				"dns_servers":     s.config.Scanner.Domain.DNSServers,
				"whois_timeout":   s.config.Scanner.Domain.WhoisTimeout,
			},
		},
		"export": gin.H{
			"output_directory": s.config.Export.OutputDirectory,
			"max_file_size":    s.config.Export.MaxFileSize,
		},
		"logging": gin.H{
			"level": s.config.Logging.Level,
		},
	}

	c.JSON(http.StatusOK, config)
}

// updateConfig updates the configuration
func (s *Server) updateConfig(c *gin.Context) {
	var configUpdates map[string]interface{}
	if err := c.ShouldBindJSON(&configUpdates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// TODO: Implement configuration updates
	// For now, return a placeholder response
	c.JSON(http.StatusNotImplemented, gin.H{
		"error": "Configuration updates not yet implemented",
		"message": "This endpoint will allow updating configuration values",
	})
}

// getStats returns server and scan statistics
func (s *Server) getStats(c *gin.Context) {
	// Get scan statistics
	allScans, _, err := s.database.ListScans(1000, 0, "", "")
	if err != nil {
		s.logger.Errorf("Failed to get scan statistics: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve statistics",
		})
		return
	}

	// Calculate statistics
	stats := gin.H{
		"total_scans": len(allScans),
		"status_counts": gin.H{},
		"type_counts": gin.H{},
	}

	statusCounts := make(map[string]int)
	typeCounts := make(map[string]int)

	for _, scan := range allScans {
		statusCounts[scan.Status]++
		typeCounts[scan.Type]++
	}

	stats["status_counts"] = statusCounts
	stats["type_counts"] = typeCounts

	// Add server info
	stats["server"] = gin.H{
		"version": "1.0.0",
		"uptime":  "0s", // TODO: Implement uptime tracking
	}

	c.JSON(http.StatusOK, stats)
}

// searchResults searches across all scan results
func (s *Server) searchResults(c *gin.Context) {
	query := c.Query("q")
	scanType := c.Query("type")
	resultType := c.Query("result_type")

	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Search query is required",
		})
		return
	}

	// TODO: Implement full-text search functionality
	// For now, return a placeholder response
	c.JSON(http.StatusNotImplemented, gin.H{
		"error": "Search functionality not yet implemented",
		"message": "This endpoint will search across scan results",
		"query": query,
		"filters": gin.H{
			"type": scanType,
			"result_type": resultType,
		},
	})
}

// Web UI handlers

// webIndex serves the main index page
func (s *Server) webIndex(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "Hanuman-Recon",
	})
}

// webDashboard serves the dashboard page
func (s *Server) webDashboard(c *gin.Context) {
	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"title": "Dashboard - Hanuman-Recon",
	})
}

// webScans serves the scans list page
func (s *Server) webScans(c *gin.Context) {
	c.HTML(http.StatusOK, "scans.html", gin.H{
		"title": "Scans - Hanuman-Recon",
	})
}

// webScanDetail serves the scan detail page
func (s *Server) webScanDetail(c *gin.Context) {
	scanID := c.Param("id")

	c.HTML(http.StatusOK, "scan_detail.html", gin.H{
		"title":   "Scan Detail - Hanuman-Recon",
		"scan_id": scanID,
	})
}