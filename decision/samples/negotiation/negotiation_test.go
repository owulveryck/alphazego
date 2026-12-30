package negotiation

import (
	"math"
	"testing"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
)

func params(units, rounds int, discountA, discountB, batnaA, batnaB float64) Params {
	return Params{
		Units: units, MaxRounds: rounds,
		Discount: [2]float64{discountA, discountB},
		BATNA:    [2]float64{batnaA, batnaB},
	}
}

func mustNew(t *testing.T, p Params) *Negotiation {
	t.Helper()
	n, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestNew_InvalidParams(t *testing.T) {
	nan := math.NaN()
	for name, p := range map[string]Params{
		"units":          params(0, 1, 1, 1, 0, 0),
		"rounds":         params(1, 0, 1, 1, 0, 0),
		"discount nul":   params(1, 1, 0, 1, 0, 0),
		"discount > 1":   params(1, 1, 1, 1.1, 0, 0),
		"discount NaN":   params(1, 1, nan, 1, 0, 0),
		"batna négative": params(1, 1, 1, 1, -0.1, 0),
		"batna > 1":      params(1, 1, 1, 1, 0, 1.1),
		"batna NaN":      params(1, 1, 1, 1, 0, nan),
	} {
		if _, err := New(p); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
}

// walk visite tous les états atteignables depuis s.
func walk(s *Negotiation, visit func(*Negotiation)) {
	visit(s)
	for _, m := range s.PossibleMoves() {
		walk(m.(*Negotiation), visit)
	}
}

func TestStateContract(t *testing.T) {
	root := mustNew(t, params(3, 3, 0.9, 0.8, 0.1, 0.2))
	seen := map[string]Negotiation{}
	walk(root, func(n *Negotiation) {
		before := *n
		moves := n.PossibleMoves()
		if *n != before {
			t.Fatalf("PossibleMoves a modifié %v", n)
		}
		if terminal := n.Evaluate() != decision.Undecided; terminal != (len(moves) == 0) {
			t.Fatalf("%v : terminal=%v mais %d coups", n, terminal, len(moves))
		}
		for _, m := range moves {
			if m.PreviousActor() != n.CurrentActor() {
				t.Fatalf("%v -> %v : PreviousActor incorrect", n, m)
			}
		}
		if old, ok := seen[n.ID()]; ok {
			// previous ne distingue que la racine, jamais revisitée.
			if old != *n {
				t.Fatalf("ID %q partagé par %v et %v", n.ID(), &old, n)
			}
		}
		seen[n.ID()] = *n
	})
}

func TestPayoffsAndOffer(t *testing.T) {
	n := mustNew(t, params(10, 2, 0.9, 0.5, 0.1, 0.2))
	if _, ok := n.Offer(); ok {
		t.Error("aucune offre attendue au départ")
	}
	if _, ok := n.Payoffs(); ok {
		t.Error("aucun gain attendu en cours de négociation")
	}

	// B refuse, puis garde 6 unités : A en reçoit 4.
	counter := n.propose(7).reject().propose(6)
	if shares, ok := counter.Offer(); !ok || shares != [2]int{4, 6} {
		t.Errorf("Offer() = %v, %v", shares, ok)
	}
	payoffs, ok := counter.accept().Payoffs()
	if !ok || math.Abs(payoffs[0]-0.36) > 1e-12 || math.Abs(payoffs[1]-0.3) > 1e-12 {
		t.Errorf("Payoffs() = %v, %v, attendu 0.36 et 0.30", payoffs, ok)
	}
	if got, ok := counter.reject().Payoffs(); !ok || got != [2]float64{0.1, 0.2} {
		t.Errorf("Payoffs() après échec = %v, %v, attendu les BATNA", got, ok)
	}
}

// backwardInduction résout le jeu à partir de la seule interface State, sans
// utiliser la structure du modèle : c'est une vérification indépendante.
func backwardInduction(n *Negotiation) [2]float64 {
	if payoffs, ok := n.Payoffs(); ok {
		return payoffs
	}
	me := n.CurrentActor() - PartyA
	best := [2]float64{-1, -1}
	for _, m := range n.PossibleMoves() {
		if v := backwardInduction(m.(*Negotiation)); v[me] > best[me]+1e-9 {
			best = v
		}
	}
	return best
}

func TestEquilibrium_MatchesBackwardInduction(t *testing.T) {
	// BATNA et facteurs choisis pour éviter les indifférences, où plusieurs
	// équilibres coexistent.
	for _, p := range []Params{
		params(10, 1, 0.9, 0.9, 0.15, 0.15),
		params(10, 2, 0.9, 0.9, 0.15, 0.15),
		params(10, 3, 0.9, 0.9, 0.15, 0.15),
		params(10, 3, 0.9, 0.61, 0.15, 0.15),
		params(10, 3, 0.9, 0.9, 0.15, 0.55),
		params(10, 3, 0.9, 0.9, 0.55, 0.55), // aucun accord possible
		params(5, 4, 0.83, 0.91, 0.07, 0.13),
	} {
		root := mustNew(t, p)
		walk(root, func(n *Negotiation) {
			if n.round < p.MaxRounds-2 && n != root {
				return // limite le coût : la racine couvre déjà ces états
			}
			got, _ := n.Equilibrium().Payoffs()
			want := backwardInduction(n)
			if math.Abs(got[0]-want[0]) > 1e-9 || math.Abs(got[1]-want[1]) > 1e-9 {
				t.Fatalf("%+v, %v : Equilibrium %v, induction %v", p, n, got, want)
			}
		})
	}
}

// TestEquilibrium_Rubinstein vérifie la limite théorique : à horizon infini,
// la première partie obtient (1-δB)/(1-δA·δB).
func TestEquilibrium_Rubinstein(t *testing.T) {
	for _, d := range [][2]float64{{0.9, 0.9}, {0.9, 0.7}, {0.7, 0.9}} {
		outcome := mustNew(t, params(10000, 300, d[0], d[1], 0, 0)).Equilibrium()
		if !outcome.Agreed() || outcome.Round() != 1 {
			t.Fatalf("δ=%v : accord immédiat attendu, obtenu %v", d, outcome)
		}
		shares, _ := outcome.Offer()
		got, want := float64(shares[0])/10000, (1-d[1])/(1-d[0]*d[1])
		if math.Abs(got-want) > 0.002 {
			t.Errorf("δ=%v : part de A = %.4f, attendu %.4f", d, got, want)
		}
	}
}

func TestEvaluator(t *testing.T) {
	n := mustNew(t, params(10, 1, 1, 1, 0.25, 0.5))
	for _, s := range []*Negotiation{n, n.propose(5)} {
		policy, values := Evaluator{}.Evaluate(s)
		if len(policy) != len(s.PossibleMoves()) {
			t.Errorf("%v : %d priors pour %d coups", s, len(policy), len(s.PossibleMoves()))
		}
		if values[PartyA] != 0 || values[PartyB] != 0 {
			t.Errorf("%v : valeur non neutre %v", s, values)
		}
	}
	if got := (Evaluator{}).EvaluateTerminal(n); got != nil {
		t.Errorf("état en cours : nil attendu, obtenu %v", got)
	}
	got := Evaluator{}.EvaluateTerminal(n.propose(5).reject())
	if got[PartyA] != -0.5 || got[PartyB] != 0 {
		t.Errorf("EvaluateTerminal = %v", got)
	}
}

// TestMCTS_SingleOffer vérifie la convergence du MCTS vers l'équilibre sur le
// cas le plus simple. Il faut déjà de l'ordre du million d'itérations.
func TestMCTS_SingleOffer(t *testing.T) {
	n := mustNew(t, params(10, 1, 0.9, 0.9, 0.15, 0.15))
	m := mcts.NewAlphaMCTS(Evaluator{}, 1.5)
	got, _ := m.RunMCTS(n, 1_000_000).(*Negotiation).Offer()
	want, _ := n.Equilibrium().Offer()
	if got != want {
		t.Errorf("offre MCTS %v, équilibre %v", got, want)
	}
	if m.ExpandErrors() != 0 {
		t.Errorf("%d erreurs d'expansion", m.ExpandErrors())
	}
}

// TestMCTS_Response vérifie que B accepte une offre meilleure que sa BATNA et
// refuse une offre moins bonne.
func TestMCTS_Response(t *testing.T) {
	n := mustNew(t, params(10, 1, 0.9, 0.9, 0.15, 0.35))
	for keep, accepts := range map[int]bool{5: true, 8: false} {
		next := mcts.NewAlphaMCTS(Evaluator{}, 1.5).RunMCTS(n.propose(keep), 5000)
		if got := next.(*Negotiation).Agreed(); got != accepts {
			t.Errorf("A garde %d : accord=%v, attendu %v", keep, got, accepts)
		}
	}
}
