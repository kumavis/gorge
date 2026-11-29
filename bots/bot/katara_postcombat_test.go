package bot

import (
	"testing"

	"github.com/adams-shaun/gorge/bots/botpolicy"
	"github.com/adams-shaun/gorge/engine/decision"
)

func TestKataraPostcombatLegalIntents(t *testing.T) {
	prodigy := decision.Option{Index: 7, Kind: "ability", Label: "Katara, Bending Prodigy: Waterbend"}
	pass := decision.Option{Index: 13, Kind: "pass"}
	unrelated := decision.Option{Index: 3, Kind: "ability", Label: "Clue: Draw a card"}
	for _, tc := range []struct {
		name         string
		library      int32
		deferDraw    bool
		stack        int
		options      []decision.Option
		chosen, want int
	}{
		{"defer native draw", 10, true, 0, []decision.Option{prodigy, pass}, 7, 13},
		{"allow native draw after combat", 10, false, 0, []decision.Option{prodigy, pass}, 7, 7},
		{"still reserve enough library for pending effects", 5, false, 1, []decision.Option{prodigy, pass}, 7, 13},
		{"preserve different ability", 10, true, 0, []decision.Option{prodigy, unrelated, pass}, 3, 3},
		{"never invent pass", 10, true, 0, []decision.Option{prodigy}, 7, 7},
		{"never force activation", 10, false, 0, []decision.Option{prodigy, pass}, 13, 13},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := botpolicy.Board{LibrarySize: tc.library, Stack: make([]botpolicy.StackEntry, tc.stack)}
			d := decision.Decision{Kind: decision.KPriority, Options: tc.options}
			in := decision.Intent{Seq: 19, Player: 1, Choices: []int{tc.chosen}}
			got := reserveProdigyDraw(b, d, in, tc.deferDraw)
			if got.Seq != in.Seq || got.Player != in.Player || len(got.Choices) != 1 || got.Choices[0] != tc.want {
				t.Fatalf("got %+v, want option %d for original decision", got, tc.want)
			}
		})
	}
}
