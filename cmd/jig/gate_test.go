package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/develdeco/jig/internal/fixture"
	"github.com/develdeco/jig/internal/journal"
	"github.com/develdeco/jig/internal/store"
	"github.com/develdeco/jig/internal/verifydeliver"
)

// TestPrintGateReportShowsFindingsWithFileLineAndRationale pins the rule
// that findings are always shown sorted by risk, high first, each
// with its rationale: the gate report's own findings table and its
// needs_a_human table must carry file:line and risk_rationale, not just
// title - the triage prompt and notes/fixes tables are covered by
// triage_test.go.
func TestPrintGateReportShowsFindingsWithFileLineAndRationale(t *testing.T) {
	t.Parallel()
	fx := newFixture(t, fixture.Opts{})
	st, err := store.Open(fx.StoreDir)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}

	report := verifydeliver.GateReport{
		Round:   1,
		Verdict: "fix-slices",
		Scope:   "full",
		Findings: []verifydeliver.Finding{
			{ID: "r1-f1", File: "alpha/alpha.go", Line: 5, Title: "FIX-TITLE", Status: verifydeliver.StatusOpen, Risk: "high", RiskRationale: "FIX-RATIONALE"},
		},
		NeedsHuman: []verifydeliver.Finding{
			{ID: "r1-f2", File: "beta/beta.go", Line: 4, Title: "ASK-TITLE", Status: verifydeliver.StatusAsked, Risk: "medium", RiskRationale: "ASK-RATIONALE"},
		},
	}

	var out bytes.Buffer
	printGateReport(&out, st, fx.Ticket, report)
	text := out.String()

	for _, want := range []string{"alpha/alpha.go:5", "FIX-RATIONALE", "beta/beta.go:4", "ASK-RATIONALE"} {
		if !strings.Contains(text, want) {
			t.Fatalf("gate report missing %q:\n%s", want, text)
		}
	}
}

// TestPrintGateReportNamesTheBudgetOnlyWhenItParkedSomething pins "The
// gate's own report, for a round that parked findings, says the budget
// is reached and how many findings were parked" - and that a round with
// nothing parked (BudgetParked 0, the ordinary case) never prints the
// row at all, even if the budget happens to be reached for other reasons.
func TestPrintGateReportNamesTheBudgetOnlyWhenItParkedSomething(t *testing.T) {
	t.Parallel()
	fx := newFixture(t, fixture.Opts{})
	st, err := store.Open(fx.StoreDir)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}

	parked := verifydeliver.GateReport{
		Round: 2, Verdict: "fix-slices", Scope: "full",
		BudgetParked: 2, BudgetUsed: 3, BudgetLimit: 3,
	}
	var out bytes.Buffer
	printGateReport(&out, st, fx.Ticket, parked)
	if !strings.Contains(out.String(), `fix_budget: "reached (3 of 3): 2 finding(s) parked"`) {
		t.Fatalf("gate report missing the budget row:\n%s", out.String())
	}

	none := verifydeliver.GateReport{Round: 1, Verdict: "fix-slices", Scope: "full"}
	var out2 bytes.Buffer
	printGateReport(&out2, st, fx.Ticket, none)
	if strings.Contains(out2.String(), "fix_budget") {
		t.Fatalf("gate report named the budget with nothing parked:\n%s", out2.String())
	}
}

// TestPrintGateReportShowsIntentRowWithFailOpenNote pins the printed
// "intent" row's own shape: source alone when there is no note (a
// resolved intent, or "none" with nothing attempted), and
// "source (note)" when inference was attempted and failed open - which is
// how a summarizer dispatch that left the gate lease dirty surfaces, as
// exactly this row rather than a round failure.
func TestPrintGateReportShowsIntentRowWithFailOpenNote(t *testing.T) {
	t.Parallel()
	fx := newFixture(t, fixture.Opts{})
	st, err := store.Open(fx.StoreDir)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}

	report := verifydeliver.GateReport{
		Round:      1,
		Verdict:    "clean",
		Intent:     verifydeliver.Intent{Source: verifydeliver.IntentSourceNone},
		IntentNote: "the intent summarizer changed the gate lease",
	}

	var out bytes.Buffer
	printGateReport(&out, st, fx.Ticket, report)
	text := out.String()

	if !strings.Contains(text, "intent: none (the intent summarizer changed the gate lease)") {
		t.Fatalf("gate report missing the intent row with its fail-open note:\n%s", text)
	}
}

// TestGateReportHintNamesDecidingAsksNotFixSlices pins the rule that a
// round leaving any ask undecided always names a human decision, recorded
// with `jig triage`, as the way forward, never "work the fix-slice round" -
// true even when the round built no fix slices at all (every routed finding
// was an undecided ask).
func TestGateReportHintNamesDecidingAsksNotFixSlices(t *testing.T) {
	t.Parallel()
	fx := newFixture(t, fixture.Opts{})
	st, err := store.Open(fx.StoreDir)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}

	report := verifydeliver.GateReport{
		Round:   1,
		Verdict: "fix-slices",
		Scope:   "full",
		NeedsHuman: []verifydeliver.Finding{
			{ID: "r1-f1", File: "beta/beta.go", Line: 4, Title: "ASK-TITLE", Status: verifydeliver.StatusAsked, Risk: "medium", RiskRationale: "ASK-RATIONALE"},
		},
	}

	hint := strings.Join(gateReportHint(st, fx.Ticket, report), "\n")
	if strings.Contains(hint, "fix-slice round") {
		t.Fatalf("hint = %q, must not point at fix-slice work when only an ask is undecided", hint)
	}
	if !strings.Contains(hint, "jig triage "+fx.Ticket) || !strings.Contains(hint, "jig gate "+fx.Ticket) || !strings.Contains(hint, "Decide the listed asks") {
		t.Fatalf("hint = %q, want it to point at `jig triage` to decide the listed asks and `jig gate` to apply them", hint)
	}
}

// TestGateReportHintNamesTheOrderWhenFixSlicesAreQueuedToo pins the rule
// that when the same round both queues fix slices (which checkFrontier
// refuses the next `jig gate` until green) and leaves an ask undecided, the
// hint names the order: work the fix slices first, then decide the asks and
// gate. The printed `jig gate <ticket>` command alone cannot work in this
// state, since checkFrontier would refuse it.
func TestGateReportHintNamesTheOrderWhenFixSlicesAreQueuedToo(t *testing.T) {
	t.Parallel()
	fx := newFixture(t, fixture.Opts{})
	st, err := store.Open(fx.StoreDir)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	// The round is on record, so the ticket's work has begun and its phase is
	// the build, not the brief the fixture never approves.
	if err := journal.Append(st, fx.Ticket, journal.Line{Event: journal.EventGateRound, Attempt: 1}); err != nil {
		t.Fatalf("journal.Append: %v", err)
	}

	report := verifydeliver.GateReport{
		Round:   1,
		Verdict: "fix-slices",
		Scope:   "full",
		NeedsHuman: []verifydeliver.Finding{
			{ID: "r1-f1", File: "beta/beta.go", Line: 4, Title: "ASK-TITLE", Status: verifydeliver.StatusAsked, Risk: "medium", RiskRationale: "ASK-RATIONALE"},
		},
		FixSlices: []string{"fix-1-alpha"},
	}

	lines := gateReportHint(st, fx.Ticket, report)
	joined := strings.Join(lines, "\n")
	if len(lines) < 2 {
		t.Fatalf("hint = %v, want several lines naming the order", lines)
	}
	nextIdx := strings.Index(joined, "jig next "+fx.Ticket)
	gateIdx := strings.Index(joined, "jig gate "+fx.Ticket)
	if nextIdx < 0 || gateIdx < 0 || nextIdx > gateIdx {
		t.Fatalf("hint = %q, want `jig next` named before `jig gate`", joined)
	}
}

// TestGateReportHintReadsTheFrontierNotTheFixSliceCount pins that the hint
// decides from the same frontier state checkFrontier applies, not from a
// proxy for it. A round queuing fix slices is only one way for the frontier
// to be short of green: `jig gate --early` reviews an unfinished frontier
// and can leave an ask undecided having queued nothing at all, which a
// fix-slice count reads as green while the check does not. A hint naming
// the bare `jig gate <ticket>` there would be refused with GATE_NOT_GREEN
// the moment anyone ran it, so the hint must name the frontier's own next
// step.
func TestGateReportHintReadsTheFrontierNotTheFixSliceCount(t *testing.T) {
	t.Parallel()
	report := verifydeliver.GateReport{
		Round:   1,
		Verdict: "fix-slices",
		Scope:   "full",
		NeedsHuman: []verifydeliver.Finding{
			{ID: "r1-f1", File: "beta/beta.go", Line: 4, Title: "ASK-TITLE", Status: verifydeliver.StatusAsked, Risk: "medium", RiskRationale: "ASK-RATIONALE"},
		},
		// No fix slices this round: the only thing holding the frontier
		// back is the unfinished slice below.
	}

	t.Run("frontier short of green names the order", func(t *testing.T) {
		t.Parallel()
		fx := newFixture(t, fixture.Opts{})
		st, err := store.Open(fx.StoreDir)
		if err != nil {
			t.Fatalf("store.Open: %v", err)
		}
		if err := st.WriteSliceState(fx.Ticket, "c", store.SliceState{State: "needs-input", Attempts: 1, Question: "q-001"}); err != nil {
			t.Fatalf("write slice state c: %v", err)
		}

		lines := gateReportHint(st, fx.Ticket, report)
		joined := strings.Join(lines, "\n")
		if len(lines) < 2 {
			t.Fatalf("hint = %v, want several lines naming the order", lines)
		}
		nextIdx := strings.Index(joined, "jig next "+fx.Ticket)
		gateIdx := strings.Index(joined, "jig gate "+fx.Ticket)
		if nextIdx < 0 || gateIdx < 0 || nextIdx > gateIdx {
			t.Fatalf("hint = %q, want `jig next` named before `jig gate`", joined)
		}
	})

	// A frontier parked on an unanswered question does not advance on a
	// bare `jig next <ticket>`: what frees it is the answer, which is what
	// `jig status` prints for the same state. The gate's hint must not
	// send a person to a command that cannot move anything.
	t.Run("frontier parked on a question names the answer", func(t *testing.T) {
		t.Parallel()
		fx := newFixture(t, fixture.Opts{})
		st, err := store.Open(fx.StoreDir)
		if err != nil {
			t.Fatalf("store.Open: %v", err)
		}
		if err := st.WriteSliceState(fx.Ticket, "c", store.SliceState{State: "needs-input", Attempts: 1, Question: "q-001"}); err != nil {
			t.Fatalf("write slice state c: %v", err)
		}
		if err := st.WriteQuestion(fx.Ticket, store.Question{ID: "q-001", Slice: "c", Status: "open", Body: "casual or formal?"}); err != nil {
			t.Fatalf("write question: %v", err)
		}

		lines := gateReportHint(st, fx.Ticket, report)
		joined := strings.Join(lines, "\n")
		if !strings.Contains(joined, "jig answer "+fx.Ticket+" q-001") {
			t.Fatalf("hint = %q, want the answer that actually frees the frontier", joined)
		}
		want, err := nextStepHint(st, fx.Ticket)
		if err != nil {
			t.Fatalf("nextStepHint: %v", err)
		}
		if lines[0] != want {
			t.Fatalf("hint first line = %q, want the same next step `jig status` prints (%q)", lines[0], want)
		}
	})

	t.Run("green frontier names the gate directly", func(t *testing.T) {
		t.Parallel()
		fx := newFixture(t, fixture.Opts{})
		st, err := store.Open(fx.StoreDir)
		if err != nil {
			t.Fatalf("store.Open: %v", err)
		}
		for _, id := range []string{"a", "b", "c", "d"} {
			if err := st.WriteSliceState(fx.Ticket, id, store.SliceState{State: "green", Attempts: 1}); err != nil {
				t.Fatalf("write slice state %s: %v", id, err)
			}
		}

		lines := gateReportHint(st, fx.Ticket, report)
		if len(lines) != 1 {
			t.Fatalf("hint = %v, want one line: the gate runs now", lines)
		}
		if strings.Contains(lines[0], "jig next ") {
			t.Fatalf("hint = %q, must not send a person to the frontier when it is already green", lines[0])
		}
		if !strings.Contains(lines[0], "jig gate "+fx.Ticket) {
			t.Fatalf("hint = %q, want the deciding command", lines[0])
		}
	})
}

// TestPrintGateReportListsWhatTheHintPointsAt pins that the tables print
// whenever they hold anything, not only on a round that recorded a scope.
// A round with no review to run sets no scope, so gating all three tables
// on it left a round that exits 2 telling the reader to "decide the listed
// asks" with nothing listed, while `jig status` and the stored round both
// named the ask.
func TestPrintGateReportListsWhatTheHintPointsAt(t *testing.T) {
	t.Parallel()
	fx := newFixture(t, fixture.Opts{})
	st, err := store.Open(fx.StoreDir)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}

	ask := verifydeliver.Finding{
		ID: "r1-f1", File: "alpha/alpha.go", Line: 4, Title: "ASK-TITLE",
		Status: verifydeliver.StatusAsked, Risk: "high", RiskRationale: "ASK-RATIONALE",
	}
	report := verifydeliver.GateReport{
		Round:      2,
		Verdict:    "fix-slices",
		Findings:   []verifydeliver.Finding{ask},
		NeedsHuman: []verifydeliver.Finding{ask},
		// No Scope: nothing was reviewed this round.
	}

	var buf bytes.Buffer
	code := printGateReport(&buf, st, fx.Ticket, report)
	if code != 2 {
		t.Fatalf("exit = %d, want 2 (an ask is undecided)", code)
	}
	out := buf.String()
	for _, want := range []string{"needs_a_human[1]", "findings[1]", "r1-f1", "ASK-TITLE", "ASK-RATIONALE"} {
		if !strings.Contains(out, want) {
			t.Errorf("gate report is missing %q; the hint points at findings it never listed:\n%s", want, out)
		}
	}
}

// TestGateReportHintSaysABuilderReviewedFirst: a round the records show one of
// the builders reviewed says so before its way forward, whatever that way is -
// asks to decide with the frontier short of green or green, or nothing left -
// and a round an independent reviewer closed says nothing of it.
func TestGateReportHintSaysABuilderReviewedFirst(t *testing.T) {
	t.Parallel()
	fx := newFixture(t, fixture.Opts{})
	st, err := store.Open(fx.StoreDir)
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	if err := journal.Append(st, fx.Ticket, journal.Line{Event: journal.EventGateRound, Attempt: 1}); err != nil {
		t.Fatalf("journal.Append: %v", err)
	}
	ask := []verifydeliver.Finding{{ID: "r1-f1", File: "beta/beta.go", Line: 4, Title: "ASK-TITLE", Status: verifydeliver.StatusAsked, Risk: "medium", RiskRationale: "ASK-RATIONALE"}}
	const builder = "Recorded as reviewed by one of the builders (independent: false)"
	check := func(name string, report verifydeliver.GateReport, wantLines int) {
		t.Helper()
		lines := gateReportHint(st, fx.Ticket, report)
		if len(lines) != wantLines || !strings.HasPrefix(lines[0], builder) || !strings.Contains(lines[0], "jig gate "+fx.Ticket) {
			t.Errorf("%s: hint = %q, want %d lines with the builder line first", name, lines, wantLines)
		}
	}
	check("asks, frontier short of green", verifydeliver.GateReport{Round: 1, Verdict: "fix-slices", Independent: verifydeliver.IndependentNo, NeedsHuman: ask}, 3)

	slices, err := st.ReadSlices(fx.Ticket)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range slices {
		if err := st.WriteSliceState(fx.Ticket, s.ID, store.SliceState{State: "green", Attempts: 1}); err != nil {
			t.Fatal(err)
		}
	}
	check("asks, frontier green", verifydeliver.GateReport{Round: 1, Verdict: "fix-slices", Independent: verifydeliver.IndependentNo, NeedsHuman: ask}, 2)
	check("nothing left", verifydeliver.GateReport{Round: 1, Verdict: "clean", Independent: verifydeliver.IndependentNo}, 2)

	if lines := gateReportHint(st, fx.Ticket, verifydeliver.GateReport{Round: 1, Verdict: "clean", Independent: verifydeliver.IndependentYes}); strings.Contains(strings.Join(lines, "\n"), "one of the builders") {
		t.Errorf("an independent round's hint = %q, want nothing of the builders", lines)
	}
}
