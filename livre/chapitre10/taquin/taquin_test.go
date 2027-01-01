package taquin

import (
	"fmt"
	"math/rand"
)

// Le puzzle répond aux questions : d'abord mélangé, puis rangé.
func ExamplePuzzle() {
	p := New(2, 3, 10).Slide(4).Slide(3)
	fmt.Printf("%sacteur %d, vient d'agir %d, suites %d, issue %d\n", p, p.CurrentActor(), p.PreviousActor(), len(p.PossibleMoves()), p.Evaluate())
	p = p.Slide(4).Slide(5)
	fmt.Printf("%sissue %d, coups joués %d, suites %d\n", p, p.Evaluate(), p.Played(), len(p.PossibleMoves()))
	// Output:
	//   1  2  3
	//   .  4  5
	// acteur 1, vient d'agir 1, suites 2, issue 0
	//   1  2  3
	//   4  5  .
	// issue 1, coups joués 4, suites 0
}

// Sans solution, la partie s'arrête à la limite, sans gagnant.
func ExamplePuzzle_Evaluate() {
	p := New(3, 3, 2).Shuffle(9, rand.New(rand.NewSource(1)))
	for len(p.PossibleMoves()) > 0 {
		p = p.PossibleMoves()[0].(Puzzle)
	}
	fmt.Println("coups joués", p.Played(), "issue", p.Evaluate())
	fmt.Println("situation", p.ID(), len(p.Layout()))
	// Output:
	// coups joués 2 issue -1
	// situation [1 2 3 4 5 0 7 8 6] 2 25
}
