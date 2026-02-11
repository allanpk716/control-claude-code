/**
 * Logger for SDK Bridge
 *
 * ALL logging output goes to stderr to avoid polluting stdout
 * which is reserved for JSON Lines protocol messages only.
 */
/**
 * Log level
 */
export declare enum LogLevel {
    DEBUG = "DEBUG",
    INFO = "INFO",
    WARN = "WARN",
    ERROR = "ERROR"
}
/**
 * Simple logger that writes to stderr with timestamps
 */
declare class Logger {
    private level;
    /**
     * Format timestamp in ISO format
     */
    private timestamp;
    /**
     * Format and write log message to stderr
     */
    private write;
    /**
     * Log debug message
     */
    debug(message: string, ...args: unknown[]): void;
    /**
     * Log info message
     */
    info(message: string, ...args: unknown[]): void;
    /**
     * Log warning message
     */
    warn(message: string, ...args: unknown[]): void;
    /**
     * Log error message
     */
    error(message: string, ...args: unknown[]): void;
    /**
     * Set log level
     */
    setLevel(level: LogLevel): void;
    /**
     * Check if a log level should be output
     */
    private shouldLog;
}
/**
 * Singleton logger instance
 */
export declare const logger: Logger;
/**
 * Redirect console.log to stderr
 *
 * This prevents any accidental console.log calls from polluting stdout.
 * Must be called at module load time.
 */
export declare function redirectConsoleLogToStderr(): void;
/**
 * Initialize logging system
 * Redirects console.log and sets up the logger
 */
export declare function initLogger(): void;
export {};
//# sourceMappingURL=logger.d.ts.map