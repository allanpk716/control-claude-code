import { ToastProvider } from './components/feedback'
import { ChatInterface } from './components/chat'

/**
 * Main App component for development and demo purposes.
 *
 * Features:
 * - Full-screen ChatInterface demo
 * - ToastProvider for notification support
 * - Environment-based gateway URL configuration
 */
export function App() {
  return (
    <div className="h-screen w-screen">
      <ToastProvider />
      <ChatInterface
        baseUrl={import.meta.env.VITE_GATEWAY_URL || 'ws://127.0.0.1:8080'}
        sessionId="demo-session"
      />
    </div>
  )
}
