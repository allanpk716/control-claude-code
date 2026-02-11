/**
 * SDK Bridge Main Entry Point
 *
 * This is the main entry point for the Node.js SDK Bridge.
 * It reads JSON Lines commands from stdin and writes JSON Lines events to stdout.
 * All logging goes to stderr to avoid polluting the protocol stream.
 *
 * Protocol:
 * - stdin: JSON Lines commands from Go gateway
 * - stdout: JSON Lines events to Go gateway
 * - stderr: Logging output only
 */
import * as readline from "node:readline";
import { logger } from "./logger.js";
// Load package.json for version info
const packageVersion = "0.1.0";
let sdkVersion = "unknown";
// Get SDK version asynchronously after module load
Promise.resolve().then(async () => {
    try {
        const sdkPackage = await import("@anthropic-ai/claude-agent-sdk/package.json", { with: { type: "json" } });
        sdkVersion = sdkPackage.default.version || "unknown";
    }
    catch {
        // SDK version not available, continue with unknown
    }
});
/**
 * Active sessions indexed by sessionId
 */
const sessions = new Map();
/**
 * Heartbeat interval
 */
let heartbeatInterval = null;
/**
 * SessionRunner class is imported dynamically to avoid circular dependencies
 * We'll load it when needed
 */
let SessionRunnerClass;
/**
 * Get package version from package.json
 */
function getPackageVersion() {
    return "0.1.0";
}
/**
 * Send an event to Go via stdout
 *
 * IMPORTANT: This is the ONLY place that should write to stdout.
 * All logging must go to stderr via the logger.
 */
function sendEvent(event) {
    try {
        const json = JSON.stringify(event);
        process.stdout.write(json + "\n");
        logger.debug(`Sent event: ${event.type}`);
    }
    catch (error) {
        logger.error(`Failed to send event: ${error}`);
    }
}
/**
 * Send bridge_ready event
 */
function sendBridgeReady() {
    sendEvent({
        type: "bridge_ready",
        version: packageVersion,
        sdkVersion: sdkVersion,
    });
    logger.info(`Bridge ready (v${packageVersion}, SDK v${sdkVersion})`);
}
/**
 * Start heartbeat timer
 */
function startHeartbeat() {
    // Send heartbeat every 30 seconds
    heartbeatInterval = setInterval(() => {
        sendEvent({
            type: "heartbeat",
            timestamp: Date.now(),
        });
    }, 30000);
    logger.info("Heartbeat started (30s interval)");
}
/**
 * Stop heartbeat timer
 */
function stopHeartbeat() {
    if (heartbeatInterval) {
        clearInterval(heartbeatInterval);
        heartbeatInterval = null;
        logger.info("Heartbeat stopped");
    }
}
/**
 * Handle create_session command
 */
async function handleCreateSession(cmd) {
    const { sessionId, config } = cmd;
    logger.info(`Creating session ${sessionId}`, config);
    // Check if session already exists
    if (sessions.has(sessionId)) {
        logger.warn(`Session ${sessionId} already exists, stopping existing`);
        await handleStopSession({ type: "stop_session", sessionId });
    }
    // Load SessionRunner class
    if (!SessionRunnerClass) {
        const module = await import("./session-runner.js");
        SessionRunnerClass = module.SessionRunner;
    }
    // Create new session runner
    const runner = new SessionRunnerClass(sessionId, config, sendEvent);
    sessions.set(sessionId, runner);
    // Run session in background (don't await)
    runner.run().catch((error) => {
        logger.error(`Session ${sessionId} failed:`, error);
        sessions.delete(sessionId);
    });
    logger.info(`Session ${sessionId} started`);
}
/**
 * Handle send_message command
 */
function handleSendMessage(cmd) {
    if (cmd.type !== "send_message")
        return;
    const { sessionId, message } = cmd;
    const runner = sessions.get(sessionId);
    if (!runner) {
        sendEvent({
            type: "session_error",
            sessionId: sessionId,
            error: {
                code: "SESSION_NOT_FOUND",
                message: `Session ${sessionId} not found`,
                recoverable: false,
            },
        });
        logger.warn(`Send message failed: session ${sessionId} not found`);
        return;
    }
    runner.pushMessage(message);
    logger.debug(`Sent message to session ${sessionId}`);
}
/**
 * Handle approve_permission command
 */
function handleApprovePermission(cmd) {
    if (cmd.type !== "approve_permission")
        return;
    const { sessionId, toolUseId, approved } = cmd;
    const runner = sessions.get(sessionId);
    if (!runner) {
        logger.warn(`Approve permission failed: session ${sessionId} not found`);
        return;
    }
    runner.approvePermission(toolUseId, approved);
    logger.debug(`Permission ${approved ? "approved" : "denied"} for ${toolUseId} in session ${sessionId}`);
}
/**
 * Handle answer_question command
 */
function handleAnswerQuestion(cmd) {
    if (cmd.type !== "answer_question")
        return;
    const { sessionId, answer } = cmd;
    const runner = sessions.get(sessionId);
    if (!runner) {
        logger.warn(`Answer question failed: session ${sessionId} not found`);
        return;
    }
    runner.answerQuestion(answer);
    logger.debug(`Answered question in session ${sessionId}`);
}
/**
 * Handle abort command
 */
function handleAbort(cmd) {
    if (cmd.type !== "abort")
        return;
    const { sessionId } = cmd;
    const runner = sessions.get(sessionId);
    if (!runner) {
        logger.warn(`Abort failed: session ${sessionId} not found`);
        return;
    }
    runner.abort();
    logger.info(`Aborted session ${sessionId}`);
}
/**
 * Handle set_permission_mode command
 */
async function handleSetPermissionMode(cmd) {
    if (cmd.type !== "set_permission_mode")
        return;
    const { sessionId, mode } = cmd;
    const runner = sessions.get(sessionId);
    if (!runner) {
        logger.warn(`Set permission mode failed: session ${sessionId} not found`);
        return;
    }
    await runner.setPermissionMode(mode);
    logger.debug(`Set permission mode to ${mode} for session ${sessionId}`);
}
/**
 * Handle resume_session command
 */
async function handleResumeSession(cmd) {
    if (cmd.type !== "resume_session")
        return;
    const { sessionId, previousSessionId } = cmd;
    logger.info(`Resuming session ${sessionId} from ${previousSessionId}`);
    // Load SessionRunner class if needed
    if (!SessionRunnerClass) {
        const module = await import("./session-runner.js");
        SessionRunnerClass = module.SessionRunner;
    }
    // Create session runner with resume option
    // We'll treat this as a create_session with resume config
    const runner = new SessionRunnerClass(sessionId, {
        workingDirectory: ".",
        permissionMode: "default",
    }, sendEvent, previousSessionId);
    sessions.set(sessionId, runner);
    // Run in background
    runner.run().catch((error) => {
        logger.error(`Resumed session ${sessionId} failed:`, error);
        sessions.delete(sessionId);
    });
}
/**
 * Handle stop_session command
 */
async function handleStopSession(cmd) {
    if (cmd.type !== "stop_session")
        return;
    const { sessionId } = cmd;
    const runner = sessions.get(sessionId);
    if (!runner) {
        logger.warn(`Stop session failed: session ${sessionId} not found`);
        return;
    }
    runner.stop();
    sessions.delete(sessionId);
    logger.info(`Stopped session ${sessionId}`);
}
/**
 * Process a command from stdin
 */
async function processCommand(line) {
    let command;
    try {
        command = JSON.parse(line);
    }
    catch (error) {
        logger.error(`Failed to parse command: ${line}`, error);
        return;
    }
    logger.debug(`Received command: ${command.type}`);
    switch (command.type) {
        case "create_session":
            await handleCreateSession(command);
            break;
        case "send_message":
            handleSendMessage(command);
            break;
        case "approve_permission":
            handleApprovePermission(command);
            break;
        case "answer_question":
            handleAnswerQuestion(command);
            break;
        case "abort":
            handleAbort(command);
            break;
        case "set_permission_mode":
            await handleSetPermissionMode(command);
            break;
        case "resume_session":
            await handleResumeSession(command);
            break;
        case "stop_session":
            await handleStopSession(command);
            break;
        default:
            // @ts-expect-error - Unknown command type
            logger.warn(`Unknown command type: ${command.type}`);
    }
}
/**
 * Clean up all sessions on exit
 */
function cleanupAllSessions() {
    logger.info("Cleaning up all sessions...");
    for (const [sessionId, runner] of sessions) {
        logger.debug(`Stopping session ${sessionId}`);
        runner.stop();
    }
    sessions.clear();
    stopHeartbeat();
}
/**
 * Setup stdin/stdout handling
 */
function setupStdio() {
    const rl = readline.createInterface({
        input: process.stdin,
        crlfDelay: Infinity,
    });
    rl.on("line", async (line) => {
        if (line.trim() === "") {
            return; // Skip empty lines
        }
        await processCommand(line);
    });
    rl.on("close", () => {
        logger.info("stdin closed, shutting down...");
        cleanupAllSessions();
        process.exit(0);
    });
    logger.debug("stdio setup complete");
}
/**
 * Setup error handlers
 */
function setupErrorHandlers() {
    process.on("uncaughtException", (error) => {
        logger.error("Uncaught exception:", error);
        cleanupAllSessions();
        process.exit(1);
    });
    process.on("unhandledRejection", (reason, promise) => {
        logger.error("Unhandled rejection at:", promise, "reason:", reason);
        // Don't exit, just log
    });
    process.on("SIGINT", () => {
        logger.info("Received SIGINT, shutting down gracefully...");
        cleanupAllSessions();
        process.exit(0);
    });
    process.on("SIGTERM", () => {
        logger.info("Received SIGTERM, shutting down gracefully...");
        cleanupAllSessions();
        process.exit(0);
    });
    logger.debug("Error handlers setup complete");
}
/**
 * Main entry point
 */
async function main() {
    logger.info("SDK Bridge starting...");
    logger.debug(`Node version: ${process.version}`);
    logger.debug(`Platform: ${process.platform}`);
    logger.debug(`Arch: ${process.arch}`);
    // Setup stdio and error handlers
    setupStdio();
    setupErrorHandlers();
    // Send bridge_ready event
    sendBridgeReady();
    // Start heartbeat
    startHeartbeat();
    logger.info("SDK Bridge ready, waiting for commands...");
}
// Start the bridge
main().catch((error) => {
    logger.error("Failed to start bridge:", error);
    process.exit(1);
});
//# sourceMappingURL=index.js.map