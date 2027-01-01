package mcts_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	before "github.com/owulveryck/alphazego/livre/chapitre13/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre19/mcts"
)

// score juge une partie finie, et ne sait rien avant.
type score struct{}

func (score) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	gains := map[decision.ActorID]float64{1: 0.5, 2: 0.5}
	if winner := s.Evaluate(); winner == 1 || winner == 2 {
		gains = map[decision.ActorID]float64{winner: 1, 3 - winner: 0}
	}
	return before.Uniform(len(s.PossibleMoves())), gains
}

// Les ronds doivent bloquer en case 3.
func ExampleSearch() {
	s := tictactoe.NewBoard().Play(0).Play(4).Play(1)
	shares, best := mcts.Search(s, 2000, score{}).Shares(), 0
	for i := range shares {
		if shares[i] > shares[best] {
			best = i
		}
	}
	fmt.Println(s.PossibleMoves()[best].ID() == s.Play(2).ID())
	// Output: true
}

// Une situation vaut exactement son meilleur choix déjà essayé.
func TestWorthIsBest(t *testing.T) {
	root := mcts.Search(tictactoe.NewBoard(), 3000, score{})
	best, visits := 0.0, 1.0
	for _, child := range root.Children() {
		best = max(best, child.Gains[1])
		visits += child.Visits
	}
	if root.Gains[1] != best || root.Visits != visits {
		t.Errorf("gains %v et meilleur %v, essais %v et %v", root.Gains, best, root.Visits, visits)
	}
	sum := 0.0
	for _, share := range root.Shares() {
		sum += share
	}
	if math.Abs(sum-1) > 1e-9 {
		t.Errorf("les parts font %v", sum)
	}
}
