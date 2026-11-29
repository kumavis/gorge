package rules

import (
	"strings"
	"testing"

	"github.com/adams-shaun/gorge/engine/decision"
	"github.com/adams-shaun/gorge/engine/events"
	"github.com/adams-shaun/gorge/engine/state"
)

var AvatarMechanicsNativePilot func() func(*Engine, *decision.Decision) (decision.Intent, error)

func avatarMechanicsEngine(t *testing.T, fixtures ...string) (*Engine, Config) {
	t.Helper()
	return searchEngine(t, searchTestRegistry(t), fixtures...)
}

func avatarMechanicsClearHand(e *Engine, except state.ObjID) {
	for _, id := range append([]state.ObjID(nil), e.G.Zone(state.ZHand, 0)...) {
		if id != except {
			e.emit(events.Event{Kind: events.MoveZone, Obj: id, From: state.ZHand, To: state.ZLibrary})
		}
	}
	e.pending = nil
	e.priorityRound()
}

func avatarMechanicsNativeOption(t *testing.T, e *Engine, kind string, obj state.ObjID) {
	t.Helper()
	d := e.Pending()
	native, err := AvatarMechanicsNativePilot()(e, d)
	if err != nil {
		t.Fatal(err)
	}
	matched := false
	if native.Payment != nil && kind == "cast" {
		for _, action := range d.PaymentActions {
			if action.ID == native.Payment.ActionID && action.Cast.Object == obj {
				t.Logf("native selected %s using a payment plan", action.Label)
				matched = true
			}
		}
	} else if len(native.Choices) == 1 {
		for _, o := range d.Options {
			if o.Index == native.Choices[0] {
				t.Logf("native selected %s (%s)", o.Kind, o.Label)
				matched = o.Kind == kind && o.Obj == obj
			}
		}
	}
	if !matched {
		t.Fatalf("native did not choose %s for object %d, got %+v", kind, obj, native)
	}
	if err := e.Submit(native); err != nil {
		t.Fatal(err)
	}
}

func TestAvatarMechanicsLeavesFromTheVine(t *testing.T) {
	e, cfg := avatarMechanicsEngine(t, "Leaves from the Vine")
	bear := searchMoveByName(t, e, "Grizzly Bears", state.ZBattlefield)
	saga := searchMoveByName(t, e, "Leaves from the Vine", state.ZHand)
	avatarMechanicsClearHand(e, saga)
	addMana(t, e, 0, "GC")
	libBefore := len(e.G.Zone(state.ZLibrary, 0))
	avatarMechanicsNativeOption(t, e, "cast", saga)
	passUntilStackEmpty(t, e, 20)
	if lib := len(e.G.Zone(state.ZLibrary, 0)); lib != libBefore-3 {
		t.Fatalf("chapter I library count = %d, want %d", lib, libBefore-3)
	}
	if n := countTokensNamedOnSeat(t, e, 0, "Food Token"); n != 1 {
		t.Fatalf("chapter I Food tokens = %d, want 1", n)
	}
	turn := e.G.Turn
	driveToStepAll(t, e, turn+2, 0, state.StepMain1)
	d := e.Pending()
	if d == nil || d.Kind != decision.KTarget {
		t.Fatalf("chapter II did not offer a target decision: %+v", d)
	}
	answer, err := AvatarMechanicsNativePilot()(e, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(answer.Choices) != 1 || d.Options[answer.Choices[0]].Obj != bear {
		t.Fatalf("chapter II native did not choose the lone friendly creature: %+v", answer)
	}
	if err := e.Submit(answer); err != nil {
		t.Fatal(err)
	}
	passUntilStackEmpty(t, e, 20)
	if got := e.Power(bear); got != 3 {
		t.Fatalf("chapter II Bear power = %d, want 3", got)
	}
	searchMoveByName(t, e, "Grizzly Bears", state.ZGraveyard)
	driveToStepAll(t, e, turn+4, 0, state.StepMain1)
	libBefore = len(e.G.Zone(state.ZLibrary, 0))
	passUntilStackEmpty(t, e, 20)
	if lib := len(e.G.Zone(state.ZLibrary, 0)); lib != libBefore-1 {
		t.Fatalf("chapter III library count = %d, want %d", lib, libBefore-1)
	}
	if zone := e.G.Obj(saga).Zone; zone != state.ZGraveyard {
		t.Fatalf("Saga zone after chapter III = %s, want graveyard", zone)
	}
	replayCheck(t, e, cfg)
}

func TestAvatarMechanicsObsessivePursuitClue(t *testing.T) {
	e, cfg := avatarMechanicsEngine(t, "Obsessive Pursuit")
	chase := searchMoveByName(t, e, "Obsessive Pursuit", state.ZHand)
	avatarMechanicsClearHand(e, chase)
	addMana(t, e, 0, "BC")
	life := e.G.Players[0].Life
	castFirstOf(t, e, chase)
	passUntilStackEmpty(t, e, 20)
	clues := investigateClueIDs(t, e, 0)
	if len(clues) != 1 || e.G.Players[0].Life != life-1 {
		t.Fatalf("Obsessive Pursuit ETB should cause one life loss and create one Clue, got life=%d, Clues=%d", e.G.Players[0].Life, len(clues))
	}

	hand := len(e.G.Zone(state.ZHand, 0))
	addMana(t, e, 0, "CC")
	activation := abilityOption(t, e, clues[0], 0)
	avatarMechanicsNativeOption(t, e, activation.Kind, clues[0])
	investigateDrain(t, e)
	if n, live := len(e.G.Zone(state.ZHand, 0)), investigateClueIDs(t, e, 0); n != hand+1 || len(live) != 0 {
		t.Fatalf("Clue activation should sacrifice the Clue and draw a card, got hand=%d, Clues=%v", n, live)
	}

	driveToStepAll(t, e, e.G.Turn+2, 0, state.StepUpkeep)
	passUntilStackEmpty(t, e, 20)
	if n := len(investigateClueIDs(t, e, 0)); n != 1 || e.G.Players[0].Life != life-2 {
		t.Fatalf("upkeep trigger should give another Clue and lose another life, got life=%d, Clues=%d", e.G.Players[0].Life, n)
	}
	replayCheck(t, e, cfg)
}

func TestAvatarMechanicsShrineCrossTrigger(t *testing.T) {
	t.Run("native cast", func(t *testing.T) { avatarMechanicsShrines(t, true) })
	t.Run("scripted cast", func(t *testing.T) { avatarMechanicsShrines(t, false) })
}

func avatarMechanicsShrines(t *testing.T, native bool) {
	t.Helper()
	e, cfg := avatarMechanicsEngine(t, "The Spirit Oasis", "Southern Air Temple")
	bear := searchMoveByName(t, e, "Grizzly Bears", state.ZBattlefield)
	oasis := searchMoveByName(t, e, "The Spirit Oasis", state.ZHand)
	addMana(t, e, 0, "UCC")
	library := len(e.G.Zone(state.ZLibrary, 0))
	castFirstOf(t, e, oasis)
	passUntilStackEmpty(t, e, 20)
	if n := len(e.G.Zone(state.ZLibrary, 0)); n != library-1 {
		t.Fatalf("first Shrine should count itself and draw a card, library=%d want %d", n, library-1)
	}

	temple := searchMoveByName(t, e, "Southern Air Temple", state.ZHand)
	avatarMechanicsClearHand(e, temple)
	addMana(t, e, 0, "WCCC")
	library = len(e.G.Zone(state.ZLibrary, 0))
	if native {
		avatarMechanicsNativeOption(t, e, "cast", temple)
	} else {
		castFirstOf(t, e, temple)
	}
	// The two simultaneous triggers ask for an order before any of them
	// are on the stack. A stack-depth-only drain would stop too early.
	passUntilStackEmpty(t, e, 30)
	d := e.Pending()
	if d == nil || d.Kind != decision.KTriggerOrder || len(d.Options) != 2 {
		t.Fatalf("both Shrine triggers should be waiting to be ordered, got %+v", d)
	}
	t.Logf("Temple and Oasis triggered together: %q, %q", d.Options[0].Label, d.Options[1].Label)
	submitChoices(t, e, d.Options[0].Index, d.Options[1].Index)
	passUntilStackEmpty(t, e, 30)
	if power := e.Power(bear); power != 4 {
		t.Fatalf("Temple should count two Shrines and give the Bear two counters, power=%d counters=%+v", power, e.G.Obj(bear).Counters)
	}
	if n := len(e.G.Zone(state.ZLibrary, 0)); n != library-1 {
		t.Fatalf("Oasis should draw a card when the Temple enters, library=%d want %d", n, library-1)
	}
	replayCheck(t, e, cfg)
}

func TestAvatarMechanicsRokuTransformation(t *testing.T) {
	e, cfg := avatarMechanicsEngine(t, "The Legend of Roku")
	saga := searchMoveByName(t, e, "The Legend of Roku", state.ZHand)
	addMana(t, e, 0, "RRCC")
	initialExileCount := len(e.G.Zone(state.ZExile, 0))
	castFirstOf(t, e, saga)
	passUntilStackEmpty(t, e, 20)
	if n := len(e.G.Zone(state.ZExile, 0)); n != initialExileCount+3 {
		t.Fatalf("chapter I exile count = %d, want %d", n, initialExileCount+3)
	}
	start := e.G.Turn
	driveToStepAll(t, e, start+2, 0, state.StepMain1)
	if d := passUntilNonPriority(t, e, 20); d == nil || d.Kind != decision.KChoose {
		t.Fatalf("chapter II should ask for a mana color, got %+v", d)
	}
	submitChoices(t, e, 0)
	passUntilStackEmpty(t, e, 20)

	driveToStepAll(t, e, start+4, 0, state.StepMain1)
	passUntilStackEmpty(t, e, 30)
	if o := e.G.Obj(saga); o.Zone != state.ZBattlefield || o.Face().Name != "Avatar Roku" {
		t.Fatalf("chapter III should return the Saga transformed, got zone=%s face=%s", o.Zone, o.Face().Name)
	}
	replayCheck(t, e, cfg)
}

func TestAvatarMechanicsRockalancheFlashback(t *testing.T) {
	e, cfg := avatarMechanicsEngine(t, "Rockalanche")
	spell := searchMoveByName(t, e, "Rockalanche", state.ZGraveyard)
	forest := searchMoveByName(t, e, "Forest", state.ZBattlefield)
	avatarMechanicsClearHand(e, 0)
	addMana(t, e, 0, "GCCCCC")
	avatarMechanicsNativeOption(t, e, "cast", spell)
	d := e.Pending()
	if d == nil || d.Kind != decision.KTarget {
		t.Fatalf("flashback must offer a land target, got %+v", d)
	}
	if o := d.Options[0]; o.Obj != forest || len(d.Options) != 1 {
		t.Fatalf("expected the lone Forest as target, got %+v", d.Options)
	}
	submitChoices(t, e, d.Options[0].Index)
	passUntilStackEmpty(t, e, 30)
	if o := e.G.Obj(spell); o.Zone != state.ZExile {
		t.Fatalf("flashback spell should be exiled, got %s", o.Zone)
	}
	if o := e.G.Obj(forest); o.Counter("P1P1") != 1 || e.Power(forest) != 1 {
		t.Fatalf("expected Forest with one earthbend counter, got %+v", o.Counters)
	}
	replayCheck(t, e, cfg)
}

func TestAvatarMechanicsKickedJourneySearch(t *testing.T) {
	e, cfg := avatarMechanicsEngine(t, "Aang's Journey", "The Spirit Oasis")
	spell := searchMoveByName(t, e, "Aang's Journey", state.ZHand)
	shrine := searchMoveByName(t, e, "The Spirit Oasis", state.ZLibrary)
	avatarMechanicsClearHand(e, spell)
	addMana(t, e, 0, "CCCC")
	life := e.G.Players[0].Life
	d := e.Pending()
	var kicked bool
	for _, o := range castOptions(t, e) {
		if o.Obj == spell && strings.HasPrefix(o.Mode, "kicked") {
			submitChoices(t, e, o.Index)
			kicked = true
			break
		}
	}
	if !kicked {
		t.Fatalf("no kicker option in %+v", d)
	}
	for i := 0; i < 30 && (len(e.G.Stack) > 0 || e.G.Obj(spell).Zone == state.ZStack); i++ {
		d = e.Pending()
		if d.Kind == decision.KPriority {
			passPriorityOnce(t, e)
			continue
		}
		var choices []int
		var basicSelected, shrineSelected bool
		for _, o := range d.Options {
			card := e.G.Obj(o.Obj)
			if card == nil {
				continue
			}
			if o.Obj == shrine && !shrineSelected {
				choices = append(choices, o.Index)
				shrineSelected = true
			} else if (card.Face().Name == "Forest" || card.Face().Name == "Mountain") && !basicSelected {
				choices = append(choices, o.Index)
				basicSelected = true
			}
		}
		if len(choices) == 0 {
			t.Fatalf("kicked search offered no basic land or Shrine: %+v", d)
		}
		submitChoices(t, e, choices...)
	}
	hand := e.G.Zone(state.ZHand, 0)
	basics := 0
	for _, id := range hand {
		name := e.G.Obj(id).Face().Name
		if name == "Forest" || name == "Mountain" {
			basics++
		}
	}
	if len(hand) != 2 || basics != 1 || e.G.Obj(shrine).Zone != state.ZHand || e.G.Players[0].Life != life+2 {
		t.Fatalf("expected one basic land, one Shrine and two life, got hand=%v, basics=%d, shrine=%s, life=%d",
			hand, basics, e.G.Obj(shrine).Zone, e.G.Players[0].Life)
	}
	replayCheck(t, e, cfg)
}
