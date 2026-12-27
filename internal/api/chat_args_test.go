package api

import (
	"reflect"
	"testing"

	"agent-room/internal/adapter"
)

func TestChatCommandArgsAutonomousOptIn(t *testing.T) {
	target := &adapter.Adapter{}
	target.Agent.ChatArgs = []string{"-p", "{prompt}"}
	target.Agent.AutonomousArgs = []string{"--dangerously-skip-permissions"}

	if got, want := chatCommandArgs(target, "oi", false), []string{"-p", "oi"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("default must not skip permissions: got %v want %v", got, want)
	}
	if got, want := chatCommandArgs(target, "oi", true), []string{"-p", "oi", "--dangerously-skip-permissions"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("autonomous opt-in: got %v want %v", got, want)
	}
}
