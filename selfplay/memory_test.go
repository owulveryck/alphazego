package selfplay

import (
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
	"github.com/owulveryck/alphazego/decision/samples/negotiation"
)

// recorder est un Learner qui note les lots reçus.
type recorder struct {
	Uniform
	batches [][]Example
}

func (r *recorder) Learn(batch []Example) error {
	r.batches = append(r.batches, append([]Example(nil), batch...))
	return nil
}

// numbered crée des exemples reconnaissables à leur gain.
func numbered(from, to int) []Example {
	var game []Example
	for i := from; i < to; i++ {
		game = append(game, Example{Values: map[decision.ActorID]float64{1: float64(i)}})
	}
	return game
}

func newMemory(t *testing.T, l Learner, cfg MemoryConfig) *Memory {
	t.Helper()
	m, err := NewMemory(l, cfg, rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestMemory_KeepsLatest(t *testing.T) {
	r := &recorder{}
	m := newMemory(t, r, MemoryConfig{Capacity: 10, Batch: 4, Steps: 50})
	if err := m.Learn(nil); err != nil || len(r.batches) != 0 {
		t.Errorf("mémoire vide : rien à apprendre, obtenu %d lots (%v)", len(r.batches), err)
	}
	for _, game := range [][]Example{numbered(0, 7), numbered(7, 14), numbered(14, 23)} {
		if err := m.Learn(game); err != nil {
			t.Fatal(err)
		}
	}
	if m.Len() != 10 || len(r.batches) != 150 {
		t.Fatalf("%d exemples, %d lots", m.Len(), len(r.batches))
	}
	// Après 23 exemples, seuls les 10 derniers restent, et tous sont tirés.
	seen := map[float64]bool{}
	for _, batch := range r.batches[100:] {
		if len(batch) != 4 {
			t.Fatalf("lot de taille %d", len(batch))
		}
		for _, ex := range batch {
			if ex.Values[1] < 13 {
				t.Fatalf("exemple %v oublié mais tiré", ex.Values[1])
			}
			seen[ex.Values[1]] = true
		}
	}
	if len(seen) != 10 {
		t.Errorf("%d exemples différents tirés, attendu 10", len(seen))
	}
}

func TestMemory_Errors(t *testing.T) {
	for _, cfg := range []MemoryConfig{{0, 1, 1}, {1, 0, 1}, {1, 1, 0}} {
		if _, err := NewMemory(&recorder{}, cfg, nil); err == nil {
			t.Errorf("%+v : erreur attendue", cfg)
		}
	}
	if err := newMemory(t, failing{}, DefaultMemoryConfig()).Learn(numbered(0, 1)); err == nil {
		t.Error("l'erreur du Learner doit être retournée")
	}
}

// Les notes des états terminaux doivent traverser la mémoire : sans elles, tous
// les accords d'une négociation se vaudraient.
func TestMemory_TerminalValues(t *testing.T) {
	var s decision.State = newNegotiation(t, 1)
	s = s.PossibleMoves()[7]
	s = s.PossibleMoves()[0] // accord : 7 pour A, 3 pour B
	m := newMemory(t, NewTable(negotiation.Evaluator{}), DefaultMemoryConfig())
	if got := m.EvaluateTerminal(s); got == nil || got[negotiation.PartyA] <= got[negotiation.PartyB] {
		t.Errorf("notes terminales : %v", got)
	}
	if got := newMemory(t, &recorder{}, DefaultMemoryConfig()).EvaluateTerminal(tictactoe.NewTicTacToe()); got != nil {
		t.Errorf("nil attendu sans TerminalEvaluator, obtenu %v", got)
	}
}
