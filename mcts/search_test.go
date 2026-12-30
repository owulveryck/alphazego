package mcts

import (
	"math"
	"testing"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
)

func TestSearch_VisitsMatchMoves(t *testing.T) {
	game := tictactoe.NewTicTacToe()
	want := game.PossibleMoves()
	for name, tc := range map[string]struct {
		m          *MCTS
		iterations int
		total      float64
	}{
		"mcts pur":            {NewMCTS(), 500, 500},
		"expansion partielle": {NewMCTS(), 3, 3},
		// La première itération développe la racine sans visiter d'enfant.
		"alphazero": {NewAlphaMCTS(&uniformEvaluator{}, 1.5), 500, 499},
	} {
		got := tc.m.Search(game, tc.iterations)
		if len(got.Moves) != len(want) || len(got.Visits) != len(want) {
			t.Fatalf("%s : %d coups, %d visites, attendu %d", name, len(got.Moves), len(got.Visits), len(want))
		}
		var total float64
		for i := range want {
			if got.Moves[i].ID() != want[i].ID() {
				t.Errorf("%s : coup %d dans le désordre", name, i)
			}
			total += got.Visits[i]
		}
		if total != tc.total {
			t.Errorf("%s : %v visites, attendu %v", name, total, tc.total)
		}
	}
}

func TestSearch_AgreesWithRunMCTS(t *testing.T) {
	// Sans rollout, la recherche est déterministe : le coup le plus visité
	// doit être celui que choisit RunMCTS.
	game := tictactoe.NewTicTacToe()
	for _, move := range []int{0, 3, 1} { // X menace de gagner, O doit parer
		if err := game.Play(uint8(move)); err != nil {
			t.Fatal(err)
		}
	}
	best := NewAlphaMCTS(&uniformEvaluator{}, 1.5).RunMCTS(game, 1000)
	result := NewAlphaMCTS(&uniformEvaluator{}, 1.5).Search(game, 1000)
	top := 0
	for i, v := range result.Visits {
		if v > result.Visits[top] {
			top = i
		}
	}
	if result.Moves[top].ID() != best.ID() {
		t.Error("Search et RunMCTS ne préfèrent pas le même coup")
	}
}

func TestSearchResult_Policy(t *testing.T) {
	got := SearchResult{Visits: []float64{1, 0, 3}}.Policy()
	for i, want := range []float64{0.25, 0, 0.75} {
		if math.Abs(got[i]-want) > 1e-12 {
			t.Errorf("Policy()[%d] = %v, attendu %v", i, got[i], want)
		}
	}
	if got := (SearchResult{Visits: []float64{0, 0}}).Policy(); got != nil {
		t.Errorf("aucune visite : nil attendu, obtenu %v", got)
	}
}

func TestSearch_Terminal(t *testing.T) {
	game := tictactoe.NewTicTacToe()
	for _, move := range []int{0, 3, 1, 4, 2} {
		if err := game.Play(uint8(move)); err != nil {
			t.Fatal(err)
		}
	}
	if game.Evaluate() == decision.Undecided {
		t.Fatal("la partie devrait être terminée")
	}
	if got := NewMCTS().Search(game, 10); len(got.Moves) != 0 || got.Policy() != nil {
		t.Errorf("état terminal : résultat vide attendu, obtenu %+v", got)
	}
}
