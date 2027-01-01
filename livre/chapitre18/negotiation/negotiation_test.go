package negotiation_test

import (
	"fmt"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre18/negotiation"
)

var artisan = negotiation.Person{Patience: 0.9, Fallback: 150}

func deal(offers int) negotiation.Deal {
	return negotiation.New(negotiation.Rules{Offers: offers, Step: 100, A: artisan, B: artisan})
}

// Attendre coûte 10 % à chaque refus.
func ExampleDeal_Worth() {
	d := deal(3).Offer(700)
	fmt.Println(d, ":", d.Worth(negotiation.B))
	d = d.Refuse().Offer(700)
	fmt.Println(d, ":", d.Worth(negotiation.A))
	// Output:
	// A propose : 700 € pour A, 300 € pour B : 300
	// B propose : 300 € pour A, 700 € pour B : 270
}

// Les deux négociateurs parfaits s'accordent dès la première offre.
func ExampleDeal_Perfect() {
	for offers := 1; offers <= 4; offers++ {
		fmt.Println(offers, deal(offers).Perfect())
	}
	// Output:
	// 1 B accepte : 800 € pour A, 200 € pour B
	// 2 B accepte : 200 € pour A, 800 € pour B
	// 3 B accepte : 800 € pour A, 200 € pour B
	// 4 B accepte : 300 € pour A, 700 € pour B
}

func ExampleDeal_Loss() {
	d := deal(1)
	fmt.Println(d.Loss(8), d.Loss(5), d.Loss(10))
	// Output: 0 300 650
}

// Le calcul qui part de la fin donne le même résultat que celui qui essaie tout.
func TestPerfectTriesEverything(t *testing.T) {
	var full func(d negotiation.Deal) negotiation.Deal
	full = func(d negotiation.Deal) negotiation.Deal {
		moves := d.PossibleMoves()
		if len(moves) == 0 {
			return d
		}
		me := d.CurrentActor()
		best := full(moves[0].(negotiation.Deal))
		for _, m := range moves[1:] {
			if end := full(m.(negotiation.Deal)); end.Gain(me) > best.Gain(me)+1e-9 {
				best = end
			}
		}
		return best
	}
	people := []negotiation.Person{{Patience: 0.9, Fallback: 150}, {Patience: 0.55, Fallback: 320}, {Patience: 1, Fallback: 0}}
	for offers := 1; offers <= 3; offers++ {
		for _, a := range people {
			for _, b := range people {
				d := negotiation.New(negotiation.Rules{Offers: offers, Step: 100, A: a, B: b})
				if got, want := d.Perfect().Gain(negotiation.A), full(d).Gain(negotiation.A); got < want-1e-6 {
					t.Errorf("%d offres, %v, %v : %v au lieu de %v", offers, a, b, got, want)
				}
			}
		}
	}
}

func TestQuestions(t *testing.T) {
	d := deal(1)
	if len(d.PossibleMoves()) != 11 || d.CurrentActor() != negotiation.A || d.PreviousActor() != negotiation.B || d.String() != "A doit proposer" {
		t.Errorf("départ : %v", d)
	}
	d = d.Offer(900)
	if !d.Answering() || len(d.PossibleMoves()) != 2 || d.OnTable() != 900 {
		t.Errorf("offre : %v", d)
	}
	end := d.Refuse()
	if end.Evaluate() != decision.Stalemate || end.Agreed() || end.Gain(negotiation.A) != 150 || end.Gain(negotiation.B) != 150 {
		t.Errorf("pas d'accord : %v", end)
	}
	if end.String() != "B refuse, pas d'accord" || end.Refusals() != 1 || end.Rules().Offers != 1 || len(end.PossibleMoves()) != 0 {
		t.Errorf("fin : %v", end)
	}
	if d.ID() == end.ID() || d.Evaluate() != decision.Undecided {
		t.Error("deux situations, un seul ID")
	}
}
