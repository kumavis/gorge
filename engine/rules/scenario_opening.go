package rules

import (
	"github.com/adams-shaun/gorge/engine/events"
	"github.com/adams-shaun/gorge/engine/state"
)

func placeOpeningPieces(e *Engine, ids []state.ObjID, pieces []OpeningPiece) {
	for _, piece := range pieces {
		if piece.Card < 0 || piece.Card >= len(ids) || (piece.Zone != state.ZExile && piece.Zone != state.ZBattlefield) {
			continue
		}
		o := e.G.Obj(ids[piece.Card])
		if o.Zone != state.ZLibrary && o.Zone != state.ZCommand {
			continue
		}
		if piece.BackFace && len(o.Card.Faces) > 1 {
			e.emit(events.Event{Kind: events.FlipFace, Obj: o.ID, Amount: 1, Text: "Transformed"})
		}
		e.emit(events.Event{Kind: events.MoveZone, Obj: o.ID, From: o.Zone, To: piece.Zone})
		if piece.Zone == state.ZBattlefield {
			e.emit(events.Event{Kind: events.SetupSettled, Obj: o.ID})
		}
		if piece.Captive && piece.Zone == state.ZExile {
			e.scenarioCaptive = o.ID
		}
	}
	// These permanents were here before the opening scene. No entrance triggers.
	e.pendingTriggers = nil
	e.orderedTriggers = 0
	e.cmdZoneScan = len(e.L.Events)
}

func (e *Engine) ScenarioCaptive() (state.ObjID, bool) { return e.scenarioCaptive, e.scenarioReleased }

func releaseScenarioCaptive(e *Engine, actor state.PlayerID) {
	o := e.G.Obj(e.scenarioCaptive)
	if o.Owner != actor || o.Zone != state.ZExile {
		return
	}
	e.scenarioReleased = true
	e.emit(events.Event{Kind: events.Note, Player: actor, Obj: o.ID, Text: "The rescue party frees Hakoda"})
	e.emit(events.Event{Kind: events.MoveZone, Obj: o.ID, From: state.ZExile, To: state.ZBattlefield})
}
