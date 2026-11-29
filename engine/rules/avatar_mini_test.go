package rules

import (
	"testing"

	"github.com/adams-shaun/gorge/engine/decision"
	"github.com/adams-shaun/gorge/engine/state"
)

func TestAvatarMiniOpeningContract(t *testing.T) {
	_, cfg := commanderGame(t, commanderDamageSeed, FormatCommander, 20, [][]string{{cmdCreature(2)}, {cmdCreature(2)}})
	first := 1
	cfg.StartChooser = &first
	cfg.Mulligans = 7
	cfg.DisableCommanderDamageLoss = true
	e := New(cfg)
	if got := int(e.G.StartingPlayer); got != first {
		t.Fatalf("starting player = %d, want %d", got, first)
	}
	for p := range cfg.Names {
		seat := state.PlayerID(p)
		if e.G.Players[p].Life != 20 || len(e.G.Zone(state.ZCommand, seat)) != 1 || len(e.G.Zone(state.ZLibrary, seat)) != 32 || len(e.G.Zone(state.ZHand, seat)) != 7 {
			t.Fatalf("seat %d does not have 20 life, one commander, 32 cards in library and seven in hand", p)
		}
	}

	mulliganed := false
	playPregame(t, e, func(d *decision.Decision) decision.Intent {
		if d.Player == 1 && !mulliganed {
			for _, option := range d.Options {
				if option.Kind == "mulligan" {
					mulliganed = true
					return decision.Intent{Seq: d.Seq, Player: d.Player, Choices: []int{option.Index}}
				}
			}
		}
		return keepEverywhere(d)
	})
	if !mulliganed {
		t.Fatal("seat one was never offered a mulligan")
	}
	driveToStep(t, e, 1, 1, state.StepMain1)
	if got := len(e.G.Zone(state.ZHand, 1)); got != 6 {
		t.Fatalf("first seat has %d cards after paid mulligan and no first draw, want 6", got)
	}
	driveToStep(t, e, 2, 0, state.StepMain1)
	if got := len(e.G.Zone(state.ZHand, 0)); got != 8 {
		t.Fatalf("second seat has %d cards after its first draw, want 8", got)
	}
}

func TestAvatarMiniCommanderDamageDoesNotLose(t *testing.T) {
	// Extra starting life isolates the commander damage threshold from the
	// independent rule that a player loses at zero life.
	_, cfg := commanderGame(t, commanderDamageSeed, FormatCommander, 40, [][]string{{cmdCreature(21)}, {}})
	cfg.DisableCommanderDamageLoss = true
	e := New(cfg).Clone()
	cmd := fieldCommander(t, e, 0, 0)
	swing(t, e, cmd)
	defender := e.G.Players[1]
	if e.G.Over || defender.Lost || defender.Life != 19 || defender.CmdDamage[0] != 21 {
		t.Fatalf("defender: lost=%t, life=%d, commander damage=%v", defender.Lost, defender.Life, defender.CmdDamage)
	}
}
