// Package ws provides WebSocket communication functionality for the gateway.
// This file defines the WebSocket message protocol used for bidirectional
// communication between clients and the gateway.
package ws

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// WSMessageType defines the type of WebSocket message.
type WSMessageType string

const (
	// Client -> Server message types

	// WSMsgUserMessage is sent when user sends a message to Claude
	WSMsgUserMessage WSMessageType = "user_message"
	// WSMsgSlashCommand is sent when user executes a slash command
	WSMsgSlashCommand WSMessageType = "slash_command"
	// WSMsgApproveRequest is sent when user approves/denies a permission request
	WSMsgApproveRequest WSMessageType = "approve_request"
	// WSMsgPong is the response to server's ping message
	WSMsgPong WSMessageType = "pong"
	// WSMsgSyncRequest is sent by client to request message sync after reconnection
	WSMsgSyncRequest WSMessageType = "sync_request"
	// WSMsgExecuteCommand is sent when user wants to execute a shell command
	WSMsgExecuteCommand WSMessageType = "execute_command"
	// WSMsgTerminateCommand is sent when user wants to terminate a running command
	WSMsgTerminateCommand WSMessageType = "terminate_command"
	// WSMsgCancelQueuedCommand is sent when user wants to cancel a queued command
	WSMsgCancelQueuedCommand WSMessageType = "cancel_queued_command"

	// Server -> Client message types

	// WSMsgAIResponse is sent when Claude generates a response (streaming)
	WSMsgAIResponse WSMessageType = "ai_response"
	// WSMsgPermissionRequest is sent when Claude requests permission
	WSMsgPermissionRequest WSMessageType = "permission_request"
	// WSMsgStateChange is sent when session state changes
	WSMsgStateChange WSMessageType = "state_change"
	// WSMsgCommandOutput is sent for command execution output
	WSMsgCommandOutput WSMessageType = "command_output"
	// WSMsgCommandStart is sent when a command starts executing
	WSMsgCommandStart WSMessageType = "command_start"
	// WSMsgCommandComplete is sent when a command finishes executing
	WSMsgCommandComplete WSMessageType = "command_complete"
	// WSMsgCommandQueue is sent when the command queue changes
	WSMsgCommandQueue WSMessageType = "command_queue"
	// WSMsgPing is a server-initiated ping for connection health check
	WSMsgPing WSMessageType = "ping"
	// WSMsgSyncMessages is sent in response to sync_request
	WSMsgSyncMessages WSMessageType = "sync_messages"
	// WSMsgError is sent when an error occurs
	WSMsgError WSMessageType = "error"
	// WSMsgUserMessageBroadcast is broadcast to all clients when a user sends a message
	WSMsgUserMessageBroadcast WSMessageType = "user_message_broadcast"
)

// WebSocket connection constants as defined in CONTEXT.md
const (
	// PingInterval is the interval between ping messages (30 seconds per CONTEXT.md)
	PingInterval = 30 * time.Second
	// PongTimeout is the timeout waiting for pong response (10 seconds per CONTEXT.md)
	PongTimeout = 10 * time.Second
	// MaxConsecutivePongFailures is the number of missed pongs before disconnect
	MaxConsecutivePongFailures = 3
	// WriteTimeout is the timeout for write operations
	WriteTimeout = 10 * time.Second
	// MaxMessageSize is the maximum message size in bytes (512KB)
	MaxMessageSize = 512 * 1024
	// SendChannelSize is the buffer size for the send channel
	SendChannelSize = 256
)

// WSMessage is the standard WebSocket message envelope.
// All messages between client and server follow this structure.
type WSMessage struct {
	// ID is the unique message identifier (UUID v4 format)
	ID string `json:"id"`
	// Type indicates the message type
	Type WSMessageType `json:"type"`
	// Timestamp is the Unix timestamp in milliseconds
	Timestamp int64 `json:"timestamp"`
	// Payload contains the message-specific data as raw JSON
	Payload json.RawMessage `json:"payload"`
}

// UserMessagePayload is sent when user sends a message to Claude.
type UserMessagePayload struct {
	// Message is the user's text message
	Message string `json:"message"`
	// Images is an optional array of image data (base64 encoded)
	Images []string `json:"images,omitempty"`
}

// SlashCommandPayload is sent when user executes a slash command.
type SlashCommandPayload struct {
	// Command is the slash command (e.g., "/clear", "/help")
	Command string `json:"command"`
}

// ApproveRequestPayload is sent when user responds to a permission request.
type ApproveRequestPayload struct {
	// ToolUseID is the ID of the tool use request being responded to
	ToolUseID string `json:"toolUseId"`
	// Approved indicates whether the request was approved
	Approved bool `json:"approved"`
}

// SyncRequestPayload is sent by client to request message sync after reconnection.
type SyncRequestPayload struct {
	// LastMessageID is the ID of the last message received by client
	LastMessageID string `json:"lastMessageId"`
}

// AIResponsePayload is sent when Claude generates a response.
type AIResponsePayload struct {
	// Content is the text content of the response
	Content string `json:"content"`
	// IsStreaming indicates if more content will follow
	IsStreaming bool `json:"isStreaming"`
	// MessageID is the unique identifier for this AI response
	MessageID string `json:"messageId"`
}

// PermissionRequestPayload is sent when Claude requests permission.
type PermissionRequestPayload struct {
	// ToolUseID is the unique identifier for this permission request
	ToolUseID string `json:"toolUseId"`
	// Tool is the name of the tool requesting permission
	Tool string `json:"tool"`
	// Input contains the tool input parameters
	Input json.RawMessage `json:"input"`
}

// StateChangePayload is sent when session state changes.
type StateChangePayload struct {
	// State is the new session state
	State string `json:"state"`
	// Error contains error message if state is "error"
	Error string `json:"error,omitempty"`
}

// CommandOutputPayload is sent for command execution output.
type CommandOutputPayload struct {
	// CommandID is the ID of the command producing this output
	CommandID string `json:"commandId"`
	// Output is the command output text
	Output string `json:"output"`
	// IsComplete indicates if the command has finished
	IsComplete bool `json:"isComplete"`
	// ExitCode is the command's exit code (only when IsComplete is true)
	ExitCode int `json:"exitCode,omitempty"`
}

// ExecuteCommandPayload is sent to execute a shell command.
type ExecuteCommandPayload struct {
	// CommandID is a unique identifier for this command execution
	CommandID string `json:"commandId"`
	// Command is the shell command to execute
	Command string `json:"command"`
}

// TerminateCommandPayload is sent to terminate a running command.
type TerminateCommandPayload struct {
	// CommandID is the ID of the command to terminate
	CommandID string `json:"commandId"`
}

// CancelQueuedCommandPayload is sent to cancel a queued command.
type CancelQueuedCommandPayload struct {
	// CommandID is the ID of the queued command to cancel
	CommandID string `json:"commandId"`
}

// CommandStartPayload is sent when a command starts.
type CommandStartPayload struct {
	// CommandID is the unique identifier for this command
	CommandID string `json:"commandId"`
	// Command is the command being executed
	Command string `json:"command"`
}

// CommandCompletePayload is sent when a command completes.
type CommandCompletePayload struct {
	// CommandID is the unique identifier for this command
	CommandID string `json:"commandId"`
	// ExitCode is the command's exit code (0 for success, -1 for terminated)
	ExitCode int `json:"exitCode"`
}

// CommandQueuePayload is sent when the command queue changes.
type CommandQueuePayload struct {
	// Commands is the list of queued commands
	Commands []QueuedCommandInfo `json:"commands"`
}

// QueuedCommandInfo represents a command in the queue for WebSocket messages.
type QueuedCommandInfo struct {
	// CommandID is the unique identifier for this command
	CommandID string `json:"commandId"`
	// Command is the queued command string
	Command string `json:"command"`
}

// SyncMessagesPayload is sent in response to sync_request.
type SyncMessagesPayload struct {
	// Messages contains the messages to sync
	Messages []WSMessage `json:"messages"`
}

// ErrorPayload is sent when an error occurs.
type ErrorPayload struct {
	// Code is the error code
	Code string `json:"code"`
	// Message is the human-readable error message
	Message string `json:"message"`
}

// UserMessageBroadcastPayload is broadcast to all clients when a user sends a message.
type UserMessageBroadcastPayload struct {
	// ClientID is the ID of the client that sent the message
	ClientID string `json:"clientId"`
	// Message is the user's message content
	Message string `json:"message"`
	// Timestamp is when the message was sent
	Timestamp int64 `json:"timestamp"`
}

// NewWSMessage creates a new WSMessage with generated ID and current timestamp.
func NewWSMessage(msgType WSMessageType, payload interface{}) (*WSMessage, error) {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	return &WSMessage{
		ID:        GenerateMessageID(),
		Type:      msgType,
		Timestamp: CurrentTimestamp(),
		Payload:   payloadBytes,
	}, nil
}

// GenerateMessageID generates a new UUID v4 message ID.
func GenerateMessageID() string {
	return uuid.New().String()
}

// CurrentTimestamp returns the current Unix timestamp in milliseconds.
func CurrentTimestamp() int64 {
	return time.Now().UnixMilli()
}
