// Package taquin contient les règles du taquin, le puzzle où l'on fait glisser des
// cases dans un trou, et ses réponses aux questions du chapitre 9.
package taquin

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
)

// Solver est la seule personne qui agit : celle qui range le puzzle.
const Solver decision.ActorID = 1

// Puzzle est une situation : la place de chaque nombre, et les coups déjà joués.
type Puzzle struct {
	cells      [25]uint8 // de gauche à droite, puis de haut en bas. 0 est le trou
	rows, cols int
	hole       int // la place du trou
	played     int // les coups déjà joués
	limit      int // au-delà, on abandonne
}

// New retourne un puzzle rangé, que l'on pourra mélanger. Il a 25 cases au plus.
func New(rows, cols, limit int) Puzzle {
	p := Puzzle{rows: rows, cols: cols, hole: rows*cols - 1, limit: limit}
	for i := range p.hole {
		p.cells[i] = uint8(i + 1)
	}
	return p
}

// Neighbors donne les cases voisines du trou : celles que l'on peut faire glisser.
func (p Puzzle) Neighbors() []int {
	cells := make([]int, 0, 4)
	if p.hole >= p.cols {
		cells = append(cells, p.hole-p.cols) // au-dessus
	}
	if p.hole+p.cols < p.rows*p.cols {
		cells = append(cells, p.hole+p.cols) // en dessous
	}
	if p.hole%p.cols > 0 {
		cells = append(cells, p.hole-1) // à gauche
	}
	if p.hole%p.cols < p.cols-1 {
		cells = append(cells, p.hole+1) // à droite
	}
	return cells
}

// Slide fait glisser une case dans le trou, et retourne le puzzle d'après.
func (p Puzzle) Slide(cell int) Puzzle {
	p.cells[p.hole], p.cells[cell] = p.cells[cell], 0
	p.hole = cell
	p.played++
	return p
}

// Shuffle mélange en faisant glisser des cases au hasard. Comme on part d'un puzzle
// rangé, on peut toujours revenir en arrière : il reste possible à résoudre.
func (p Puzzle) Shuffle(times int, rng *rand.Rand) Puzzle {
	for range times {
		cells := p.Neighbors()
		p = p.Slide(cells[rng.Intn(len(cells))])
	}
	p.played = 0
	return p
}

// Solved dit si chaque nombre est à sa place.
func (p Puzzle) Solved() bool {
	for i := range p.rows*p.cols - 1 {
		if int(p.cells[i]) != i+1 {
			return false
		}
	}
	return true
}

// Played retourne le nombre de coups joués.
func (p Puzzle) Played() int { return p.played }

// Layout donne la place des nombres, sans compter les coups joués.
func (p Puzzle) Layout() [25]uint8 { return p.cells }

// String dessine le puzzle. Le trou est un point.
func (p Puzzle) String() string {
	var s strings.Builder
	for i, n := range p.cells[:p.rows*p.cols] {
		if n == 0 {
			s.WriteString("  .")
		} else {
			fmt.Fprintf(&s, "%3d", n)
		}
		if i%p.cols == p.cols-1 {
			fmt.Fprintln(&s)
		}
	}
	return s.String()
}

// Les réponses aux questions.

// CurrentActor répond à « qui doit agir ? » : toujours la même personne.
func (p Puzzle) CurrentActor() decision.ActorID { return Solver }

// PreviousActor répond à « qui vient d'agir ? » : encore la même.
func (p Puzzle) PreviousActor() decision.ActorID { return Solver }

// PossibleMoves répond à « que peut-on faire ? » : un puzzle par case à glisser.
func (p Puzzle) PossibleMoves() []decision.State {
	if p.Evaluate() != decision.Undecided {
		return nil
	}
	cells := p.Neighbors()
	states := make([]decision.State, len(cells))
	for i, cell := range cells {
		states[i] = p.Slide(cell)
	}
	return states
}

// Evaluate répond à « est-ce fini, et qui gagne ? ». Rangé, c'est gagné. Quand tous
// les coups sont joués, c'est fini sans gagnant.
func (p Puzzle) Evaluate() decision.ActorID {
	switch {
	case p.Solved():
		return Solver
	case p.played >= p.limit:
		return decision.Stalemate
	}
	return decision.Undecided
}

// ID répond à « où en est-on ? » : la place des nombres et les coups joués.
func (p Puzzle) ID() string {
	return fmt.Sprintf("%d %d", p.cells[:p.rows*p.cols], p.played)
}
