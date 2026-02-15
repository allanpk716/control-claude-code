package session

import (
	"sync"
)

// QueuedCommand represents a command waiting to be executed.
type QueuedCommand struct {
	CommandID string `json:"commandId"`
	Command   string `json:"command"`
}

// CommandQueue manages FIFO queue of pending commands.
type CommandQueue struct {
	commands []QueuedCommand
	mu       sync.RWMutex
}

// NewCommandQueue creates a new command queue.
func NewCommandQueue() *CommandQueue {
	return &CommandQueue{
		commands: make([]QueuedCommand, 0),
	}
}

// Enqueue adds a command to the end of the queue.
// Returns the queue position (1-based).
func (q *CommandQueue) Enqueue(commandID, command string) int {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.commands = append(q.commands, QueuedCommand{
		CommandID: commandID,
		Command:   command,
	})

	return len(q.commands)
}

// Dequeue removes and returns the first command in the queue.
// Returns nil if queue is empty.
func (q *CommandQueue) Dequeue() *QueuedCommand {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.commands) == 0 {
		return nil
	}

	cmd := q.commands[0]
	q.commands = q.commands[1:]
	return &cmd
}

// Peek returns the first command without removing it.
// Returns nil if queue is empty.
func (q *CommandQueue) Peek() *QueuedCommand {
	q.mu.RLock()
	defer q.mu.RUnlock()

	if len(q.commands) == 0 {
		return nil
	}

	return &q.commands[0]
}

// Remove removes a command from the queue by ID.
// Returns true if the command was found and removed.
func (q *CommandQueue) Remove(commandID string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	for i, cmd := range q.commands {
		if cmd.CommandID == commandID {
			q.commands = append(q.commands[:i], q.commands[i+1:]...)
			return true
		}
	}
	return false
}

// List returns all queued commands.
func (q *CommandQueue) List() []QueuedCommand {
	q.mu.RLock()
	defer q.mu.RUnlock()

	result := make([]QueuedCommand, len(q.commands))
	copy(result, q.commands)
	return result
}

// Len returns the number of queued commands.
func (q *CommandQueue) Len() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return len(q.commands)
}

// Clear removes all commands from the queue.
func (q *CommandQueue) Clear() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.commands = make([]QueuedCommand, 0)
}
