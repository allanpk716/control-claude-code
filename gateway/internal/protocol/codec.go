package protocol

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
)

const maxScannerBuffer = 10 * 1024 * 1024 // 10MB buffer for large messages

// Codec handles JSON Lines encoding and decoding.
type Codec struct {
	scanner *bufio.Scanner
	writer  io.Writer
}

// NewCodec creates a new Codec with the given reader and writer.
// The scanner uses a 10MB buffer to handle large JSON messages.
func NewCodec(r io.Reader, w io.Writer) *Codec {
	scanner := bufio.NewScanner(r)
	// Set custom buffer to handle large messages (pitfall #2 from research)
	scanner.Buffer(make([]byte, 0, 4096), maxScannerBuffer)
	return &Codec{
		scanner: scanner,
		writer:  w,
	}
}

// ReadMessage reads a single JSON-encoded message from the input.
// Returns io.EOF when the reader is closed.
func (c *Codec) ReadMessage() (json.RawMessage, error) {
	if !c.scanner.Scan() {
		if err := c.scanner.Err(); err != nil {
			return nil, fmt.Errorf("scanner error: %w", err)
		}
		return nil, io.EOF
	}

	// Validate JSON before returning
	raw := json.RawMessage(c.scanner.Bytes())
	if !json.Valid(raw) {
		return nil, fmt.Errorf("invalid JSON: %s", string(raw))
	}

	return raw, nil
}

// WriteMessage encodes a message as JSON with a trailing newline and writes it.
func (c *Codec) WriteMessage(msg any) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal error: %w", err)
	}

	// Write JSON + newline atomically
	_, err = fmt.Fprintf(c.writer, "%s\n", data)
	if err != nil {
		return fmt.Errorf("write error: %w", err)
	}

	return nil
}

// ParseEvent extracts the "type" field from a raw JSON message
// and returns both the type and the remaining payload.
func ParseEvent(raw json.RawMessage) (EventType, json.RawMessage, error) {
	var wrapper struct {
		Type    EventType       `json:"type"`
		Payload json.RawMessage `json:"payload"`
	}

	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return "", nil, fmt.Errorf("failed to parse event wrapper: %w", err)
	}

	if wrapper.Type == "" {
		return "", nil, fmt.Errorf("event missing 'type' field")
	}

	return wrapper.Type, wrapper.Payload, nil
}

// ParseCommand extracts the "type" field from a raw command message
// and returns both the type and the remaining payload.
func ParseCommand(raw json.RawMessage) (CommandType, json.RawMessage, error) {
	var wrapper struct {
		Type    CommandType     `json:"type"`
		Payload json.RawMessage `json:"payload"`
	}

	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return "", nil, fmt.Errorf("failed to parse command wrapper: %w", err)
	}

	if wrapper.Type == "" {
		return "", nil, fmt.Errorf("command missing 'type' field")
	}

	return wrapper.Type, wrapper.Payload, nil
}
