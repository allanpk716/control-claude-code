// Markdown rendering
export {
  StreamingMarkdownRenderer,
  type StreamingMarkdownRendererProps,
} from './components/markdown'
export { CodeBlock, type CodeBlockProps } from './components/markdown'

// Chat components
export {
  MessageList,
  MessageItem,
  CollapsibleMessage,
  type MessageListProps,
  type MessageItemProps,
  type Message,
  type CollapsibleMessageProps,
} from './components/chat'

// App component
export { App } from './App'

// Styles (for consumers to import)
import './styles/markdown.css'
