package agent

import (
	"fmt"
	"sync"

	pb "github.com/labkit/labkit/gen/labkit/v1"
)

// Action represents an operation that triggers a state transition.
type Action int

const (
	ActionUpload Action = iota
	ActionExecute
	ActionComplete
	ActionFail
	ActionKill
	ActionReset
)

func (a Action) String() string {
	switch a {
	case ActionUpload:
		return "Upload"
	case ActionExecute:
		return "Execute"
	case ActionComplete:
		return "Complete"
	case ActionFail:
		return "Fail"
	case ActionKill:
		return "Kill"
	case ActionReset:
		return "Reset"
	default:
		return "Unknown"
	}
}

// transitions defines the valid state machine transitions.
// Key: (current state, action) → new state.
var transitions = map[struct {
	state  pb.AgentState
	action Action
}]pb.AgentState{
	// IDLE
	{pb.AgentState_AGENT_STATE_IDLE, ActionUpload}: pb.AgentState_AGENT_STATE_UPLOADED,
	{pb.AgentState_AGENT_STATE_IDLE, ActionReset}:  pb.AgentState_AGENT_STATE_IDLE,

	// UPLOADED
	{pb.AgentState_AGENT_STATE_UPLOADED, ActionExecute}: pb.AgentState_AGENT_STATE_RUNNING,
	{pb.AgentState_AGENT_STATE_UPLOADED, ActionUpload}:  pb.AgentState_AGENT_STATE_UPLOADED,
	{pb.AgentState_AGENT_STATE_UPLOADED, ActionReset}:   pb.AgentState_AGENT_STATE_IDLE,

	// RUNNING — completion, failure, kill, or reset
	{pb.AgentState_AGENT_STATE_RUNNING, ActionComplete}: pb.AgentState_AGENT_STATE_COMPLETED,
	{pb.AgentState_AGENT_STATE_RUNNING, ActionFail}:     pb.AgentState_AGENT_STATE_FAILED,
	{pb.AgentState_AGENT_STATE_RUNNING, ActionKill}:     pb.AgentState_AGENT_STATE_KILLED,
	{pb.AgentState_AGENT_STATE_RUNNING, ActionReset}:    pb.AgentState_AGENT_STATE_IDLE,

	// Terminal states: allow re-upload, re-execute, and reset
	{pb.AgentState_AGENT_STATE_COMPLETED, ActionUpload}:  pb.AgentState_AGENT_STATE_UPLOADED,
	{pb.AgentState_AGENT_STATE_COMPLETED, ActionExecute}: pb.AgentState_AGENT_STATE_RUNNING,
	{pb.AgentState_AGENT_STATE_COMPLETED, ActionReset}:   pb.AgentState_AGENT_STATE_IDLE,

	{pb.AgentState_AGENT_STATE_FAILED, ActionUpload}:  pb.AgentState_AGENT_STATE_UPLOADED,
	{pb.AgentState_AGENT_STATE_FAILED, ActionExecute}: pb.AgentState_AGENT_STATE_RUNNING,
	{pb.AgentState_AGENT_STATE_FAILED, ActionReset}:   pb.AgentState_AGENT_STATE_IDLE,

	{pb.AgentState_AGENT_STATE_KILLED, ActionUpload}:  pb.AgentState_AGENT_STATE_UPLOADED,
	{pb.AgentState_AGENT_STATE_KILLED, ActionExecute}: pb.AgentState_AGENT_STATE_RUNNING,
	{pb.AgentState_AGENT_STATE_KILLED, ActionReset}:   pb.AgentState_AGENT_STATE_IDLE,
}

// StateMachine manages the agent's lifecycle state.
type StateMachine struct {
	mu          sync.Mutex
	state       pb.AgentState
	binaryPath  string
	processInfo *pb.ProcessInfo
}

func NewStateMachine() *StateMachine {
	return &StateMachine{
		state: pb.AgentState_AGENT_STATE_IDLE,
	}
}

// CanTransition checks whether the given action is valid from the current state
// without actually performing the transition.
func (sm *StateMachine) CanTransition(action Action) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	key := struct {
		state  pb.AgentState
		action Action
	}{sm.state, action}

	if _, ok := transitions[key]; !ok {
		return fmt.Errorf("invalid transition: %s -> %s", sm.state, action)
	}
	return nil
}

// Transition attempts a state transition for the given action.
// Returns the new state or an error if the transition is invalid.
func (sm *StateMachine) Transition(action Action) (pb.AgentState, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	key := struct {
		state  pb.AgentState
		action Action
	}{sm.state, action}

	newState, ok := transitions[key]
	if !ok {
		return sm.state, fmt.Errorf("invalid transition: %s -> %s", sm.state, action)
	}

	sm.state = newState
	return newState, nil
}

// State returns the current state.
func (sm *StateMachine) State() pb.AgentState {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.state
}

// SetBinaryPath stores the path to the uploaded binary.
func (sm *StateMachine) SetBinaryPath(path string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.binaryPath = path
}

// BinaryPath returns the stored binary path.
func (sm *StateMachine) BinaryPath() string {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.binaryPath
}

// SetProcessInfo stores the result of a completed process.
func (sm *StateMachine) SetProcessInfo(info *pb.ProcessInfo) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.processInfo = info
}

// ProcessInfo returns the last process info.
func (sm *StateMachine) ProcessInfo() *pb.ProcessInfo {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.processInfo
}

// Reset clears all state back to defaults.
func (sm *StateMachine) Reset() {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.binaryPath = ""
	sm.processInfo = nil
}
