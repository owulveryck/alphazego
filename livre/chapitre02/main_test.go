package main

import (
	"fmt"
	"slices"
	"testing"
)

// Un seul coup gagne. Les deux autres perdent, si l'autre joue bien.
func ExampleReport() {
	fmt.Print(Report(EndGame))
	// Output:
	// il reste 1, 3 et 4
	//    jouer en 1 : 1
	//    jouer en 3 : -1
	//    jouer en 4 : -1
	//    coup parfait : jouer en 1
}

// Le même calcul, sans changement, sur le vélo du chapitre 1.
func ExampleReport_bike() {
	fmt.Print(Report(Bike))
	// Output:
	// le vélo est affiché 1 000 €
	//    proposer 500 € : 0
	//    proposer 700 € : 150
	//    proposer 850 € : 100
	//    coup parfait : proposer 700 €
}

// Une machine qui regarde un milliard de positions par seconde.
func ExampleSizes() {
	fmt.Print(Sizes(1e9))
	// Output:
	// À 1e+09 positions par seconde :
	//    morpion        moins d'une seconde
	//    puissance 4    1.3 heures
	//    dames (8 x 8)  15876 ans
	//    échecs         10^28 ans
	//    go             10^153 ans
}

// Quand tous les choix se valent, ils sont tous parfaits.
func TestPerfectWithTies(t *testing.T) {
	s := &Situation{where: "deux chemins", actor: "vous", choices: []Choice{
		{"à gauche", end("arrivé", 1)}, {"à droite", end("arrivé", 1)}, {"rester", end("perdu", 0)},
	}}
	if got := Perfect(s); !slices.Equal(got, []string{"à gauche", "à droite"}) {
		t.Errorf("coups parfaits : %q", got)
	}
}
