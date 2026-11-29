package bot

import (
	"context"
	"strings"

	"github.com/adams-shaun/gorge/bots"
	"github.com/adams-shaun/gorge/bots/botpolicy"
	"github.com/adams-shaun/gorge/bots/heuristic"
	"github.com/adams-shaun/gorge/engine/decision"
	"github.com/adams-shaun/gorge/engine/rules"
	"github.com/adams-shaun/gorge/engine/seat"
	"github.com/adams-shaun/gorge/engine/state"
)

const hopeActivationLabel = "Katara, Water Tribe's Hope: Creatures you control have base power and toughness X/X"

func init() {
	bots.Register(bots.Entry{
		Info: bots.Info{
			Name: "avatar-tactical", Label: "Avatar Tactical",
			Description: "Production bot with a bounded post-blockers lethal check for Katara, Water Tribe's Hope.",
			Tier:        bots.Experimental, Env: true, MaxSeats: 2, Formats: []string{"commander"}, Caretaker: "bot",
		},
		New: func(o bots.Options) (seat.Seat, error) {
			base, err := newBot(o)
			if err != nil {
				return nil, err
			}
			return &avatarTactical{base.(avatarBase)}, nil
		},
	})
}

type avatarBase interface {
	seat.PaymentPlanConsumer
	heuristic.BoardSeat
}

type avatarTactical struct{ avatarBase }

func (s *avatarTactical) WantsTargetHints() bool {
	consumer, ok := s.avatarBase.(seat.TargetHintConsumer)
	return ok && consumer.WantsTargetHints()
}

func (s *avatarTactical) WantsEnv(d *decision.Decision) bool {
	_, ok := hopeActivation(d)
	return ok
}

func (s *avatarTactical) DecideEnv(ctx context.Context, env bots.Env, d decision.Decision) (decision.Intent, error) {
	if option, win := s.lethalHopeActivation(ctx, env.Search.Engine, &d); win {
		return decision.Intent{Seq: d.Seq, Player: d.Player, Choices: []int{option.Index}}, nil
	}
	return s.DecideBoard(ctx, env.Board, d)
}

func (s *avatarTactical) lethalHopeActivation(ctx context.Context, root *rules.Engine, d *decision.Decision) (decision.Option, bool) {
	option, offered := hopeActivation(d)
	if !offered || root == nil {
		return decision.Option{}, false
	}
	g := root.Game()
	if len(g.Players) != 2 || g.Active != d.Player || g.Step != state.StepDeclareBlockers || len(g.Stack) != 0 {
		return decision.Option{}, false
	}
	rootDecision := root.Pending()
	rootOption, rootOffers := hopeActivation(rootDecision)
	if !rootOffers || rootOption.Obj != option.Obj {
		return decision.Option{}, false
	}
	pass, canPass := priorityPass(rootDecision)
	win := canPass && !s.combatWins(ctx, root.CloneHypothetical(1), d.Player, pass) &&
		s.combatWins(ctx, root.CloneHypothetical(1), d.Player, rootOption.Index)
	return option, win
}

func hopeActivation(d *decision.Decision) (decision.Option, bool) {
	if d != nil && d.Kind == decision.KPriority {
		for _, o := range d.Options {
			if o.Kind == "ability" && o.Ability == 0 && strings.HasPrefix(o.Label, hopeActivationLabel) {
				return o, true
			}
		}
	}
	return decision.Option{}, false
}

func priorityPass(d *decision.Decision) (int, bool) {
	for _, o := range d.Options {
		if o.Kind == "pass" {
			return o.Index, true
		}
	}
	return 0, false
}

// combatWins assumes both seats pass priority after the initial choice. The
// rules engine supplies legal Waterbend options and resolves combat damage.
func (s *avatarTactical) combatWins(ctx context.Context, e *rules.Engine, actor state.PlayerID, first int) bool {
	d := e.Pending()
	if d == nil || d.Player != actor || e.SubmitHypothetical(decision.Intent{Seq: d.Seq, Player: actor, Choices: []int{first}}) != nil {
		return false
	}
	for i := 0; i < 20 && ctx.Err() == nil; i++ {
		g := e.Game()
		if g.Over {
			return !g.Draw && g.Winner == actor
		}
		if g.Step < state.StepDeclareBlockers || g.Step > state.StepCombatDamage {
			return false
		}
		d = e.Pending()
		if d == nil {
			return false
		}
		var in decision.Intent
		switch d.Kind {
		case decision.KPriority:
			pass, ok := priorityPass(d)
			if !ok {
				return false
			}
			in = decision.Intent{Seq: d.Seq, Player: d.Player, Choices: []int{pass}}
		case decision.KChoose:
			if d.Player != actor || len(d.Options) == 0 || (d.Options[0].Kind != "waterbend_generic" && d.Options[0].Kind != "x") {
				return false
			}
			board := botpolicy.BoardFromGame(g, e, actor)
			var err error
			in, err = s.DecideBoard(ctx, board, *d)
			if err != nil {
				return false
			}
		default:
			return false
		}
		if e.SubmitHypothetical(in) != nil {
			return false
		}
	}
	return false
}
