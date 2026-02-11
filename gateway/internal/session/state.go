package session

import (
	"fmt"
	"sync"
)

// SessionState represents the current state of a session
type SessionState string

// State constants
const (
	StateStarting  SessionState = "starting"
	StateRunning   SessionState = "running"
	StateIdle      SessionState = "idle"
	StateStopped   SessionState = "stopped"
	StateError     SessionState = "error"
	StateRestarting SessionState = "restarting"
)

// Trigger represents an event that causes a state transition
type Trigger string

// Trigger constants
const (
	TriggerBridgeReady  Trigger = "bridge_ready"
	TriggerBridgeCrash  Trigger = "bridge_crash"
	TriggerIdleTimeout  Trigger = "idle_timeout"
	TriggerNewMessage   Trigger = "new_message"
	TriggerUserStop     Trigger = "user_stop"
	TriggerUserRestart  Trigger = "user_restart"
	TriggerRestartBegin Trigger = "restart_begin"
)

// TransitionCallback is called when a valid state transition occurs
type TransitionCallback func(from, to SessionState, trigger Trigger)

// StateMachine manages session state transitions
type StateMachine struct {
	mu            sync.Mutex
	current       SessionState
	transitions   map[SessionState]map[Trigger]SessionState
	onTransition  TransitionCallback
}

// NewStateMachine creates a new state machine in the starting state
func NewStateMachine(onTransition TransitionCallback) *StateMachine {
	sm := &StateMachine{
		current:      StateStarting,
		onTransition: onTransition,
		transitions:  make(map[SessionState]map[Trigger]SessionState),
	}

	// Initialize transition table
	sm.initTransitions()

	return sm
}

// initTransitions builds the static transition table
func (sm *StateMachine) initTransitions() {
	// starting -> running (bridge reports ready)
	sm.addTransition(StateStarting, TriggerBridgeReady, StateRunning)
	// starting -> error (startup timeout or bridge crash)
	sm.addTransition(StateStarting, TriggerBridgeCrash, StateError)

	// running -> idle (idle timeout elapsed)
	sm.addTransition(StateRunning, TriggerIdleTimeout, StateIdle)
	// running -> stopped (user requests stop)
	sm.addTransition(StateRunning, TriggerUserStop, StateStopped)
	// running -> error (bridge crash or abnormal exit)
	sm.addTransition(StateRunning, TriggerBridgeCrash, StateError)

	// idle -> running (new message received)
	sm.addTransition(StateIdle, TriggerNewMessage, StateRunning)
	// idle -> stopped (user requests stop)
	sm.addTransition(StateIdle, TriggerUserStop, StateStopped)

	// error -> restarting (user requests restart)
	sm.addTransition(StateError, TriggerUserRestart, StateRestarting)

	// stopped -> restarting (user requests restart)
	sm.addTransition(StateStopped, TriggerUserRestart, StateRestarting)

	// restarting -> starting (restart process begins)
	sm.addTransition(StateRestarting, TriggerRestartBegin, StateStarting)
}

// addTransition adds a single transition to the table
func (sm *StateMachine) addTransition(from SessionState, trigger Trigger, to SessionState) {
	if sm.transitions[from] == nil {
		sm.transitions[from] = make(map[Trigger]SessionState)
	}
	sm.transitions[from][trigger] = to
}

// Transition attempts to transition to a new state based on the trigger
func (sm *StateMachine) Transition(trigger Trigger) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	from := sm.current

	// Look up the transition
	nextState, ok := sm.transitions[from][trigger]
	if !ok {
		return fmt.Errorf("invalid transition: %s + %s", from, trigger)
	}

	// Perform the transition
	sm.current = nextState

	// Fire callback if provided
	if sm.onTransition != nil {
		sm.onTransition(from, nextState, trigger)
	}

	return nil
}

// Current returns the current state
func (sm *StateMachine) Current() SessionState {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.current
}

// IsTerminal returns true if the state is stopped or error (no active process)
func (sm *StateMachine) IsTerminal() bool {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.current == StateStopped || sm.current == StateError
}

// forceSetState sets the state directly (for testing only)
func (sm *StateMachine) forceSetState(state SessionState) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.current = state
}
