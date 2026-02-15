package ws

import (
	"encoding/json"
	"log/slog"
)

// MessageRouter handles routing of incoming WebSocket messages to appropriate handlers.
// It provides the downstream (client -> session) message handling logic.
type MessageRouter struct {
	// sessionID is the ID of the session this router belongs to
	sessionID string
	// logger for router operations
	logger *slog.Logger
	// handlers is the map of message type to handler functions
	handlers map[WSMessageType]MessageHandlerFunc
	// hub is the Hub for broadcasting responses
	hub *Hub
	// sendMessageToSession is the callback to send a message to the session
	sendMessageToSession func(sessionID string, message string) error
	// approvePermission is the callback to approve/deny a permission
	approvePermission func(sessionID string, toolUseID string, approved bool) error
	// executeCommand is the callback to execute a shell command
	executeCommand func(sessionID string, commandID string, command string) error
	// terminateCommand is the callback to terminate a running command
	terminateCommand func(sessionID string, commandID string) error
	// cancelQueuedCommand is the callback to cancel a queued command
	cancelQueuedCommand func(sessionID string, commandID string) error
}

// MessageHandlerFunc is the signature for message handler functions.
type MessageHandlerFunc func(payload json.RawMessage, clientID string)

// MessageRouterOption is a functional option for configuring MessageRouter.
type MessageRouterOption func(*MessageRouter)

// WithExecuteCommand sets the execute command callback.
func WithExecuteCommand(fn func(sessionID string, commandID string, command string) error) MessageRouterOption {
	return func(r *MessageRouter) {
		r.executeCommand = fn
	}
}

// WithTerminateCommand sets the terminate command callback.
func WithTerminateCommand(fn func(sessionID string, commandID string) error) MessageRouterOption {
	return func(r *MessageRouter) {
		r.terminateCommand = fn
	}
}

// WithCancelQueuedCommand sets the cancel queued command callback.
func WithCancelQueuedCommand(fn func(sessionID string, commandID string) error) MessageRouterOption {
	return func(r *MessageRouter) {
		r.cancelQueuedCommand = fn
	}
}

// NewMessageRouter creates a new MessageRouter for a session.
func NewMessageRouter(
	sessionID string,
	hub *Hub,
	logger *slog.Logger,
	sendMessageToSession func(sessionID string, message string) error,
	approvePermission func(sessionID string, toolUseID string, approved bool) error,
	opts ...MessageRouterOption,
) *MessageRouter {
	if logger == nil {
		logger = slog.Default()
	}

	router := &MessageRouter{
		sessionID:            sessionID,
		logger:               logger.With("sessionId", sessionID, "component", "ws_message_router"),
		handlers:             make(map[WSMessageType]MessageHandlerFunc),
		hub:                  hub,
		sendMessageToSession: sendMessageToSession,
		approvePermission:    approvePermission,
	}

	// Apply options
	for _, opt := range opts {
		opt(router)
	}

	// Register default handlers
	router.registerHandlers()

	return router
}

// registerHandlers registers all the default message handlers.
func (r *MessageRouter) registerHandlers() {
	r.handlers[WSMsgUserMessage] = r.handleUserMessage
	r.handlers[WSMsgSlashCommand] = r.handleSlashCommand
	r.handlers[WSMsgApproveRequest] = r.handleApproveRequest
	r.handlers[WSMsgSyncRequest] = r.handleSyncRequest
	r.handlers[WSMsgPong] = r.handlePong
	r.handlers[WSMsgExecuteCommand] = r.handleExecuteCommand
	r.handlers[WSMsgTerminateCommand] = r.handleTerminateCommand
	r.handlers[WSMsgCancelQueuedCommand] = r.handleCancelQueuedCommand
}

// HandleMessage routes an incoming message to the appropriate handler.
// It parses the WSMessage envelope and calls the registered handler.
func (r *MessageRouter) HandleMessage(rawMessage []byte, clientID string) {
	// Parse the message envelope
	var msg WSMessage
	if err := json.Unmarshal(rawMessage, &msg); err != nil {
		r.logger.Warn("failed to parse message envelope", "error", err, "clientId", clientID)
		r.sendErrorToClient(clientID, "PARSE_ERROR", "Failed to parse message")
		return
	}

	r.logger.Debug("received message",
		"type", msg.Type,
		"messageId", msg.ID,
		"clientId", clientID)

	// Find the handler for this message type
	handler, exists := r.handlers[msg.Type]
	if !exists {
		r.logger.Warn("unknown message type", "type", msg.Type, "clientId", clientID)
		r.sendErrorToClient(clientID, "UNKNOWN_TYPE", "Unknown message type")
		return
	}

	// Call the handler
	handler(msg.Payload, clientID)
}

// handleUserMessage handles user_message from clients.
// Per CONTEXT.md:
// - User messages broadcast to ALL clients with source client ID
// - Multiple clients can send messages: latest overwrites (server-side timestamp)
func (r *MessageRouter) handleUserMessage(payload json.RawMessage, clientID string) {
	var userMsg UserMessagePayload
	if err := json.Unmarshal(payload, &userMsg); err != nil {
		r.logger.Warn("failed to parse user_message payload", "error", err, "clientId", clientID)
		r.sendErrorToClient(clientID, "PARSE_ERROR", "Failed to parse user_message payload")
		return
	}

	// Validate message is not empty
	if userMsg.Message == "" {
		r.logger.Warn("empty user message", "clientId", clientID)
		r.sendErrorToClient(clientID, "EMPTY_MESSAGE", "Message cannot be empty")
		return
	}

	r.logger.Debug("user message received",
		"clientId", clientID,
		"messageLength", len(userMsg.Message))

	// Send message to the session
	if r.sendMessageToSession != nil {
		if err := r.sendMessageToSession(r.sessionID, userMsg.Message); err != nil {
			r.logger.Error("failed to send message to session", "error", err, "clientId", clientID)
			r.sendErrorToClient(clientID, "SEND_FAILED", "Failed to send message to session")
			return
		}
	}

	// Broadcast user_message_broadcast to all clients with source client ID
	broadcastPayload := UserMessageBroadcastPayload{
		ClientID:  clientID,
		Message:   userMsg.Message,
		Timestamp: CurrentTimestamp(),
	}

	broadcastMsg, err := NewWSMessage(WSMsgUserMessageBroadcast, broadcastPayload)
	if err != nil {
		r.logger.Error("failed to create broadcast message", "error", err)
		return
	}

	broadcastBytes, err := json.Marshal(broadcastMsg)
	if err != nil {
		r.logger.Error("failed to marshal broadcast message", "error", err)
		return
	}

	// Broadcast to all clients (including sender) per CONTEXT.md
	r.hub.BroadcastAll(broadcastBytes)
}

// handleSlashCommand handles slash_command from clients.
// For now, commands are passed through to the session.
// Future: command list from gateway endpoint (Phase 9).
func (r *MessageRouter) handleSlashCommand(payload json.RawMessage, clientID string) {
	var cmdPayload SlashCommandPayload
	if err := json.Unmarshal(payload, &cmdPayload); err != nil {
		r.logger.Warn("failed to parse slash_command payload", "error", err, "clientId", clientID)
		r.sendErrorToClient(clientID, "PARSE_ERROR", "Failed to parse slash_command payload")
		return
	}

	// Validate command is not empty
	if cmdPayload.Command == "" {
		r.logger.Warn("empty slash command", "clientId", clientID)
		r.sendErrorToClient(clientID, "EMPTY_COMMAND", "Command cannot be empty")
		return
	}

	r.logger.Debug("slash command received",
		"clientId", clientID,
		"command", cmdPayload.Command)

	// Pass through to session as a regular message
	if r.sendMessageToSession != nil {
		if err := r.sendMessageToSession(r.sessionID, cmdPayload.Command); err != nil {
			r.logger.Error("failed to send slash command to session", "error", err, "clientId", clientID)
			r.sendErrorToClient(clientID, "SEND_FAILED", "Failed to send command to session")
			return
		}
	}
}

// handleApproveRequest handles approve_request from clients.
// Per CONTEXT.md: any client can respond, result broadcasts to all.
func (r *MessageRouter) handleApproveRequest(payload json.RawMessage, clientID string) {
	var approvePayload ApproveRequestPayload
	if err := json.Unmarshal(payload, &approvePayload); err != nil {
		r.logger.Warn("failed to parse approve_request payload", "error", err, "clientId", clientID)
		r.sendErrorToClient(clientID, "PARSE_ERROR", "Failed to parse approve_request payload")
		return
	}

	// Validate toolUseID is not empty
	if approvePayload.ToolUseID == "" {
		r.logger.Warn("empty toolUseID in approve_request", "clientId", clientID)
		r.sendErrorToClient(clientID, "EMPTY_TOOL_USE_ID", "toolUseId is required")
		return
	}

	r.logger.Debug("approve request received",
		"clientId", clientID,
		"toolUseId", approvePayload.ToolUseID,
		"approved", approvePayload.Approved)

	// Send approval to session
	if r.approvePermission != nil {
		if err := r.approvePermission(r.sessionID, approvePayload.ToolUseID, approvePayload.Approved); err != nil {
			r.logger.Error("failed to approve permission", "error", err, "clientId", clientID)
			r.sendErrorToClient(clientID, "APPROVE_FAILED", "Failed to process approval")
			return
		}
	}

	// Note: The result will be broadcast to all clients via the session's
	// event forwarding mechanism (state_change or permission_result)
}

// handleSyncRequest handles sync_request from clients for reconnection sync.
// Returns queued messages after the specified lastMessageId with pacing.
// Per CONTEXT.md: sync method is one-by-one, simulating real-time stream
// (preserving original time intervals) for typewriter experience.
func (r *MessageRouter) handleSyncRequest(payload json.RawMessage, clientID string) {
	var syncPayload SyncRequestPayload
	if err := json.Unmarshal(payload, &syncPayload); err != nil {
		r.logger.Warn("failed to parse sync_request payload", "error", err, "clientId", clientID)
		r.sendErrorToClient(clientID, "PARSE_ERROR", "Failed to parse sync_request payload")
		return
	}

	r.logger.Debug("sync request received",
		"clientId", clientID,
		"lastMessageId", syncPayload.LastMessageID)

	// Get queued messages after the last message ID
	messages := r.hub.GetQueuedMessagesAfter(syncPayload.LastMessageID)

	if len(messages) == 0 {
		r.logger.Debug("no messages to sync", "clientId", clientID)
		// Send empty sync response
		r.sendSyncResponse(clientID, []WSMessage{})
		return
	}

	r.logger.Info("syncing messages with pacing",
		"clientId", clientID,
		"messageCount", len(messages))

	// Send messages with pacing in a goroutine to preserve typewriter experience
	// Each message is sent individually via hub.SendTo with proper delays (50-500ms)
	go func() {
		send := func(data []byte) {
			r.hub.SendTo(clientID, data)
		}
		// done channel is nil (no early termination needed for sync)
		SyncMessagesWithPacing(messages, send, nil)
	}()
}

// handlePong handles pong messages from clients for application-level heartbeat.
// Signals the client's pongReceived channel and resets heartbeat failure counter.
func (r *MessageRouter) handlePong(payload json.RawMessage, clientID string) {
	r.logger.Debug("pong received", "clientId", clientID)

	// Get the client and signal pong received
	r.hub.mu.RLock()
	client, exists := r.hub.clients[clientID]
	r.hub.mu.RUnlock()

	if !exists {
		r.logger.Warn("client not found for pong", "clientId", clientID)
		return
	}

	// Signal that pong was received
	client.SignalPongReceived()
}

// handleExecuteCommand handles execute_command from clients.
// It executes a shell command and streams output back to all clients.
func (r *MessageRouter) handleExecuteCommand(payload json.RawMessage, clientID string) {
	var execPayload ExecuteCommandPayload
	if err := json.Unmarshal(payload, &execPayload); err != nil {
		r.logger.Warn("failed to parse execute_command payload", "error", err, "clientId", clientID)
		r.sendErrorToClient(clientID, "PARSE_ERROR", "Failed to parse execute_command payload")
		return
	}

	// Validate command is not empty
	if execPayload.Command == "" {
		r.logger.Warn("empty shell command", "clientId", clientID)
		r.sendErrorToClient(clientID, "EMPTY_COMMAND", "Command cannot be empty")
		return
	}

	// Validate command ID is not empty
	if execPayload.CommandID == "" {
		r.logger.Warn("empty commandId", "clientId", clientID)
		r.sendErrorToClient(clientID, "EMPTY_COMMAND_ID", "commandId is required")
		return
	}

	r.logger.Info("executing shell command",
		"clientId", clientID,
		"commandId", execPayload.CommandID,
		"command", execPayload.Command)

	// Send command_start notification to all clients
	startPayload := CommandStartPayload{
		CommandID: execPayload.CommandID,
		Command:   execPayload.Command,
	}
	startMsg, err := NewWSMessage(WSMsgCommandStart, startPayload)
	if err != nil {
		r.logger.Error("failed to create command_start message", "error", err)
		return
	}
	startBytes, err := json.Marshal(startMsg)
	if err != nil {
		r.logger.Error("failed to marshal command_start message", "error", err)
		return
	}
	r.hub.BroadcastAll(startBytes)

	// Execute the command via callback
	if r.executeCommand != nil {
		if err := r.executeCommand(r.sessionID, execPayload.CommandID, execPayload.Command); err != nil {
			r.logger.Error("failed to execute command", "error", err, "clientId", clientID)
			r.sendErrorToClient(clientID, "EXECUTE_FAILED", "Failed to execute command")
			return
		}
	}
}

// handleTerminateCommand handles terminate_command from clients.
// It terminates a running shell command.
func (r *MessageRouter) handleTerminateCommand(payload json.RawMessage, clientID string) {
	var termPayload TerminateCommandPayload
	if err := json.Unmarshal(payload, &termPayload); err != nil {
		r.logger.Warn("failed to parse terminate_command payload", "error", err, "clientId", clientID)
		r.sendErrorToClient(clientID, "PARSE_ERROR", "Failed to parse terminate_command payload")
		return
	}

	// Validate command ID is not empty
	if termPayload.CommandID == "" {
		r.logger.Warn("empty commandId in terminate_command", "clientId", clientID)
		r.sendErrorToClient(clientID, "EMPTY_COMMAND_ID", "commandId is required")
		return
	}

	r.logger.Info("terminating command",
		"clientId", clientID,
		"commandId", termPayload.CommandID)

	// Terminate the command via callback
	if r.terminateCommand != nil {
		if err := r.terminateCommand(r.sessionID, termPayload.CommandID); err != nil {
			r.logger.Error("failed to terminate command", "error", err, "clientId", clientID)
			r.sendErrorToClient(clientID, "TERMINATE_FAILED", "Failed to terminate command")
			return
		}
	}
}

// handleCancelQueuedCommand handles cancel_queued_command from clients.
// It cancels a command that is waiting in the queue.
func (r *MessageRouter) handleCancelQueuedCommand(payload json.RawMessage, clientID string) {
	var cancelPayload CancelQueuedCommandPayload
	if err := json.Unmarshal(payload, &cancelPayload); err != nil {
		r.logger.Warn("failed to parse cancel_queued_command payload", "error", err, "clientId", clientID)
		r.sendErrorToClient(clientID, "PARSE_ERROR", "Failed to parse cancel_queued_command payload")
		return
	}

	// Validate command ID is not empty
	if cancelPayload.CommandID == "" {
		r.logger.Warn("empty commandId in cancel_queued_command", "clientId", clientID)
		r.sendErrorToClient(clientID, "EMPTY_COMMAND_ID", "commandId is required")
		return
	}

	r.logger.Info("cancelling queued command",
		"clientId", clientID,
		"commandId", cancelPayload.CommandID)

	// Cancel the queued command via callback
	if r.cancelQueuedCommand != nil {
		if err := r.cancelQueuedCommand(r.sessionID, cancelPayload.CommandID); err != nil {
			r.logger.Error("failed to cancel queued command", "error", err, "clientId", clientID)
			r.sendErrorToClient(clientID, "CANCEL_FAILED", "Failed to cancel queued command")
			return
		}
	}
}

// sendErrorToClient sends an error message to a specific client.
func (r *MessageRouter) sendErrorToClient(clientID string, code string, message string) {
	errorPayload := ErrorPayload{
		Code:    code,
		Message: message,
	}

	errorMsg, err := NewWSMessage(WSMsgError, errorPayload)
	if err != nil {
		r.logger.Error("failed to create error message", "error", err)
		return
	}

	errorBytes, err := json.Marshal(errorMsg)
	if err != nil {
		r.logger.Error("failed to marshal error message", "error", err)
		return
	}

	r.hub.SendTo(clientID, errorBytes)
}

// sendSyncResponse sends a sync_messages response to a client.
func (r *MessageRouter) sendSyncResponse(clientID string, messages []WSMessage) {
	syncPayload := SyncMessagesPayload{
		Messages: messages,
	}

	syncMsg, err := NewWSMessage(WSMsgSyncMessages, syncPayload)
	if err != nil {
		r.logger.Error("failed to create sync response", "error", err)
		return
	}

	syncBytes, err := json.Marshal(syncMsg)
	if err != nil {
		r.logger.Error("failed to marshal sync response", "error", err)
		return
	}

	r.hub.SendTo(clientID, syncBytes)
}
