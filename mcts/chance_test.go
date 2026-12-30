package mcts

import (
	"math"
	"testing"

	"github.com/owulveryck/alphazego/decision"
)

// gamble propose à l'acteur 1 un gain sûr, ou une loterie : 1 avec la probabilité
// p, -0.2 sinon.
func gamble(sure, p float64) *treeState {
	leaf := func(id string, before decision.ActorID, v float64) *treeState {
		return &treeState{id: id, actor: 1, before: before, payoffs: map[decision.ActorID]float64{1: v, 2: -v}}
	}
	lottery := &treeState{
		id: "loterie", actor: decision.Nature, before: 1, chances: []float64{p, 1 - p},
		next: []*treeState{leaf("gagné", decision.Nature, 1), leaf("perdu", decision.Nature, -0.2)},
	}
	return &treeState{id: "racine", actor: 1, before: 2, next: []*treeState{leaf("sûr", 1, sure), lottery}}
}

func TestChance_ChoosesByExpectation(t *testing.T) {
	for _, c := range []struct {
		sure, p float64
		want    string
	}{
		{0.30, 0.10, "sûr"},     // la loterie vaut -0.08, même si on peut y gagner 1
		{0.30, 0.50, "loterie"}, // elle vaut 0.40, même si on peut y perdre
	} {
		for name, opts := range map[string][]Option{"moyenne": nil, "meilleur coup": {WithBestMoveBackup()}} {
			m := NewAlphaMCTS(&treeEvaluator{}, 1.5, opts...)
			if got := m.RunMCTS(gamble(c.sure, c.p), 500).ID(); got != c.want {
				t.Errorf("%s, gain sûr %v contre %v chances de gagner : %q, %q attendu", name, c.sure, c.p, got, c.want)
			}
		}
	}
}

func TestChance_VisitsAndValue(t *testing.T) {
	lottery := gamble(0, 0.3).next[1]
	for name, opts := range map[string][]Option{"moyenne": nil, "meilleur coup": {WithBestMoveBackup()}} {
		root := NewAlphaMCTS(&treeEvaluator{}, 1.5, opts...).search(lottery, 1000)
		for i, want := range []float64{300, 700} {
			// Aucun tirage au sort : les visites suivent les probabilités à 1 près.
			if got := root.children[i].visits; math.Abs(got-want) > 1 {
				t.Errorf("%s : %v visites de %q, %v attendues", name, got, root.children[i].state.ID(), want)
			}
		}
		if name == "moyenne" {
			continue
		}
		if got, want := root.values[1], 0.3*1-0.7*0.2; math.Abs(got-want) > 1e-12 {
			t.Errorf("valeur de la loterie : %v, %v attendu", got, want)
		}
		if got := root.values[2]; math.Abs(got+root.values[1]) > 1e-12 {
			t.Errorf("valeur pour l'acteur 2 : %v, l'opposé attendu", got)
		}
	}
}

func TestChance_PartialExpectation(t *testing.T) {
	// Après une seule visite, seule la suite la plus probable est connue : elle
	// donne la valeur, sans compter les autres pour 0.
	root := NewAlphaMCTS(&treeEvaluator{}, 1.5, WithBestMoveBackup()).search(gamble(0, 0.3).next[1], 1)
	if got := root.values[1]; math.Abs(got+0.2) > 1e-12 {
		t.Errorf("valeur après une visite : %v, -0.2 attendu", got)
	}
}

// TestChance_Consecutive vérifie deux tirages de suite, que la recherche doit
// traverser sans demander l'avis de l'évaluateur.
func TestChance_Consecutive(t *testing.T) {
	inner := gamble(0, 0.5).next[1] // vaut 0.4
	inner.before = decision.Nature
	zero := &treeState{id: "zéro", actor: 1, before: decision.Nature, payoffs: map[decision.ActorID]float64{1: 0, 2: 0}}
	outer := &treeState{id: "double", actor: decision.Nature, before: 1, chances: []float64{0.5, 0.5}, next: []*treeState{inner, zero}}
	root := NewAlphaMCTS(noChance{t}, 1.5, WithBestMoveBackup()).search(outer, 400)
	if got := root.values[1]; math.Abs(got-0.2) > 1e-12 {
		t.Errorf("valeur : %v, 0.2 attendu", got)
	}
}

// noChance échoue si on lui demande d'évaluer un état tiré au sort.
type noChance struct{ t *testing.T }

func (e noChance) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	if s.CurrentActor() == decision.Nature {
		e.t.Errorf("évaluation de l'état tiré au sort %q", s.ID())
	}
	return (&treeEvaluator{}).Evaluate(s)
}

func (e noChance) EvaluateTerminal(s decision.State) map[decision.ActorID]float64 {
	return s.(*treeState).payoffs
}

// duel oppose deux tirages : l'acteur 1 gagne avec la probabilité 0.3 dans le
// premier, 0.6 dans le second.
func duel() *treeState {
	draw := func(id string, p float64) *treeState {
		return &treeState{
			id: id, actor: decision.Nature, before: 1, chances: []float64{p, 1 - p},
			next: []*treeState{
				{id: id + " gagné", actor: 1, before: decision.Nature, winner: 1},
				{id: id + " perdu", actor: 1, before: decision.Nature, winner: 2},
			},
		}
	}
	return &treeState{id: "racine", actor: 1, before: 2, next: []*treeState{draw("faible", 0.3), draw("fort", 0.6)}}
}

func TestChance_PureMCTS(t *testing.T) {
	m := NewMCTS()
	m.rng = newDeterministicRNG(1)
	root := m.search(duel(), 3000)
	if got := root.selectBestMove().state.ID(); got != "fort" {
		t.Errorf("coup choisi : %q, \"fort\" attendu", got)
	}
	strong := root.children[1]
	if got := strong.wins / strong.visits; math.Abs(got-0.6) > 0.02 {
		t.Errorf("part de victoires : %v, 0.6 attendu", got)
	}
}

func TestSimulate_FollowsProbabilities(t *testing.T) {
	m := NewMCTS()
	m.rng = newDeterministicRNG(1)
	node := m.newNode(duel().next[0], nil)
	const games = 20000
	var wins float64
	for range games {
		if node.simulate() == 1 {
			wins++
		}
	}
	// Écart-type : 0.0032. Un tirage uniforme donnerait 0.5.
	if got := wins / games; math.Abs(got-0.3) > 0.015 {
		t.Errorf("part de victoires : %v, 0.3 attendu", got)
	}
}

func TestChance_WrongProbabilities(t *testing.T) {
	bad := gamble(0, 0.5).next[1]
	bad.chances = []float64{1}
	m := NewAlphaMCTS(&treeEvaluator{}, 1.5)
	m.RunMCTS(bad, 10)
	if got := m.ExpandErrors(); got != 10 {
		t.Errorf("%d erreurs comptées, 10 attendues", got)
	}
}

func TestChance_NoOutcome(t *testing.T) {
	// Un tirage sans aucune suite possible est neutre, comme toute impasse.
	empty := &treeState{id: "vide", actor: decision.Nature, before: 1, chances: []float64{}}
	root := NewAlphaMCTS(&treeEvaluator{}, 1.5, WithBestMoveBackup()).search(empty, 10)
	if root.visits != 10 || root.wins != 0 {
		t.Errorf("%v visites et gain %v, 10 et 0 attendus", root.visits, root.wins)
	}
}
