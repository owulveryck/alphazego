package main

import (
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre11/sharing"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
)

// Money est l'avis du chapitre 12 pour le partage, sans instinct : toutes les offres
// ont la même part.
type Money struct{}

// Evaluate compte l'argent à la fin. Avant, chacun peut espérer 0,5.
func (Money) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	d := s.(sharing.Deal)
	if d.Evaluate() == decision.Undecided {
		return mcts.Uniform(len(d.PossibleMoves())),
			map[decision.ActorID]float64{sharing.A: 0.5, sharing.B: 0.5}
	}
	a, b := d.Gains()
	return nil, map[decision.ActorID]float64{
		sharing.A: float64(a) / sharing.Total,
		sharing.B: float64(b) / sharing.Total,
	}
}

// Instinct regarde un plateau de morpion, et donne un nombre à chaque case libre,
// dans l'ordre de Moves. La somme fait 1.
type Instinct func(b tictactoe.Board) []float64

// None n'a pas d'instinct : la même part pour chaque case.
func None(b tictactoe.Board) []float64 {
	return mcts.Uniform(len(b.Moves()))
}

// Habit suit l'habitude des joueurs : le centre, puis les coins, puis les bords.
func Habit(b tictactoe.Board) []float64 {
	return prefer(b, 4, 2, 1)
}

// Reverse conseille le contraire : les bords d'abord, et le centre en dernier.
func Reverse(b tictactoe.Board) []float64 {
	return prefer(b, 1, 2, 4)
}

// Alert suit l'habitude, mais voit aussi un coup qui gagne tout de suite.
func Alert(b tictactoe.Board) []float64 {
	policy := Habit(b)
	for i, cell := range b.Moves() {
		if b.Play(cell).Winner() != 0 {
			policy[i] = 20
		}
	}
	return share(policy)
}

// prefer donne un poids au centre, aux coins et aux bords.
func prefer(b tictactoe.Board, center, corner, side float64) []float64 {
	var policy []float64
	for _, cell := range b.Moves() {
		switch {
		case cell == 4:
			policy = append(policy, center)
		case cell%2 == 0:
			policy = append(policy, corner)
		default:
			policy = append(policy, side)
		}
	}
	return share(policy)
}

// share divise chaque poids par leur somme, pour que le tout fasse 1.
func share(weights []float64) []float64 {
	sum := 0.0
	for _, w := range weights {
		sum += w
	}
	for i := range weights {
		weights[i] /= sum
	}
	return weights
}

// Player réunit un instinct et la partie au hasard.
type Player struct {
	Instinct Instinct
	Rng      *rand.Rand
}

// Evaluate demande à l'instinct quels coups regarder, et au hasard ce que vaut le
// plateau.
func (p Player) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	return p.Instinct(s.(tictactoe.Board)), mcts.Playout(s, []decision.ActorID{1, 2}, p.Rng)
}
