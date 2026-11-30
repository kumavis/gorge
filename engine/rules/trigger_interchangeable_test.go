package rules

import (
	"reflect"
	"testing"

	"github.com/adams-shaun/gorge/engine/decision"
)

func TestInterchangeableTriggerOrder(t *testing.T) {
	e, _ := upkeepEngine(t, gainerSrc, trigModeAnyEchoSrc)
	if !e.putTriggersOnStack() || e.Pending().Kind != decision.KTriggerOrder || !e.InterchangeableTriggerOrder() {
		t.Fatal("two instances of the same doubled upkeep trigger should be interchangeable")
	}
	next := &e.pendingTriggers[1]
	next.follows++
	if e.InterchangeableTriggerOrder() {
		t.Fatal("different tracked objects must keep the choice")
	}
	next.follows--
	n := len(e.L.Events)
	a, b := e.Clone(), e.Clone()
	submit(t, a, 0, 1)
	submit(t, b, 1, 0)
	// The answer itself differs. The resulting stack and subsequent rules
	// events must agree before either player has passed priority.
	if !reflect.DeepEqual(a.G.Stack, b.G.Stack) || !reflect.DeepEqual(a.L.Events[n+1:], b.L.Events[n+1:]) {
		t.Fatal("orders diverged before resolution")
	}
	for _, second := range []string{gainerSrc, drainerSrc} {
		diff, _ := upkeepEngine(t, gainerSrc, second)
		if !diff.putTriggersOnStack() || diff.InterchangeableTriggerOrder() {
			t.Fatal("distinct trigger sources must keep their ordering choice")
		}
	}
}
