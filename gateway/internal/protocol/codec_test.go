package protocol

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

// TestWriteReadRoundtrip tests that a message written can be read back correctly.
func TestWriteReadRoundtrip(t *testing.T) {
	var buf bytes.Buffer
	codec := NewCodec(&buf, &buf)

	originalCmd := BridgeCommand{
		Type: CommandCreateSession,
		Payload: mustMarshalJSON(CreateSessionCmd{
			SessionID: "test-session-123",
			Config: SessionConfig{
				WorkingDirectory: "/tmp/test",
				PermissionMode:   PermissionDefault,
			},
		}),
	}

	// Write message
	if err := codec.WriteMessage(originalCmd); err != nil {
		t.Fatalf("WriteMessage failed: %v", err)
	}

	// Read message back
	raw, err := codec.ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage failed: %v", err)
	}

	// Unmarshal and verify
	var decodedCmd BridgeCommand
	if err := json.Unmarshal(raw, &decodedCmd); err != nil {
		t.Fatalf("Failed to unmarshal command: %v", err)
	}

	if decodedCmd.Type != originalCmd.Type {
		t.Errorf("Expected type %s, got %s", originalCmd.Type, decodedCmd.Type)
	}
}

// TestMultipleMessages tests reading multiple messages from a single input.
func TestMultipleMessages(t *testing.T) {
	input := `{"type":"session_ready","payload":{"sessionId":"s1","sdkSessionId":"sdk1"}}
{"type":"heartbeat","payload":{"timestamp":1234567890}}
{"type":"bridge_ready","payload":{"version":"1.0.0"}}
`
	codec := NewCodec(strings.NewReader(input), nil)

	// First message
	raw, err := codec.ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage 1 failed: %v", err)
	}
	msgType, payload, err := ParseEvent(raw)
	if err != nil {
		t.Fatalf("ParseEvent 1 failed: %v", err)
	}
	if msgType != EventSessionReady {
		t.Errorf("Expected EventSessionReady, got %s", msgType)
	}
	var ready SessionReadyEvent
	if err := json.Unmarshal(payload, &ready); err != nil {
		t.Fatalf("Failed to unmarshal SessionReadyEvent: %v", err)
	}
	if ready.SessionID != "s1" {
		t.Errorf("Expected sessionId 's1', got '%s'", ready.SessionID)
	}

	// Second message
	raw, err = codec.ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage 2 failed: %v", err)
	}
	msgType, payload, err = ParseEvent(raw)
	if err != nil {
		t.Fatalf("ParseEvent 2 failed: %v", err)
	}
	if msgType != EventHeartbeat {
		t.Errorf("Expected EventHeartbeat, got %s", msgType)
	}

	// Third message
	raw, err = codec.ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage 3 failed: %v", err)
	}
	msgType, payload, err = ParseEvent(raw)
	if err != nil {
		t.Fatalf("ParseEvent 3 failed: %v", err)
	}
	if msgType != EventBridgeReady {
		t.Errorf("Expected EventBridgeReady, got %s", msgType)
	}

	// Fourth message should return EOF
	_, err = codec.ReadMessage()
	if err != io.EOF {
		t.Errorf("Expected EOF, got %v", err)
	}
}

// TestReadMessageEOF tests that ReadMessage returns io.EOF when input is exhausted.
func TestReadMessageEOF(t *testing.T) {
	input := `{"type":"heartbeat","payload":{"timestamp":123}}`
	codec := NewCodec(strings.NewReader(input), nil)

	// Read the single message
	_, err := codec.ReadMessage()
	if err != nil {
		t.Fatalf("First ReadMessage failed: %v", err)
	}

	// Next read should return EOF
	_, err = codec.ReadMessage()
	if err != io.EOF {
		t.Errorf("Expected io.EOF, got %v", err)
	}
}

// TestParseEventTypeExtraction tests extracting event type correctly.
func TestParseEventTypeExtraction(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expectedType EventType
	}{
		{
			name:         "session_ready event",
			input:        `{"type":"session_ready","payload":{"sessionId":"s1"}}`,
			expectedType: EventSessionReady,
		},
		{
			name:         "message event",
			input:        `{"type":"message","payload":{"sessionId":"s1","message":{}}}`,
			expectedType: EventMessage,
		},
		{
			name:         "permission_request event",
			input:        `{"type":"permission_request","payload":{"sessionId":"s1","tool":"bash"}}`,
			expectedType: EventPermissionRequest,
		},
		{
			name:         "heartbeat event",
			input:        `{"type":"heartbeat","payload":{"timestamp":123456}}`,
			expectedType: EventHeartbeat,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := json.RawMessage(tt.input)
			msgType, _, err := ParseEvent(raw)
			if err != nil {
				t.Fatalf("ParseEvent failed: %v", err)
			}
			if msgType != tt.expectedType {
				t.Errorf("Expected type %s, got %s", tt.expectedType, msgType)
			}
		})
	}
}

// TestParseCommandTypeExtraction tests extracting command type correctly.
func TestParseCommandTypeExtraction(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expectedType CommandType
	}{
		{
			name:         "create_session command",
			input:        `{"type":"create_session","payload":{"sessionId":"s1"}}`,
			expectedType: CommandCreateSession,
		},
		{
			name:         "send_message command",
			input:        `{"type":"send_message","payload":{"sessionId":"s1","message":"hello"}}`,
			expectedType: CommandSendMessage,
		},
		{
			name:         "abort command",
			input:        `{"type":"abort","payload":{"sessionId":"s1"}}`,
			expectedType: CommandAbort,
		},
		{
			name:         "stop_session command",
			input:        `{"type":"stop_session","payload":{"sessionId":"s1"}}`,
			expectedType: CommandStopSession,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := json.RawMessage(tt.input)
			cmdType, _, err := ParseCommand(raw)
			if err != nil {
				t.Fatalf("ParseCommand failed: %v", err)
			}
			if cmdType != tt.expectedType {
				t.Errorf("Expected type %s, got %s", tt.expectedType, cmdType)
			}
		})
	}
}

// TestLargeMessage tests that messages larger than default buffer work correctly.
func TestLargeMessage(t *testing.T) {
	// Create a message larger than default bufio.Scanner buffer (64KB)
	largeData := strings.Repeat("x", 200*1024) // 200KB of data

	cmd := BridgeCommand{
		Type: CommandSendMessage,
		Payload: mustMarshalJSON(SendMessageCmd{
			SessionID: "test-session",
			Message:   largeData,
		}),
	}

	var buf bytes.Buffer
	codec := NewCodec(&buf, &buf)

	if err := codec.WriteMessage(cmd); err != nil {
		t.Fatalf("WriteMessage failed for large data: %v", err)
	}

	// Read back
	raw, err := codec.ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage failed for large data: %v", err)
	}

	// Verify the message
	var decoded BridgeCommand
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal large message: %v", err)
	}

	var msgCmd SendMessageCmd
	if err := json.Unmarshal(decoded.Payload, &msgCmd); err != nil {
		t.Fatalf("Failed to unmarshal SendMessageCmd: %v", err)
	}

	if len(msgCmd.Message) != len(largeData) {
		t.Errorf("Expected message length %d, got %d", len(largeData), len(msgCmd.Message))
	}
}

// TestInvalidJSON tests that invalid JSON is properly rejected.
func TestInvalidJSON(t *testing.T) {
	input := `{not valid json`
	codec := NewCodec(strings.NewReader(input), nil)

	_, err := codec.ReadMessage()
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

// TestMissingTypeField tests that messages without type field are rejected.
func TestMissingTypeField(t *testing.T) {
	raw := json.RawMessage(`{"payload":"data"}`)

	_, _, err := ParseEvent(raw)
	if err == nil {
		t.Error("Expected error for missing type field, got nil")
	}

	_, _, err = ParseCommand(raw)
	if err == nil {
		t.Error("Expected error for missing type field in command, got nil")
	}
}

// TestPipeCommunication tests communication through an actual pipe.
func TestPipeCommunication(t *testing.T) {
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()

	codec := NewCodec(reader, writer)

	// Send command
	go func() {
		cmd := BridgeCommand{
			Type: CommandCreateSession,
			Payload: mustMarshalJSON(CreateSessionCmd{
				SessionID: "pipe-test-session",
				Config: SessionConfig{
					WorkingDirectory: "/tmp/pipe-test",
				},
			}),
		}
		if err := codec.WriteMessage(cmd); err != nil {
			t.Errorf("WriteMessage failed: %v", err)
		}
		writer.Close()
	}()

	// Receive command
	raw, err := codec.ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage failed: %v", err)
	}

	var decoded BridgeCommand
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if decoded.Type != CommandCreateSession {
		t.Errorf("Expected CommandCreateSession, got %s", decoded.Type)
	}
}

// Helper function to marshal JSON without error checking
func mustMarshalJSON(v any) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return json.RawMessage(data)
}
