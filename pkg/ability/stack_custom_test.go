package ability

import "testing"

func TestStackAddCustomAbilityRunsOnlyOnResolution(t *testing.T) {
	p1 := &mockStackPlayer{name: "A"}
	p2 := &mockStackPlayer{name: "B"}
	gs := &mockStackGameState{
		currentPlayer: p1,
		activePlayer:  p1,
		allPlayers:    []AbilityPlayer{p1, p2},
		isMainPhase:   true,
	}
	stack := NewStack(gs, NewExecutionEngine(gs))

	resolved := 0
	stack.AddCustomAbility("trigger", p1, func() { resolved++ })

	if resolved != 0 {
		t.Fatal("custom ability callback ran before resolution")
	}
	if stack.Size() != 1 {
		t.Fatalf("expected 1 item on stack, got %d", stack.Size())
	}

	if err := stack.ResolveTop(); err != nil {
		t.Fatalf("ResolveTop: %v", err)
	}
	if resolved != 1 {
		t.Fatalf("expected custom ability to resolve once, got %d", resolved)
	}
	if !stack.IsEmpty() {
		t.Fatal("expected stack to be empty after resolution")
	}
}
