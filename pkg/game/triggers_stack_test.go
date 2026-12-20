package game

import "testing"

type recordingSimpleStack struct {
	abilities []func(*Game)
}

func (r *recordingSimpleStack) EnqueueSpell(string, int, string, string, any, []any) error {
	return nil
}

func (r *recordingSimpleStack) AddAbility(_ string, _ any, action func(*Game)) error {
	r.abilities = append(r.abilities, action)
	return nil
}

func (r *recordingSimpleStack) Size() int { return len(r.abilities) }

func TestProcessPendingTriggersOnStackQueuesWithoutExecuting(t *testing.T) {
	p1 := NewPlayer("P1", 20)
	p2 := NewPlayer("P2", 20)
	g := NewGame(p1, p2)
	stack := &recordingSimpleStack{}
	g.SetStack(stack)

	fired := 0
	var got Event
	g.AddTrigger(&Trigger{
		On:         EventEntersBattlefield,
		Controller: p1,
		Action: func(gg *Game, e Event) {
			if gg != g {
				t.Errorf("trigger received wrong game pointer")
			}
			fired++
			got = e
		},
	})

	p1.Hand = append(p1.Hand, SimpleCard{Name: "Bear", TypeLine: "Creature — Bear"})
	if _, err := g.SummonCreature(p1, "Bear"); err != nil {
		t.Fatalf("SummonCreature: %v", err)
	}
	if fired != 0 {
		t.Fatal("trigger fired immediately during event emission")
	}
	if !g.HasPendingTriggers() {
		t.Fatal("expected pending trigger after event")
	}

	g.ProcessPendingTriggersOnStack()

	if fired != 0 {
		t.Fatal("trigger fired while being put on the stack")
	}
	if len(stack.abilities) != 1 {
		t.Fatalf("expected 1 ability on stack, got %d", len(stack.abilities))
	}
	stack.abilities[0](g)
	if fired != 1 {
		t.Fatalf("expected trigger to fire once on resolution, got %d", fired)
	}
	if got.Type != EventEntersBattlefield {
		t.Fatalf("expected trigger event to be preserved, got %v", got.Type)
	}
}
