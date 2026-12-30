package selfplay

import (
	"math"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/samples/haggling"
)

func newHaggling(t *testing.T) *haggling.Haggling {
	t.Helper()
	p := haggling.DefaultParams()
	p.Steps, p.MaxOffers, p.Lowest, p.Floor = 10, 2, 0.4, [2]float64{0.6, 0.9}
	h, err := haggling.New(p)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// journal retient les exemples d'une table, pour les examiner.
type journal struct {
	*Table
	examples []Example
}

func (j *journal) Learn(batch []Example) error {
	j.examples = append(j.examples, batch...)
	return j.Table.Learn(batch)
}

// TestTrain_Chance entraîne une table face à un vendeur dont les réponses sont
// tirées au sort.
func TestTrain_Chance(t *testing.T) {
	start := newHaggling(t)
	learner := &journal{Table: NewTable(haggling.Evaluator{})}
	cfg := DefaultConfig()
	cfg.Iterations, cfg.BestMoveBackup = 50, true
	trainer := newTrainer(t, learner, cfg, 1)
	if err := trainer.Train(start, 2000); err != nil {
		t.Fatal(err)
	}
	for _, e := range learner.examples {
		if e.State.CurrentActor() != haggling.Buyer {
			t.Fatalf("exemple tiré de l'état %q, où personne ne décide", e.State.ID())
		}
	}
	_, best := haggling.NewSolver().Best(start)
	got := haggling.Expected(start, func(h *haggling.Haggling) decision.State {
		return policyPlay(learner, h)
	}).Saving
	if got < 0.9*best {
		t.Errorf("gain appris %v, au moins 90 %% de %v attendu", got, best)
	}
}

// TestTrain_ChanceHasNoPayoff utilise l'issue par défaut, sans TerminalEvaluator :
// elle donne un gain à chaque acteur de la partie, mais pas au hasard.
func TestTrain_ChanceHasNoPayoff(t *testing.T) {
	learner := &journal{Table: NewTable(Uniform{})}
	cfg := DefaultConfig()
	cfg.Iterations = 10
	if err := newTrainer(t, learner, cfg, 1).Train(newHaggling(t), 20); err != nil {
		t.Fatal(err)
	}
	if len(learner.examples) == 0 {
		t.Fatal("aucun exemple")
	}
	for _, e := range learner.examples {
		if _, ok := e.Values[haggling.Buyer]; !ok || len(e.Values) != 1 {
			t.Fatalf("gains %v, un seul attendu, pour l'acheteur", e.Values)
		}
	}
}

func TestRandomOpenings_Chance(t *testing.T) {
	// L'offre attend une réponse : les départs doivent suivre les probabilités du
	// vendeur, sans compter les réponses qui terminent le marchandage.
	offer := newHaggling(t).PossibleMoves()[0].(*haggling.Haggling)
	next := RandomOpenings(offer, 1)
	rng := rand.New(rand.NewSource(1))
	const n = 40000
	counts := map[string]float64{}
	for range n {
		counts[next(rng).ID()]++
	}
	stay := 0.5 // aucun coup joué une fois sur deux
	for i, m := range offer.PossibleMoves() {
		p := offer.Probabilities()[i] / 2
		if m.Evaluate() != decision.Undecided {
			stay += p
			continue
		}
		if got := counts[m.ID()] / n; math.Abs(got-p) > 0.01 {
			t.Errorf("départ %q : %.3f, %.3f attendu", m.ID(), got, p)
		}
	}
	if got := counts[offer.ID()] / n; math.Abs(got-stay) > 0.01 {
		t.Errorf("départ inchangé : %.3f, %.3f attendu", got, stay)
	}
}
