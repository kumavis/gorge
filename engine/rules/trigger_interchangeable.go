package rules

import (
	"reflect"

	"github.com/adams-shaun/gorge/engine/decision"
)

// InterchangeableTriggerOrder reports whether every permutation of the current
// ordering decision supplies identical entries to the trigger drain. Compare
// at placement, before targets, responses or optional resolutions are chosen.
func (e *Engine) InterchangeableTriggerOrder() bool {
	d := e.Pending()
	if d == nil || d.Kind != decision.KTriggerOrder || len(d.Options) < 2 || !e.frontIsTheOfferedGroup(d) {
		return false
	}
	first := &e.pendingTriggers[0]
	for i := 1; i < len(d.Options); i++ {
		next := &e.pendingTriggers[i]
		// SA identity matters for source-face lookups. The complete record
		// includes originating events, remembered objects and last-known values.
		if first.SA != next.SA || first.Trigger.Effect != next.Trigger.Effect || !reflect.DeepEqual(first, next) {
			return false
		}
	}
	return true
}
