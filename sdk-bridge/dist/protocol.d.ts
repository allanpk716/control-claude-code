/**
 * Protocol types for SDK Bridge
 *
 * Defines TypeScript types matching the Go protocol messages.
 * These MUST match the Go-side types in gateway/internal/protocol/messages.go exactly.
 */
/**
 * Permission modes supported by Claude Code SDK
 */
export type PermissionMode = "default" | "acceptEdits" | "bypassPermissions" | "plan";
/**
 * Session configuration passed from Go to Bridge
 */
export interface SessionConfig {
    /** Working directory for the Claude Code session */
    workingDirectory: string;
    /** Permission mode for tool execution */
    permissionMode: PermissionMode;
    /** Optional list of allowed tools (empty = all tools allowed) */
    allowedTools?: string[];
    /** Optional system prompt to override default */
    systemPrompt?: string;
    /** Maximum number of conversation turns (optional) */
    maxTurns?: number;
    /** Model to use (optional, uses SDK default if not specified) */
    model?: string;
}
/**
 * Bridge commands received from Go via stdin
 * Each command is a complete JSON line ending with newline
 */
export type BridgeCommand = CreateSessionCommand | SendMessageCommand | ApprovePermissionCommand | AnswerQuestionCommand | AbortCommand | SetPermissionModeCommand | ResumeSessionCommand | StopSessionCommand;
/**
 * Create a new Claude Code session
 */
export interface CreateSessionCommand {
    type: "create_session";
    sessionId: string;
    config: SessionConfig;
}
/**
 * Send a user message to an existing session
 */
export interface SendMessageCommand {
    type: "send_message";
    sessionId: string;
    message: string;
}
/**
 * Approve or deny a tool permission request
 */
export interface ApprovePermissionCommand {
    type: "approve_permission";
    sessionId: string;
    toolUseId: string;
    approved: boolean;
}
/**
 * Answer a question from the SDK
 */
export interface AnswerQuestionCommand {
    type: "answer_question";
    sessionId: string;
    questionId: string;
    answer: string;
}
/**
 * Abort an ongoing session
 */
export interface AbortCommand {
    type: "abort";
    sessionId: string;
}
/**
 * Change permission mode for a session
 */
export interface SetPermissionModeCommand {
    type: "set_permission_mode";
    sessionId: string;
    mode: PermissionMode;
}
/**
 * Resume a previous session
 */
export interface ResumeSessionCommand {
    type: "resume_session";
    sessionId: string;
    previousSessionId: string;
}
/**
 * Stop and clean up a session
 */
export interface StopSessionCommand {
    type: "stop_session";
    sessionId: string;
}
/**
 * Bridge events sent to Go via stdout
 * Each event is serialized as a complete JSON line ending with newline
 */
export type BridgeEvent = BridgeReadyEvent | SessionReadyEvent | MessageEvent | PermissionRequestEvent | AskUserEvent | SessionCompleteEvent | SessionErrorEvent | HeartbeatEvent;
/**
 * Sent when bridge starts up, indicates readiness
 */
export interface BridgeReadyEvent {
    type: "bridge_ready";
    version: string;
    sdkVersion?: string;
}
/**
 * Sent when a session is initialized and SDK session ID is available
 */
export interface SessionReadyEvent {
    type: "session_ready";
    sessionId: string;
    sdkSessionId: string;
}
/**
 * Forward any message from SDK to Go
 */
export interface MessageEvent {
    type: "message";
    sessionId: string;
    message: any;
}
/**
 * Request permission for a tool use
 */
export interface PermissionRequestEvent {
    type: "permission_request";
    sessionId: string;
    toolUseId: string;
    tool: string;
    input: any;
}
/**
 * SDK asks a question to the user
 */
export interface AskUserEvent {
    type: "ask_user";
    sessionId: string;
    questionId: string;
    question: string;
}
/**
 * Session completed successfully
 */
export interface SessionCompleteEvent {
    type: "session_complete";
    sessionId: string;
    result: any;
}
/**
 * Session ended with an error
 */
export interface SessionErrorEvent {
    type: "session_error";
    sessionId: string;
    error: ErrorInfo;
}
/**
 * Heartbeat to keep connection alive
 */
export interface HeartbeatEvent {
    type: "heartbeat";
    timestamp: number;
}
/**
 * Structured error information
 */
export interface ErrorInfo {
    /** Machine-readable error code */
    code: string;
    /** Human-readable error message */
    message: string;
    /** Additional error details (stack trace, etc.) */
    details?: any;
    /** Whether the error is recoverable (user can retry) */
    recoverable: boolean;
}
/**
 * Error codes for session_error events
 */
export declare const ErrorCodes: {
    /** Bridge crashed unexpectedly */
    readonly BRIDGE_CRASH: "BRIDGE_CRASH";
    /** SDK returned an error */
    readonly SDK_ERROR: "SDK_ERROR";
    /** Session timed out */
    readonly TIMEOUT: "TIMEOUT";
    /** Permission was denied */
    readonly PERMISSION_DENIED: "PERMISSION_DENIED";
    /** Invalid configuration */
    readonly INVALID_CONFIG: "INVALID_CONFIG";
    /** Session not found */
    readonly SESSION_NOT_FOUND: "SESSION_NOT_FOUND";
    /** Unknown error */
    readonly UNKNOWN: "UNKNOWN";
};
export type ErrorCode = typeof ErrorCodes[keyof typeof ErrorCodes];
//# sourceMappingURL=protocol.d.ts.map