import React from 'react'
import ReactDOM from 'react-dom/client'
import { ChatInterface, useSessions, SessionList } from '@control-claude-code/ui'
import { useStore, useConnection } from '@control-claude-code/core'
import '@control-claude-code/ui/styles.css'

function App() {
  const { sessions, isLoading, createSession, deleteSession, stopSession, validatePath } = useSessions()

  return (
    <div style={{ height: '100vh', display: 'flex' }}>
      {/* Session list sidebar */}
      <div style={{ width: '300px', borderRight: '1px solid #ccc', overflow: 'auto' }}>
        <SessionList
          sessions={sessions}
          isLoading={isLoading}
          onCreateClick={() => {/* handled by inline form */}}
          onDeleteSession={deleteSession}
          onStopSession={stopSession}
          onValidatePath={validatePath}
        />
      </div>

      {/* Chat area */}
      <div style={{ flex: 1 }}>
        <ChatInterface
          gatewayUrl="http://localhost:8080"
          sessionId="test-session-id"
        />
      </div>
    </div>
  )
}

ReactDOM.createRoot(document.getElementById('root')).render(<App />)
