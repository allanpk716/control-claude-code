package protocol

import "encoding/json"

// ============================================================================
// Bridge Commands (Go -> Bridge)
// ============================================================================

// CommandType represents the type of command sent from Go to the bridge.
type CommandType string

const (
	CommandCreateSession      CommandType = "create_session"
	CommandSendMessage       CommandType = "send_message"
	CommandApprovePermission CommandType = "approve_permission"
	CommandAnswerQuestion    CommandType = "answer_question"
	CommandAbort             CommandType = "abort"
	CommandSetPermissionMode CommandType = "set_permission_mode"
	CommandResumeSession     CommandType = "resume_session"
	CommandStopSession       CommandType = "stop_session"
)

// BridgeCommand is a wrapper for all commands sent from Go to the bridge.
type BridgeCommand struct {
	Type    CommandType  `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// CreateSessionCmd creates a new Claude Code session.
type CreateSessionCmd struct {
	SessionID string       `json:"sessionId"`
	Config    SessionConfig `json:"config"`
}

// SendMessageCmd sends a message to an active session.
type SendMessageCmd struct {
	SessionID string            `json:"sessionId"`
	Message   string            `json:"message"`
	Images    []ImageAttachment `json:"images,omitempty"`
}

// ApprovePermissionCmd responds to a permission request.
type ApprovePermissionCmd struct {
	SessionID string `json:"sessionId"`
	ToolUseID string `json:"toolUseId"`
	Approved  bool   `json:"approved"`
}

// AnswerQuestionCmd responds to a question from the SDK.
type AnswerQuestionCmd struct {
	SessionID  string `json:"sessionId"`
	QuestionID string `json:"questionId"`
	Answer     string `json:"answer"`
}

// AbortCmd aborts the current session operation.
type AbortCmd struct {
	SessionID string `json:"sessionId"`
}

// SetPermissionModeCmd changes the permission mode for a session.
type SetPermissionModeCmd struct {
	SessionID string          `json:"sessionId"`
	Mode      PermissionMode `json:"mode"`
}

// ResumeSessionCmd resumes a previous session.
type ResumeSessionCmd struct {
	SessionID       string `json:"sessionId"`
	PreviousSessionID string `json:"previousSessionId"`
}

// StopSessionCmd stops a session.
type StopSessionCmd struct {
	SessionID string `json:"sessionId"`
}

// SessionConfig holds configuration for a Claude Code session.
type SessionConfig struct {
	WorkingDirectory string          `json:"workingDirectory"`
	PermissionMode   PermissionMode  `json:"permissionMode"`
	AllowedTools     []string        `json:"allowedTools,omitempty"`
	SystemPrompt     string          `json:"systemPrompt,omitempty"`
	MaxTurns         int             `json:"maxTurns,omitempty"`
	Model            string          `json:"model,omitempty"`
}

// PermissionMode represents the permission mode for tool usage.
type PermissionMode string

const (
	PermissionDefault        PermissionMode = "default"
	PermissionAcceptEdits    PermissionMode = "acceptEdits"
	PermissionBypassPermissions PermissionMode = "bypassPermissions"
	PermissionPlan           PermissionMode = "plan"
)

// ImageAttachment represents an image to be sent with a message.
type ImageAttachment struct {
	Type      string `json:"type"`      // "image" or "url"
	MediaType string `json:"mediaType"` // e.g., "image/png"
	Data      string `json:"data"`      // base64 or URL
}

// ============================================================================
// Bridge Events (Bridge -> Go)
// ============================================================================

// EventType represents the type of event sent from the bridge to Go.
type EventType string

const (
	EventSessionReady    EventType = "session_ready"
	EventMessage         EventType = "message"
	EventPermissionRequest EventType = "permission_request"
	EventAskUser         EventType = "ask_user"
	EventSessionComplete EventType = "session_complete"
	EventSessionError    EventType = "session_error"
	EventHeartbeat       EventType = "heartbeat"
	EventBridgeReady     EventType = "bridge_ready"
)

// BridgeEvent is a wrapper for all events sent from the bridge to Go.
type BridgeEvent struct {
	Type    EventType       `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// SessionReadyEvent indicates a session is ready for communication.
type SessionReadyEvent struct {
	SessionID   string `json:"sessionId"`
	SDKSessionID string `json:"sdkSessionId"`
}

// MessageEvent contains a message from the SDK.
type MessageEvent struct {
	SessionID string          `json:"sessionId"`
	Message   json.RawMessage `json:"message"` // SDK message structure is complex
}

// PermissionRequestEvent requests permission for a tool use.
type PermissionRequestEvent struct {
	SessionID string          `json:"sessionId"`
	ToolUseID string          `json:"toolUseId"`
	Tool      string          `json:"tool"`
	Input     json.RawMessage `json:"input"`
}

// AskUserEvent asks the user a question.
type AskUserEvent struct {
	SessionID  string `json:"sessionId"`
	QuestionID string `json:"questionId"`
	Question   string `json:"question"`
}

// SessionCompleteEvent indicates a session has completed.
type SessionCompleteEvent struct {
	SessionID string          `json:"sessionId"`
	Result    json.RawMessage `json:"result"`
}

// SessionErrorEvent indicates a session error occurred.
type SessionErrorEvent struct {
	SessionID string    `json:"sessionId"`
	Error     ErrorInfo `json:"error"`
}

// HeartbeatEvent is a periodic heartbeat from the bridge.
type HeartbeatEvent struct {
	Timestamp int64 `json:"timestamp"`
}

// BridgeReadyEvent indicates the bridge is ready to accept commands.
type BridgeReadyEvent struct {
	Version string `json:"version"`
}

// ErrorInfo represents structured error information.
type ErrorInfo struct {
	Code       string          `json:"code"`
	Message    string          `json:"message"`
	Details    json.RawMessage `json:"details,omitempty"`
	Recoverable bool           `json:"recoverable"`
}
