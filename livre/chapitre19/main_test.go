package main

import (
	"math"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre18/negotiation"
)

func ExampleOffers() {
	Offers(Average, []int{1}, []int{1000})
	Offers(Best, []int{1}, []int{10000})
	// Output:
	//      1    800 €      700 €
	//      1    800 €      800 €
}

// Vingt négociations suffisent à changer les notes : l'entraînement entier en demande 5 000.
func TestCompareLearns(t *testing.T) {
	exam := Exam(20)
	nets := Compare([]Method{{"essai", Best, 4}}, exam, []int{0, 20}, 1)
	fresh := NewNet(64, rand.New(rand.NewSource(1)))
	if len(nets) != 1 || Grade(exam, Alone(nets[0])) == Grade(exam, Alone(fresh)) {
		t.Error("le réseau n'a pas changé")
	}
}

// L'arbitre a 100 sur 100, et ne perd rien.
func TestGradePerfect(t *testing.T) {
	score := Grade(Exam(50), func(d negotiation.Deal) int {
		for i := range d.PossibleMoves() {
			if d.Loss(i) < 1e-6 {
				return i
			}
		}
		return 0
	})
	if math.Abs(score.Perfect-100) > 1e-6 || score.Loss > 1e-6 {
		t.Errorf("note %v", score)
	}
}

// Les 16 nombres sont entre 0 et 1, et le choix 11 est « accepter ».
func TestInputs(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for range 200 {
		d := Random(rng)
		for _, s := range []negotiation.Deal{d, d.Offer(700)} {
			if in := Inputs(s); len(in) != 16 {
				t.Fatalf("%d nombres", len(in))
			}
			for i, x := range Inputs(s) {
				if x < 0 || x > 1 {
					t.Fatalf("nombre %d : %v", i, x)
				}
			}
			open := 0
			for _, ok := range allowed(s) {
				if ok {
					open++
				}
			}
			if open != len(s.PossibleMoves()) {
				t.Fatalf("%d choix permis, %d possibles", open, len(s.PossibleMoves()))
			}
		}
	}
}

// Une leçon garde le gain de chacun, et la préférence tombe sur le bon choix.
func TestTranslate(t *testing.T) {
	d := negotiation.New(negotiation.Rules{Offers: 1, Step: 100, A: negotiation.Person{Patience: 0.9, Fallback: 150}, B: negotiation.Person{Patience: 0.9, Fallback: 150}}).Offer(800)
	lesson := Translate(d, []float64{0.75, 0.25}, d.Accept())
	if lesson.Mine.Value != 0.2 || lesson.Theirs.Value != 0.8 || lesson.Mine.Policy[11] != 0.75 || lesson.Mine.Policy[12] != 0.25 {
		t.Errorf("leçon %+v", lesson)
	}
}

// Play retourne une leçon par choix, et aucune après la fin.
func TestPlay(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	l := &Learner{net: NewNet(8, rng), search: Best, opening: 2, rng: rng}
	for range 5 {
		lessons := l.Play()
		if len(lessons) == 0 || len(lessons) > 8 {
			t.Errorf("%d leçons", len(lessons))
		}
	}
	policy, gains := l.net.Evaluate(Random(rng).Offer(500))
	if len(policy) != 2 || len(gains) != 2 {
		t.Errorf("avis %v %v", policy, gains)
	}
}

// Le hasard ne se mêle qu'au premier instinct.
func TestDaring(t *testing.T) {
	d := &Daring{Evaluator: Money{}, rng: rand.New(rand.NewSource(1))}
	s := Random(rand.New(rand.NewSource(1)))
	first, _ := d.Evaluate(s)
	second, _ := d.Evaluate(s)
	if first[0] == second[0] {
		t.Error("le premier instinct n'a pas changé")
	}
	if _, gains := d.Evaluate(s.Offer(500).Accept()); gains[decision.ActorID(1)] != 0.5 {
		t.Errorf("gains %v", gains)
	}
}
