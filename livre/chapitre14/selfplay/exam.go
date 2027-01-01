package selfplay

import (
	"math/rand"
	"slices"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
)

// Position est une situation où l'on peut se tromper, et ses coups parfaits.
type Position struct {
	State decision.State
	Best  []string // les ID des situations où mène un coup parfait
}

// Exam est l'arbitre du chapitre 7 : il calcule tout, et retourne les situations où un
// mauvais coup est possible.
func Exam(start decision.State) []Position {
	var exam []Position
	known := map[string]float64{}
	var solve func(s decision.State) float64
	solve = func(s decision.State) float64 {
		if value, ok := known[s.ID()]; ok {
			return value
		}
		value, best := 0.0, []string(nil)
		moves := s.PossibleMoves()
		if len(moves) == 0 {
			value = Result(s)[1]
		}
		for i, next := range moves {
			note := solve(next)
			better := note > value
			if s.CurrentActor() == 2 {
				better = note < value
			}
			if i == 0 || better {
				value, best = note, nil
			}
			if note == value {
				best = append(best, next.ID())
			}
		}
		if len(best) < len(moves) {
			exam = append(exam, Position{s, best})
		}
		known[s.ID()] = value
		return value
	}
	solve(start)
	return exam
}

// Alone joue le choix préféré d'un évaluateur, par exemple le cahier, sans aucune
// recherche.
func Alone(table mcts.Evaluator) func(decision.State) decision.State {
	return func(s decision.State) decision.State {
		policy, _ := table.Evaluate(s)
		return s.PossibleMoves()[slices.Index(policy, slices.Max(policy))]
	}
}

// Checked joue le choix du moteur, guidé par un évaluateur.
func Checked(table mcts.Evaluator, trials int) func(decision.State) decision.State {
	return func(s decision.State) decision.State {
		return mcts.Search(s, trials, table).Best().State
	}
}

// Grade retourne la part de coups parfaits, sur 100.
func Grade(exam []Position, play func(decision.State) decision.State) float64 {
	right := 0
	for _, p := range exam {
		if slices.Contains(p.Best, play(p.State).ID()) {
			right++
		}
	}
	return 100 * float64(right) / float64(len(exam))
}

// Duel joue une partie de morpion, et retourne son résultat.
func Duel(cross, circle func(decision.State) decision.State) decision.ActorID {
	var s decision.State = tictactoe.NewBoard()
	for s.Evaluate() == decision.Undecided {
		if s.CurrentActor() == 1 {
			s = cross(s)
		} else {
			s = circle(s)
		}
	}
	return s.Evaluate()
}

// Losses compte les défaites d'un joueur en 1 000 parties contre quelqu'un qui joue
// au hasard. Il a les croix une fois sur deux.
func Losses(play func(decision.State) decision.State, seed int64) int {
	rng := rand.New(rand.NewSource(seed))
	random := func(s decision.State) decision.State {
		moves := s.PossibleMoves()
		return moves[rng.Intn(len(moves))]
	}
	lost := 0
	for range 500 {
		if Duel(play, random) == 2 {
			lost++
		}
		if Duel(random, play) == 1 {
			lost++
		}
	}
	return lost
}
