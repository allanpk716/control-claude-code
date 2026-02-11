/**
 * Session Runner
 *
 * Manages a single Claude Code session lifecycle using the Claude Agent SDK
 * streaming input mode. Handles permission requests, message queuing,
 * and session abort capability.
 */

import { query, type Query, type SDKMessage, type SDKSystemMessage, type SDKUserMessage } from "@anthropic-ai/claude-agent-sdk";
import type {
  SessionConfig,
  BridgeEvent,
  PermissionMode,
  ErrorInfo,
  ErrorCodes,
} from "./protocol.js";
import { logger } from "./logger.js";

/**
 * Represents a pending permission request
 */
interface PendingPermission {
  resolve: (approved: boolean) => void;
  timeout: NodeJS.Timeout;
}

/**
 * Represents a pending question answer
 */
interface PendingQuestion {
  resolve: (answer: string) => void;
  timeout: NodeJS.Timeout;
}

/**
 * Represents a pending message in the queue
 */
interface QueuedMessage {
  message: string;
  resolve: () => void;
}

/**
 * Result of processing a message from the SDK
 */
interface MessageProcessResult {
  continue: boolean;
}

/**
 * Session runner manages a single Claude Code session
 */
export class SessionRunner {
  private readonly sessionId: string;
  private readonly config: SessionConfig;
  private readonly sendEvent: (event: BridgeEvent) => void;

  private abortController: AbortController | null = null;
  private query: Query | null = null;
  private sdkSessionId: string | null = null;
  private isRunning: boolean = false;
  private isStopped: boolean = false;

  // Message queue for streaming input
  private messageQueue: QueuedMessage[] = [];
  private messageSignal: ((msg: QueuedMessage | null) => void) | null = null;

  // Permission waiting
  private pendingPermissions: Map<string, PendingPermission> = new Map();
  private questionCounter: number = 0;
  private pendingQuestions: Map<string, PendingQuestion> = new Map();

  // Session resume
  private previousSessionId: string | undefined;

  constructor(
    sessionId: string,
    config: SessionConfig,
    sendEvent: (event: BridgeEvent) => void,
    previousSessionId?: string
  ) {
    this.sessionId = sessionId;
    this.config = config;
    this.sendEvent = sendEvent;
    this.previousSessionId = previousSessionId;
  }

  /**
   * Start the session
   */
  async run(): Promise<void> {
    if (this.isRunning) {
      logger.warn(`Session ${this.sessionId} already running`);
      return;
    }

    this.isRunning = true;
    this.isStopped = false;
    this.abortController = new AbortController();

    logger.info(`Starting session ${this.sessionId}`);

    try {
      // Build SDK options from session config
      const sdkOptions: Record<string, unknown> = {
        cwd: this.config.workingDirectory,
        permissionMode: this.config.permissionMode,
        abortController: this.abortController,
      };

      // Add optional config
      if (this.config.allowedTools) {
        sdkOptions.allowedTools = this.config.allowedTools;
      }
      if (this.config.systemPrompt) {
        sdkOptions.systemPrompt = this.config.systemPrompt;
      }
      if (this.config.maxTurns) {
        sdkOptions.maxTurns = this.config.maxTurns;
      }
      if (this.config.model) {
        sdkOptions.model = this.config.model;
      }
      if (this.previousSessionId) {
        sdkOptions.resume = this.previousSessionId;
      }

      // Add canUseTool callback
      sdkOptions.canUseTool = this.createCanUseToolCallback();

      // Create the query with streaming input
      this.query = query({
        prompt: this.messageGenerator(),
        options: sdkOptions,
      });

      // Process messages from the SDK
      await this.processMessages();

      logger.info(`Session ${this.sessionId} completed normally`);
    } catch (error) {
      if (error instanceof Error && error.name === "AbortError") {
        logger.info(`Session ${this.sessionId} was aborted`);
        // Abort is expected, don't send error event
      } else {
        this.handleError(error as Error);
      }
    } finally {
      this.isRunning = false;
      this.cleanup();
    }
  }

  /**
   * Process messages from the SDK query
   */
  private async processMessages(): Promise<void> {
    if (!this.query) {
      return;
    }

    for await (const message of this.query) {
      if (this.isStopped) {
        break;
      }

      await this.processMessage(message);
    }
  }

  /**
   * Process a single SDK message
   */
  private async processMessage(message: SDKMessage): Promise<void> {
    logger.debug(`Session ${this.sessionId} received message:`, message.type);

    // Handle system init message to extract session ID
    if (message.type === "system" && message.subtype === "init") {
      const initMsg = message as SDKSystemMessage;
      this.sdkSessionId = initMsg.session_id;
      logger.info(
        `Session ${this.sessionId} initialized with SDK session ID: ${this.sdkSessionId}`
      );
      this.sendEvent({
        type: "session_ready",
        sessionId: this.sessionId,
        sdkSessionId: this.sdkSessionId,
      });
    }

    // Handle permission denied (SDK denies tool use)
    if (
      message.type === "result" &&
      message.subtype === "error_during_execution" &&
      message.permission_denials &&
      message.permission_denials.length > 0
    ) {
      // Send permission_denied events for each denial
      for (const denial of message.permission_denials) {
        logger.warn(
          `Permission denied for tool ${denial.tool_name} in session ${this.sessionId}`
        );
        // Could send an event to Go about this
      }
    }

    // Handle result messages (session completion)
    if (message.type === "result") {
      this.sendEvent({
        type: "session_complete",
        sessionId: this.sessionId,
        result: message,
      });
      return;
    }

    // Forward all other messages to Go
    this.sendEvent({
      type: "message",
      sessionId: this.sessionId,
      message: message,
    });
  }

  /**
   * Create the canUseTool callback for the SDK
   */
  private createCanUseToolCallback() {
    return async (
      toolName: string,
      toolInput: Record<string, unknown>,
      options: { toolUseID: string; signal: AbortSignal }
    ) => {
      const toolUseId = options.toolUseID;

      logger.debug(
        `Permission request for tool ${toolName} in session ${this.sessionId}`
      );

      // Send permission request to Go
      this.sendEvent({
        type: "permission_request",
        sessionId: this.sessionId,
        toolUseId: toolUseId,
        tool: toolName,
        input: toolInput,
      });

      // Wait for response from Go (via approvePermission call)
      const result = await this.waitForPermissionResponse(toolUseId);

      logger.debug(
        `Permission ${result ? "granted" : "denied"} for tool ${toolName}`
      );

      return { behavior: result ? "allow" : "deny" } as const;
    };
  }

  /**
   * Wait for permission response from Go
   */
  private waitForPermissionResponse(toolUseId: string): Promise<boolean> {
    return new Promise<boolean>((resolve) => {
      const timeout = setTimeout(() => {
        this.pendingPermissions.delete(toolUseId);
        resolve(false); // Deny on timeout
      }, 300000); // 5 minute default timeout

      this.pendingPermissions.set(toolUseId, {
        resolve,
        timeout,
      });
    });
  }

  /**
   * Message generator for streaming input mode
   * Yields user messages as they arrive from Go
   */
  private async *messageGenerator(): AsyncGenerator<SDKUserMessage> {
    logger.debug(`Message generator started for session ${this.sessionId}`);

    while (!this.isStopped) {
      // Wait for a message to be pushed
      const queued = await this.waitForMessage();

      if (queued === null) {
        // Null signals end of generator
        logger.debug(`Message generator ending for session ${this.sessionId}`);
        return;
      }

      logger.debug(`Yielding message for session ${this.sessionId}`);
      queued.resolve();

      // Yield SDKUserMessage structure with required fields
      yield {
        type: "user",
        message: {
          role: "user",
          content: queued.message,
        },
        parent_tool_use_id: null,
        session_id: this.sessionId,
      };
    }
  }

  /**
   * Wait for a message to be pushed to the queue
   */
  private waitForMessage(): Promise<QueuedMessage | null> {
    return new Promise<QueuedMessage | null>((resolve) => {
      this.messageSignal = resolve;
    });
  }

  /**
   * Push a message from Go into the queue
   */
  pushMessage(message: string): void {
    if (!this.isRunning) {
      logger.warn(
        `Cannot push message to stopped session ${this.sessionId}`
      );
      return;
    }

    logger.debug(`Pushing message to session ${this.sessionId}`);

    const queued: QueuedMessage = {
      message,
      resolve: () => {
        // Message was yielded to SDK
      },
    };

    this.messageQueue.push(queued);

    // Signal the generator
    if (this.messageSignal) {
      const signal = this.messageSignal;
      this.messageSignal = null;
      signal(queued);
    }
  }

  /**
   * Approve or deny a pending permission request
   */
  approvePermission(toolUseId: string, approved: boolean): void {
    const pending = this.pendingPermissions.get(toolUseId);
    if (!pending) {
      logger.warn(
        `No pending permission found for toolUseId ${toolUseId} in session ${this.sessionId}`
      );
      return;
    }

    clearTimeout(pending.timeout);
    this.pendingPermissions.delete(toolUseId);
    pending.resolve(approved);
  }

  /**
   * Answer a question from the SDK
   */
  answerQuestion(answer: string): void {
    // This would be used if SDK supports ask_user flow
    // For now, we treat questions as messages
    logger.debug(`Answering question in session ${this.sessionId}`);
    this.pushMessage(answer);
  }

  /**
   * Change permission mode for the session
   */
  async setPermissionMode(mode: PermissionMode): Promise<void> {
    if (!this.query) {
      logger.warn(
        `Cannot set permission mode: no active query for session ${this.sessionId}`
      );
      return;
    }

    try {
      await this.query.setPermissionMode(mode);
      logger.info(
        `Permission mode changed to ${mode} for session ${this.sessionId}`
      );
    } catch (error) {
      logger.error(
        `Failed to set permission mode for session ${this.sessionId}:`,
        error
      );
    }
  }

  /**
   * Abort the session
   */
  abort(): void {
    if (this.isStopped) {
      return;
    }

    logger.info(`Aborting session ${this.sessionId}`);

    this.isStopped = true;

    // Abort the SDK query
    if (this.abortController) {
      this.abortController.abort();
    }

    // Resolve any pending permissions
    for (const [toolUseId, pending] of this.pendingPermissions) {
      clearTimeout(pending.timeout);
      pending.resolve(false); // Deny on abort
    }
    this.pendingPermissions.clear();

    // Resolve any pending questions
    for (const [questionId, pending] of this.pendingQuestions) {
      clearTimeout(pending.timeout);
      pending.resolve(""); // Empty answer on abort
    }
    this.pendingQuestions.clear();

    // Signal the message generator to stop
    if (this.messageSignal) {
      const signal = this.messageSignal;
      this.messageSignal = null;
      signal(null); // Null signals end
    }
  }

  /**
   * Stop the session gracefully
   */
  stop(): void {
    this.isStopped = true;
    this.abort();
  }

  /**
   * Handle an error during session execution
   */
  private handleError(error: Error): void {
    logger.error(`Error in session ${this.sessionId}:`, error.message);

    const errorInfo: ErrorInfo = {
      code: this.getErrorCode(error),
      message: error.message || "Unknown error",
      details: error.stack,
      recoverable: this.isRecoverable(error),
    };

    this.sendEvent({
      type: "session_error",
      sessionId: this.sessionId,
      error: errorInfo,
    });
  }

  /**
   * Map error to error code
   */
  private getErrorCode(error: Error): string {
    if (error.name === "AbortError") {
      return "ABORTED";
    }
    if (error.message.includes("ECONNREFUSED")) {
      return "CONNECTION_ERROR";
    }
    if (error.message.includes("timeout") || error.message.includes("TIMEOUT")) {
      return "TIMEOUT";
    }
    return "SDK_ERROR";
  }

  /**
   * Determine if error is recoverable
   */
  private isRecoverable(error: Error): boolean {
    if (error.name === "AbortError") {
      return false; // Abort is intentional
    }
    if (error.message.includes("timeout")) {
      return true; // Timeouts can be retried
    }
    return false; // Other errors are likely not recoverable
  }

  /**
   * Clean up resources
   */
  private cleanup(): void {
    // Clear timeouts
    for (const pending of this.pendingPermissions.values()) {
      clearTimeout(pending.timeout);
    }
    this.pendingPermissions.clear();

    for (const pending of this.pendingQuestions.values()) {
      clearTimeout(pending.timeout);
    }
    this.pendingQuestions.clear();

    // Clear message queue
    this.messageQueue = [];
    this.messageSignal = null;

    logger.debug(`Cleaned up session ${this.sessionId}`);
  }
}
