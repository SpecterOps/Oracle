package agent

import (
	"testing"

	pb "github.com/labkit/labkit/gen/labkit/v1"
)

func TestStateMachine_ValidTransitions(t *testing.T) {
	tests := []struct {
		name     string
		actions  []Action
		expected []pb.AgentState
	}{
		{
			name:    "idle -> upload -> uploaded",
			actions: []Action{ActionUpload},
			expected: []pb.AgentState{
				pb.AgentState_AGENT_STATE_UPLOADED,
			},
		},
		{
			name:    "upload -> execute -> complete",
			actions: []Action{ActionUpload, ActionExecute, ActionComplete},
			expected: []pb.AgentState{
				pb.AgentState_AGENT_STATE_UPLOADED,
				pb.AgentState_AGENT_STATE_RUNNING,
				pb.AgentState_AGENT_STATE_COMPLETED,
			},
		},
		{
			name:    "upload -> execute -> fail",
			actions: []Action{ActionUpload, ActionExecute, ActionFail},
			expected: []pb.AgentState{
				pb.AgentState_AGENT_STATE_UPLOADED,
				pb.AgentState_AGENT_STATE_RUNNING,
				pb.AgentState_AGENT_STATE_FAILED,
			},
		},
		{
			name:    "upload -> execute -> kill",
			actions: []Action{ActionUpload, ActionExecute, ActionKill},
			expected: []pb.AgentState{
				pb.AgentState_AGENT_STATE_UPLOADED,
				pb.AgentState_AGENT_STATE_RUNNING,
				pb.AgentState_AGENT_STATE_KILLED,
			},
		},
		{
			name:    "completed -> re-execute",
			actions: []Action{ActionUpload, ActionExecute, ActionComplete, ActionExecute, ActionComplete},
			expected: []pb.AgentState{
				pb.AgentState_AGENT_STATE_UPLOADED,
				pb.AgentState_AGENT_STATE_RUNNING,
				pb.AgentState_AGENT_STATE_COMPLETED,
				pb.AgentState_AGENT_STATE_RUNNING,
				pb.AgentState_AGENT_STATE_COMPLETED,
			},
		},
		{
			name:    "failed -> upload -> execute",
			actions: []Action{ActionUpload, ActionExecute, ActionFail, ActionUpload, ActionExecute, ActionComplete},
			expected: []pb.AgentState{
				pb.AgentState_AGENT_STATE_UPLOADED,
				pb.AgentState_AGENT_STATE_RUNNING,
				pb.AgentState_AGENT_STATE_FAILED,
				pb.AgentState_AGENT_STATE_UPLOADED,
				pb.AgentState_AGENT_STATE_RUNNING,
				pb.AgentState_AGENT_STATE_COMPLETED,
			},
		},
		{
			name:    "killed -> reset -> idle",
			actions: []Action{ActionUpload, ActionExecute, ActionKill, ActionReset},
			expected: []pb.AgentState{
				pb.AgentState_AGENT_STATE_UPLOADED,
				pb.AgentState_AGENT_STATE_RUNNING,
				pb.AgentState_AGENT_STATE_KILLED,
				pb.AgentState_AGENT_STATE_IDLE,
			},
		},
		{
			name:    "running -> reset",
			actions: []Action{ActionUpload, ActionExecute, ActionReset},
			expected: []pb.AgentState{
				pb.AgentState_AGENT_STATE_UPLOADED,
				pb.AgentState_AGENT_STATE_RUNNING,
				pb.AgentState_AGENT_STATE_IDLE,
			},
		},
		{
			name:    "reset from idle",
			actions: []Action{ActionReset},
			expected: []pb.AgentState{
				pb.AgentState_AGENT_STATE_IDLE,
			},
		},
		{
			name:    "re-upload overwrites",
			actions: []Action{ActionUpload, ActionUpload},
			expected: []pb.AgentState{
				pb.AgentState_AGENT_STATE_UPLOADED,
				pb.AgentState_AGENT_STATE_UPLOADED,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sm := NewStateMachine()
			for i, action := range tt.actions {
				got, err := sm.Transition(action)
				if err != nil {
					t.Fatalf("step %d (%s): unexpected error: %v", i, action, err)
				}
				if got != tt.expected[i] {
					t.Fatalf("step %d (%s): got %s, want %s", i, action, got, tt.expected[i])
				}
			}
		})
	}
}

func TestStateMachine_InvalidTransitions(t *testing.T) {
	tests := []struct {
		name    string
		setup   []Action
		invalid Action
	}{
		{
			name:    "idle -> execute",
			setup:   nil,
			invalid: ActionExecute,
		},
		{
			name:    "idle -> complete",
			setup:   nil,
			invalid: ActionComplete,
		},
		{
			name:    "idle -> kill",
			setup:   nil,
			invalid: ActionKill,
		},
		{
			name:    "running -> upload",
			setup:   []Action{ActionUpload, ActionExecute},
			invalid: ActionUpload,
		},
		{
			name:    "running -> execute",
			setup:   []Action{ActionUpload, ActionExecute},
			invalid: ActionExecute,
		},
		// running -> reset is now valid (needed for reset-while-running)
		{
			name:    "uploaded -> complete",
			setup:   []Action{ActionUpload},
			invalid: ActionComplete,
		},
		{
			name:    "uploaded -> kill",
			setup:   []Action{ActionUpload},
			invalid: ActionKill,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sm := NewStateMachine()
			for _, a := range tt.setup {
				if _, err := sm.Transition(a); err != nil {
					t.Fatalf("setup: %v", err)
				}
			}
			if _, err := sm.Transition(tt.invalid); err == nil {
				t.Fatalf("expected error for %s, got nil", tt.invalid)
			}
		})
	}
}

func TestStateMachine_BinaryPathAndProcessInfo(t *testing.T) {
	sm := NewStateMachine()

	sm.SetBinaryPath("/tmp/test")
	if got := sm.BinaryPath(); got != "/tmp/test" {
		t.Errorf("binary path = %q, want /tmp/test", got)
	}

	info := &pb.ProcessInfo{Pid: 42, ExitCode: 0}
	sm.SetProcessInfo(info)
	if got := sm.ProcessInfo(); got.Pid != 42 {
		t.Errorf("pid = %d, want 42", got.Pid)
	}

	sm.Reset()
	if got := sm.BinaryPath(); got != "" {
		t.Errorf("after reset, binary path = %q, want empty", got)
	}
	if got := sm.ProcessInfo(); got != nil {
		t.Errorf("after reset, process info = %v, want nil", got)
	}
}
