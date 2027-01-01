package main

import (
	"math"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre18/negotiation"
)

func ExampleBackward() {
	Backward(3)
	// Output:
	// 3 offres possibles, en partant de la dernière :
	// offre  propose  pour A  pour B
	//     3        A   800 €   200 €
	//     2        B   800 €   200 €
	//     1        A   800 €   200 €
}

func ExampleEndless() {
	Endless([][2]float64{{0.9, 0.9}, {0.9, 0.6}})
	// Output:
	// 300 offres possibles, à l'euro près, sans autre client :
	// patience de A  patience de B  pour A
	//           0.9            0.9   526 €
	//           0.9            0.6   869 €
}

func ExampleCompare() {
	Compare("La recherche :", Money{}, []int{1}, []int{1000})
	Compare("Avec l'arbitre :", Whisper{}, []int{1}, []int{1000})
	// Output:
	// La recherche :
	// offres  parfait       1000
	//      1    800 €      700 €
	// Avec l'arbitre :
	// offres  parfait       1000
	//      1    800 €      800 €
}

// Le calcul de Rubinstein : entre deux personnes, sans fin, celle qui commence garde
// (1 - patience de B) / (1 - patience de A × patience de B).
func TestRubinstein(t *testing.T) {
	for _, p := range [][2]float64{{0.9, 0.9}, {0.9, 0.6}, {0.6, 0.9}, {0.8, 0.7}} {
		end := negotiation.New(negotiation.Rules{Offers: 300, Step: 1, A: negotiation.Person{Patience: p[0]}, B: negotiation.Person{Patience: p[1]}}).Perfect()
		want := 1000 * (1 - p[1]) / (1 - p[0]*p[1])
		if math.Abs(float64(end.OnTable())-want) > 3 {
			t.Errorf("%v : %d € au lieu de %.1f", p, end.OnTable(), want)
		}
	}
}

// Quoi que l'arbitre souffle, les parts d'attention font 1.
func TestWhisper(t *testing.T) {
	d := between(2)
	for _, s := range []negotiation.Deal{d, d.Offer(500)} {
		policy, _ := Whisper{}.Evaluate(s)
		sum := 0.0
		for _, part := range policy {
			sum += part
		}
		if math.Abs(sum-1) > 1e-9 {
			t.Errorf("%v : somme %v", s, sum)
		}
	}
}
