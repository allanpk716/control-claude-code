package ws

import (
	"encoding/json"
	"log/slog"
	"sync"
	"time"
)

// Hub manages WebSocket connections within a single session.
// It provides per-session connection registry and broadcast capabilities.
type Hub struct {
	// sessionID is the ID of the session this hub belongs to
	sessionID string
	// clients maps client IDs to their connections
	clients map[string]*Client
	// mu protects the clients map
	mu sync.RWMutex
	// logger for hub operations
	logger *slog.Logger
	// onMessage is the callback for incoming client messages
	onMessage OnMessageFunc
	// onClientDisconnect is called when a client disconnects
	onClientDisconnect func(clientID string)
	// messageQueue caches broadcast messages for disconnection recovery
	messageQueue *MessageQueue
	// messageRouter handles routing of incoming messages to handlers
	messageRouter *MessageRouter
}

// NewHub creates a new Hub for managing connections within a session.
func NewHub(sessionID string, logger *slog.Logger) *Hub {
	if logger == nil {
		logger = slog.Default()
	}

	return &Hub{
		sessionID:    sessionID,
		clients:      make(map[string]*Client),
		logger:       logger.With("sessionId", sessionID, "component", "ws_hub"),
		messageQueue: NewMessageQueue(),
	}
}

// SetOnMessage sets the callback for handling incoming messages from clients.
// This should be called before any clients are registered.
func (h *Hub) SetOnMessage(handler OnMessageFunc) {
	h.onMessage = handler
}

// SetOnClientDisconnect sets the callback for when a client disconnects.
func (h *Hub) SetOnClientDisconnect(handler func(clientID string)) {
	h.onClientDisconnect = handler
}

// SetMessageRouter sets the message router for handling incoming messages.
// This should be called before any clients are registered.
func (h *Hub) SetMessageRouter(router *MessageRouter) {
	h.messageRouter = router
	// Set up the onMessage callback to route messages
	h.onMessage = func(message []byte) {
		// This is a placeholder - actual routing needs clientID
		// The real routing happens in handleMessageWithClientID
	}
}

// GetMessageRouter returns the message router.
func (h *Hub) GetMessageRouter() *MessageRouter {
	return h.messageRouter
}

// Register adds a client to the hub and starts its pumps.
// The client will receive messages broadcast to the hub.
// This method accepts interface{} to satisfy the session.WSHub interface.
// The client parameter must be of type *Client.
func (h *Hub) Register(client interface{}) {
	c, ok := client.(*Client)
	if !ok {
		h.logger.Error("invalid client type passed to Register")
		return
	}

	h.mu.Lock()
	h.clients[c.ID()] = c
	h.mu.Unlock()

	// Set up message handler for the client
	if h.messageRouter != nil {
		// Create a closure that captures the client ID
		clientID := c.ID()
		c.SetOnMessage(func(message []byte) {
			h.messageRouter.HandleMessage(message, clientID)
		})
	} else if h.onMessage != nil {
		c.SetOnMessage(h.onMessage)
	}

	// Set up disconnect callback for heartbeat failures
	c.SetOnDisconnect(func() {
		h.Unregister(c.ID())
	})

	// Start the client's read and write pumps
	c.Run()

	h.logger.Info("client connected",
		"clientId", c.ID(),
		"clientCount", h.ClientCount())
}

// Unregister removes a client from the hub.
// It closes the client's send channel and calls the disconnect callback if set.
func (h *Hub) Unregister(clientID string) {
	h.mu.Lock()
	client, exists := h.clients[clientID]
	if exists {
		delete(h.clients, clientID)
	}
	h.mu.Unlock()

	if !exists {
		return
	}

	// Close the client
	client.Close()

	h.logger.Info("client disconnected",
		"clientId", clientID,
		"clientCount", h.ClientCount())

	// Call disconnect callback if set
	if h.onClientDisconnect != nil {
		h.onClientDisconnect(clientID)
	}
}

// Broadcast sends a message to all connected clients except the excluded one.
// Uses non-blocking send to prevent slow clients from blocking the hub.
// If a client's send channel is full, the message is dropped for that client.
// Messages are queued for disconnection recovery.
func (h *Hub) Broadcast(message []byte, excludeClientID string) {
	// Queue the message for disconnection recovery before broadcasting
	h.queueMessage(message)

	h.mu.RLock()
	defer h.mu.RUnlock()

	for clientID, client := range h.clients {
		// Skip excluded client
		if clientID == excludeClientID {
			continue
		}

		// Non-blocking send - if channel is full, message is dropped
		if !client.Send(message) {
			h.logger.Warn("broadcast message dropped for slow client",
				"clientId", clientID)
		}
	}
}

// queueMessage extracts the message ID and queues the message for disconnection recovery.
func (h *Hub) queueMessage(message []byte) {
	// Extract message ID and timestamp from the serialized JSON
	var msgInfo struct {
		ID        string `json:"id"`
		Timestamp int64  `json:"timestamp"`
	}

	if err := json.Unmarshal(message, &msgInfo); err != nil {
		h.logger.Warn("failed to extract message info for queuing", "error", err)
		return
	}

	queuedMsg := &QueuedMessage{
		ID:        msgInfo.ID,
		Data:      message,
		Timestamp: time.UnixMilli(msgInfo.Timestamp),
	}

	h.messageQueue.Add(queuedMsg)
	h.logger.Debug("queued message for disconnection recovery",
		"messageId", msgInfo.ID,
		"queueSize", h.messageQueue.Count())
}

// BroadcastAll sends a message to all connected clients.
func (h *Hub) BroadcastAll(message []byte) {
	h.Broadcast(message, "")
}

// SendTo sends a message to a specific client.
// Returns true if the message was queued, false if the client doesn't exist
// or the channel was full.
func (h *Hub) SendTo(clientID string, message []byte) bool {
	h.mu.RLock()
	client, exists := h.clients[clientID]
	h.mu.RUnlock()

	if !exists {
		return false
	}

	return client.Send(message)
}

// ClientCount returns the number of connected clients.
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// HasClients returns true if there are any connected clients.
func (h *Hub) HasClients() bool {
	return h.ClientCount() > 0
}

// ClientIDs returns a list of all connected client IDs.
func (h *Hub) ClientIDs() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	ids := make([]string, 0, len(h.clients))
	for id := range h.clients {
		ids = append(ids, id)
	}
	return ids
}

// Close closes all client connections and clears the hub.
// This should be called when the session is stopping.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Close all clients
	for clientID, client := range h.clients {
		client.Close()
		h.logger.Debug("closed client connection", "clientId", clientID)
	}

	// Clear the map
	h.clients = make(map[string]*Client)

	// Clear the message queue
	h.messageQueue.Clear()

	h.logger.Info("hub closed")
}

// GetQueuedMessagesAfter returns all queued messages after the given message ID.
// This is used for client reconnection sync.
// If lastID is empty or not found, returns all messages.
func (h *Hub) GetQueuedMessagesAfter(lastID string) []*QueuedMessage {
	return h.messageQueue.GetAfter(lastID)
}

// ClearMessageQueue clears all queued messages.
// This should be called when the session ends.
func (h *Hub) ClearMessageQueue() {
	h.messageQueue.Clear()
	h.logger.Debug("message queue cleared")
}

// QueuedMessageCount returns the number of queued messages.
func (h *Hub) QueuedMessageCount() int {
	return h.messageQueue.Count()
}
