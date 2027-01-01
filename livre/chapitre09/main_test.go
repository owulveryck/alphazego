package main

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
)

// Sur le morpion habituel, deviner ou demander donne le même résultat : aucune
// épreuve ne pouvait montrer la limite de l'ancien moteur.
func ExampleReport() {
	Report("Morpion habituel", tictactoe.NewBoard(), []int{30}, 1)
	Report("Morpion à deux signes", tictactoe.NewDouble(), []int{30, 100}, 1)
	// Output:
	// Morpion habituel, examen de 3191 plateaux :
	// essais  il devine  il demande
	//     30       92.9       92.9
	// Morpion à deux signes, examen de 2497 plateaux :
	// essais  il devine  il demande
	//     30       65.6       93.2
	//    100       66.5       98.1
}

// Entre joueurs parfaits : match nul au morpion habituel, et victoire des croix
// quand on pose deux signes à la suite.
func ExampleExam() {
	_, value := Exam(tictactoe.NewBoard())
	_, double := Exam(tictactoe.NewDouble())
	fmt.Println("morpion habituel :", value)
	fmt.Println("à deux signes :", double)
	// Output:
	// morpion habituel : 0
	// à deux signes : 1
}

// Avec 1 000 essais, le nouveau moteur ne se trompe presque jamais : selon la
// graine du hasard, sur zéro, un ou deux plateaux parmi 2 497.
func TestGradeDouble(t *testing.T) {
	exam, _ := Exam(tictactoe.NewDouble())
	for seed := range int64(2) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			if got := Grade(exam, 1000, false, rand.New(rand.NewSource(seed))); got < 0.999 {
				t.Errorf("note %.4f", got)
			}
		})
	}
}
