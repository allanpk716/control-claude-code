package ws

import (
	"sync"
	"time"
)

// SyncConfig constants for message sync pacing.
// These values ensure a balance between preserving the original user experience
// and not taking too long to sync missed messages.
const (
	// MinSyncInterval is the minimum interval between sync messages.
	// 50ms minimum ensures UI doesn't flash.
	MinSyncInterval = 50 * time.Millisecond
	// MaxSyncInterval is the maximum interval between sync messages.
	// Prevents syncing from taking too long when original intervals were long.
	MaxSyncInterval = 500 * time.Millisecond
)

// QueuedMessage represents a message stored in the queue for disconnection recovery.
type QueuedMessage struct {
	// ID is the unique message identifier (UUID v4)
	ID string
	// Data is the serialized WSMessage
	Data []byte
	// Timestamp is when the message was queued
	Timestamp time.Time
	// OriginalInterval is the time since the previous message, for sync pacing
	OriginalInterval time.Duration
}

// MessageQueue is an in-memory queue for caching messages during client disconnection.
// It supports unlimited storage until reconnect or session ends per CONTEXT.md.
type MessageQueue struct {
	// messages stores all queued messages in order
	messages []*QueuedMessage
	// mu protects the messages slice
	mu sync.Mutex
	// maxSize is the maximum number of messages (high default, not enforced)
	maxSize int
	// lastMessageTime tracks when the last message was added for interval calculation
	lastMessageTime time.Time
}

// NewMessageQueue creates a new MessageQueue with a high default max size.
// Per CONTEXT.md, cache quantity is unlimited - maxSize is set high (10000)
// but not enforced during Add operations.
func NewMessageQueue() *MessageQueue {
	return &MessageQueue{
		messages:  make([]*QueuedMessage, 0),
		maxSize:   10000,
	}
}

// Add adds a message to the queue.
// Thread-safe append to messages slice.
// Calculates OriginalInterval from last message timestamp.
// No size limit enforcement per CONTEXT.md ("unlimited until reconnect or session end").
func (q *MessageQueue) Add(msg *QueuedMessage) {
	q.mu.Lock()
	defer q.mu.Unlock()

	// Calculate the interval since the last message
	if !q.lastMessageTime.IsZero() {
		msg.OriginalInterval = msg.Timestamp.Sub(q.lastMessageTime)
	}
	q.lastMessageTime = msg.Timestamp

	q.messages = append(q.messages, msg)
}

// GetAfter returns all messages after the message with the given ID.
// If ID not found, returns all messages (per RESEARCH.md).
// Thread-safe with mutex.
func (q *MessageQueue) GetAfter(lastID string) []*QueuedMessage {
	q.mu.Lock()
	defer q.mu.Unlock()

	// If no last ID, return all messages
	if lastID == "" {
		result := make([]*QueuedMessage, len(q.messages))
		copy(result, q.messages)
		return result
	}

	// Find the message with matching ID
	for i, msg := range q.messages {
		if msg.ID == lastID {
			// Return all messages after this ID
			if i+1 >= len(q.messages) {
				// No messages after this one
				return []*QueuedMessage{}
			}
			result := make([]*QueuedMessage, len(q.messages)-i-1)
			copy(result, q.messages[i+1:])
			return result
		}
	}

	// ID not found, return all messages
	result := make([]*QueuedMessage, len(q.messages))
	copy(result, q.messages)
	return result
}

// Clear removes all messages from the queue.
// Used when session ends.
func (q *MessageQueue) Clear() {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.messages = make([]*QueuedMessage, 0)
	q.lastMessageTime = time.Time{}
}

// Count returns the number of queued messages.
func (q *MessageQueue) Count() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.messages)
}

// CalculateSyncDelay calculates the delay for a sync message based on its original interval.
// First message (position 0): return 0 (immediate).
// If originalInterval < MinSyncInterval: return MinSyncInterval.
// If originalInterval > MaxSyncInterval: return MaxSyncInterval.
// Otherwise: return originalInterval.
func CalculateSyncDelay(originalInterval time.Duration, position, total int) time.Duration {
	// First message is sent immediately
	if position == 0 {
		return 0
	}

	// Clamp the interval to min/max bounds
	if originalInterval < MinSyncInterval {
		return MinSyncInterval
	}
	if originalInterval > MaxSyncInterval {
		return MaxSyncInterval
	}
	return originalInterval
}

// SyncMessagesWithPacing sends messages with pacing to simulate real-time streaming.
// It respects the done channel for early termination.
// This provides the "simulated real-time" sync experience per CONTEXT.md:
// - Preserve original user experience (typewriter effect)
// - Don't take 10 minutes to sync 10 minutes of messages
// - 50ms minimum ensures UI doesn't flash
func SyncMessagesWithPacing(messages []*QueuedMessage, send func([]byte), done <-chan struct{}) {
	for i, msg := range messages {
		// Check for early termination
		select {
		case <-done:
			return
		default:
		}

		// Calculate and apply delay
		delay := CalculateSyncDelay(msg.OriginalInterval, i, len(messages))
		if delay > 0 {
			select {
			case <-time.After(delay):
				// Continue to send
			case <-done:
				return
			}
		}

		// Send the message
		send(msg.Data)
	}
}
