/**
 * Logger for SDK Bridge
 *
 * ALL logging output goes to stderr to avoid polluting stdout
 * which is reserved for JSON Lines protocol messages only.
 */
/**
 * Log level
 */
export var LogLevel;
(function (LogLevel) {
    LogLevel["DEBUG"] = "DEBUG";
    LogLevel["INFO"] = "INFO";
    LogLevel["WARN"] = "WARN";
    LogLevel["ERROR"] = "ERROR";
})(LogLevel || (LogLevel = {}));
/**
 * Simple logger that writes to stderr with timestamps
 */
class Logger {
    level = LogLevel.INFO;
    /**
     * Format timestamp in ISO format
     */
    timestamp() {
        return new Date().toISOString();
    }
    /**
     * Format and write log message to stderr
     */
    write(level, message, ...args) {
        const timestamp = this.timestamp();
        const formattedMessage = args.length > 0
            ? `${message} ${args.map((arg) => JSON.stringify(arg)).join(" ")}`
            : message;
        // Write to stderr only - NEVER stdout
        process.stderr.write(`[${timestamp}] [${level}] ${formattedMessage}\n`);
    }
    /**
     * Log debug message
     */
    debug(message, ...args) {
        if (this.shouldLog(LogLevel.DEBUG)) {
            this.write(LogLevel.DEBUG, message, ...args);
        }
    }
    /**
     * Log info message
     */
    info(message, ...args) {
        if (this.shouldLog(LogLevel.INFO)) {
            this.write(LogLevel.INFO, message, ...args);
        }
    }
    /**
     * Log warning message
     */
    warn(message, ...args) {
        if (this.shouldLog(LogLevel.WARN)) {
            this.write(LogLevel.WARN, message, ...args);
        }
    }
    /**
     * Log error message
     */
    error(message, ...args) {
        if (this.shouldLog(LogLevel.ERROR)) {
            this.write(LogLevel.ERROR, message, ...args);
        }
    }
    /**
     * Set log level
     */
    setLevel(level) {
        this.level = level;
    }
    /**
     * Check if a log level should be output
     */
    shouldLog(level) {
        const levels = [LogLevel.DEBUG, LogLevel.INFO, LogLevel.WARN, LogLevel.ERROR];
        return levels.indexOf(level) >= levels.indexOf(this.level);
    }
}
/**
 * Singleton logger instance
 */
export const logger = new Logger();
/**
 * Redirect console.log to stderr
 *
 * This prevents any accidental console.log calls from polluting stdout.
 * Must be called at module load time.
 */
export function redirectConsoleLogToStderr() {
    const originalLog = console.log;
    console.log = (...args) => {
        // Format similar to original console.log but write to stderr
        const message = args
            .map((arg) => typeof arg === "string" ? arg : JSON.stringify(arg, null, 2))
            .join(" ");
        process.stderr.write(`${message}\n`);
    };
    // Also redirect console.warn to stderr (though it should already be there)
    const originalWarn = console.warn;
    console.warn = (...args) => {
        const message = args
            .map((arg) => typeof arg === "string" ? arg : JSON.stringify(arg, null, 2))
            .join(" ");
        process.stderr.write(`[WARN] ${message}\n`);
    };
    // console.error should already go to stderr, but ensure it
    const originalError = console.error;
    console.error = (...args) => {
        const message = args
            .map((arg) => typeof arg === "string" ? arg : JSON.stringify(arg, null, 2))
            .join(" ");
        process.stderr.write(`[ERROR] ${message}\n`);
    };
}
/**
 * Initialize logging system
 * Redirects console.log and sets up the logger
 */
export function initLogger() {
    redirectConsoleLogToStderr();
    logger.info("Logger initialized - all output redirected to stderr");
}
// Auto-initialize on module load
initLogger();
//# sourceMappingURL=logger.js.map