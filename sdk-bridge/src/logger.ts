/**
 * Logger for SDK Bridge
 *
 * ALL logging output goes to stderr to avoid polluting stdout
 * which is reserved for JSON Lines protocol messages only.
 */

/**
 * Log level
 */
export enum LogLevel {
  DEBUG = "DEBUG",
  INFO = "INFO",
  WARN = "WARN",
  ERROR = "ERROR",
}

/**
 * Simple logger that writes to stderr with timestamps
 */
class Logger {
  private level: LogLevel = LogLevel.INFO;

  /**
   * Format timestamp in ISO format
   */
  private timestamp(): string {
    return new Date().toISOString();
  }

  /**
   * Format and write log message to stderr
   */
  private write(level: LogLevel, message: string, ...args: unknown[]): void {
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
  debug(message: string, ...args: unknown[]): void {
    if (this.shouldLog(LogLevel.DEBUG)) {
      this.write(LogLevel.DEBUG, message, ...args);
    }
  }

  /**
   * Log info message
   */
  info(message: string, ...args: unknown[]): void {
    if (this.shouldLog(LogLevel.INFO)) {
      this.write(LogLevel.INFO, message, ...args);
    }
  }

  /**
   * Log warning message
   */
  warn(message: string, ...args: unknown[]): void {
    if (this.shouldLog(LogLevel.WARN)) {
      this.write(LogLevel.WARN, message, ...args);
    }
  }

  /**
   * Log error message
   */
  error(message: string, ...args: unknown[]): void {
    if (this.shouldLog(LogLevel.ERROR)) {
      this.write(LogLevel.ERROR, message, ...args);
    }
  }

  /**
   * Set log level
   */
  setLevel(level: LogLevel): void {
    this.level = level;
  }

  /**
   * Check if a log level should be output
   */
  private shouldLog(level: LogLevel): boolean {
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
export function redirectConsoleLogToStderr(): void {
  const originalLog = console.log;

  console.log = (...args: unknown[]) => {
    // Format similar to original console.log but write to stderr
    const message = args
      .map((arg) =>
        typeof arg === "string" ? arg : JSON.stringify(arg, null, 2)
      )
      .join(" ");

    process.stderr.write(`${message}\n`);
  };

  // Also redirect console.warn to stderr (though it should already be there)
  const originalWarn = console.warn;
  console.warn = (...args: unknown[]) => {
    const message = args
      .map((arg) =>
        typeof arg === "string" ? arg : JSON.stringify(arg, null, 2)
      )
      .join(" ");

    process.stderr.write(`[WARN] ${message}\n`);
  };

  // console.error should already go to stderr, but ensure it
  const originalError = console.error;
  console.error = (...args: unknown[]) => {
    const message = args
      .map((arg) =>
        typeof arg === "string" ? arg : JSON.stringify(arg, null, 2)
      )
      .join(" ");

    process.stderr.write(`[ERROR] ${message}\n`);
  };
}

/**
 * Initialize logging system
 * Redirects console.log and sets up the logger
 */
export function initLogger(): void {
  redirectConsoleLogToStderr();
  logger.info("Logger initialized - all output redirected to stderr");
}

// Auto-initialize on module load
initLogger();
