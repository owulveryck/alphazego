// Package tictactoe contient les règles du morpion, celles du chapitre 5, et une
// variante où l'on pose deux signes à la suite. Il ne sait pas qu'un moteur existe.
package tictactoe

import (
	"fmt"
	"slices"
	"strings"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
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

// Board est une feuille de papier : les neuf cases, à qui le tour, et qui vient de
// jouer. Les cases vont de 0 à 8, de gauche à droite puis de haut en bas.
type Board struct {
	cells    [9]Player
	next     Player // celui dont c'est le tour
	previous Player // celui qui vient de jouer
	marks    int    // combien de signes on pose à chaque tour : 1, ou 2
	left     int    // combien il en reste à poser dans ce tour
}

// NewBoard retourne une feuille vide, pour le morpion habituel.
func NewBoard() Board {
	return Board{next: Cross, marks: 1, left: 1}
}

// NewDouble retourne une feuille vide, pour le morpion à deux signes. Les croix en
// posent un seul pour commencer. Ensuite, chacun en pose deux à la suite.
func NewDouble() Board {
	return Board{next: Cross, marks: 2, left: 1}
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
	b.previous = b.next
	b.left--
	if b.left == 0 { // le tour est fini : à l'autre
		b.next, b.left = b.next.opponent(), b.marks
	}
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

// Les réponses aux cinq questions.

// CurrentActor répond à « qui doit agir ? » : 1 pour les croix, 2 pour les ronds.
func (b Board) CurrentActor() decision.ActorID {
	return decision.ActorID(b.next)
}

// PreviousActor répond à « qui vient d'agir ? ». Ce n'est pas toujours l'autre.
func (b Board) PreviousActor() decision.ActorID {
	return decision.ActorID(b.previous)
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

// ID répond à « où en est-on ? » : les neuf cases, le tour, et combien de signes il
// reste à poser, par exemple « X...O.... O1 ».
func (b Board) ID() string {
	var s strings.Builder
	for _, p := range b.cells {
		s.WriteString(p.String())
	}
	return fmt.Sprintf("%s %s%d", s.String(), b.next, b.left)
}
