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
  type ChatContainerProps,
  type MessageListProps,
  type MessageItemProps,
  type Message,
  type CollapsibleMessageProps,
  type ScrollToBottomProps,
} from './components/chat'

// Hooks
export { useAutoScroll, type UseAutoScrollOptions, type AutoScrollState } from './hooks'

// App component
export { App } from './App'

// Styles (for consumers to import)
import './styles/markdown.css'
