package main

import (
	"fmt"
	"testing"
)

// L'arbre d'une décision à vous : ici, un parapluie.
func ExampleSituation_Draw() {
	umbrella := &Situation{where: "vous sortez", actor: "vous", choices: []Choice{
		{"prendre le parapluie", end("au sec", 1)},
		{"le laisser", &Situation{where: "sans parapluie", actor: "le ciel", choices: []Choice{
			{"pleuvoir", end("trempé", 0)},
			{"rester bleu", end("au sec, les mains libres", 2)},
		}}},
	}}
	fmt.Print(umbrella.Draw())
	// Output:
	// vous sortez
	//    vous : prendre le parapluie -> au sec, gain 1
	//    vous : le laisser
	//       le ciel : pleuvoir -> trempé, gain 0
	//       le ciel : rester bleu -> au sec, les mains libres, gain 2
}

// L'offre la plus basse n'est pas celle qui mène au meilleur prix.
func ExampleSituation_Summary() {
	fmt.Print(Bike.Summary())
	// Output:
	// proposer 500 € : 3 fins, gain de 0 à 50
	// proposer 700 € : 5 fins, gain de 0 à 300
	// proposer 850 € : 3 fins, gain de 0 à 150
}

// Une situation finie n'a pas d'acteur, une situation en cours en a un.
func TestBikeIsWellFormed(t *testing.T) {
	var check func(s *Situation)
	check = func(s *Situation) {
		if s.where == "" || s.Over() != (s.actor == "") {
			t.Errorf("situation mal décrite : %+v", s)
		}
		for _, c := range s.choices {
			check(c.next)
		}
	}
	check(Bike)
}
