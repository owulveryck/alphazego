package tictactoe

import "fmt"

// Le morpion répond aux questions, au départ puis à la fin d'une partie.
func ExampleBoard() {
	b := NewBoard()
	fmt.Println(b.ID(), "acteur", b.CurrentActor(), "suites", len(b.PossibleMoves()), "issue", b.Evaluate())
	for _, cell := range []int{0, 4, 1, 3, 2} { // les croix alignent 1, 2 et 3
		b = b.Play(cell)
	}
	fmt.Println(b.ID(), "acteur", b.CurrentActor(), "suites", len(b.PossibleMoves()), "issue", b.Evaluate())
	// Output:
	// ......... X1 acteur 1 suites 9 issue 0
	// XXXOO.... O1 acteur 2 suites 0 issue 1
}

// Un plateau plein, sans alignement : personne ne gagne.
func ExampleBoard_Evaluate() {
	b := NewBoard()
	for _, cell := range []int{0, 1, 2, 4, 3, 5, 7, 6, 8} {
		b = b.Play(cell)
	}
	fmt.Printf("%sissue %d\n", b, b.Evaluate())
	// Output:
	//  X O X
	//  X O O
	//  O X X
	// issue -1
}

// Au morpion à deux signes, celui qui doit agir est parfois celui qui vient d'agir.
func ExampleNewDouble() {
	b := NewDouble()
	for _, cell := range []int{4, 0, 2, 1, 7} {
		b = b.Play(cell)
		fmt.Println("case", cell+1, ": joué par", b.PreviousActor(), "au tour de", b.CurrentActor())
	}
	// Output:
	// case 5 : joué par 1 au tour de 2
	// case 1 : joué par 2 au tour de 2
	// case 3 : joué par 2 au tour de 1
	// case 2 : joué par 1 au tour de 1
	// case 8 : joué par 1 au tour de 2
}
