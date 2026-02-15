/**
 * @control-claude-code/core
 *
 * Core package containing WebSocket types, connection management, and state store.
 */

// Types
export * from './types'

// Connection
export { ConnectionManager, CONNECTION_CONSTANTS } from './connection'
export type {
  ConnectionStatus,
  ConnectionEvent,
  ConnectionConfig,
  OutgoingMessage,
} from './connection'

// Store
export { useStore, connectStoreToManager, useConnection, useSession, useMessages, usePermissions, useCommands } from './store'
export type {
  BoundStore,
  // Connection
  ConnectionState,
  ConnectionActions,
  // Session
  SessionState,
  SessionInfo,
  SessionStateData,
  SessionActions,
  // Messages
  Message,
  MessagesStateData,
  MessagesActions,
  // Permissions
  PermissionMode,
  PermissionRequest,
  PermissionsStateData,
  PermissionsActions,
  // Commands
  RunningCommand,
  CompletedCommand,
  QueuedCommand,
  CommandsStateData,
  CommandsActions,
} from './store'
