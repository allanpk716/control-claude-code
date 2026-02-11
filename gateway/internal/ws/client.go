package ws

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// OnMessageFunc is the callback type for handling received messages.
type OnMessageFunc func(message []byte)

// OnDisconnectFunc is the callback type for handling client disconnection.
type OnDisconnectFunc func()

// Client represents a WebSocket client connection.
// Each client manages its own read and write pumps as separate goroutines
// to satisfy the Gorilla WebSocket constraint of single concurrent reader/writer.
type Client struct {
	// id is the unique client identifier (UUID v4)
	id string
	// conn is the underlying WebSocket connection
	conn *websocket.Conn
	// sessionID is the session this client is connected to
	sessionID string
	// send is the buffered channel for outbound messages
	send chan []byte
	// done is closed when the client should shut down
	done chan struct{}
	// logger for client operations
	logger *slog.Logger
	// mu protects write operations to the connection
	mu sync.Mutex
	// connectedAt records when the client connected
	connectedAt time.Time
	// onMessage is the callback for received messages
	onMessage OnMessageFunc
	// pongMisses counts consecutive missed pong responses (WebSocket-level)
	pongMisses int
	// pongReceived is signaled when an application-level pong is received
	pongReceived chan struct{}
	// consecutivePongFailures counts consecutive missed application-level pongs
	consecutivePongFailures int
	// onDisconnect is called when the client should disconnect due to heartbeat failure
	onDisconnect OnDisconnectFunc
}

// NewClient creates a new WebSocket client.
// The client is created with a unique ID and initialized channels.
// The caller should start the read and write pumps after creation.
func NewClient(conn *websocket.Conn, sessionID string, logger *slog.Logger) *Client {
	clientID := uuid.New().String()
	return &Client{
		id:                    clientID,
		conn:                  conn,
		sessionID:             sessionID,
		send:                  make(chan []byte, SendChannelSize),
		done:                  make(chan struct{}),
		logger:                logger.With("clientId", clientID).With("sessionId", sessionID),
		connectedAt:           time.Now(),
		pongMisses:            0,
		pongReceived:          make(chan struct{}, 1),
		consecutivePongFailures: 0,
	}
}

// SetOnMessage sets the callback for received messages.
// This should be called before starting the read pump.
func (c *Client) SetOnMessage(handler OnMessageFunc) {
	c.onMessage = handler
}

// SetOnDisconnect sets the callback for client disconnection.
// This is called when the client should disconnect due to heartbeat failure.
func (c *Client) SetOnDisconnect(handler OnDisconnectFunc) {
	c.onDisconnect = handler
}

// ID returns the client's unique identifier.
func (c *Client) ID() string {
	return c.id
}

// SessionID returns the session ID this client is connected to.
func (c *Client) SessionID() string {
	return c.sessionID
}

// ConnectedAt returns the time when the client connected.
func (c *Client) ConnectedAt() time.Time {
	return c.connectedAt
}

// Send queues a message to be sent to the client.
// This is non-blocking - if the send channel is full, the message is dropped.
// Returns true if the message was queued, false if dropped.
func (c *Client) Send(message []byte) bool {
	select {
	case c.send <- message:
		return true
	default:
		c.logger.Warn("send channel full, message dropped")
		return false
	}
}

// Close initiates a graceful shutdown of the client.
// It closes the done channel, which signals both pumps to stop.
func (c *Client) Close() {
	select {
	case <-c.done:
		// Already closed
	default:
		close(c.done)
	}
}

// SignalPongReceived signals that an application-level pong was received.
// This is called by the Hub when a pong message is received from this client.
// It resets the consecutive pong failure counter.
func (c *Client) SignalPongReceived() {
	select {
	case c.pongReceived <- struct{}{}:
		// Signal sent successfully
	default:
		// Channel already has a signal, no need to send another
	}
	c.consecutivePongFailures = 0
}

// ConsecutivePongFailures returns the number of consecutive missed pongs.
func (c *Client) ConsecutivePongFailures() int {
	return c.consecutivePongFailures
}

// checkHeartbeat is the heartbeat checker goroutine.
// It runs as a separate goroutine and:
// - Periodically checks for application-level pong responses
// - Tracks consecutive pong failures
// - Triggers disconnect when max failures reached
//
// Per CONTEXT.md:
// - Heartbeat initiator: client sends Ping, server responds with Pong
// - Interval: 30 seconds
// - Timeout: 10 seconds (wait for Pong response)
// - Failure: 3 consecutive misses triggers disconnect
func (c *Client) checkHeartbeat() {
	ticker := time.NewTicker(PingInterval)
	defer func() {
		ticker.Stop()
		c.logger.Debug("heartbeat checker stopped")
	}()

	for {
		select {
		case <-c.done:
			// Client shutting down
			return

		case <-ticker.C:
			// Time to check for pong response
			// Wait for pong with timeout
			if !c.waitForPong(PongTimeout) {
				// Pong not received within timeout
				c.consecutivePongFailures++
				c.logger.Warn("pong timeout",
					"consecutiveFailures", c.consecutivePongFailures,
					"maxFailures", MaxConsecutivePongFailures)

				// Check if max failures reached
				if c.consecutivePongFailures >= MaxConsecutivePongFailures {
					c.logger.Error("max consecutive pong failures reached, disconnecting",
						"failures", c.consecutivePongFailures)
					// Call disconnect callback if set
					if c.onDisconnect != nil {
						c.onDisconnect()
					}
					// Close the client
					c.Close()
					return
				}
			}
		}
	}
}

// waitForPong waits for a pong signal with the given timeout.
// Returns true if pong was received, false if timeout.
func (c *Client) waitForPong(timeout time.Duration) bool {
	select {
	case <-c.pongReceived:
		// Pong received
		c.consecutivePongFailures = 0
		return true
	case <-time.After(timeout):
		// Timeout waiting for pong
		return false
	case <-c.done:
		// Client shutting down
		return false
	}
}

// writePump handles all write operations to the WebSocket connection.
// It runs as a separate goroutine and handles:
// - Outbound messages from the send channel
// - Periodic ping messages for connection health
// - Graceful shutdown via the done channel
//
// This method satisfies the single-writer constraint of Gorilla WebSocket.
func (c *Client) writePump() {
	ticker := time.NewTicker(PingInterval)
	defer func() {
		ticker.Stop()
		c.conn.Close()
		c.logger.Debug("write pump stopped")
	}()

	for {
		select {
		case <-c.done:
			// Graceful shutdown - send close message
			c.mu.Lock()
			c.conn.SetWriteDeadline(time.Now().Add(WriteTimeout))
			c.conn.WriteMessage(websocket.CloseMessage, []byte{})
			c.mu.Unlock()
			return

		case message, ok := <-c.send:
			if !ok {
				// Send channel closed - this shouldn't happen in our design
				c.logger.Warn("send channel closed unexpectedly")
				return
			}

			c.mu.Lock()
			c.conn.SetWriteDeadline(time.Now().Add(WriteTimeout))
			err := c.conn.WriteMessage(websocket.TextMessage, message)
			c.mu.Unlock()

			if err != nil {
				c.logger.Error("write error", "error", err)
				return
			}

		case <-ticker.C:
			// Send WebSocket-level ping (not application-level)
			c.mu.Lock()
			c.conn.SetWriteDeadline(time.Now().Add(WriteTimeout))
			err := c.conn.WriteMessage(websocket.PingMessage, nil)
			c.mu.Unlock()

			if err != nil {
				c.logger.Error("ping write error", "error", err)
				return
			}
		}
	}
}

// readPump handles all read operations from the WebSocket connection.
// It runs as a separate goroutine and handles:
// - Incoming messages forwarded to the onMessage callback
// - Pong messages resetting the read deadline
// - Connection close and error handling
//
// This method satisfies the single-reader constraint of Gorilla WebSocket.
func (c *Client) readPump() {
	defer func() {
		c.Close() // Signal writePump to stop
		c.conn.Close()
		c.logger.Debug("read pump stopped")
	}()

	// Configure read limits and deadlines
	c.conn.SetReadLimit(MaxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(PingInterval + PongTimeout))

	// Set up pong handler to reset deadline and clear miss counter
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(PingInterval + PongTimeout))
		c.pongMisses = 0
		return nil
	})

	for {
		select {
		case <-c.done:
			// Graceful shutdown
			return
		default:
			_, message, err := c.conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					c.logger.Error("read error", "error", err)
				} else {
					c.logger.Debug("connection closed", "error", err)
				}
				return
			}

			// Forward message to handler if set
			if c.onMessage != nil {
				c.onMessage(message)
			}
		}
	}
}

// Run starts both the read and write pumps.
// This is a convenience method that starts both pumps as goroutines.
// It returns immediately - the pumps run in the background.
func (c *Client) Run() {
	go c.writePump()
	go c.readPump()
	go c.checkHeartbeat()
}

// RunWithContext starts both pumps with context cancellation support.
// When the context is cancelled, the client will shut down gracefully.
func (c *Client) RunWithContext(ctx context.Context) {
	go func() {
		<-ctx.Done()
		c.Close()
	}()

	c.Run()
}
