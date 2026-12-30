package reasoning

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
)

// mockGenerator retourne des réponses pré-programmées.
type mockGenerator struct {
	responses [][]string
	callIdx   int
}

func (m *mockGenerator) Generate(_ context.Context, _ string, _ int) ([]string, error) {
	if m.callIdx >= len(m.responses) {
		return nil, nil
	}
	r := m.responses[m.callIdx]
	m.callIdx++
	return r, nil
}

// errorGenerator retourne toujours une erreur.
type errorGenerator struct{}

func (e *errorGenerator) Generate(_ context.Context, _ string, _ int) ([]string, error) {
	return nil, fmt.Errorf("connection refused")
}

// mockJudge retourne des scores pré-programmés.
type mockJudge struct {
	scores  []float64
	callIdx int
}

func (m *mockJudge) Score(_ context.Context, _ string) (float64, error) {
	if m.callIdx >= len(m.scores) {
		return 0.5, nil
	}
	s := m.scores[m.callIdx]
	m.callIdx++
	return s, nil
}

func TestNew(t *testing.T) {
	gen := &mockGenerator{}
	ctx := context.Background()

	s := New(ctx, "question", "critère", gen)
	if s.maxDepth != 5 {
		t.Errorf("default maxDepth = %d, want 5", s.maxDepth)
	}
	if s.branchFactor != 3 {
		t.Errorf("default branchFactor = %d, want 3", s.branchFactor)
	}

	s = New(ctx, "question", "critère", gen, WithMaxDepth(10), WithBranchFactor(5))
	if s.maxDepth != 10 {
		t.Errorf("maxDepth = %d, want 10", s.maxDepth)
	}
	if s.branchFactor != 5 {
		t.Errorf("branchFactor = %d, want 5", s.branchFactor)
	}
}

func TestCurrentActor_PreviousActor(t *testing.T) {
	s := New(context.Background(), "q", "c", &mockGenerator{})
	if s.CurrentActor() != Player {
		t.Errorf("CurrentActor() = %d, want %d", s.CurrentActor(), Player)
	}
	if s.PreviousActor() != Player {
		t.Errorf("PreviousActor() = %d, want %d", s.PreviousActor(), Player)
	}
}

func TestEvaluate_Undecided(t *testing.T) {
	s := New(context.Background(), "q", "c", &mockGenerator{})
	if s.Evaluate() != decision.Undecided {
		t.Errorf("Evaluate() = %d, want Undecided", s.Evaluate())
	}
}

func TestEvaluate_Conclusion(t *testing.T) {
	s := &State{
		question:     "q",
		criterion:    "c",
		steps:        []string{"étape 1", "CONCLUSION: la réponse est 42"},
		maxDepth:     5,
		branchFactor: 3,
	}
	if s.Evaluate() != Player {
		t.Errorf("Evaluate() = %d, want Player (%d)", s.Evaluate(), Player)
	}
}

func TestEvaluate_MaxDepth(t *testing.T) {
	s := &State{
		question:     "q",
		criterion:    "c",
		steps:        []string{"a", "b", "c"},
		maxDepth:     3,
		branchFactor: 3,
	}
	if s.Evaluate() != decision.Stalemate {
		t.Errorf("Evaluate() = %d, want Stalemate", s.Evaluate())
	}
}

func TestPossibleMoves_GeneratesCandidates(t *testing.T) {
	gen := &mockGenerator{
		responses: [][]string{
			{"étape A", "étape B", "étape C"},
		},
	}
	s := New(context.Background(), "question", "critère", gen)

	moves := s.PossibleMoves()
	if len(moves) != 3 {
		t.Fatalf("PossibleMoves() returned %d moves, want 3", len(moves))
	}

	for i, move := range moves {
		child := move.(*State)
		if len(child.steps) != 1 {
			t.Errorf("child %d has %d steps, want 1", i, len(child.steps))
		}
		if child.question != "question" {
			t.Errorf("child %d question = %q, want %q", i, child.question, "question")
		}
		if child.criterion != "critère" {
			t.Errorf("child %d criterion = %q, want %q", i, child.criterion, "critère")
		}
	}

	// Vérifier que les étapes sont distinctes
	steps := make(map[string]bool)
	for _, move := range moves {
		child := move.(*State)
		steps[child.steps[0]] = true
	}
	if len(steps) != 3 {
		t.Errorf("expected 3 distinct steps, got %d", len(steps))
	}
}

func TestPossibleMoves_Cached(t *testing.T) {
	gen := &mockGenerator{
		responses: [][]string{
			{"a", "b"},
		},
	}
	s := New(context.Background(), "q", "c", gen, WithBranchFactor(2))

	moves1 := s.PossibleMoves()
	moves2 := s.PossibleMoves()

	if len(moves1) != len(moves2) {
		t.Fatalf("cached moves length mismatch: %d vs %d", len(moves1), len(moves2))
	}
	for i := range moves1 {
		if moves1[i].ID() != moves2[i].ID() {
			t.Errorf("move %d: ID mismatch %q vs %q", i, moves1[i].ID(), moves2[i].ID())
		}
	}
	if gen.callIdx != 1 {
		t.Errorf("Generator called %d times, want 1 (cached)", gen.callIdx)
	}
}

func TestPossibleMoves_Terminal(t *testing.T) {
	s := &State{
		question:     "q",
		criterion:    "c",
		steps:        []string{"CONCLUSION: done"},
		maxDepth:     5,
		branchFactor: 3,
	}
	if moves := s.PossibleMoves(); moves != nil {
		t.Errorf("PossibleMoves() = %v, want nil for terminal state", moves)
	}
}

func TestID_Deterministic(t *testing.T) {
	s1 := &State{question: "q", steps: []string{"a", "b"}}
	s2 := &State{question: "q", steps: []string{"a", "b"}}
	if s1.ID() != s2.ID() {
		t.Errorf("same state, different IDs: %q vs %q", s1.ID(), s2.ID())
	}
}

func TestID_DifferentSteps(t *testing.T) {
	s1 := &State{question: "q", steps: []string{"a"}}
	s2 := &State{question: "q", steps: []string{"b"}}
	if s1.ID() == s2.ID() {
		t.Errorf("different steps should produce different IDs")
	}
}

func TestSteps_Question_Criterion(t *testing.T) {
	s := New(context.Background(), "ma question", "mon critère", &mockGenerator{})
	if s.Question() != "ma question" {
		t.Errorf("Question() = %q, want %q", s.Question(), "ma question")
	}
	if s.Criterion() != "mon critère" {
		t.Errorf("Criterion() = %q, want %q", s.Criterion(), "mon critère")
	}
	if len(s.Steps()) != 0 {
		t.Errorf("Steps() length = %d, want 0", len(s.Steps()))
	}
}

func TestEvaluator_PolicyNormalized(t *testing.T) {
	gen := &mockGenerator{
		responses: [][]string{
			{"a", "b", "c"},
		},
	}
	judge := &mockJudge{
		scores: []float64{0.8, 0.5, 0.3, 0.6}, // 3 pour policy + 1 pour value
	}
	s := New(context.Background(), "q", "c", gen)
	eval := NewEvaluator(context.Background(), judge)

	policy, values := eval.Evaluate(s)

	if len(policy) != 3 {
		t.Fatalf("policy length = %d, want 3", len(policy))
	}

	sum := 0.0
	for _, p := range policy {
		sum += p
	}
	if math.Abs(sum-1.0) > 1e-6 {
		t.Errorf("policy sum = %f, want 1.0", sum)
	}

	if _, ok := values[Player]; !ok {
		t.Error("values should contain Player")
	}
}

func TestEvaluator_Value(t *testing.T) {
	gen := &mockGenerator{
		responses: [][]string{
			{"a"},
		},
	}
	judge := &mockJudge{
		scores: []float64{0.5, 0.8}, // 1 pour policy + 1 pour value (0.8)
	}
	s := New(context.Background(), "q", "c", gen, WithBranchFactor(1))
	eval := NewEvaluator(context.Background(), judge)

	_, values := eval.Evaluate(s)

	// Value 0.8 en [0,1] → 0.6 en [-1,1]
	expected := 0.8*2 - 1
	if math.Abs(values[Player]-expected) > 1e-6 {
		t.Errorf("values[Player] = %f, want %f", values[Player], expected)
	}
}

func TestEvaluator_EmptyMoves(t *testing.T) {
	s := &State{
		question:     "q",
		criterion:    "c",
		steps:        []string{"CONCLUSION: done"},
		maxDepth:     5,
		branchFactor: 3,
	}
	eval := NewEvaluator(context.Background(), &mockJudge{})

	policy, values := eval.Evaluate(s)
	if policy != nil {
		t.Errorf("policy should be nil for terminal state")
	}
	if len(values) != 0 {
		t.Errorf("values should be empty for terminal state")
	}
}

func TestPossibleMoves_GeneratorError(t *testing.T) {
	gen := &errorGenerator{}
	s := New(context.Background(), "question", "critère", gen)

	moves := s.PossibleMoves()
	if moves != nil {
		t.Errorf("PossibleMoves() = %v, want nil on Generator error", moves)
	}
	if s.LastError() == nil {
		t.Fatal("LastError() should be non-nil after Generator error")
	}
	if s.LastError().Error() == "" {
		t.Error("LastError() should contain a message")
	}
}

func TestPossibleMoves_EmptyCandidates(t *testing.T) {
	gen := &mockGenerator{
		responses: [][]string{
			{}, // retourne une liste vide
		},
	}
	s := New(context.Background(), "question", "critère", gen)

	moves := s.PossibleMoves()
	if moves != nil {
		t.Errorf("PossibleMoves() = %v, want nil for empty candidates", moves)
	}
	if s.LastError() == nil {
		t.Fatal("LastError() should be non-nil when Generator returns empty candidates")
	}
}

func TestErrors_NilByDefault(t *testing.T) {
	s := New(context.Background(), "q", "c", &mockGenerator{
		responses: [][]string{{"a"}},
	})
	if s.Errors() != nil {
		t.Errorf("Errors() = %v, want nil", s.Errors())
	}
}

func TestErrors_ReturnsLastError(t *testing.T) {
	gen := &errorGenerator{}
	s := New(context.Background(), "q", "c", gen)
	s.PossibleMoves() // déclenche l'erreur
	if s.Errors() == nil {
		t.Fatal("Errors() should be non-nil after Generator error")
	}
	if s.Errors().Error() != s.LastError().Error() {
		t.Errorf("Errors() = %v, want same as LastError() = %v", s.Errors(), s.LastError())
	}
}

// --- Evaluator fallback Tests ---

// nonReasoningState is a decision.State that is NOT a *reasoning.State,
// triggering the type assertion fallback in Evaluator.Evaluate.
type nonReasoningState struct {
	moves []decision.State
}

func (s *nonReasoningState) CurrentActor() decision.ActorID  { return Player }
func (s *nonReasoningState) PreviousActor() decision.ActorID { return Player }
func (s *nonReasoningState) Evaluate() decision.ActorID      { return decision.Undecided }
func (s *nonReasoningState) ID() string                      { return "non-reasoning" }
func (s *nonReasoningState) PossibleMoves() []decision.State { return s.moves }

func TestEvaluator_NonReasoningState_UniformFallback(t *testing.T) {
	state := &nonReasoningState{
		moves: []decision.State{
			&nonReasoningState{},
			&nonReasoningState{},
		},
	}
	eval := NewEvaluator(context.Background(), &mockJudge{})

	policy, values := eval.Evaluate(state)
	if len(policy) != 2 {
		t.Fatalf("policy length = %d, want 2", len(policy))
	}
	for i, p := range policy {
		if math.Abs(p-0.5) > 1e-9 {
			t.Errorf("policy[%d] = %f, want 0.5 (uniform)", i, p)
		}
	}
	if v, ok := values[Player]; !ok || math.Abs(v) > 1e-9 {
		t.Errorf("values[Player] = %f, want 0.0 (neutral)", values[Player])
	}
}

// errorJudge retourne toujours une erreur.
type errorJudge struct{}

func (e *errorJudge) Score(_ context.Context, _ string) (float64, error) {
	return 0, fmt.Errorf("judge error")
}

func TestEvaluator_JudgeError_FallbackScore(t *testing.T) {
	gen := &mockGenerator{
		responses: [][]string{{"step1", "step2"}},
	}
	s := New(context.Background(), "q", "c", gen, WithBranchFactor(2))
	eval := NewEvaluator(context.Background(), &errorJudge{})

	policy, values := eval.Evaluate(s)
	if len(policy) != 2 {
		t.Fatalf("policy length = %d, want 2", len(policy))
	}
	// Both children get fallback score 1/n, then normalized → 0.5 each
	for i, p := range policy {
		if math.Abs(p-0.5) > 1e-6 {
			t.Errorf("policy[%d] = %f, want 0.5", i, p)
		}
	}
	// Value : une panne du Judge est neutre, pas une défaite.
	if v, ok := values[Player]; !ok || v != 0 {
		t.Errorf("values[Player] = %f (present=%v), want 0 (neutral fallback)", v, ok)
	}
}

func TestLastError_NilByDefault(t *testing.T) {
	s := New(context.Background(), "q", "c", &mockGenerator{
		responses: [][]string{{"a"}},
	})
	if s.LastError() != nil {
		t.Errorf("LastError() = %v, want nil", s.LastError())
	}
	// Après un appel réussi, LastError reste nil
	s.PossibleMoves()
	if s.LastError() != nil {
		t.Errorf("LastError() = %v after successful PossibleMoves, want nil", s.LastError())
	}
}

var _ mcts.TerminalEvaluator = (*Evaluator)(nil)

func TestEvaluateTerminal(t *testing.T) {
	ctx := context.Background()
	concluded := New(ctx, "q", "c", &mockGenerator{})
	concluded.steps = []string{ConclusionPrefix + " réponse"}
	exhausted := New(ctx, "q", "c", &mockGenerator{}, WithMaxDepth(1))
	exhausted.steps = []string{"étape sans conclusion"}

	tests := []struct {
		name  string
		judge Judge
		state decision.State
		want  map[decision.ActorID]float64
	}{
		{"conclusion juste", &mockJudge{scores: []float64{1}}, concluded, map[decision.ActorID]float64{Player: 1}},
		{"conclusion fausse", &mockJudge{scores: []float64{0}}, concluded, map[decision.ActorID]float64{Player: -1}},
		{"judge en erreur", &errorJudge{}, concluded, map[decision.ActorID]float64{Player: 0}},
		{"profondeur atteinte", &mockJudge{scores: []float64{1}}, exhausted, nil},
		{"autre type d'état", &mockJudge{scores: []float64{1}}, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewEvaluator(ctx, tt.judge).EvaluateTerminal(tt.state)
			if (got == nil) != (tt.want == nil) || got[Player] != tt.want[Player] {
				t.Errorf("EvaluateTerminal() = %v, want %v", got, tt.want)
			}
		})
	}
}

// longPathGenerator propose toujours une conclusion fausse et ne propose la
// conclusion juste qu'après length étapes.
type longPathGenerator struct{ length int }

func (g longPathGenerator) Generate(_ context.Context, prompt string, _ int) ([]string, error) {
	depth := strings.Count(prompt, "  Étape ")
	if depth >= g.length {
		return []string{"CONCLUSION: juste", "CONCLUSION: faux", "étape"}, nil
	}
	return []string{"CONCLUSION: faux", "étape a", "étape b"}, nil
}

type contentJudge struct{ wrong, step float64 }

func (j contentJudge) Score(_ context.Context, prompt string) (float64, error) {
	switch {
	case strings.Contains(prompt, "CONCLUSION: faux"):
		return j.wrong, nil
	case strings.Contains(prompt, "CONCLUSION: juste"):
		return 1, nil
	}
	return j.step, nil
}

// TestRunMCTS_AvoidsWrongConclusion vérifie qu'une conclusion hâtive mal notée
// par le Judge ne l'emporte pas sur un raisonnement plus long mais juste.
func TestRunMCTS_AvoidsWrongConclusion(t *testing.T) {
	ctx := context.Background()
	for _, iterations := range []int{15, 50, 200} {
		for _, wrong := range []float64{0.1, 0.3} {
			for _, step := range []float64{0.5, 0.7} {
				for length := 1; length <= 5; length++ {
					m := mcts.NewAlphaMCTS(NewEvaluator(ctx, contentJudge{wrong, step}), 1.5)
					current := New(ctx, "q", "c", longPathGenerator{length}, WithMaxDepth(6))
					for current.Evaluate() == decision.Undecided {
						next := m.RunMCTS(current, iterations).(*State)
						if next == current {
							t.Fatal("no move found")
						}
						current = next
					}
					if last := current.steps[len(current.steps)-1]; last != "CONCLUSION: juste" {
						t.Errorf("iterations=%d wrong=%.1f step=%.1f length=%d: got %q",
							iterations, wrong, step, length, last)
					}
				}
			}
		}
	}
}
