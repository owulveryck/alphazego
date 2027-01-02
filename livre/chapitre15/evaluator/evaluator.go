// Package evaluator relie le réseau de neurones au moteur : il traduit un plateau de
// morpion en nombres, et les réponses du réseau en instinct et en valeur.
package evaluator

import (
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre14/selfplay"
	"github.com/owulveryck/alphazego/livre/chapitre15/neural"
)

// Net est un évaluateur, comme le cahier du chapitre 14. Il calcule ses réponses au lieu
// de les chercher.
type Net struct {
	Network *neural.Network
}

// New retourne un réseau pour le morpion, qui ne sait rien : 27 entrées, des neurones, et
// 9 cases où jouer.
func New(neurons int, rng *rand.Rand) *Net {
	return &Net{Network: neural.New(27, neurons, 9, rng)}
}

// Inputs pose trois questions sur chaque case : est-elle à moi, est-elle à l'autre,
// est-elle vide ? Oui donne 1, non donne 0. « Moi », c'est celui qui doit jouer.
func Inputs(s decision.State) []float64 {
	me, other := byte('X'), byte('O')
	if s.CurrentActor() == 2 {
		me, other = other, me
	}
	inputs := make([]float64, 27)
	for cell, sign := range []byte(s.ID()[:9]) {
		switch sign {
		case me:
			inputs[cell] = 1
		case other:
			inputs[9+cell] = 1
		default:
			inputs[18+cell] = 1
		}
	}
	return inputs
}

// allowed dit quelles cases sont libres.
func allowed(moves []int) []bool {
	free := make([]bool, 9)
	for _, cell := range moves {
		free[cell] = true
	}
	return free
}

// Evaluate répond au moteur. Si la partie est finie, elle donne le résultat. Sinon, elle
// demande au réseau.
func (n *Net) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	if s.Evaluate() != decision.Undecided {
		return nil, selfplay.Result(s)
	}
	moves := s.(tictactoe.Board).Moves()
	shares, value := n.Network.Predict(Inputs(s), allowed(moves))
	var policy []float64
	for _, cell := range moves {
		policy = append(policy, shares[cell])
	}
	me := s.CurrentActor()
	return policy, map[decision.ActorID]float64{me: value, 3 - me: 1 - value}
}

// Translate traduit une leçon du chapitre 14 pour le réseau.
func Translate(lesson selfplay.Lesson) neural.Lesson {
	moves := lesson.State.(tictactoe.Board).Moves()
	policy := make([]float64, 9)
	for i, cell := range moves {
		policy[cell] = lesson.Policy[i]
	}
	return neural.Lesson{
		Inputs:  Inputs(lesson.State),
		Allowed: allowed(moves),
		Policy:  policy,
		Value:   lesson.Values[lesson.State.CurrentActor()],
	}
}
