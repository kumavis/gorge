package bot

import (
	"context"
	"strings"

	"github.com/adams-shaun/gorge/bots"
	"github.com/adams-shaun/gorge/bots/botpolicy"
	"github.com/adams-shaun/gorge/bots/heuristic"
	"github.com/adams-shaun/gorge/engine/decision"
	"github.com/adams-shaun/gorge/engine/seat"
	"github.com/adams-shaun/gorge/engine/state"
	"github.com/adams-shaun/gorge/engine/view"
)

const kataraDrawReserve = 4

// drawReservePilot is a controlled experiment on the native bot's optional
// Prodigy draw. It leaves all other action choices to the same native bot.
type drawReservePilot struct {
	*heuristic.Bot
	postcombat, allowLowHand bool
}

func init() {
	bots.Register(bots.Entry{
		Info: bots.Info{
			Name: "katara-draw-reserve", Label: "Katara Draw Reserve",
			Description: "The native bot passes on Prodigy draw activations when the public library count is low.",
			Tier:        bots.Experimental, MaxSeats: 2, Formats: []string{"commander"}, Caretaker: "bot",
		},
		New: func(o bots.Options) (seat.Seat, error) {
			return &drawReservePilot{Bot: Base(o)}, nil
		},
	})
	registerPostcombat("katara-postcombat", "Katara Postcombat", false)
	registerPostcombat("katara-postcombat-low-hand", "Katara Postcombat (Low Hand Exception)", true)
}

func registerPostcombat(name, label string, lowHand bool) {
	bots.Register(bots.Entry{
		Info: bots.Info{Name: name, Label: label, Description: "Defer optional Prodigy draws until after combat and preserve a library reserve.", Tier: bots.Experimental, MaxSeats: 2, Formats: []string{"commander"}, Caretaker: "bot"},
		New: func(o bots.Options) (seat.Seat, error) {
			return &drawReservePilot{Bot: Base(o), postcombat: true, allowLowHand: lowHand}, nil
		},
	})
}

func (p *drawReservePilot) Decide(ctx context.Context, v view.View, d decision.Decision) (decision.Intent, error) {
	return p.DecideBoard(ctx, heuristic.BoardFromView(v), d)
}

func (p *drawReservePilot) DecideBoard(ctx context.Context, b botpolicy.Board, d decision.Decision) (decision.Intent, error) {
	in, err := p.Bot.DecideBoard(ctx, b, d)
	if err != nil {
		return in, err
	}
	deferDraw := p.postcombat && b.Step < state.StepMain2 && !(p.allowLowHand && b.HandSize <= 1)
	return reserveProdigyDraw(b, d, in, deferDraw), nil
}

func reserveProdigyDraw(b botpolicy.Board, d decision.Decision, in decision.Intent, deferDraw bool) decision.Intent {
	if d.Kind != decision.KPriority || len(in.Choices) != 1 || (!deferDraw && int(b.LibrarySize) > kataraDrawReserve+len(b.Stack)) {
		return in
	}
	for _, option := range d.Options {
		if option.Index == in.Choices[0] && option.Kind == "ability" && option.Ability == 0 &&
			strings.HasPrefix(option.Label, "Katara, Bending Prodigy: ") {
			if pass, offered := priorityPass(&d); offered {
				in.Choices = []int{pass}
			}
			break
		}
	}
	return in
}
