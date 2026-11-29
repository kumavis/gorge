package rules

import (
	"testing"

	"github.com/adams-shaun/gorge/engine/decision"
	"github.com/adams-shaun/gorge/engine/events"
	"github.com/adams-shaun/gorge/engine/state"
)

var GorgePilotAuditNewBot func() func(*Engine, *decision.Decision) (decision.Intent, error)
var GorgePilotAuditTryTactic func(*Engine, *decision.Decision) (decision.Intent, error)

func TestAvatarMiniBotPassesKataraHopePostBlockersLethal(t *testing.T) {
	reg := searchTestRegistry(t)
	e, _ := searchEngine(t, reg, "Katara, Water Tribe's Hope")
	katara := searchMoveByName(t, e, "Katara, Water Tribe's Hope", state.ZBattlefield)
	bear := searchMoveByName(t, e, "Grizzly Bears", state.ZBattlefield)
	e.G.Obj(bear).SummonSick = false
	e.emit(events.Event{Kind: events.LifeChange, Player: 1, Amount: 3 - e.G.Players[1].Life})
	driveToStep(t, e, e.G.Turn, 0, state.StepDeclareAttackers)
	d := e.Pending()
	if d.Kind != decision.KAttackers {
		t.Fatalf("expected declare attackers, got %+v", d)
	}
	for _, o := range d.Options {
		if o.Obj == bear {
			submitChoices(t, e, o.Index)
			break
		}
	}
	driveToStep(t, e, e.G.Turn, 0, state.StepDeclareBlockers)
	for i := 0; i < 3; i++ {
		e.emit(events.Event{Kind: events.ManaAdd, Player: 0, Counter: "U", Amount: 1})
	}
	e.pending = nil
	e.priorityRound()
	d = e.Pending()
	if d == nil || d.Player != 0 || d.Kind != decision.KPriority || e.Power(bear) != 2 || e.G.Players[1].Life != 3 {
		t.Fatalf("bad preconditions, d=%+v bear=%d life=%d", d, e.Power(bear), e.G.Players[1].Life)
	}
	ability := abilityOption(t, e, katara, 0)
	pilot := GorgePilotAuditNewBot()
	native, err := pilot(e, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(native.Choices) != 1 || d.Options[native.Choices[0]].Kind != "pass" {
		t.Fatalf("expected current native policy to pass, got %+v", native)
	}
	t.Logf("native priority choice = pass, although actual Katara activation index %d is legal", ability.Index)
	if GorgePilotAuditTryTactic != nil {
		tactical, err := GorgePilotAuditTryTactic(e, d)
		if err != nil {
			t.Fatal(err)
		}
		if len(tactical.Choices) != 1 || tactical.Choices[0] != ability.Index {
			t.Fatalf("expected Avatar Tactical to take the offered lethal, got %+v and options %+v", tactical, d.Options)
		}
		t.Log("Avatar Tactical selects the lethal activation")
	}
	submitChoices(t, e, ability.Index)
	for i := 0; i < 30 && !e.G.Over; i++ {
		d = e.Pending()
		switch d.Kind {
		case decision.KChoose:
			in, err := pilot(e, d)
			if err != nil {
				t.Fatal(err)
			}
			for _, oi := range in.Choices {
				t.Logf("native payment choice = %s amount %d", d.Options[oi].Kind, d.Options[oi].Amount)
			}
			if err := e.Submit(in); err != nil {
				t.Fatal(err)
			}
		case decision.KPriority:
			for _, o := range d.Options {
				if o.Kind == "pass" {
					submitChoices(t, e, o.Index)
					break
				}
			}
		default:
			t.Fatalf("unexpected follow-up: %+v", d)
		}
	}
	if !e.G.Over || e.G.Players[1].Life > 0 {
		t.Fatalf("manual activation with native payment should win this combat; life=%d, over=%v", e.G.Players[1].Life, e.G.Over)
	}
	t.Logf("manually taking only the offered activation, then using native choices for its payment, deals lethal damage (opponent life = %d)", e.G.Players[1].Life)
}

func TestAvatarMiniBotPassesKataraProdigyOpponentEndDraw(t *testing.T) {
	reg := searchTestRegistry(t)
	e, _ := searchEngine(t, reg, "Katara, Bending Prodigy")
	katara := searchMoveByName(t, e, "Katara, Bending Prodigy", state.ZBattlefield)
	driveToStep(t, e, e.G.Turn+1, 1, state.StepEnd)
	d := e.Pending()
	if d == nil || d.Player != 1 || d.Kind != decision.KPriority {
		t.Fatalf("expected first end-step priority for opponent, got %+v", d)
	}
	for _, o := range d.Options {
		if o.Kind == "pass" {
			submitChoices(t, e, o.Index)
			break
		}
	}
	for i := 0; i < 5; i++ {
		e.emit(events.Event{Kind: events.ManaAdd, Player: 0, Counter: "U", Amount: 1})
	}
	e.pending = nil
	e.priorityRound()
	d = e.Pending()
	if d == nil || d.Player != 0 || d.Kind != decision.KPriority || e.G.Obj(katara).Tapped {
		t.Fatalf("bad priority or tapped commander: ask=%+v, tapped=%v", d, e.G.Obj(katara).Tapped)
	}
	ability := abilityOption(t, e, katara, 0)
	pilot := GorgePilotAuditNewBot()
	native, err := pilot(e, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(native.Choices) != 1 || d.Options[native.Choices[0]].Kind != "pass" {
		t.Fatalf("expected current native policy to pass, got %+v", native)
	}
	handBefore := len(e.G.Zone(state.ZHand, 0))
	submitChoices(t, e, ability.Index)
	for i := 0; i < 25 && len(e.G.Zone(state.ZHand, 0)) <= handBefore; i++ {
		d = e.Pending()
		switch d.Kind {
		case decision.KChoose:
			in, err := pilot(e, d)
			if err != nil {
				t.Fatal(err)
			}
			for _, oi := range in.Choices {
				t.Logf("native payment choice = %s amount %d object %d, Katara object %d", d.Options[oi].Kind, d.Options[oi].Amount, d.Options[oi].Obj, katara)
			}
			if err := e.Submit(in); err != nil {
				t.Fatal(err)
			}
		case decision.KPriority:
			for _, o := range d.Options {
				if o.Kind == "pass" {
					submitChoices(t, e, o.Index)
					break
				}
			}
		default:
			t.Fatalf("unexpected follow-up: %+v", d)
		}
	}
	if len(e.G.Zone(state.ZHand, 0)) != handBefore+1 || !e.G.Obj(katara).Tapped {
		t.Fatalf("expected native payment after forced activation to draw one card and tap Katara")
	}
	t.Log("native priority choice = pass, although manually taking only the offered activation then using native payment taps Prodigy and draws one card")
}
