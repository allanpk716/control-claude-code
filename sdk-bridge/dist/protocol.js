/**
 * Protocol types for SDK Bridge
 *
 * Defines TypeScript types matching the Go protocol messages.
 * These MUST match the Go-side types in gateway/internal/protocol/messages.go exactly.
 */
/**
 * Error codes for session_error events
 */
export const ErrorCodes = {
    /** Bridge crashed unexpectedly */
    BRIDGE_CRASH: "BRIDGE_CRASH",
    /** SDK returned an error */
    SDK_ERROR: "SDK_ERROR",
    /** Session timed out */
    TIMEOUT: "TIMEOUT",
    /** Permission was denied */
    PERMISSION_DENIED: "PERMISSION_DENIED",
    /** Invalid configuration */
    INVALID_CONFIG: "INVALID_CONFIG",
    /** Session not found */
    SESSION_NOT_FOUND: "SESSION_NOT_FOUND",
    /** Unknown error */
    UNKNOWN: "UNKNOWN",
};
//# sourceMappingURL=protocol.js.map