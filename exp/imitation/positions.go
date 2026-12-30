// Package imitation mesure ce qu'un réseau de neurones apprend en imitant la
// table de l'auto-jeu au morpion, y compris sur des positions jamais vues.
//
// Le morpion est assez petit pour être résolu exactement. Le réseau et son
// professeur sont donc jugés sur les coups parfaits, et pas l'un sur l'autre.
package imitation

import (
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
	"github.com/owulveryck/alphazego/mcts"
)

// Position est un état du morpion avec sa solution exacte.
type Position struct {
	State *tictactoe.TicTacToe
	// Value est le résultat pour l'acteur courant si les deux jouent
	// parfaitement : 1, 0 ou -1.
	Value float64
	// Best indique les coups parfaits, dans l'ordre de PossibleMoves.
	Best []bool
}

// Decisive indique si la position permet de se tromper, c'est-à-dire si au moins
// un coup dégrade le résultat. Sur les autres, tout choix est parfait.
func (p Position) Decisive() bool {
	for _, best := range p.Best {
		if !best {
			return true
		}
	}
	return false
}

// Positions retourne toutes les positions en cours atteignables, résolues, dans
// un ordre déterministe.
func Positions() []Position {
	var all []Position
	solved := map[string]float64{}
	var solve func(s *tictactoe.TicTacToe) float64 // valeur pour l'acteur courant
	solve = func(s *tictactoe.TicTacToe) float64 {
		if v, ok := solved[s.ID()]; ok {
			return v
		}
		value := -1.0
		switch s.Evaluate() {
		case decision.Undecided:
			moves := s.PossibleMoves()
			values := make([]float64, len(moves))
			for i, m := range moves {
				values[i] = -solve(m.(*tictactoe.TicTacToe)) // jeu à somme nulle
				value = max(value, values[i])
			}
			best := make([]bool, len(moves))
			for i, v := range values {
				best[i] = v == value
			}
			all = append(all, Position{State: s, Value: value, Best: best})
		case decision.Stalemate:
			value = 0
		}
		// Sinon, l'adversaire vient de gagner : -1.
		solved[s.ID()] = value
		return value
	}
	solve(tictactoe.NewTicTacToe())
	return all
}

// symmetries donne les 8 rotations et réflexions du plateau : la case i reçoit
// le contenu de la case symmetries[k][i].
var symmetries = [8][tictactoe.BoardSize]int{
	{0, 1, 2, 3, 4, 5, 6, 7, 8}, {6, 3, 0, 7, 4, 1, 8, 5, 2},
	{8, 7, 6, 5, 4, 3, 2, 1, 0}, {2, 5, 8, 1, 4, 7, 0, 3, 6},
	{2, 1, 0, 5, 4, 3, 8, 7, 6}, {6, 7, 8, 3, 4, 5, 0, 1, 2},
	{0, 3, 6, 1, 4, 7, 2, 5, 8}, {8, 5, 2, 7, 4, 1, 6, 3, 0},
}

// class retourne un identifiant commun à toutes les symétries d'une position.
func class(s *tictactoe.TicTacToe) string {
	id := s.ID() // les 9 cases, puis l'acteur courant
	smallest := id
	for _, sym := range symmetries {
		turned := []byte(id)
		for i, from := range sym {
			turned[i] = id[from]
		}
		smallest = min(smallest, string(turned))
	}
	return smallest
}

// Split réserve environ une part hidden des positions pour l'évaluation. Une
// position et ses symétries restent toujours du même côté : sans cela, le réseau
// aurait vu une version tournée ou reflétée des positions « cachées ».
func Split(positions []Position, hidden float64, rng *rand.Rand) (seen, unseen []Position) {
	side := map[string]bool{}
	for _, p := range positions {
		c := class(p.State)
		isHidden, ok := side[c]
		if !ok {
			isHidden = rng.Float64() < hidden
			side[c] = isHidden
		}
		if isHidden {
			unseen = append(unseen, p)
		} else {
			seen = append(seen, p)
		}
	}
	return seen, unseen
}

// Accuracy retourne la part des positions décisives où le coup préféré de
// l'évaluateur, sans recherche, est parfait. En cas d'égalité entre plusieurs
// coups préférés, chacun compte à parts égales : une policy uniforme obtient
// donc le score du hasard.
func Accuracy(e mcts.Evaluator, positions []Position) float64 {
	var score, count float64
	for _, p := range positions {
		if !p.Decisive() {
			continue
		}
		count++
		policy, _ := e.Evaluate(p.State)
		var top, tied, good float64
		for i, prob := range policy {
			if prob > top {
				top, tied, good = prob, 0, 0
			}
			if prob == top {
				tied++
				if p.Best[i] {
					good++
				}
			}
		}
		score += good / tied
	}
	if count == 0 {
		return 0
	}
	return score / count
}

// ValueError retourne l'écart moyen entre la valeur estimée pour l'acteur
// courant et le résultat parfait.
func ValueError(e mcts.Evaluator, positions []Position) float64 {
	if len(positions) == 0 {
		return 0
	}
	var sum float64
	for _, p := range positions {
		_, values := e.Evaluate(p.State)
		sum += max(values[p.State.CurrentActor()]-p.Value, p.Value-values[p.State.CurrentActor()])
	}
	return sum / float64(len(positions))
}
