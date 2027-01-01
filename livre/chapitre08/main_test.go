package main

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre08/tictactoe"
)

// Les mêmes épreuves qu'aux chapitres 6 et 7, en plus court : les mêmes nombres.
func ExampleCheck() {
	Check(200, []int{1, 10}, []int{30}, 1)
	// Output:
	// Sur 200 parties contre le hasard :
	// essais  gagnées  nulles  perdues
	//      1      117       8       75
	//     10      153      14       33
	//
	// L'examen de l'arbitre, sur 3191 plateaux :
	// essais  note sur 100
	//     30          92.9
}

// Les croix ont joué en 1 et 2, les ronds en 5. Le moteur bloque en 3.
func Example_think() {
	b := tictactoe.NewBoard().Play(0).Play(4).Play(1)
	next := think(b, 1000, rand.New(rand.NewSource(1)))
	fmt.Printf("%sLe moteur joue en %d.\n", next, played(b, next)+1)
	// Output:
	//  X X O
	//  4 O 6
	//  7 8 9
	// Le moteur joue en 3.
}

func ExampleMatch() {
	// Avec un seul essai, le moteur joue dans la première case libre.
	in := strings.NewReader("1 1 5 7 9")
	if err := Match(in, 1, rand.New(rand.NewSource(1))); err != nil {
		fmt.Println(err)
	}
	// Output:
	// 1 2 3
	//  4 5 6
	//  7 8 9
	// Vous jouez X. Quelle case ? Le moteur joue en 2.
	//  X O 3
	//  4 5 6
	//  7 8 9
	// Vous jouez X. Quelle case ? Coup impossible : tapez le numéro d'une case vide.
	//  X O 3
	//  4 5 6
	//  7 8 9
	// Vous jouez X. Quelle case ? Le moteur joue en 3.
	//  X O O
	//  4 X 6
	//  7 8 9
	// Vous jouez X. Quelle case ? Le moteur joue en 4.
	//  X O O
	//  O X 6
	//  X 8 9
	// Vous jouez X. Quelle case ?  X O O
	//  O X 6
	//  X 8 X
	// Vous avez gagné.
}

func TestMatch(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	if err := Match(strings.NewReader("1 1 2 3 4 5 6 7 8 9 1 2 3 4 5 6 7 8 9"), 1, rng); err != nil {
		t.Errorf("partie complète : %v", err)
	}
	if err := Match(strings.NewReader("1"), 1, rng); err == nil {
		t.Error("partie interrompue : une erreur est attendue")
	}
	b := tictactoe.NewBoard()
	if got := played(b, b); got != -1 {
		t.Errorf("aucun coup joué : %d", got)
	}
}
