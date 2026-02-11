/**
 * Session Runner
 *
 * Manages a single Claude Code session lifecycle using the Claude Agent SDK
 * streaming input mode. Handles permission requests, message queuing,
 * and session abort capability.
 */
import type { SessionConfig, BridgeEvent, PermissionMode } from "./protocol.js";
/**
 * Session runner manages a single Claude Code session
 */
export declare class SessionRunner {
    private readonly sessionId;
    private readonly config;
    private readonly sendEvent;
    private abortController;
    private query;
    private sdkSessionId;
    private isRunning;
    private isStopped;
    private messageQueue;
    private messageSignal;
    private pendingPermissions;
    private questionCounter;
    private pendingQuestions;
    private previousSessionId;
    constructor(sessionId: string, config: SessionConfig, sendEvent: (event: BridgeEvent) => void, previousSessionId?: string);
    /**
     * Start the session
     */
    run(): Promise<void>;
    /**
     * Process messages from the SDK query
     */
    private processMessages;
    /**
     * Process a single SDK message
     */
    private processMessage;
    /**
     * Create the canUseTool callback for the SDK
     */
    private createCanUseToolCallback;
    /**
     * Wait for permission response from Go
     */
    private waitForPermissionResponse;
    /**
     * Message generator for streaming input mode
     * Yields user messages as they arrive from Go
     */
    private messageGenerator;
    /**
     * Wait for a message to be pushed to the queue
     */
    private waitForMessage;
    /**
     * Push a message from Go into the queue
     */
    pushMessage(message: string): void;
    /**
     * Approve or deny a pending permission request
     */
    approvePermission(toolUseId: string, approved: boolean): void;
    /**
     * Answer a question from the SDK
     */
    answerQuestion(answer: string): void;
    /**
     * Change permission mode for the session
     */
    setPermissionMode(mode: PermissionMode): Promise<void>;
    /**
     * Abort the session
     */
    abort(): void;
    /**
     * Stop the session gracefully
     */
    stop(): void;
    /**
     * Handle an error during session execution
     */
    private handleError;
    /**
     * Map error to error code
     */
    private getErrorCode;
    /**
     * Determine if error is recoverable
     */
    private isRecoverable;
    /**
     * Clean up resources
     */
    private cleanup;
}
//# sourceMappingURL=session-runner.d.ts.map