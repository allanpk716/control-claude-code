// Markdown rendering
export {
  StreamingMarkdownRenderer,
  type StreamingMarkdownRendererProps,
} from './components/markdown'
export { CodeBlock, type CodeBlockProps } from './components/markdown'

// Chat components
export {
  ChatContainer,
  MessageList,
  MessageItem,
  CollapsibleMessage,
  ScrollToBottom,
  ChatInput,
  FormatToolbar,
  ChatInterface,
  PermissionRequestCard,
  CommandOutput,
  SlashCommandMenu,
  type ChatContainerProps,
  type MessageListProps,
  type MessageItemProps,
  type Message,
  type CollapsibleMessageProps,
  type ScrollToBottomProps,
  type ChatInputProps,
  type FormatToolbarProps,
  type ChatInterfaceProps,
  type PermissionRequestCardProps,
  type CommandOutputProps,
  type SlashCommandMenuProps,
} from './components/chat'

// Dialogs
export { ConfirmDialog, type ConfirmDialogProps } from './components/dialogs'

// Feedback
export { NetworkStatus, type NetworkStatusProps } from './components/feedback'

// Toolbar components
export {
  PermissionModeSelector,
  type PermissionModeSelectorProps,
} from './components/toolbar'

// Session components
export {
  DirectoryPicker,
  CreateSessionForm,
  SessionList,
  SessionItem,
  SessionStatusBadge,
  EmptySessionState,
  formatRelativeTime,
  type DirectoryPickerProps,
  type CreateSessionFormProps,
  type SessionListProps,
  type SessionItemProps,
  type SessionStatusBadgeProps,
  type EmptySessionStateProps,
} from './components/session'

// Hooks
export {
  useAutoScroll,
  useDraft,
  useStopGeneration,
  usePermissionDecision,
  usePermissionMode,
  useSlashCommands,
  useCommandHistory,
  useSessions,
  type UseAutoScrollOptions,
  type AutoScrollState,
  type UsePermissionDecisionReturn,
  type UsePermissionModeReturn,
  type SlashCommand,
  type UseSlashCommandsReturn,
  type CommandHistoryItem,
  type UseCommandHistoryReturn,
  type UseSessionsReturn,
  type PathValidationResult,
} from './hooks'

// Utils
export { ansiToHtml } from './utils'

// App component
export { App } from './App'

// Styles (for consumers to import)
// Import order: globals.css (includes themes.css) -> markdown.css
import './styles/globals.css'
import './styles/markdown.css'
