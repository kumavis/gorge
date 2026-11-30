package rules

import (
	"slices"
	"strings"
	"testing"

	"github.com/adams-shaun/gorge/engine/state"
)

func TestScenarioOpening(t *testing.T) {
	special := [2]map[int]string{{1: strings.Replace(startDFC, "Types:Creature Human", "Types:Legendary Creature Human", 1), 3: startETB}, nil}
	cfg := startConfig(t, 718, nil, special)
	cfg.Format = FormatCommander
	cfg.Commanders = [][]int{{1}, nil}
	cfg.Mulligans = 7
	cfg.OpeningPieces = [][]OpeningPiece{{{Card: 1, Zone: state.ZBattlefield, BackFace: true}, {Card: 3, Zone: state.ZBattlefield}}, {{Card: 4, Zone: state.ZExile, Captive: true}}}
	e := New(cfg)
	if !slices.Equal(zoneIdx(e, state.ZBattlefield, 0), []int{1, 3}) || e.G.Obj(e.G.Players[0].Commanders[0]).Face().Name != "Back Half" || len(e.pendingTriggers) != 0 {
		t.Fatal("opening must preserve commander identity, back face and settled entrance")
	}
	for p := 0; p < 2; p++ {
		if len(zoneIdx(e, state.ZHand, p)) != 7 {
			t.Fatal("short opening hand")
		}
	}
	id, freed := e.ScenarioCaptive()
	if id == 0 || freed || e.G.Obj(id).Zone != state.ZExile {
		t.Fatal("captive missing")
	}
	c := e.Clone()
	releaseScenarioCaptive(c, 0)
	if c.G.Obj(id).Zone != state.ZExile {
		t.Fatal("other side freed captive")
	}
	releaseScenarioCaptive(c, 1)
	if e.G.Obj(id).Zone != state.ZExile || c.G.Obj(id).Zone != state.ZBattlefield || !c.scenarioReleased {
		t.Fatal("branch changed original or failed to free captive")
	}
	if e.L.Head() != New(cfg).L.Head() {
		t.Fatal("opening replay diverged")
	}
}
