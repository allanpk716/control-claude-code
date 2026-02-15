package session

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/allanpk716/control-claude-code/gateway/internal/process"
	"github.com/allanpk716/control-claude-code/gateway/internal/protocol"
	"github.com/allanpk716/control-claude-code/gateway/internal/ws"
)

// WSHub is the interface for WebSocket Hub operations.
// This interface is implemented by ws.Hub to avoid circular dependencies.
type WSHub interface {
	// Register registers a WebSocket client with the hub.
	// The client parameter is expected to be *ws.Client.
	Register(client interface{})
	// Broadcast sends a message to all connected clients except the excluded one.
	Broadcast(message []byte, excludeClientID string)
	// BroadcastAll sends a message to all connected clients.
	BroadcastAll(message []byte)
	// SendTo sends a message to a specific client.
	// Returns true if the message was queued, false if the client doesn't exist
	// or the channel was full.
	SendTo(clientID string, message []byte) bool
	// ClientCount returns the number of connected clients.
	ClientCount() int
	// HasClients returns true if there are any connected clients.
	HasClients() bool
	// Close closes all client connections and clears the hub.
	Close()
}

// SessionInfo is a read-only snapshot of session state for API consumers.
type SessionInfo struct {
	ID             string        `json:"id"`
	State          SessionState `json:"state"`
	WorkDir        string        `json:"work_dir"`
	PermissionMode string        `json:"permission_mode"`
	SDKSessionID   string        `json:"sdk_session_id"`
	CreatedAt      time.Time     `json:"created_at"`
	Error          string        `json:"error,omitempty"`
}

// Session manages a single Claude Code session with state machine and bridge process.
type Session struct {
	id            string
	config        protocol.SessionConfig
	stateMachine  *StateMachine
	bridge        *process.BridgeProcess
	sdkSessionID  string
	createdAt     time.Time
	lastError     string
	eventCh       chan protocol.BridgeEvent
	subscribers   []func(json.RawMessage)
	mu            sync.RWMutex
	logger        *slog.Logger

	// Startup timeout tracking
	startupTimeout time.Duration
	startupTimer   *time.Timer
	bridgeReadyCh  chan struct{}

	// WebSocket Hub for managing client connections
	// Created lazily on first client connection
	wsHub WSHub

	// Command execution
	commandExecutor *CommandExecutor
	commandQueue    *CommandQueue
}

// NewSession creates a new Session instance.
// The session is not started until Start() is called.
func NewSession(
	id string,
	cfg protocol.SessionConfig,
	bridgeCfg process.BridgeProcessConfig,
	startupTimeout time.Duration,
	logger *slog.Logger,
) *Session {
	if logger == nil {
		logger = slog.Default()
	}

	// Create event channel with buffer
	eventCh := make(chan protocol.BridgeEvent, 100)

	s := &Session{
		id:             id,
		config:         cfg,
		createdAt:      time.Now(),
		eventCh:        eventCh,
		subscribers:    make([]func(json.RawMessage), 0),
		logger:         logger.With("session_id", id),
		startupTimeout: startupTimeout,
		bridgeReadyCh:  make(chan struct{}),
	}

	// Create state machine with transition callback
	s.stateMachine = NewStateMachine(s.onStateTransition)

	// Create bridge process
	s.bridge = process.NewBridgeProcess(bridgeCfg)

	// Create command queue
	s.commandQueue = NewCommandQueue()

	// Create command executor with output callback
	s.commandExecutor = NewCommandExecutor(
		cfg.WorkingDirectory,
		s.logger.With("component", "command_executor"),
		s.handleCommandOutput,
	)

	return s
}

// Start starts the session by launching the bridge process and event loop.
func (s *Session) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.bridge != nil && s.bridge.IsRunning() {
		return fmt.Errorf("session already started")
	}

	s.logger.Info("starting session",
		"work_dir", s.config.WorkingDirectory,
		"permission_mode", s.config.PermissionMode)

	// Start the bridge process
	if err := s.bridge.Start(); err != nil {
		s.lastError = fmt.Sprintf("failed to start bridge: %v", err)
		s.logger.Error("bridge start failed", "error", err)
		return err
	}

	// Start event read loop
	go s.eventLoop()

	// Start bridge exit watcher
	go s.watchBridgeExit()

	// Start startup timeout timer
	s.startupTimer = time.AfterFunc(s.startupTimeout, s.onStartupTimeout)

	// Send create_session command to bridge
	createCmd := protocol.CreateSessionCmd{
		SessionID: s.id,
		Config:    s.config,
	}
	if err := s.bridge.SendCreateSession(createCmd); err != nil {
		s.lastError = fmt.Sprintf("failed to send create_session: %v", err)
		s.logger.Error("send create_session failed", "error", err)
		s.bridge.Stop(s.startupTimeout)
		return err
	}

	return nil
}

// Stop stops the session gracefully.
func (s *Session) Stop(timeout time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	currentState := s.stateMachine.Current()
	if currentState == StateStopped || currentState == StateError {
		return nil // Already stopped
	}

	s.logger.Info("stopping session", "state", currentState)

	// Cancel startup timer if still running
	if s.startupTimer != nil {
		s.startupTimer.Stop()
		s.startupTimer = nil
	}

	// Transition state based on current state
	var trigger Trigger
	switch currentState {
	case StateStarting, StateRunning, StateIdle, StateRestarting:
		trigger = TriggerUserStop
	default:
		// Already in terminal state
		return nil
	}

	if err := s.stateMachine.Transition(trigger); err != nil {
		s.logger.Warn("state transition failed on stop", "error", err)
	}

	// Stop the bridge process
	if err := s.bridge.Stop(timeout); err != nil {
		s.logger.Warn("bridge stop returned error", "error", err)
	}

	// Close WebSocket Hub if it exists
	if s.wsHub != nil {
		s.wsHub.Close()
	}

	// Close event channel
	close(s.eventCh)

	return nil
}

// SendMessage sends a message to the session.
func (s *Session) SendMessage(message string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	currentState := s.stateMachine.Current()

	// Validate state
	if currentState != StateRunning && currentState != StateIdle {
		return fmt.Errorf("cannot send message in state %s", currentState)
	}

	// If idle, transition to running
	if currentState == StateIdle {
		if err := s.stateMachine.Transition(TriggerNewMessage); err != nil {
			return fmt.Errorf("state transition failed: %w", err)
		}
	}

	// Send send_message command to bridge
	sendCmd := protocol.SendMessageCmd{
		SessionID: s.id,
		Message:   message,
	}
	if err := s.bridge.SendSendMessage(sendCmd); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	s.logger.Debug("message sent", "length", len(message))
	return nil
}

// ApprovePermission approves or denies a permission request.
func (s *Session) ApprovePermission(toolUseID string, approved bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	currentState := s.stateMachine.Current()
	if currentState != StateRunning && currentState != StateIdle {
		return fmt.Errorf("cannot approve permission in state %s", currentState)
	}

	// Send approve_permission command to bridge
	approveCmd := protocol.ApprovePermissionCmd{
		SessionID: s.id,
		ToolUseID: toolUseID,
		Approved:  approved,
	}
	if err := s.bridge.SendApprovePermission(approveCmd); err != nil {
		return fmt.Errorf("failed to approve permission: %w", err)
	}

	s.logger.Debug("permission decision sent", "tool_use_id", toolUseID, "approved", approved)
	return nil
}

// Abort aborts the current operation.
func (s *Session) Abort() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	currentState := s.stateMachine.Current()
	if currentState != StateRunning && currentState != StateIdle {
		return fmt.Errorf("cannot abort in state %s", currentState)
	}

	// Send abort command to bridge
	abortCmd := protocol.AbortCmd{
		SessionID: s.id,
	}
	if err := s.bridge.SendAbort(abortCmd); err != nil {
		return fmt.Errorf("failed to send abort: %w", err)
	}

	s.logger.Info("abort sent")
	return nil
}

// SetPermissionMode sets the permission mode for the session.
// It updates both the session config and sends the command to the bridge.
func (s *Session) SetPermissionMode(mode protocol.PermissionMode) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	currentState := s.stateMachine.Current()
	if currentState != StateRunning && currentState != StateIdle {
		return fmt.Errorf("cannot set permission mode in state %s", currentState)
	}

	// Send set_permission_mode command to bridge
	setModeCmd := protocol.SetPermissionModeCmd{
		SessionID: s.id,
		Mode:      mode,
	}
	if err := s.bridge.SendSetPermissionMode(setModeCmd); err != nil {
		return fmt.Errorf("failed to set permission mode: %w", err)
	}

	// Update local config
	s.config.PermissionMode = mode

	s.logger.Info("permission mode set", "mode", mode)
	return nil
}

// ExecuteCommand either executes immediately or queues the command.
// If a command is currently running, the new command is added to the queue.
// The command will be executed when the current command completes.
func (s *Session) ExecuteCommand(commandID string, command string) error {
	s.mu.RLock()
	currentState := s.stateMachine.Current()
	s.mu.RUnlock()

	// Validate state
	if currentState != StateRunning && currentState != StateIdle {
		return fmt.Errorf("cannot execute command in state %s", currentState)
	}

	// Check if another command is already running
	if s.commandExecutor.IsRunning("") {
		// Queue the command for later execution
		position := s.commandQueue.Enqueue(commandID, command)
		s.logger.Info("command queued", "commandId", commandID, "position", position)

		// Broadcast queue update to WebSocket clients
		s.broadcastCommandQueue()

		return nil
	}

	s.logger.Info("executing command", "commandId", commandID, "command", command)

	// Execute via CommandExecutor
	return s.commandExecutor.Execute(commandID, command)
}

// TerminateCommand terminates a running command.
// Returns error if the command is not found or not running.
func (s *Session) TerminateCommand(commandID string) error {
	s.logger.Info("terminating command", "commandId", commandID)

	if !s.commandExecutor.Terminate(commandID) {
		return fmt.Errorf("command %s not found or not running", commandID)
	}

	return nil
}

// CancelQueuedCommand removes a command from the queue.
func (s *Session) CancelQueuedCommand(commandID string) error {
	if s.commandQueue.Remove(commandID) {
		s.logger.Info("cancelled queued command", "commandId", commandID)
		// Broadcast queue update to WebSocket clients
		s.broadcastCommandQueue()
		return nil
	}
	return fmt.Errorf("command %s not found in queue", commandID)
}

// GetQueuedCommands returns all queued commands.
func (s *Session) GetQueuedCommands() []QueuedCommand {
	return s.commandQueue.List()
}

// processNextQueuedCommand dequeues and executes the next command.
// Called by handleCommandOutput when a command completes.
func (s *Session) processNextQueuedCommand() {
	nextCmd := s.commandQueue.Dequeue()
	if nextCmd == nil {
		return
	}

	s.logger.Info("executing queued command", "commandId", nextCmd.CommandID)

	// Broadcast queue update
	s.broadcastCommandQueue()

	// Execute the command
	if err := s.commandExecutor.Execute(nextCmd.CommandID, nextCmd.Command); err != nil {
		s.logger.Error("failed to execute queued command", "commandId", nextCmd.CommandID, "error", err)
	}
}

// broadcastCommandQueue broadcasts the current queue state to WebSocket clients.
func (s *Session) broadcastCommandQueue() {
	queuedCommands := s.commandQueue.List()

	// Convert to WebSocket payload format
	commands := make([]ws.QueuedCommandInfo, len(queuedCommands))
	for i, cmd := range queuedCommands {
		commands[i] = ws.QueuedCommandInfo{
			CommandID: cmd.CommandID,
			Command:   cmd.Command,
		}
	}

	msg, err := ws.NewWSMessage(ws.WSMsgCommandQueue, ws.CommandQueuePayload{
		Commands: commands,
	})
	if err != nil {
		s.logger.Error("failed to create queue message", "error", err)
		return
	}

	msgBytes, err := json.Marshal(msg)
	if err != nil {
		s.logger.Error("failed to marshal queue message", "error", err)
		return
	}

	s.BroadcastToAllWSClients(msgBytes)
}

// ClearCommandQueue removes all commands from the queue.
func (s *Session) ClearCommandQueue() {
	s.commandQueue.Clear()
	s.broadcastCommandQueue()
}

// TerminateAllCommands terminates all running commands and clears the queue.
// It waits for commands to fully terminate before returning.
// This is used before session restart to ensure clean state.
func (s *Session) TerminateAllCommands() error {
	s.logger.Info("terminating all commands")

	// Clear the command queue first
	s.ClearCommandQueue()

	// Get all running commands from executor and terminate them
	if s.commandExecutor != nil {
		runningIDs := s.commandExecutor.GetRunningCommands()
		for _, cmdID := range runningIDs {
			s.logger.Debug("terminating command", "commandId", cmdID)
			s.commandExecutor.Terminate(cmdID)
		}
	}

	s.logger.Info("all commands terminated and queue cleared")
	return nil
}

// handleCommandOutput is the callback for command output.
// It broadcasts command output to all WebSocket clients.
func (s *Session) handleCommandOutput(commandID, output string, isComplete bool, exitCode int) {
	// Create command output message
	var msgType ws.WSMessageType
	var payload interface{}

	if isComplete {
		msgType = ws.WSMsgCommandComplete
		payload = ws.CommandCompletePayload{
			CommandID: commandID,
			ExitCode:  exitCode,
		}

		// Process next queued command if any
		go s.processNextQueuedCommand()
	} else {
		msgType = ws.WSMsgCommandOutput
		payload = ws.CommandOutputPayload{
			CommandID: commandID,
			Output:    output,
		}
	}

	msg, err := ws.NewWSMessage(msgType, payload)
	if err != nil {
		s.logger.Error("failed to create command output message", "error", err)
		return
	}

	msgBytes, err := json.Marshal(msg)
	if err != nil {
		s.logger.Error("failed to marshal command output message", "error", err)
		return
	}

	// Broadcast to all WebSocket clients
	s.BroadcastToAllWSClients(msgBytes)
}

// Info returns a read-only snapshot of the session state.
func (s *Session) Info() SessionInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return SessionInfo{
		ID:             s.id,
		State:          s.stateMachine.Current(),
		WorkDir:        s.config.WorkingDirectory,
		PermissionMode: string(s.config.PermissionMode),
		SDKSessionID:   s.sdkSessionID,
		CreatedAt:      s.createdAt,
		Error:          s.lastError,
	}
}

// Subscribe adds an event subscriber callback.
// The callback receives raw JSON events from the bridge.
// This is used for WebSocket relay in future phases.
func (s *Session) Subscribe(fn func(json.RawMessage)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subscribers = append(s.subscribers, fn)
}

// eventLoop reads events from the bridge and routes them by type.
func (s *Session) eventLoop() {
	for {
		rawEvent, err := s.bridge.ReadEvent()
		if err != nil {
			s.logger.Warn("event read failed", "error", err)
			break
		}

		// Parse event type
		var eventType struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(rawEvent, &eventType); err != nil {
			s.logger.Warn("failed to parse event type", "error", err)
			continue
		}

		s.logger.Debug("event received", "type", eventType.Type)

		// Route event by type
		switch eventType.Type {
		case "bridge_ready":
			s.handleBridgeReady(rawEvent)

		case "session_ready":
			s.handleSessionReady(rawEvent)

		case "message":
			s.forwardToSubscribers(rawEvent)

		case "permission_request":
			s.forwardToSubscribers(rawEvent)

		case "ask_user":
			s.forwardToSubscribers(rawEvent)

		case "session_complete":
			s.handleSessionComplete(rawEvent)

		case "session_error":
			s.handleSessionError(rawEvent)

		case "heartbeat":
			s.handleHeartbeat(rawEvent)

		default:
			s.logger.Debug("unknown event type", "type", eventType.Type)
			// Still forward to subscribers
			s.forwardToSubscribers(rawEvent)
		}
	}
}

// handleBridgeReady handles the bridge_ready event.
func (s *Session) handleBridgeReady(rawEvent json.RawMessage) {
	s.logger.Debug("bridge ready event received")
	// Bridge ready is logged but doesn't change session state
	// Session state changes when we receive session_ready
}

// handleSessionReady handles the session_ready event.
func (s *Session) handleSessionReady(rawEvent json.RawMessage) {
	var event protocol.SessionReadyEvent
	if err := json.Unmarshal(rawEvent, &event); err != nil {
		s.logger.Error("failed to parse session_ready", "error", err)
		return
	}

	s.mu.Lock()
	s.sdkSessionID = event.SDKSessionID

	// Cancel startup timer
	if s.startupTimer != nil {
		s.startupTimer.Stop()
		s.startupTimer = nil
	}
	close(s.bridgeReadyCh)
	s.mu.Unlock()

	// Transition to running
	if err := s.stateMachine.Transition(TriggerBridgeReady); err != nil {
		s.logger.Warn("state transition to running failed", "error", err)
		return
	}

	s.logger.Info("session ready", "sdk_session_id", event.SDKSessionID)

	// Forward to subscribers
	s.forwardToSubscribers(rawEvent)
}

// handleSessionComplete handles the session_complete event.
func (s *Session) handleSessionComplete(rawEvent json.RawMessage) {
	s.logger.Info("session complete event received")

	s.mu.Lock()
	// Cancel startup timer if still running
	if s.startupTimer != nil {
		s.startupTimer.Stop()
		s.startupTimer = nil
	}
	s.mu.Unlock()

	// Transition to stopped
	if err := s.stateMachine.Transition(TriggerUserStop); err != nil {
		s.logger.Warn("state transition to stopped failed", "error", err)
	}

	// Forward to subscribers
	s.forwardToSubscribers(rawEvent)
}

// handleSessionError handles the session_error event.
func (s *Session) handleSessionError(rawEvent json.RawMessage) {
	var event protocol.SessionErrorEvent
	if err := json.Unmarshal(rawEvent, &event); err != nil {
		s.logger.Error("failed to parse session_error", "error", err)
		return
	}

	s.mu.Lock()
	s.lastError = fmt.Sprintf("%s: %s", event.Error.Code, event.Error.Message)
	// Cancel startup timer if still running
	if s.startupTimer != nil {
		s.startupTimer.Stop()
		s.startupTimer = nil
	}
	s.mu.Unlock()

	s.logger.Error("session error", "code", event.Error.Code, "message", event.Error.Message)

	// Transition to error state
	if err := s.stateMachine.Transition(TriggerBridgeCrash); err != nil {
		s.logger.Warn("state transition to error failed", "error", err)
	}

	// Forward to subscribers
	s.forwardToSubscribers(rawEvent)
}

// handleHeartbeat handles the heartbeat event.
func (s *Session) handleHeartbeat(rawEvent json.RawMessage) {
	var event protocol.HeartbeatEvent
	if err := json.Unmarshal(rawEvent, &event); err != nil {
		s.logger.Debug("failed to parse heartbeat", "error", err)
		return
	}
	s.logger.Debug("heartbeat received", "timestamp", event.Timestamp)
	// Heartbeats update last heartbeat timestamp implicitly
	// We don't forward heartbeats to subscribers to reduce noise
}

// forwardToSubscribers forwards an event to all subscribers and broadcasts to WebSocket clients.
func (s *Session) forwardToSubscribers(rawEvent json.RawMessage) {
	// Forward to traditional subscribers
	s.mu.RLock()
	subs := make([]func(json.RawMessage), len(s.subscribers))
	copy(subs, s.subscribers)
	s.mu.RUnlock()

	for _, sub := range subs {
		// Call subscriber in goroutine to avoid blocking
		go sub(rawEvent)
	}

	// Parse event type to check if it should be forwarded to WebSocket clients
	var eventType struct {
		Type protocol.EventType `json:"type"`
	}
	if err := json.Unmarshal(rawEvent, &eventType); err != nil {
		s.logger.Warn("failed to parse event type for WebSocket broadcast", "error", err)
		return
	}

	// Convert bridge event to WebSocket message
	wsMsg, err := s.bridgeEventToWSMessage(eventType.Type, rawEvent)
	if err != nil {
		s.logger.Warn("failed to convert event to WebSocket message", "error", err, "type", eventType.Type)
		return
	}

	// nil means event should not be forwarded (e.g., heartbeat)
	if wsMsg == nil {
		return
	}

	// Marshal the WebSocket message
	msgBytes, err := json.Marshal(wsMsg)
	if err != nil {
		s.logger.Error("failed to marshal WebSocket message", "error", err)
		return
	}

	// Broadcast to all WebSocket clients (empty string = no exclusion)
	s.BroadcastToAllWSClients(msgBytes)

	// Log broadcast at debug level
	s.logger.Debug("broadcast to WebSocket clients",
		"eventType", eventType.Type,
		"wsMsgType", wsMsg.Type,
		"clientCount", s.WSClientsCount(),
		"msgSize", len(msgBytes))
}

// onStateTransition is called when a state transition occurs.
func (s *Session) onStateTransition(from, to SessionState, trigger Trigger) {
	s.logger.Info("state transition",
		"from", from,
		"to", to,
		"trigger", trigger)
}

// watchBridgeExit watches the bridge process and transitions to error if it exits unexpectedly.
func (s *Session) watchBridgeExit() {
	<-s.bridge.Done()

	s.mu.RLock()
	currentState := s.stateMachine.Current()
	isStartupTimerRunning := s.startupTimer != nil
	s.mu.RUnlock()

	// If we're in a terminal state or session was stopped, exit is expected
	if currentState == StateStopped || currentState == StateError {
		return
	}

	// If startup timer is still running, the bridge crashed during startup
	if isStartupTimerRunning {
		s.logger.Warn("bridge exited during startup")
		s.mu.Lock()
		if s.startupTimer != nil {
			s.startupTimer.Stop()
			s.startupTimer = nil
		}
		s.lastError = "bridge process exited during startup"
		s.mu.Unlock()

		if err := s.stateMachine.Transition(TriggerBridgeCrash); err != nil {
			s.logger.Warn("state transition to error failed", "error", err)
		}
		return
	}

	// Bridge exited unexpectedly while running
	s.logger.Warn("bridge exited unexpectedly")
	s.mu.Lock()
	s.lastError = "bridge process exited unexpectedly"
	s.mu.Unlock()

	if err := s.stateMachine.Transition(TriggerBridgeCrash); err != nil {
		s.logger.Warn("state transition to error failed", "error", err)
	}
}

// onStartupTimeout is called when the startup timeout expires.
func (s *Session) onStartupTimeout() {
	s.mu.RLock()
	currentState := s.stateMachine.Current()
	s.mu.RUnlock()

	if currentState == StateStarting {
		s.logger.Error("startup timeout reached")
		s.mu.Lock()
		s.lastError = "startup timeout - bridge did not become ready"
		s.mu.Unlock()

		if err := s.stateMachine.Transition(TriggerBridgeCrash); err != nil {
			s.logger.Warn("state transition to error failed", "error", err)
		}

		// Stop the bridge
		go s.bridge.Stop(5 * time.Second)
	}
}

// IsRunning returns true if the session is in a running state.
func (s *Session) IsRunning() bool {
	currentState := s.stateMachine.Current()
	return currentState == StateRunning || currentState == StateIdle
}

// IsTerminal returns true if the session is in a terminal state.
func (s *Session) IsTerminal() bool {
	return s.stateMachine.IsTerminal()
}

// SetWSHub sets the WebSocket Hub for this session.
// This should be called by the SessionManager when a Hub is created.
func (s *Session) SetWSHub(hub WSHub) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.wsHub = hub
}

// GetWSHub returns the WebSocket Hub for this session.
// Returns nil if no Hub has been set.
func (s *Session) GetWSHub() WSHub {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.wsHub
}

// RegisterWSClient registers a WebSocket client with the session's Hub.
// The client parameter is expected to be *ws.Client.
// Returns false if no Hub is available.
// After successful registration, sends current session state to the new client.
func (s *Session) RegisterWSClient(client interface{}) bool {
	s.mu.RLock()
	hub := s.wsHub
	s.mu.RUnlock()

	if hub == nil {
		return false
	}

	// Type assert to get client ID for state sync
	wsClient, ok := client.(*ws.Client)
	if !ok {
		s.logger.Warn("invalid client type passed to RegisterWSClient")
		return false
	}

	hub.Register(client)

	// Send state sync to the new client
	s.syncStateToClient(hub, wsClient.ID())

	return true
}

// syncStateToClient sends the current session state to a specific client.
// This gives new clients immediate context about the session.
func (s *Session) syncStateToClient(hub WSHub, clientID string) {
	s.mu.RLock()
	currentState := s.stateMachine.Current()
	workDir := s.config.WorkingDirectory
	lastErr := s.lastError
	s.mu.RUnlock()

	// Build state change payload with session info
	payload := ws.StateChangePayload{
		State: string(currentState),
		Error: lastErr,
	}

	// Create the WebSocket message
	msg, err := ws.NewWSMessage(ws.WSMsgStateChange, payload)
	if err != nil {
		s.logger.Error("failed to create state sync message", "error", err)
		return
	}

	// Marshal the message
	msgBytes, err := json.Marshal(msg)
	if err != nil {
		s.logger.Error("failed to marshal state sync message", "error", err)
		return
	}

	// Send to the specific client
	if !hub.SendTo(clientID, msgBytes) {
		s.logger.Warn("failed to send state sync to client", "clientId", clientID)
		return
	}

	s.logger.Debug("state sync sent to client",
		"clientId", clientID,
		"state", currentState,
		"workDir", workDir)
}

// BroadcastToWSClients broadcasts a message to all connected WebSocket clients.
// If excludeClientID is not empty, that client will not receive the message.
// This is a no-op if no Hub is available.
func (s *Session) BroadcastToWSClients(message []byte, excludeClientID string) {
	s.mu.RLock()
	hub := s.wsHub
	s.mu.RUnlock()

	if hub == nil {
		return
	}

	hub.Broadcast(message, excludeClientID)
}

// BroadcastToAllWSClients broadcasts a message to all connected WebSocket clients.
// This is a no-op if no Hub is available.
func (s *Session) BroadcastToAllWSClients(message []byte) {
	s.mu.RLock()
	hub := s.wsHub
	s.mu.RUnlock()

	if hub == nil {
		return
	}

	hub.BroadcastAll(message)
}

// WSClientsCount returns the number of connected WebSocket clients.
// Returns 0 if no Hub is available.
func (s *Session) WSClientsCount() int {
	s.mu.RLock()
	hub := s.wsHub
	s.mu.RUnlock()

	if hub == nil {
		return 0
	}

	return hub.ClientCount()
}

// HasWSClients returns true if there are any connected WebSocket clients.
func (s *Session) HasWSClients() bool {
	s.mu.RLock()
	hub := s.wsHub
	s.mu.RUnlock()

	if hub == nil {
		return false
	}

	return hub.HasClients()
}

// bridgeEventToWSMessage converts a bridge event to a WebSocket message.
// It maps bridge event types to WebSocket message types and creates the
// appropriate payload structure.
// Returns nil if the event should not be forwarded (e.g., heartbeat).
func (s *Session) bridgeEventToWSMessage(eventType protocol.EventType, rawEvent json.RawMessage) (*ws.WSMessage, error) {
	// Map bridge event types to WebSocket message types
	var wsMsgType ws.WSMessageType
	var payload interface{}

	switch eventType {
	case protocol.EventSessionReady:
		wsMsgType = ws.WSMsgStateChange
		payload = ws.StateChangePayload{
			State: string(StateRunning),
		}

	case protocol.EventMessage:
		wsMsgType = ws.WSMsgAIResponse
		// Parse the message event to extract content
		var msgEvent protocol.MessageEvent
		if err := json.Unmarshal(rawEvent, &msgEvent); err != nil {
			s.logger.Warn("failed to parse message event", "error", err)
			// Fall back to raw message as content
			payload = ws.AIResponsePayload{
				Content:    string(msgEvent.Message),
				IsStreaming: true,
				MessageID:  ws.GenerateMessageID(),
			}
		} else {
			// Use the raw message as content (SDK message structure is complex)
			payload = ws.AIResponsePayload{
				Content:    string(msgEvent.Message),
				IsStreaming: true,
				MessageID:  ws.GenerateMessageID(),
			}
		}

	case protocol.EventPermissionRequest:
		wsMsgType = ws.WSMsgPermissionRequest
		var permEvent protocol.PermissionRequestEvent
		if err := json.Unmarshal(rawEvent, &permEvent); err != nil {
			s.logger.Warn("failed to parse permission_request event", "error", err)
			return nil, err
		}
		payload = ws.PermissionRequestPayload{
			ToolUseID: permEvent.ToolUseID,
			Tool:      permEvent.Tool,
			Input:     permEvent.Input,
		}

	case protocol.EventAskUser:
		// Pass through ask_user events
		wsMsgType = ws.WSMsgAIResponse
		var askEvent protocol.AskUserEvent
		if err := json.Unmarshal(rawEvent, &askEvent); err != nil {
			s.logger.Warn("failed to parse ask_user event", "error", err)
			return nil, err
		}
		// Treat ask_user as a special AI response
		payload = ws.AIResponsePayload{
			Content:    askEvent.Question,
			IsStreaming: false,
			MessageID:  askEvent.QuestionID,
		}

	case protocol.EventSessionComplete:
		wsMsgType = ws.WSMsgStateChange
		payload = ws.StateChangePayload{
			State: string(StateStopped),
		}

	case protocol.EventSessionError:
		wsMsgType = ws.WSMsgStateChange
		var errEvent protocol.SessionErrorEvent
	 errMsg := ""
		if err := json.Unmarshal(rawEvent, &errEvent); err == nil {
			errMsg = fmt.Sprintf("%s: %s", errEvent.Error.Code, errEvent.Error.Message)
		}
		payload = ws.StateChangePayload{
			State: string(StateError),
			Error: errMsg,
		}

	case protocol.EventHeartbeat:
		// Do not forward heartbeat events - internal use only
		return nil, nil

	case protocol.EventBridgeReady:
		// Do not forward bridge_ready events - internal use only
		return nil, nil

	default:
		// Unknown event type - log but don't forward
		s.logger.Debug("unknown event type not forwarded", "type", eventType)
		return nil, nil
	}

	// Create the WebSocket message
	msg, err := ws.NewWSMessage(wsMsgType, payload)
	if err != nil {
		s.logger.Error("failed to create WebSocket message", "error", err, "type", wsMsgType)
		return nil, err
	}

	return msg, nil
}
