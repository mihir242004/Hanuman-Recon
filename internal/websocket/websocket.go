package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/hanuman-recon/hanuman-recon/internal/database"
)

// Upgrader is used to upgrade HTTP connections to WebSocket connections
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for now, make configurable later
	},
}

// Hub maintains the set of active clients and broadcasts messages to them
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Inbound messages from the clients
	broadcast chan []byte

	// Register requests from the clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Mutex for thread safety
	mutex sync.RWMutex
}

// Client is a middleman between the websocket connection and the hub
type Client struct {
	hub *Hub

	// The websocket connection
	conn *websocket.Conn

	// Buffered channel of outbound messages
	send chan []byte

	// Client ID (optional, for tracking)
	id string
}

// Message represents a WebSocket message
type Message struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

// ScanProgressMessage represents a scan progress update
type ScanProgressMessage struct {
	ScanID      string `json:"scan_id"`
	Progress    int    `json:"progress"`
	Status      string `json:"status"`
	CurrentTask string `json:"current_task,omitempty"`
}

// ScanStartedMessage represents a scan started notification
type ScanStartedMessage struct {
	ScanID string `json:"scan_id"`
	Target string `json:"target"`
	Type   string `json:"type"`
}

// ScanCompletedMessage represents a scan completed notification
type ScanCompletedMessage struct {
	ScanID    string `json:"scan_id"`
	Target    string `json:"target"`
	Type      string `json:"type"`
	Duration  string `json:"duration"`
	Results   int    `json:"results_count"`
}

// ScanErrorMessage represents a scan error notification
type ScanErrorMessage struct {
	ScanID string `json:"scan_id"`
	Error  string `json:"error"`
}

// ResultMessage represents a new scan result
type ResultMessage struct {
	ScanID     string `json:"scan_id"`
	ResultID   string `json:"result_id"`
	ResultType string `json:"result_type"`
	Data       interface{} `json:"data"`
}

// NewHub creates a new WebSocket hub
func NewHub() *Hub {
	return &Hub{
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
	}
}

// Run starts the hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			h.clients[client] = true
			h.mutex.Unlock()
			log.Printf("Client connected. Total clients: %d", len(h.clients))

		case client := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				log.Printf("Client disconnected. Total clients: %d", len(h.clients))
			}
			h.mutex.Unlock()

		case message := <-h.broadcast:
			h.mutex.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					// Client send buffer is full, disconnect
					delete(h.clients, client)
					close(client.send)
				}
			}
			h.mutex.RUnlock()
		}
	}
}

// BroadcastMessage broadcasts a message to all connected clients
func (h *Hub) BroadcastMessage(messageType string, data interface{}) error {
	message := Message{
		Type: messageType,
		Data: data,
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		return err
	}

	select {
	case h.broadcast <- messageBytes:
	default:
		// Broadcast channel is full
		log.Println("Broadcast channel is full, dropping message")
	}

	return nil
}

// BroadcastScanProgress broadcasts a scan progress update
func (h *Hub) BroadcastScanProgress(scanID string, progress int, status, currentTask string) {
	message := ScanProgressMessage{
		ScanID:      scanID,
		Progress:    progress,
		Status:      status,
		CurrentTask: currentTask,
	}

	h.BroadcastMessage("scan.progress", message)
}

// BroadcastScanStarted broadcasts a scan started notification
func (h *Hub) BroadcastScanStarted(scanID, target, scanType string) {
	message := ScanStartedMessage{
		ScanID: scanID,
		Target: target,
		Type:   scanType,
	}

	h.BroadcastMessage("scan.started", message)
}

// BroadcastScanCompleted broadcasts a scan completed notification
func (h *Hub) BroadcastScanCompleted(scan *database.Scan, resultsCount int) {
	duration := ""
	if dur := scan.Duration(); dur != nil {
		duration = dur.String()
	}

	message := ScanCompletedMessage{
		ScanID:   scan.ID,
		Target:   scan.Target,
		Type:     scan.Type,
		Duration: duration,
		Results:  resultsCount,
	}

	h.BroadcastMessage("scan.completed", message)
}

// BroadcastScanError broadcasts a scan error notification
func (h *Hub) BroadcastScanError(scanID, error string) {
	message := ScanErrorMessage{
		ScanID: scanID,
		Error:  error,
	}

	h.BroadcastMessage("scan.error", message)
}

// BroadcastResult broadcasts a new scan result
func (h *Hub) BroadcastResult(scanID, resultID, resultType string, data interface{}) {
	message := ResultMessage{
		ScanID:     scanID,
		ResultID:   resultID,
		ResultType: resultType,
		Data:       data,
	}

	h.BroadcastMessage("scan.result", message)
}

// GetClientCount returns the number of connected clients
func (h *Hub) GetClientCount() int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	return len(h.clients)
}

// ServeWebSocket handles WebSocket requests from clients
func ServeWebSocket(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	client := &Client{
		hub:  hub,
		conn: conn,
		send: make(chan []byte, 256), // Buffered channel
		id:   generateClientID(),
	}

	client.hub.register <- client

	// Allow collection of memory referenced by the caller by doing all work in new goroutines
	go client.writePump()
	go client.readPump()
}

// readPump pumps messages from the websocket connection to the hub
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Handle incoming messages from client
		c.handleMessage(message)
	}
}

// writePump pumps messages from the hub to the websocket connection
func (c *Client) writePump() {
	ticker := make(chan struct{})
	defer func() {
		close(ticker)
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				// Hub closed the channel
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			err := c.conn.WriteMessage(websocket.TextMessage, message)
			if err != nil {
				log.Printf("WebSocket write error: %v", err)
				return
			}

		case <-ticker:
			// Send ping message periodically
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleMessage handles incoming messages from clients
func (c *Client) handleMessage(message []byte) {
	var msg Message
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Printf("Invalid message format: %v", err)
		return
	}

	// Handle different message types
	switch msg.Type {
	case "ping":
		// Respond with pong
		response := Message{Type: "pong", Data: map[string]string{"client_id": c.id}}
		if data, err := json.Marshal(response); err == nil {
			select {
			case c.send <- data:
			default:
				// Send buffer is full
			}
		}

	case "subscribe":
		// Handle subscription to specific scan updates
		// TODO: Implement scan-specific subscriptions
		log.Printf("Client %s subscribed to updates", c.id)

	default:
		log.Printf("Unknown message type: %s", msg.Type)
	}
}

// generateClientID generates a unique client ID
func generateClientID() string {
	// For simplicity, use a timestamp-based ID
	// In production, you might want to use UUID or similar
	return "client_" + string(rune(len("websocket")))
}