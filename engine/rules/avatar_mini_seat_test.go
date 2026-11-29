package rules_test

import (
	"context"

	"github.com/adams-shaun/gorge/bots"
	_ "github.com/adams-shaun/gorge/bots/bot"
	"github.com/adams-shaun/gorge/bots/botpolicy"
	"github.com/adams-shaun/gorge/bots/searchseat"
	"github.com/adams-shaun/gorge/engine/decision"
	"github.com/adams-shaun/gorge/engine/rules"
	"github.com/adams-shaun/gorge/engine/seat"
)

func init() {
	rules.GorgePilotAuditTryTactic = func(e *rules.Engine, d *decision.Decision) (decision.Intent, error) {
		pilot, err := bots.New("avatar-tactical", bots.Options{Seed: 1, AutoPayMana: true})
		if err != nil {
			return decision.Intent{}, err
		}
		tactical := pilot.(bots.EnvSeat)
		if !tactical.WantsEnv(d) {
			panic("registered tactic did not request a searchable environment")
		}
		return tactical.DecideEnv(context.Background(), bots.Env{
			Board:  botpolicy.BoardFromGame(e.Game(), e, d.Player),
			Search: searchseat.Env{Engine: e.CloneHypothetical(2)},
		}, *d)
	}

	rules.GorgePilotAuditNewBot = func() func(*rules.Engine, *decision.Decision) (decision.Intent, error) {
		pilot, err := bots.New("bot", bots.Options{Seed: 1, AutoPayMana: true})
		if err != nil {
			panic(err)
		}
		native := pilot.(interface {
			DecideBoard(context.Context, botpolicy.Board, decision.Decision) (decision.Intent, error)
		})
		return func(e *rules.Engine, d *decision.Decision) (decision.Intent, error) {
			if consumer, ok := pilot.(seat.PaymentPlanConsumer); ok && consumer.WantsPaymentActions() {
				e.EnsurePaymentActions()
			}
			b := botpolicy.BoardFromGame(e.Game(), e, d.Player)
			return native.DecideBoard(context.Background(), b, *d)
		}
	}
}
