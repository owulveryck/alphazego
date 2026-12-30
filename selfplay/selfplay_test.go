package selfplay

import (
	"errors"
	"math"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
	"github.com/owulveryck/alphazego/decision/samples/negotiation"
	"github.com/owulveryck/alphazego/mcts"
)

func newNegotiation(t *testing.T, rounds int) *negotiation.Negotiation {
	t.Helper()
	n, err := negotiation.New(negotiation.Params{
		Units: 10, MaxRounds: rounds,
		Discount: [2]float64{0.9, 0.9}, BATNA: [2]float64{0.15, 0.15},
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func newTrainer(t *testing.T, learner Learner, cfg Config, seed int64) *Trainer {
	t.Helper()
	trainer, err := NewTrainer(learner, cfg, rand.New(rand.NewSource(seed)))
	if err != nil {
		t.Fatal(err)
	}
	return trainer
}

func TestNewTrainer_InvalidConfig(t *testing.T) {
	for name, change := range map[string]func(*Config){
		"iterations":  func(c *Config) { c.Iterations = 1 },
		"cpuct":       func(c *Config) { c.Cpuct = 0 },
		"noiseWeight": func(c *Config) { c.NoiseWeight = 1.1 },
		"noiseAlpha":  func(c *Config) { c.NoiseAlpha = 0 },
	} {
		cfg := DefaultConfig()
		change(&cfg)
		if _, err := NewTrainer(NewTable(Uniform{}), cfg, nil); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
}

func TestTable_Learn(t *testing.T) {
	table := NewTable(Uniform{})
	table.MinRate = 0.5
	state := deadEnd{} // seul son identifiant compte ici
	learn := func(p, v float64) *entry {
		t.Helper()
		ex := Example{State: state, Policy: []float64{p, 1 - p}, Values: map[decision.ActorID]float64{1: v}}
		if err := table.Learn([]Example{ex}); err != nil {
			t.Fatal(err)
		}
		return table.entries[state.ID()]
	}
	// Moyenne tant que 1/n dépasse le pas minimal.
	learn(1, 1)
	if e := learn(0, -1); e.policy[0] != 0.5 || e.values[1] != 0 {
		t.Errorf("après 2 exemples : %+v", e)
	}
	// Ensuite, pas minimal : 1/3 serait la moyenne, on attend 1/2.
	if e := learn(1, 1); e.policy[0] != 0.75 || e.values[1] != 0.5 {
		t.Errorf("après 3 exemples : %+v", e)
	}
	if table.Len() != 1 {
		t.Errorf("Len() = %d", table.Len())
	}
	table.MinRate = math.NaN()
	if err := table.Learn(nil); err == nil {
		t.Error("erreur attendue pour un pas invalide")
	}
}

func TestTrain_Reproducible(t *testing.T) {
	run := func() *Table {
		table := NewTable(negotiation.Evaluator{})
		if err := newTrainer(t, table, DefaultConfig(), 7).Train(newNegotiation(t, 3), 20); err != nil {
			t.Fatal(err)
		}
		return table
	}
	a, b := run(), run()
	if a.Len() == 0 || a.Len() != b.Len() {
		t.Fatalf("%d et %d états appris", a.Len(), b.Len())
	}
	for id, e := range a.entries {
		var sum float64
		for i, p := range e.policy {
			sum += p
			if p != b.entries[id].policy[i] {
				t.Fatalf("état %q : policies différentes à graine égale", id)
			}
		}
		if math.Abs(sum-1) > 1e-9 {
			t.Errorf("état %q : policy de somme %v", id, sum)
		}
		for actor, v := range e.values {
			if v < -1 || v > 1 {
				t.Errorf("état %q : valeur %v pour l'acteur %d", id, v, actor)
			}
		}
	}
}

// TestTrain_ImprovesNegotiation vérifie l'intérêt de l'auto-jeu : à budget de
// recherche égal, l'offre se rapproche de l'équilibre (8 unités pour A).
func TestTrain_ImprovesNegotiation(t *testing.T) {
	n := newNegotiation(t, 3)
	table := NewTable(negotiation.Evaluator{})
	offer := func() int {
		next := mcts.NewAlphaMCTS(table, 1.5).RunMCTS(n, 1000)
		shares, _ := next.(*negotiation.Negotiation).Offer()
		return shares[0]
	}
	before := offer()
	if err := newTrainer(t, table, DefaultConfig(), 1).Train(n, 1000); err != nil {
		t.Fatal(err)
	}
	if after := offer(); before != 5 || after != 7 {
		t.Errorf("part de A : %d avant, %d après, attendu 5 puis 7", before, after)
	}
}

// TestTrain_BestMoveBackup : avec deux offres, la moyenne laisse A à 3 unités.
// Remonter le meilleur coup permet d'atteindre l'équilibre, soit 2 unités.
func TestTrain_BestMoveBackup(t *testing.T) {
	n := newNegotiation(t, 2)
	for _, tc := range []struct {
		best bool
		want int
	}{{false, 3}, {true, 2}} {
		var opts []mcts.Option
		if tc.best {
			opts = append(opts, mcts.WithBestMoveBackup())
		}
		cfg := DefaultConfig()
		cfg.BestMoveBackup = tc.best
		table := NewTable(negotiation.Evaluator{})
		if err := newTrainer(t, table, cfg, 1).Train(n, 3000); err != nil {
			t.Fatal(err)
		}
		next := mcts.NewAlphaMCTS(table, 1.5, opts...).RunMCTS(n, 1000)
		if shares, _ := next.(*negotiation.Negotiation).Offer(); shares[0] != tc.want {
			t.Errorf("BestMoveBackup=%v : part de A = %d, attendu %d", tc.best, shares[0], tc.want)
		}
	}
}

// failing est un Learner qui refuse d'apprendre.
type failing struct{ Uniform }

func (failing) Learn([]Example) error { return errors.New("refus") }

func TestTrain_LearnError(t *testing.T) {
	if err := newTrainer(t, failing{}, DefaultConfig(), 1).Train(tictactoe.NewTicTacToe(), 1); err == nil {
		t.Error("l'erreur de Learn doit être retournée")
	}
}

// policyPlay joue le coup préféré de la table, sans aucune recherche.
func policyPlay(e mcts.Evaluator, s decision.State) decision.State {
	policy, _ := e.Evaluate(s)
	best := 0
	for i, p := range policy {
		if p > policy[best] {
			best = i
		}
	}
	return s.PossibleMoves()[best]
}

// TestTrain_TicTacToe vérifie que la boucle est générique : après l'auto-jeu,
// la policy seule, sans recherche, joue une partie parfaite contre elle-même.
func TestTrain_TicTacToe(t *testing.T) {
	table := NewTable(Uniform{})
	start := tictactoe.NewTicTacToe()
	if err := newTrainer(t, table, DefaultConfig(), 1).Train(start, 1500); err != nil {
		t.Fatal(err)
	}
	result := func(e mcts.Evaluator) decision.ActorID {
		var s decision.State = start
		for s.Evaluate() == decision.Undecided {
			s = policyPlay(e, s)
		}
		return s.Evaluate()
	}
	if got := result(Uniform{}); got == decision.Stalemate {
		t.Error("sans apprentissage, un match nul n'est pas attendu")
	}
	if got := result(table); got != decision.Stalemate {
		t.Errorf("après apprentissage : match nul attendu, gagnant %d", got)
	}
}

func TestOutcome_Default(t *testing.T) {
	game := tictactoe.NewTicTacToe()
	for _, move := range []int{0, 3, 1, 4, 2} {
		if err := game.Play(uint8(move)); err != nil {
			t.Fatal(err)
		}
	}
	trainer := newTrainer(t, NewTable(Uniform{}), DefaultConfig(), 1)
	got := trainer.outcome(game, map[decision.ActorID]bool{1: true, 2: true})
	if got[1] != 1 || got[2] != -1 {
		t.Errorf("outcome = %v", got)
	}
}

// deadEnd est un état malformé : en cours, mais sans coup possible.
type deadEnd struct{ decision.State }

func (deadEnd) Evaluate() decision.ActorID      { return decision.Undecided }
func (deadEnd) CurrentActor() decision.ActorID  { return 1 }
func (deadEnd) PreviousActor() decision.ActorID { return 1 }
func (deadEnd) PossibleMoves() []decision.State { return nil }
func (deadEnd) ID() string                      { return "impasse" }

func TestTrain_NoMoves(t *testing.T) {
	if err := newTrainer(t, NewTable(Uniform{}), DefaultConfig(), 1).Train(deadEnd{}, 1); err == nil {
		t.Error("erreur attendue pour un état en cours sans coup possible")
	}
}

func TestRootNoise(t *testing.T) {
	cfg := DefaultConfig()
	table := NewTable(Uniform{})
	table.learn(Example{State: tictactoe.NewTicTacToe(), Policy: []float64{1, 0, 0, 0, 0, 0, 0, 0, 0}})
	eval := &rootNoise{Evaluator: table, trainer: newTrainer(t, table, cfg, 1)}

	noisy, _ := eval.Evaluate(tictactoe.NewTicTacToe())
	var sum float64
	for _, p := range noisy {
		sum += p
	}
	if noisy[0] < 1-cfg.NoiseWeight || noisy[0] == 1 || math.Abs(sum-1) > 1e-9 {
		t.Errorf("priors bruités : %v", noisy)
	}
	if next, _ := eval.Evaluate(tictactoe.NewTicTacToe()); next[0] != 1 {
		t.Errorf("seule la racine doit être bruitée, et la table rester intacte : %v", next)
	}

	cfg.NoiseWeight = 0
	eval = &rootNoise{Evaluator: table, trainer: newTrainer(t, table, cfg, 1)}
	if clean, _ := eval.Evaluate(tictactoe.NewTicTacToe()); clean[0] != 1 {
		t.Errorf("bruit nul : priors inchangés attendus, obtenu %v", clean)
	}
}

// TestGamma compare la moyenne et la variance empiriques à alpha.
func TestGamma(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	const n = 200000
	for _, alpha := range []float64{0.3, 1, 2.5} {
		var sum, squares float64
		for range n {
			x := gamma(rng, alpha)
			sum += x
			squares += x * x
		}
		mean := sum / n
		variance := squares/n - mean*mean
		if math.Abs(mean-alpha) > 0.03 || math.Abs(variance-alpha) > 0.08 {
			t.Errorf("alpha=%v : moyenne %.3f, variance %.3f", alpha, mean, variance)
		}
	}
}

func TestDirichlet_TinyAlpha(t *testing.T) {
	for _, p := range dirichlet(rand.New(rand.NewSource(1)), 1e-300, 4) {
		if math.IsNaN(p) {
			t.Fatal("NaN dans le bruit")
		}
	}
}
