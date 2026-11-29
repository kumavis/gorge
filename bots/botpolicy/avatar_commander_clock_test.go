package botpolicy

import (
	"testing"

	"github.com/adams-shaun/gorge/engine/decision"
	"github.com/adams-shaun/gorge/engine/state"
)

func TestAvatarMiniCombatPolicyIgnoresCommanderClock(t *testing.T) {
	t.Run("attack", func(t *testing.T) {
		b := boardOf(atk(1, 4, 4), def(1, 1, 1, "Deathtouch"))
		b.Life.Set(0, 20)
		b.Life.Set(1, 20)
		b.Commanders = TableOf(map[state.ObjID]Commander{101: zoneCmd(1, map[state.PlayerID]int32{1: 18})})
		d := &decision.Decision{Seq: 1, Player: 0, Kind: decision.KAttackers, Min: 0, Max: 1,
			Options: []decision.Option{{Kind: "attacker", Index: 0, Obj: 101, Player: 1}}}

		for _, simulate := range []bool{false, true} {
			choose := func(b Board) []int {
				if simulate {
					return AttackSimDecide(b, d, rng(1), DefaultAttackSimParams()).Choices
				}
				return Decide(b, d, rng(1)).Choices
			}
			b.CommanderDamageLossDisabled = false
			if got := choose(b); len(got) != 1 || got[0] != 0 {
				t.Errorf("ordinary Commander, simulate=%t: got %v, want commander attack", simulate, got)
			}
			b.CommanderDamageLossDisabled = true
			if got := choose(b); len(got) != 0 {
				t.Errorf("Mini Commander, simulate=%t: got %v, want no attack into deathtouch", simulate, got)
			}
		}
	})

	t.Run("block and rollouts", func(t *testing.T) {
		b := boardOf(atk(1, 1, 1), def(1, 3, 3))
		b.Life.Set(0, 20)
		b.Life.Set(1, 20)
		b.Commanders = TableOf(map[state.ObjID]Commander{201: zoneCmd(0, map[state.PlayerID]int32{0: 18})})
		d := &decision.Decision{Seq: 1, Player: 0, Kind: decision.KBlockers, Min: 0, Max: 1,
			Options: []decision.Option{{Kind: "block", Index: 0, Obj: 101, Attacker: 201}}}

		for _, disabled := range []bool{false, true} {
			b.CommanderDamageLossDisabled = disabled
			world := newSimWorld(b, 0, 1).board(b)
			for _, board := range []Board{b, world} {
				got := Decide(board, d, rng(1)).Choices
				if (len(got) == 0) != disabled {
					t.Errorf("commander damage loss disabled=%t: block choices = %v", disabled, got)
				}
			}
		}
		b.Life.Set(0, 3)
		if got := Decide(b, d, rng(1)).Choices; len(got) != 1 {
			t.Errorf("Mini Commander still requires the life-saving block, got %v", got)
		}
	})
}
