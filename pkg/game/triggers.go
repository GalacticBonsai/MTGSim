package game

import (
	"fmt"
	"sort"
)

// Trigger is a simple event-based action.
//
// Controller (optional) is the player whose triggered ability this is.
// When multiple triggers fire from the same event in a multiplayer game,
// CR 603.3b requires they be put on the stack in APNAP order starting
// with the active player's controller. Triggers with a nil Controller
// (game-wide system effects) are processed after all controlled
// triggers in their original registration order.
type Trigger struct {
	On         EventType
	Controller *Player
	Condition  func(Event) bool
	Action     func(g *Game, e Event)
}

func (g *Game) AddTrigger(t *Trigger) { g.triggers = append(g.triggers, t) }
func (g *Game) ClearTriggers()        { g.triggers = nil }

// PendingTrigger records a triggered action and the event that caused it
// for later resolution via the ability stack (CR 603.3).
type PendingTrigger struct {
	Trigger *Trigger
	Event   Event
}

// handleTriggers collects all triggers matching the given event into a pending
// queue sorted in APNAP order (CR 603.3b). It does NOT fire them immediately —
// callers must drain the queue via DrainPendingTriggers and resolve through
// the ability stack with a priority round.
func (g *Game) handleTriggers(e Event) {
	type pending struct {
		idx     int // registration order — used as a stable tiebreak
		apnap   int // 0 = active player, 1..n-1 = NAP rotating, n = nil controller
		trigger *Trigger
	}
	matches := make([]pending, 0, len(g.triggers))
	for i, t := range g.triggers {
		if t == nil || t.On != e.Type {
			continue
		}
		if t.Condition != nil && !t.Condition(e) {
			continue
		}
		matches = append(matches, pending{idx: i, apnap: g.apnapPosition(t.Controller), trigger: t})
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].apnap != matches[j].apnap {
			return matches[i].apnap < matches[j].apnap
		}
		return matches[i].idx < matches[j].idx
	})
	for _, m := range matches {
		g.pendingTriggers = append(g.pendingTriggers, PendingTrigger{Trigger: m.trigger, Event: e})
	}
}

// DrainPendingTriggers returns all queued triggers and clears the queue.
// Callers should process these through the ability stack with a priority
// round per CR 603.3.
func (g *Game) DrainPendingTriggers() []PendingTrigger {
	out := g.pendingTriggers
	g.pendingTriggers = nil
	return out
}

// HasPendingTriggers returns true if there are unprocessed triggers in the queue.
func (g *Game) HasPendingTriggers() bool {
	return len(g.pendingTriggers) > 0
}

// ProcessPendingTriggers fires all queued triggers immediately (legacy path).
// New code should use DrainPendingTriggers and route through the ability stack.
func (g *Game) ProcessPendingTriggers() {
	for _, pt := range g.pendingTriggers {
		if pt.Trigger != nil && pt.Trigger.Action != nil {
			pt.Trigger.Action(g, pt.Event)
		}
	}
	g.pendingTriggers = nil
}

// ProcessPendingTriggersOnStack drains pending triggers and puts each on the stack
// via a priority round (CR 603.3). It assumes g.SetStack() has been called with
// a SimpleStack implementation before calling this method.
func (g *Game) ProcessPendingTriggersOnStack() {
	triggers := g.DrainPendingTriggers()
	if len(triggers) == 0 {
		return
	}
	// Ensure casting is initialized
	g.ensureCasting()

	// Sort triggers back into APNAP order for stack processing
	type pending struct {
		idx     int
		apnap   int
		trigger *Trigger
		event   Event
	}
	sorted := make([]pending, len(triggers))
	for i, pt := range triggers {
		ctrl := pt.Trigger.Controller
		apnap := g.apnapPosition(ctrl)
		sorted[i] = pending{
			idx:     -1, // not used after sorting by apnap
			apnap:   apnap,
			trigger: pt.Trigger,
			event:   pt.Event,
		}
	}
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].apnap != sorted[j].apnap {
			return sorted[i].apnap < sorted[j].apnap
		}
		return sorted[i].idx < sorted[j].idx
	})

	// Put each ability on the stack
	for _, s := range sorted {
		if s.trigger != nil && s.trigger.Action != nil {
			g.casting.stack.AddAbility(
				fmt.Sprintf("trigger_event_type_%d", int(s.event.Type)),
				s.trigger.Controller,
				func(g *Game, e Event) { s.trigger.Action(g, e) },
			)
		}
	}
}

// apnapPosition returns 0 for the active player, then 1..n-1 walking
// forward through the seat order. Triggers with no controller are sent
// to the back of the queue.
func (g *Game) apnapPosition(p *Player) int {
	if p == nil {
		return len(g.players)
	}
	for i, pl := range g.players {
		if pl == p {
			d := i - g.activeIdx
			if d < 0 {
				d += len(g.players)
			}
			return d
		}
	}
	return len(g.players)
}
