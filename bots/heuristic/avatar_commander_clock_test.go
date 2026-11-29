package heuristic

import (
	"encoding/json"
	"testing"

	"github.com/adams-shaun/gorge/bots/botpolicy"
	"github.com/adams-shaun/gorge/engine/rules"
	"github.com/adams-shaun/gorge/engine/view"
)

func TestAvatarMiniCommanderDamageRuleReachesBothBoardAdapters(t *testing.T) {
	names, decks := commanderSampleDecks(t)
	cfg := rules.Config{Seed: 0, Names: names, Decks: decks, Commanders: [][]int{{17}, {17}},
		StartingLife: 20, Format: rules.FormatCommander}
	board := botpolicy.NewBoard(2)
	for _, disabled := range []bool{true, false} {
		cfg.DisableCommanderDamageLoss = disabled
		e := rules.New(cfg)
		projected := view.Project(e.G, e, 0, nil)
		wire, err := json.Marshal(projected)
		if err != nil {
			t.Fatal(err)
		}
		var decoded view.View
		if err := json.Unmarshal(wire, &decoded); err != nil {
			t.Fatal(err)
		}
		fromGame := botpolicy.BoardFromGameInto(e.G, e, 0, &board)
		fromView := BoardFromView(decoded)
		if fromGame.CommanderDamageLossDisabled != disabled || fromView.CommanderDamageLossDisabled != disabled {
			t.Fatalf("flag disabled=%t: game board=%t, view board=%t", disabled, fromGame.CommanderDamageLossDisabled, fromView.CommanderDamageLossDisabled)
		}
		if fromGame.Commanders.Len() != 2 || fromView.Commanders.Len() != 2 {
			t.Fatal("the rule changed commander roster accounting")
		}
	}
}
