package main

import (
	"fmt"
	"math/rand"
	"testing"
)

// L'arbitre connaît la solution : au morpion, deux joueurs parfaits font match nul.
func ExampleSolve() {
	positions := Solve(NewBoard())
	fmt.Println(len(positions), "positions en cours")
	fmt.Println(len(Exam(positions)), "où l'on peut se tromper")
	for _, p := range positions {
		switch p.board {
		case NewBoard():
			fmt.Println("départ :", p.value, p.best)
		case NewBoard().Play(0):
			fmt.Println("après un coin :", p.value, p.best)
		}
	}
	// Output:
	// 4520 positions en cours
	// 3191 où l'on peut se tromper
	// après un coin : 0 [4]
	// départ : 0 [0 1 2 3 4 5 6 7 8]
}

// Avec 100 essais, le moteur juste a au moins 95 sur 100. Les deux autres, non.
func TestGrade(t *testing.T) {
	exam := Exam(Solve(NewBoard()))
	if got := Chance(exam); got < 0.39 || got > 0.41 {
		t.Errorf("note du hasard : %.3f, attendu 0,40", got)
	}
	for mistake, want := range map[Mistake][2]float64{None: {0.95, 1}, WrongWinner: {0, 0.1}, SharedNodes: {0.75, 0.9}} {
		if got := Grade(exam, 100, mistake, rand.New(rand.NewSource(1))); got < want[0] || got > want[1] {
			t.Errorf("erreur %d : note %.3f, attendu entre %.2f et %.2f", mistake, got, want[0], want[1])
		}
	}
}

// books compte les carnets dont le total ne tombe pas juste : une ligne doit avoir
// autant d'essais que celles du carnet d'après, plus un, celui qui l'a créée.
func books(n *Node, first bool) int {
	if len(n.children) == 0 {
		return 0
	}
	wrong, total := 0, 1.0
	if first {
		total = 0 // la racine n'est créée par aucun essai
	}
	for _, child := range n.children {
		total += child.visits
		wrong += books(child, false)
	}
	if total != n.visits {
		wrong++
	}
	return wrong
}

// Ce compte trouve la seconde erreur sans arbitre.
func TestBooksAddUp(t *testing.T) {
	if got := books(Search(NewBoard(), 1000, None, rand.New(rand.NewSource(1))), true); got != 0 {
		t.Errorf("moteur juste : %d carnets faux", got)
	}
	// La première erreur se trompe de points, pas d'essais : ce compte ne la voit pas.
	if got := books(Search(NewBoard(), 1000, WrongWinner, rand.New(rand.NewSource(1))), true); got != 0 {
		t.Errorf("mauvais gagnant : %d carnets faux", got)
	}
	if got := books(Search(NewBoard(), 1000, SharedNodes, rand.New(rand.NewSource(1))), true); got == 0 {
		t.Error("lignes partagées : le compte devrait être faux")
	}
}

// Contre le hasard, la seconde erreur se voit à peine.
func ExampleReportRandom() {
	ReportRandom(200, 100, 1)
	// Output:
	// Sur 200 parties contre le hasard, avec 100 essais :
	// moteur    gagnées  nulles  perdues
	// juste         184       8        8
	// erreur 1        4       8      188
	// erreur 2      170      26        4
}

// L'arbitre, lui, la voit : la note baisse quand on ajoute des essais.
func ExampleReportGrades() {
	ReportGrades(Exam(Solve(NewBoard())), []int{30, 100}, 1)
	// Output:
	// Coups parfaits (au hasard : 40 %)
	// essais    juste  erreur 1  erreur 2
	//     30   92.9 %    4.7 %   87.3 %
	//    100   97.1 %    2.0 %   84.6 %
}

// Sans arbitre, un moteur juste bat le même moteur moins patient. Un moteur faux
// perd plus souvent qu'il ne gagne : le temps en plus lui nuit.
func ExampleReportDuel() {
	ReportDuel(200, 300, 30, 1)
	// Output:
	// Le même moteur, 300 essais contre 30, sur 200 parties :
	// moteur    gagnées  nulles  perdues
	// juste          97      95        8
	// erreur 1       48      42      110
	// erreur 2       44      82       74
}
