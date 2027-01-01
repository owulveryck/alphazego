// Package tictactoe contient les règles du morpion, celles du chapitre 5, et leurs
// réponses aux questions du package decision. Il ne sait pas qu'un moteur existe.
package tictactoe

import (
	"fmt"
	"slices"
	"strings"

	"github.com/owulveryck/alphazego/livre/chapitre08/decision"
)

// Player est un joueur, ou personne.
type Player int

const (
	Nobody Player = 0 // personne : une case vide, ou une partie sans gagnant
	Cross  Player = 1 // les croix, qui commencent
	Circle Player = 2 // les ronds
)

// String donne le signe du joueur, tel qu'on l'écrit sur le plateau.
func (p Player) String() string {
	return [...]string{".", "X", "O"}[p]
}

// opponent retourne l'autre joueur.
func (p Player) opponent() Player {
	if p == Cross {
		return Circle
	}
	return Cross
}

// Board est une feuille de papier : les neuf cases, et à qui le tour. Les cases
// vont de 0 à 8, de gauche à droite puis de haut en bas.
type Board struct {
	cells [9]Player
	next  Player
}

// NewBoard retourne une feuille vide. Les croix commencent.
func NewBoard() Board {
	return Board{next: Cross}
}

// lines donne les huit façons d'aligner trois signes.
var lines = [8][3]int{
	{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, // les rangées
	{0, 3, 6}, {1, 4, 7}, {2, 5, 8}, // les colonnes
	{0, 4, 8}, {2, 4, 6}, // les diagonales
}

// Winner répond à « qui a gagné ? » : celui qui a aligné trois signes, ou personne.
func (b Board) Winner() Player {
	for _, l := range lines {
		p := b.cells[l[0]]
		if p != Nobody && p == b.cells[l[1]] && p == b.cells[l[2]] {
			return p
		}
	}
	return Nobody
}

// Over répond à « la partie est-elle finie ? » : oui si quelqu'un a gagné, ou s'il
// ne reste aucune case vide.
func (b Board) Over() bool {
	return b.Winner() != Nobody || !slices.Contains(b.cells[:], Nobody)
}

// Moves répond à « quels coups sont permis ? » : les cases vides, ou rien si la
// partie est finie.
func (b Board) Moves() []int {
	var moves []int
	if b.Over() {
		return moves
	}
	for cell, p := range b.cells {
		if p == Nobody {
			moves = append(moves, cell)
		}
	}
	return moves
}

// Play joue dans une case, et retourne le plateau d'après. Go passe b par copie :
// le plateau d'origine ne change pas.
func (b Board) Play(cell int) Board {
	b.cells[cell] = b.next
	b.next = b.next.opponent()
	return b
}

// String dessine le plateau. Une case vide montre son numéro, de 1 à 9.
func (b Board) String() string {
	var s strings.Builder
	for cell, p := range b.cells {
		if p == Nobody {
			fmt.Fprintf(&s, " %d", cell+1)
		} else {
			fmt.Fprintf(&s, " %s", p)
		}
		if cell%3 == 2 {
			fmt.Fprintln(&s)
		}
	}
	return s.String()
}

// Les réponses aux quatre questions.

// CurrentActor répond à « qui doit agir ? » : 1 pour les croix, 2 pour les ronds.
func (b Board) CurrentActor() decision.ActorID {
	return decision.ActorID(b.next)
}

// PossibleMoves répond à « que peut-il faire ? » : un plateau par coup permis.
func (b Board) PossibleMoves() []decision.State {
	var states []decision.State
	for _, cell := range b.Moves() {
		states = append(states, b.Play(cell))
	}
	return states
}

// Evaluate répond à « est-ce fini, et qu'a-t-on gagné ? ».
func (b Board) Evaluate() decision.ActorID {
	if !b.Over() {
		return decision.Undecided
	}
	if b.Winner() == Nobody {
		return decision.Stalemate
	}
	return decision.ActorID(b.Winner())
}

// ID répond à « où en est-on ? » : les neuf cases et le tour, par exemple
// « X...O.... X ».
func (b Board) ID() string {
	var s strings.Builder
	for _, p := range b.cells {
		s.WriteString(p.String())
	}
	return s.String() + " " + b.next.String()
}
