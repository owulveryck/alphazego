package main

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// Les croix menacent d'aligner 1, 2 et 3. Le moteur joue les ronds, et bloque.
func ExampleSearch() {
	b := NewBoard().Play(0).Play(4).Play(1)
	root := Search(b, 1000, rand.New(rand.NewSource(1)))
	fmt.Print(b, root.Notebook())
	fmt.Println("Le moteur joue en", root.Best().cell+1)
	// Output:
	//  X X 3
	//  4 O 6
	//  7 8 9
	// case  essais  points
	//    3     711    58 %
	//    4      69    27 %
	//    6      61    25 %
	//    7      72    28 %
	//    8      42    14 %
	//    9      45    17 %
	// Le moteur joue en 3
}

// Il bloque à chaque fois, et prend la victoire quand elle est là.
func TestSearchBlocksAndWins(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	threat := NewBoard().Play(0).Play(4).Play(1) // les ronds doivent jouer en 2
	win := threat.Play(3).Play(8)                // les ronds gagnent en 5
	for range 50 {
		if got := Search(threat, 1000, rng).Best().cell; got != 2 {
			t.Fatalf("le moteur joue en %d au lieu de bloquer en 2", got)
		}
		if got := Search(win, 1000, rng).Best().cell; got != 5 {
			t.Fatalf("le moteur joue en %d au lieu de gagner en 5", got)
		}
	}
}

// Une victoire compte pour celui qui a joué le coup, un match nul pour les deux.
func TestBackpropagate(t *testing.T) {
	root := newRoot(NewBoard())
	x := expand(root)
	o := expand(x)
	backpropagate(o, Cross)
	backpropagate(o, Nobody)
	if x.wins != 1.5 || o.wins != 0.5 {
		t.Errorf("X = %g, O = %g, attendu 1,5 et 0,5", x.wins, o.wins)
	}
	if root.visits != 2 || x.visits != 2 || o.visits != 2 {
		t.Errorf("essais : %g %g %g, attendu 2 partout", root.visits, x.visits, o.visits)
	}
}

// Avec un seul essai, le moteur joue dans la première case vide : on le bat.
func ExampleMatch() {
	rng := rand.New(rand.NewSource(1))
	if err := Match(strings.NewReader("5 3 7"), Circle, 1, rng); err != nil {
		fmt.Println(err)
	}
	// Output:
	// case  essais  points
	//    1       1   100 %
	// Le moteur joue en 1.
	//  X 2 3
	//  4 5 6
	//  7 8 9
	// Vous jouez O. Quelle case ? case  essais  points
	//    2       1   100 %
	// Le moteur joue en 2.
	//  X X 3
	//  4 O 6
	//  7 8 9
	// Vous jouez O. Quelle case ? case  essais  points
	//    4       1   100 %
	// Le moteur joue en 4.
	//  X X O
	//  X O 6
	//  7 8 9
	// Vous jouez O. Quelle case ?  X X O
	//  X O 6
	//  O 8 9
	// Vous avez gagné.
}

func TestMatchEnds(t *testing.T) {
	for _, answers := range []string{"1 1 2 4 6 7 8 9", "2 4 5 7 9"} {
		if err := Match(strings.NewReader(answers), Cross, 1, rand.New(rand.NewSource(1))); err != nil {
			t.Errorf("%q : %v", answers, err)
		}
	}
	if err := Match(strings.NewReader(""), Cross, 10, rand.New(rand.NewSource(1))); err == nil {
		t.Error("une partie interrompue doit donner une erreur")
	}
}

// Même avec 100 essais, le moteur bat presque toujours le hasard.
func ExampleReport() {
	Report(1000, []int{1, 100}, rand.New(rand.NewSource(1)))
	// Output:
	// Sur 1000 parties contre le hasard :
	// essais  gagnées  nulles  perdues
	//      1      596      48      356
	//    100      909      65       26
}
