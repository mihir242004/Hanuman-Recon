package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hanuman-recon/hanuman-recon/internal/config"
	"github.com/hanuman-recon/hanuman-recon/internal/database"
	"github.com/hanuman-recon/hanuman-recon/internal/websocket"
	"github.com/sirupsen/logrus"
)

// Server represents the HTTP server
type Server struct {
	config     *config.Config
	database   *database.Database
	logger     *logrus.Logger
	router     *gin.Engine
	httpServer *http.Server
	wsHub      *websocket.Hub
}

// NewServer creates a new server instance
func NewServer(cfg *config.Config, db *database.Database, logger *logrus.Logger) *Server {
	// Set Gin mode
	if cfg.Server.Debug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Add middleware
	router.Use(gin.LoggerWithWriter(logger.Writer))
	router.Use(gin.Recovery())

	// CORS middleware
	if cfg.Server.EnableCORS {
		router.Use(func(c *gin.Context) {
			c.Header("Access-Control-Allow-Origin", "*")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")

			if c.Request.Method == "OPTIONS" {
				c.AbortWithStatus(204)
				return
			}

			c.Next()
		})
	}

	// Create WebSocket hub
	wsHub := websocket.NewHub()
	go wsHub.Run()

	server := &Server{
		config:   cfg,
		database: db,
		logger:   logger,
		router:   router,
		wsHub:    wsHub,
	}

	// Setup routes
	server.setupRoutes()

	return server
}

// Start starts the HTTP server
func (s *Server) Start(addr string) error {
	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return s.httpServer.Shutdown(ctx)
}

// setupRoutes configures all API routes
func (s *Server) setupRoutes() {
	// Health check
	s.router.GET("/health", s.healthCheck)

	// API v1 routes
	v1 := s.router.Group("/api/v1")
	{
		// Scan management
		scans := v1.Group("/scans")
		{
			scans.POST("", s.createScan)
			scans.GET("", s.listScans)
			scans.GET("/:id", s.getScan)
			scans.PUT("/:id", s.updateScan)
			scans.DELETE("/:id", s.deleteScan)
			scans.GET("/:id/results", s.getScanResults)
			scans.GET("/:id/export", s.exportScanResults)
		}

		// Results
		results := v1.Group("/results")
		{
			results.GET("/search", s.searchResults)
		}

		// Configuration
		v1.GET("/config", s.getConfig)
		v1.PUT("/config", s.updateConfig)

		// Statistics
		v1.GET("/stats", s.getStats)
	}

	// WebSocket endpoint
	s.router.GET("/ws", func(c *gin.Context) {
		websocket.ServeWebSocket(s.wsHub, c.Writer, c.Request)
	})

	// Static files for web UI
	s.router.Static("/static", "./web/static")
	s.router.LoadHTMLGlob("web/templates/*")

	// Web UI routes
	s.router.GET("/", s.webIndex)
	s.router.GET("/dashboard", s.webDashboard)
	s.router.GET("/scans", s.webScans)
	s.router.GET("/scan/:id", s.webScanDetail)
}

// healthCheck returns server health status
func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"timestamp": time.Now().UTC(),
		"version":   "1.0.0",
	})
}