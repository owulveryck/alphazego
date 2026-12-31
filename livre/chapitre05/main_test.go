package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Jouer un coup donne un nouveau plateau. L'ancien ne change pas.
func ExampleBoard_Play() {
	before := NewBoard().Play(0)
	after := before.Play(4)
	fmt.Print(before, "\n", after)
	// Output:
	//  X 2 3
	//  4 5 6
	//  7 8 9
	//
	//  X 2 3
	//  4 O 6
	//  7 8 9
}

// Les trois questions, sur une partie en cours. Les cases sont comptées de 0 à 8.
func ExampleBoard_Moves() {
	b := NewBoard()
	for _, cell := range []int{0, 1, 4, 8, 3, 5} {
		b = b.Play(cell)
	}
	fmt.Print(b)
	fmt.Println(b.Moves(), b.Over(), b.Winner())
	// Output:
	//  X O 3
	//  X X O
	//  7 8 O
	// [2 6 7] false .
}

// Le compte de toutes les parties vérifie les règles d'un seul coup.
func ExampleCountAll() {
	fmt.Print(CountAll(NewBoard()).Report())
	// Output:
	// coup   chemins
	//    1         9
	//    2        72
	//    3       504
	//    4      3024
	//    5     15120
	//    6     54720
	//    7    148176
	//    8    200448
	//    9    127872
	// tout    549945
	//
	// Parties finies : 255168
	//   gagnées par X : 131184
	//   gagnées par O :  77904
	//   match nul     :  46080
}

// Une partie complète. Trois réponses sont refusées : une case prise, un mot, et un
// nombre trop grand.
func ExampleMatch() {
	if err := Match(strings.NewReader("1 4 1 deux 12 2 5 3")); err != nil {
		fmt.Println(err)
	}
	// Output:
	//  1 2 3
	//  4 5 6
	//  7 8 9
	// Au tour de X. Quelle case ?  X 2 3
	//  4 5 6
	//  7 8 9
	// Au tour de O. Quelle case ?  X 2 3
	//  O 5 6
	//  7 8 9
	// Au tour de X. Quelle case ? Coup impossible : tapez le numéro d'une case vide.
	//  X 2 3
	//  O 5 6
	//  7 8 9
	// Au tour de X. Quelle case ? Coup impossible : tapez le numéro d'une case vide.
	//  X 2 3
	//  O 5 6
	//  7 8 9
	// Au tour de X. Quelle case ? Coup impossible : tapez le numéro d'une case vide.
	//  X 2 3
	//  O 5 6
	//  7 8 9
	// Au tour de X. Quelle case ?  X X 3
	//  O 5 6
	//  7 8 9
	// Au tour de O. Quelle case ?  X X 3
	//  O O 6
	//  7 8 9
	// Au tour de X. Quelle case ?  X X X
	//  O O 6
	//  7 8 9
	// X a gagné.
}

func TestMatchEnds(t *testing.T) {
	if err := Match(strings.NewReader("1 2 3 5 4 6 8 7 9")); err != nil {
		t.Errorf("match nul : %v", err)
	}
	if err := Match(strings.NewReader("1 2")); err == nil {
		t.Error("une partie interrompue doit donner une erreur")
	}
}

// Chacune des huit lignes gagne, pour les deux joueurs, et la partie s'arrête.
func TestWinner(t *testing.T) {
	for _, player := range []Player{Cross, Circle} {
		for _, line := range lines {
			b := NewBoard()
			for _, cell := range line {
				b.cells[cell] = player
			}
			if b.Winner() != player || !b.Over() || b.Moves() != nil {
				t.Errorf("la ligne %v ne gagne pas pour %s", line, player)
			}
		}
	}
	if !slices.Equal(NewBoard().Moves(), []int{0, 1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Error("au départ, les neuf cases sont permises")
	}
}
