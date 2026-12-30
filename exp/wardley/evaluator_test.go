package wardley_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/owulveryck/alphazego/exp/wardley"
	"github.com/owulveryck/alphazego/mcts"
)

type mockJudge struct {
	score float64
}

func (j *mockJudge) Score(_ context.Context, _ string) (float64, error) {
	return j.score, nil
}

func ExampleEvaluator_Evaluate() {
	proposer := sampleProposer()
	s := wardley.NewState(sampleWTG2Text, "Test", "question?", 5, proposer, context.Background())

	judge := &mockJudge{score: 0.8}
	eval := wardley.NewEvaluator(context.Background(), judge)

	policy, values := eval.Evaluate(s)
	fmt.Printf("policy len: %d\n", len(policy))
	fmt.Printf("value for Player: %.1f\n", values[wardley.Player])
	// Output:
	// policy len: 2
	// value for Player: 0.6
}

func TestEvaluatorPolicyFromConfidences(t *testing.T) {
	proposer := &mockProposer{
		candidates: []wardley.Candidate{
			{Description: "Move A", WTG2: childWTG2Text, Confidence: 0.8},
			{Description: "Move B", WTG2: sampleWTG2Text, Confidence: 0.2},
		},
	}
	s := wardley.NewState(sampleWTG2Text, "Test", "q", 5, proposer, context.Background())

	judge := &mockJudge{score: 0.5}
	eval := wardley.NewEvaluator(context.Background(), judge)

	policy, _ := eval.Evaluate(s)

	sum := 0.0
	for _, p := range policy {
		sum += p
	}
	if diff := sum - 1.0; diff > 1e-9 || diff < -1e-9 {
		t.Errorf("policy sum = %f, want 1.0", sum)
	}

	if policy[0] <= policy[1] {
		t.Errorf("policy[0]=%f should be > policy[1]=%f (higher confidence)", policy[0], policy[1])
	}
}

func TestEvaluatorValueConversion(t *testing.T) {
	tests := []struct {
		judgeScore float64
		wantValue  float64
	}{
		{0.0, -1.0},
		{0.5, 0.0},
		{1.0, 1.0},
		{0.75, 0.5},
	}

	proposer := sampleProposer()
	for _, tt := range tests {
		s := wardley.NewState(sampleWTG2Text, "Test", "q", 5, proposer, context.Background())

		judge := &mockJudge{score: tt.judgeScore}
		eval := wardley.NewEvaluator(context.Background(), judge)

		_, values := eval.Evaluate(s)

		got := values[wardley.Player]
		if diff := got - tt.wantValue; diff > 1e-9 || diff < -1e-9 {
			t.Errorf("judgeScore=%.1f: value = %f, want %f", tt.judgeScore, got, tt.wantValue)
		}
	}
}

func TestEvaluatorNoMovesReturnsEmpty(t *testing.T) {
	s := wardley.NewState(sampleWTG2Text, "Test", "q", 0, sampleProposer(), context.Background())

	judge := &mockJudge{score: 0.5}
	eval := wardley.NewEvaluator(context.Background(), judge)

	policy, values := eval.Evaluate(s)
	if policy != nil {
		t.Errorf("policy should be nil for terminal state, got len %d", len(policy))
	}
	if len(values) != 0 {
		t.Errorf("values should be empty for terminal state, got %v", values)
	}
}

var _ mcts.TerminalEvaluator = (*wardley.Evaluator)(nil)

type errorJudge struct{}

func (errorJudge) Score(context.Context, string) (float64, error) {
	return 0, errors.New("judge indisponible")
}

func TestEvaluatorJudgeErrorIsNeutral(t *testing.T) {
	ctx := context.Background()
	eval := wardley.NewEvaluator(ctx, errorJudge{})

	_, values := eval.Evaluate(wardley.NewState(sampleWTG2Text, "Test", "q", 5, sampleProposer(), ctx))
	if v, ok := values[wardley.Player]; !ok || v != 0 {
		t.Errorf("Evaluate: value = %f (present=%v), want 0", v, ok)
	}

	values = eval.EvaluateTerminal(wardley.NewState(sampleWTG2Text, "Test", "q", 0, sampleProposer(), ctx))
	if v, ok := values[wardley.Player]; !ok || v != 0 {
		t.Errorf("EvaluateTerminal: value = %f (present=%v), want 0", v, ok)
	}
}

func TestEvaluateTerminalReportsProgress(t *testing.T) {
	ctx := context.Background()
	eval := wardley.NewEvaluator(ctx, &mockJudge{score: 0.75})
	var got wardley.ProgressInfo
	eval.Progress = func(info wardley.ProgressInfo) { got = info }

	values := eval.EvaluateTerminal(wardley.NewState(sampleWTG2Text, "Test", "q", 0, sampleProposer(), ctx))
	if values[wardley.Player] != 0.5 {
		t.Errorf("value = %f, want 0.5", values[wardley.Player])
	}
	want := wardley.ProgressInfo{EvalCount: 1, LLMCalls: 1, CandidateCount: 0, Value: 0.5}
	if got != want {
		t.Errorf("progress = %+v, want %+v", got, want)
	}
}

func TestEvaluateTerminalOtherState(t *testing.T) {
	eval := wardley.NewEvaluator(context.Background(), &mockJudge{score: 1})
	if got := eval.EvaluateTerminal(nil); got != nil {
		t.Errorf("EvaluateTerminal(nil) = %v, want nil", got)
	}
}

// historyJudge note bien les séquences contenant good, mal les autres.
type historyJudge struct{ good string }

func (j historyJudge) Score(_ context.Context, prompt string) (float64, error) {
	if strings.Contains(prompt, j.good) {
		return 0.9, nil
	}
	return 0.1, nil
}

// TestLastMoveIsJudged vérifie que le dernier move est choisi selon le Judge et
// non selon la seule confiance annoncée par le Proposer.
func TestLastMoveIsJudged(t *testing.T) {
	ctx := context.Background()
	proposer := &mockProposer{candidates: []wardley.Candidate{
		{Description: "move confiant", WTG2: childWTG2Text, Confidence: 0.6},
		{Description: "move pertinent", WTG2: childWTG2Text, Confidence: 0.4},
	}}
	s := wardley.NewState(sampleWTG2Text, "Test", "q", 1, proposer, ctx)

	eval := wardley.NewEvaluator(ctx, historyJudge{good: "move pertinent"})
	best := mcts.NewAlphaMCTS(eval, 1.4).RunMCTS(s, 100).(*wardley.State)
	if got := best.LastDescription(); got != "move pertinent" {
		t.Errorf("dernier move = %q, want %q", got, "move pertinent")
	}
}
