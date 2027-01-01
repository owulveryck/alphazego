package main

import (
	"slices"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
)

// position est une situation où l'on peut se tromper, et ses coups parfaits.
type position struct {
	state decision.State
	best  []string // les ID des situations où mène un coup parfait
}

// Exam est l'arbitre du chapitre 7 : il calcule tout, et retourne les situations où un
// mauvais coup est possible.
func Exam(start decision.State) []position {
	var exam []position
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
			exam = append(exam, position{s, best})
		}
		known[s.ID()] = value
		return value
	}
	solve(start)
	return exam
}

// Alone joue le choix préféré du cahier, sans aucune recherche.
func Alone(table *Table) func(decision.State) decision.State {
	return func(s decision.State) decision.State {
		policy, _ := table.Evaluate(s)
		return s.PossibleMoves()[slices.Index(policy, slices.Max(policy))]
	}
}

// Checked joue le choix du moteur, guidé par le cahier.
func Checked(table *Table, trials int) func(decision.State) decision.State {
	return func(s decision.State) decision.State {
		return mcts.Search(s, trials, table).Best().State
	}
}

// Grade retourne la part de coups parfaits, sur 100.
func Grade(exam []position, play func(decision.State) decision.State) float64 {
	right := 0
	for _, p := range exam {
		if slices.Contains(p.best, play(p.state).ID()) {
			right++
		}
	}
	return 100 * float64(right) / float64(len(exam))
}
