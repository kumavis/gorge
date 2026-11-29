package rules_test

import (
	"context"

	"github.com/adams-shaun/gorge/bots"
	_ "github.com/adams-shaun/gorge/bots/bot"
	"github.com/adams-shaun/gorge/bots/botpolicy"
	"github.com/adams-shaun/gorge/engine/decision"
	"github.com/adams-shaun/gorge/engine/rules"
	"github.com/adams-shaun/gorge/engine/seat"
)

func init() {
	rules.AvatarMechanicsNativePilot = func() func(*rules.Engine, *decision.Decision) (decision.Intent, error) {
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
			board := botpolicy.BoardFromGame(e.Game(), e, d.Player)
			return native.DecideBoard(context.Background(), board, *d)
		}
	}
}
