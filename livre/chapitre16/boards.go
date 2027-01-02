package main

import (
	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre14/selfplay"
	"github.com/owulveryck/alphazego/livre/chapitre15/evaluator"
	"github.com/owulveryck/alphazego/livre/chapitre15/neural"
)

// faces donne les huit façons de regarder une feuille de morpion : quatre quarts de
// tour, puis les mêmes dans un miroir. La case i montre la case faces[k][i].
var faces = [8][9]int{
	{0, 1, 2, 3, 4, 5, 6, 7, 8}, {6, 3, 0, 7, 4, 1, 8, 5, 2},
	{8, 7, 6, 5, 4, 3, 2, 1, 0}, {2, 5, 8, 1, 4, 7, 0, 3, 6},
	{2, 1, 0, 5, 4, 3, 8, 7, 6}, {6, 7, 8, 3, 4, 5, 0, 1, 2},
	{0, 3, 6, 1, 4, 7, 2, 5, 8}, {8, 5, 2, 7, 4, 1, 6, 3, 0},
}

// Family donne le même nom à un plateau et à toutes ses faces.
func Family(s decision.State) string {
	cells := s.ID()[:9]
	name := cells
	for _, face := range faces {
		turned := make([]byte, 9)
		for i, from := range face {
			turned[i] = cells[from]
		}
		name = min(name, string(turned))
	}
	return name
}

// Boards retourne tous les plateaux où il reste un coup à jouer, depuis un départ.
func Boards(start decision.State) []decision.State {
	var all []decision.State
	seen := map[string]bool{}
	var visit func(s decision.State)
	visit = func(s decision.State) {
		if seen[s.ID()] || s.Evaluate() != decision.Undecided {
			return
		}
		seen[s.ID()] = true
		all = append(all, s)
		for _, next := range s.PossibleMoves() {
			visit(next)
		}
	}
	visit(start)
	return all
}

// Lessons traduit les pages du cahier pour le réseau : une leçon par page.
func Lessons(table *selfplay.Table, boards []decision.State) []neural.Lesson {
	var lessons []neural.Lesson
	for _, s := range boards {
		if table.Knows(s) {
			policy, values := table.Evaluate(s)
			lessons = append(lessons, evaluator.Translate(selfplay.Lesson{State: s, Policy: policy, Values: values}))
		}
	}
	return lessons
}

// Sort range les plateaux de l'examen en trois tas : ceux qui ont une page, ceux dont une
// autre face a une page, et ceux qui sont entièrement nouveaux.
func Sort(exam []selfplay.Position, table *selfplay.Table, boards []decision.State) [3][]selfplay.Position {
	shown := map[string]bool{}
	for _, s := range boards {
		if table.Knows(s) {
			shown[Family(s)] = true
		}
	}
	var heaps [3][]selfplay.Position
	for _, p := range exam {
		heap := 2
		if table.Knows(p.State) {
			heap = 0
		} else if shown[Family(p.State)] {
			heap = 1
		}
		heaps[heap] = append(heaps[heap], p)
	}
	return heaps
}
