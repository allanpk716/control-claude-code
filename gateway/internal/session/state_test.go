package session

import (
	"sync"
	"testing"
)

// TestNewStateMachine verifies that a new state machine starts in "starting" state
func TestNewStateMachine(t *testing.T) {
	sm := NewStateMachine(nil)
	if sm == nil {
		t.Fatal("NewStateMachine returned nil")
	}
	if sm.Current() != StateStarting {
		t.Errorf("Expected initial state %s, got %s", StateStarting, sm.Current())
	}
}

// TestValidTransitions tests all valid state transitions
func TestValidTransitions(t *testing.T) {
	tests := []struct {
		name        string
		initialState SessionState
		trigger      Trigger
		expectedState SessionState
	}{
		{"starting -> running (BridgeReady)", StateStarting, TriggerBridgeReady, StateRunning},
		{"starting -> error (BridgeCrash)", StateStarting, TriggerBridgeCrash, StateError},
		{"running -> idle (IdleTimeout)", StateRunning, TriggerIdleTimeout, StateIdle},
		{"running -> stopped (UserStop)", StateRunning, TriggerUserStop, StateStopped},
		{"running -> error (BridgeCrash)", StateRunning, TriggerBridgeCrash, StateError},
		{"idle -> running (NewMessage)", StateIdle, TriggerNewMessage, StateRunning},
		{"idle -> stopped (UserStop)", StateIdle, TriggerUserStop, StateStopped},
		{"error -> restarting (UserRestart)", StateError, TriggerUserRestart, StateRestarting},
		{"stopped -> restarting (UserRestart)", StateStopped, TriggerUserRestart, StateRestarting},
		{"restarting -> starting (RestartBegin)", StateRestarting, TriggerRestartBegin, StateStarting},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sm := NewStateMachine(nil)
			// Set initial state by transitioning from starting if needed
			if tt.initialState != StateStarting {
				// Force set state for testing (we'll need to implement this)
				sm.forceSetState(tt.initialState)
			}

			err := sm.Transition(tt.trigger)
			if err != nil {
				t.Errorf("Transition %s failed: %v", tt.name, err)
			}
			if sm.Current() != tt.expectedState {
				t.Errorf("After transition %s, expected state %s, got %s", tt.name, tt.expectedState, sm.Current())
			}
		})
	}
}

// TestInvalidTransitions tests that invalid transitions return errors
func TestInvalidTransitions(t *testing.T) {
	tests := []struct {
		name        string
		initialState SessionState
		trigger      Trigger
	}{
		{"starting -> stopped (invalid)", StateStarting, TriggerUserStop},
		{"running -> BridgeReady (already running)", StateRunning, TriggerBridgeReady},
		{"error -> UserStop (already in error)", StateError, TriggerUserStop},
		{"idle -> BridgeCrash (invalid)", StateIdle, TriggerBridgeCrash},
		{"stopped -> UserStop (already stopped)", StateStopped, TriggerUserStop},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sm := NewStateMachine(nil)
			if tt.initialState != StateStarting {
				sm.forceSetState(tt.initialState)
			}

			err := sm.Transition(tt.trigger)
			if err == nil {
				t.Errorf("Expected error for invalid transition %s, but got nil", tt.name)
			}
		})
	}
}

// TestTransitionCallback verifies that callbacks fire with correct arguments
func TestTransitionCallback(t *testing.T) {
	var capturedFrom, capturedTo SessionState
	var capturedTriggerValue Trigger

	sm := NewStateMachine(func(from, to SessionState, trigger Trigger) {
		capturedFrom = from
		capturedTo = to
		capturedTriggerValue = trigger
	})

	err := sm.Transition(TriggerBridgeReady)
	if err != nil {
		t.Fatalf("Transition failed: %v", err)
	}

	if capturedFrom != StateStarting {
		t.Errorf("Expected callback from=%s, got %s", StateStarting, capturedFrom)
	}
	if capturedTo != StateRunning {
		t.Errorf("Expected callback to=%s, got %s", StateRunning, capturedTo)
	}
	if capturedTriggerValue != TriggerBridgeReady {
		t.Errorf("Expected callback trigger=%s, got %s", TriggerBridgeReady, capturedTriggerValue)
	}
}

// TestIsTerminal verifies that IsTerminal returns true for stopped and error states
func TestIsTerminal(t *testing.T) {
	sm := NewStateMachine(nil)

	if sm.IsTerminal() {
		t.Error("Expected IsTerminal to be false for starting state")
	}

	sm.forceSetState(StateRunning)
	if sm.IsTerminal() {
		t.Error("Expected IsTerminal to be false for running state")
	}

	sm.forceSetState(StateIdle)
	if sm.IsTerminal() {
		t.Error("Expected IsTerminal to be false for idle state")
	}

	sm.forceSetState(StateRestarting)
	if sm.IsTerminal() {
		t.Error("Expected IsTerminal to be false for restarting state")
	}

	sm.forceSetState(StateStopped)
	if !sm.IsTerminal() {
		t.Error("Expected IsTerminal to be true for stopped state")
	}

	sm.forceSetState(StateError)
	if !sm.IsTerminal() {
		t.Error("Expected IsTerminal to be true for error state")
	}
}

// TestConcurrentTransitions tests thread safety of concurrent Transition calls
func TestConcurrentTransitions(t *testing.T) {
	sm := NewStateMachine(nil)
	var wg sync.WaitGroup
	transitions := make(chan bool, 100)
	errors := make(chan error, 100)

	// Launch many goroutines trying to transition simultaneously
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := sm.Transition(TriggerBridgeReady)
			if err != nil {
				errors <- err
			} else {
				transitions <- true
			}
		}()
	}

	wg.Wait()
	close(transitions)
	close(errors)

	// Count how many succeeded vs failed
	successCount := len(transitions)
	errorCount := len(errors)

	// Only one should succeed (first transition), rest should fail
	if successCount != 1 {
		t.Errorf("Expected 1 successful transition, got %d (errors: %d)", successCount, errorCount)
	}

	// Final state should be running
	if sm.Current() != StateRunning {
		t.Errorf("Expected final state %s, got %s", StateRunning, sm.Current())
	}
}

// TestMultiStepTransitionSequence tests a realistic session lifecycle
func TestMultiStepTransitionSequence(t *testing.T) {
	states := []SessionState{}
	triggers := []Trigger{}

	sm := NewStateMachine(func(from, to SessionState, trigger Trigger) {
		states = append(states, to)
		triggers = append(triggers, trigger)
	})

	// Simulate a full lifecycle: starting -> running -> idle -> running -> stopped
	sm.Transition(TriggerBridgeReady)          // starting -> running
	sm.Transition(TriggerIdleTimeout)          // running -> idle
	sm.Transition(TriggerNewMessage)           // idle -> running
	sm.Transition(TriggerUserStop)             // running -> stopped

	expectedStates := []SessionState{StateRunning, StateIdle, StateRunning, StateStopped}
	expectedTriggers := []Trigger{TriggerBridgeReady, TriggerIdleTimeout, TriggerNewMessage, TriggerUserStop}

	if len(states) != len(expectedStates) {
		t.Fatalf("Expected %d state changes, got %d", len(expectedStates), len(states))
	}

	for i := range expectedStates {
		if states[i] != expectedStates[i] {
			t.Errorf("Step %d: expected state %s, got %s", i, expectedStates[i], states[i])
		}
		if triggers[i] != expectedTriggers[i] {
			t.Errorf("Step %d: expected trigger %s, got %s", i, expectedTriggers[i], triggers[i])
		}
	}

	if sm.Current() != StateStopped {
		t.Errorf("Expected final state %s, got %s", StateStopped, sm.Current())
	}
}

// TestErrorRecoverySequence tests error -> restarting -> starting flow
func TestErrorRecoverySequence(t *testing.T) {
	sm := NewStateMachine(nil)

	// starting -> error (crash during startup)
	sm.Transition(TriggerBridgeCrash)
	if sm.Current() != StateError {
		t.Errorf("Expected state %s, got %s", StateError, sm.Current())
	}

	// error -> restarting (user requests restart)
	sm.Transition(TriggerUserRestart)
	if sm.Current() != StateRestarting {
		t.Errorf("Expected state %s, got %s", StateRestarting, sm.Current())
	}

	// restarting -> starting (restart begins)
	sm.Transition(TriggerRestartBegin)
	if sm.Current() != StateStarting {
		t.Errorf("Expected state %s, got %s", StateStarting, sm.Current())
	}

	// starting -> running (successful restart)
	sm.Transition(TriggerBridgeReady)
	if sm.Current() != StateRunning {
		t.Errorf("Expected state %s, got %s", StateRunning, sm.Current())
	}
}
