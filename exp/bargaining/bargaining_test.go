package bargaining

import (
	"math"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/samples/negotiation"
	"github.com/owulveryck/alphazego/selfplay"
)

func sample(f Family, count int, seed int64) []*negotiation.Negotiation {
	rng := rand.New(rand.NewSource(seed))
	tests := make([]*negotiation.Negotiation, count)
	for i := range tests {
		tests[i] = f.Random(rng)
	}
	return tests
}

func TestRandom_StaysInFamily(t *testing.T) {
	f := DefaultFamily()
	horizons := map[int]bool{}
	for _, n := range sample(f, 500, 1) {
		x := n.Features()
		for i := range 5 {
			if x[1+i] == 1 {
				horizons[i+1] = true
			}
		}
		for _, party := range []int{6, 11} { // début des nombres de chaque partie
			discount, batna := float64(x[party]), float64(x[party+3])
			if discount < f.Discount[0] || discount > f.Discount[1] || batna < f.BATNA[0] || batna > f.BATNA[1] {
				t.Errorf("actualisation %v, BATNA %v hors de la famille", discount, batna)
			}
		}
	}
	if len(horizons) != 4 || horizons[5] {
		t.Errorf("nombres d'offres tirés : %v, attendu 1 à 4", horizons)
	}
}

func TestRandom_PanicsOnInvalidFamily(t *testing.T) {
	for name, f := range map[string]Family{
		"sans offre": {Units: 10},
		"sans unité": {MaxRounds: 1, Discount: [2]float64{1, 1}},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s : panique attendue", name)
				}
			}()
			f.Random(rand.New(rand.NewSource(1)))
		}()
	}
}

func TestStarts(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	count := func(openings int) (responding, later int) {
		next := DefaultFamily().Starts(openings)
		for range 300 {
			n := next(rng).(*negotiation.Negotiation)
			if n.Evaluate() != decision.Undecided {
				t.Fatalf("départ terminal : %v", n)
			}
			if _, ok := n.Offer(); ok {
				responding++
			}
			if n.Round() > 1 {
				later++
			}
		}
		return responding, later
	}
	if responding, later := count(0); responding != 0 || later != 0 {
		t.Errorf("sans ouverture : %d réponses, %d départs après un refus", responding, later)
	}
	if responding, later := count(4); responding == 0 || later == 0 {
		t.Errorf("avec ouvertures : %d réponses, %d départs après un refus", responding, later)
	}
}

func TestLoss(t *testing.T) {
	n, err := negotiation.New(negotiation.Params{
		Units: 10, MaxRounds: 1, Discount: [2]float64{1, 1}, BATNA: [2]float64{0.15, 0.15},
	})
	if err != nil {
		t.Fatal(err)
	}
	// B accepte à partir de 2 unités : garder 8 est optimal, 7 fait perdre une
	// unité, et 9 mène à l'échec, donc à la BATNA.
	for keep, want := range map[int]float64{8: 0, 7: 0.1, 9: 0.65} {
		if got := Loss(n, keep); math.Abs(got-want) > 1e-9 {
			t.Errorf("garder %d : perte %v, attendue %v", keep, got, want)
		}
	}
	// La perte est celle de la partie qui répond : refuser 7/3 coûte 0,15 à B.
	offer := n.PossibleMoves()[7].(*negotiation.Negotiation)
	if got := Loss(offer, 1); math.Abs(got-0.15) > 1e-9 {
		t.Errorf("refus de B : perte %v, attendue 0.15", got)
	}
}

// oracle préfère toujours le coup d'indice donné par la solution exacte.
type oracle struct{ negotiation.Evaluator }

func (oracle) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
	policy := make([]float64, len(state.PossibleMoves()))
	for i := range policy {
		if Loss(state.(*negotiation.Negotiation), i) < 1e-9 {
			policy[i] = 1
			break
		}
	}
	payoffs, _ := state.(*negotiation.Negotiation).Equilibrium().Payoffs()
	return policy, map[decision.ActorID]float64{1: 2*payoffs[0] - 1, 2: 2*payoffs[1] - 1}
}

func TestFirstOffers_Oracle(t *testing.T) {
	tests := sample(DefaultFamily(), 30, 1)
	for _, iterations := range []int{0, 100} {
		if s := FirstOffers(oracle{}, tests, iterations); math.Abs(s.Optimal-1) > 1e-9 || s.Loss > 1e-9 {
			t.Errorf("%d itérations : %+v, attendu un sans-faute", iterations, s)
		}
	}
}

func TestNewLearner_Error(t *testing.T) {
	if _, err := NewLearner(DefaultFamily(), nil, rand.New(rand.NewSource(1))); err == nil {
		t.Error("erreur attendue sans couche cachée")
	}
}

// Après un court entraînement, le réseau perd nettement moins que la recherche sans
// réseau, sur des négociations qu'il n'a jamais vues.
func TestSelfPlay_GeneralizesToUnseen(t *testing.T) {
	f := DefaultFamily()
	f.MaxRounds = 2
	rng := rand.New(rand.NewSource(1))
	learner, err := NewLearner(f, []int{32, 32}, rng)
	if err != nil {
		t.Fatal(err)
	}
	cfg := SelfPlayConfig()
	cfg.Iterations = 100
	trainer, err := selfplay.NewTrainer(learner, cfg, rng)
	if err != nil {
		t.Fatal(err)
	}
	if err := trainer.TrainFrom(f.Starts(2), 400); err != nil {
		t.Fatal(err)
	}
	tests := sample(f, 100, 2)
	before := FirstOffers(negotiation.Evaluator{}, tests, 100)
	after := FirstOffers(learner, tests, 100)
	t.Logf("sans réseau %+v, avec réseau %+v", before, after)
	// Le rapport varie de 0,3 à 0,6 selon la graine, et un peu selon le processeur.
	if after.Loss > 0.8*before.Loss {
		t.Errorf("perte %.3f avec réseau, %.3f sans", after.Loss, before.Loss)
	}
}
