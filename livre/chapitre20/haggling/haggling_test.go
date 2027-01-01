package haggling_test

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre20/haggling"
)

func usual(worth int) *haggling.Sale {
	return haggling.New(4, worth, haggling.Usual.Secrets())
}

// Un vendeur dont le minimum est de 800 €, devant une première offre de 400 €.
func ExampleSeller_Answer() {
	seller := haggling.Seller{Habits: haggling.Usual, Floor: 800}
	ask, leaves := seller.Answer(haggling.Talk{First: 400, Offer: 400, Ask: haggling.Price})
	fmt.Printf("il demande %d €, et s'en va %.0f fois sur 100\n", ask, 100*leaves)
	// Output: il demande 900 €, et s'en va 30 fois sur 100
}

// Sa réponse trahit en partie son secret.
func ExampleSale_Answers() {
	answers, chances := usual(1000).Offer(600).Answers()
	for i, next := range answers {
		_, belief := next.Belief()
		fmt.Printf("%-15s %2.0f %%  ", next.ID(), 100*chances[i])
		for _, chance := range belief {
			fmt.Printf("%4.0f", 100*chance)
		}
		fmt.Println()
	}
	// Output:
	// 600 ? 850.      12 %   100   0   0   0   0   0   0   0
	// 600 ? 900.      43 %     0  26  25  25  24   0   0   0
	// 600 ? 950.      29 %     0   0   0   0   0  34  33  33
	// 600 ? il part   15 %     4   7  10  12  14  16  18  19
}

func ExampleExpected() {
	for _, choose := range []haggling.Strategy{
		haggling.Perfect(haggling.Average), haggling.Perfect(haggling.Hope), haggling.Split(500), haggling.List(600, 650, 700, 750),
	} {
		saved, sales := haggling.Expected(usual(1000), choose)
		fmt.Printf("%.0f € %.0f %%\n", saved, 100*sales)
	}
	// Output:
	// 165 € 54 %
	// 86 € 24 %
	// 145 € 66 %
	// 154 € 65 %
}

// Dans toutes les situations, les chances des réponses font 1, et ce que l'on croit aussi.
func TestChancesAddUp(t *testing.T) {
	var check func(s *haggling.Sale, depth int)
	check = func(s *haggling.Sale, depth int) {
		if depth == 0 {
			return
		}
		if s.Waiting() {
			sum := 0.0
			for _, chance := range s.Probabilities() {
				sum += chance
			}
			if math.Abs(sum-1) > 1e-9 || len(s.Probabilities()) != len(s.PossibleMoves()) {
				t.Fatalf("%s : %v", s.ID(), sum)
			}
		} else if s.Probabilities() != nil {
			t.Fatalf("%s : l'acheteur choisit", s.ID())
		}
		_, belief := s.Belief()
		sum := 0.0
		for _, chance := range belief {
			sum += chance
		}
		if math.Abs(sum-1) > 1e-9 {
			t.Fatalf("%s : on croit %v", s.ID(), sum)
		}
		for _, next := range s.PossibleMoves() {
			check(next.(*haggling.Sale), depth-1)
		}
	}
	check(usual(1000), 4)
}

// Croire au bon vendeur redonne la stratégie parfaite, et se tromper coûte.
func TestBelieving(t *testing.T) {
	best, _ := haggling.Expected(usual(1000), haggling.Perfect(haggling.Average))
	same, _ := haggling.Expected(usual(1000), haggling.Believing(usual(1000), haggling.Perfect(haggling.Average)))
	if math.Abs(best-same) > 1e-9 {
		t.Errorf("%v et %v", best, same)
	}
	placid := haggling.Usual
	placid.Offense = 0
	wrong, _ := haggling.Expected(usual(1000), haggling.Believing(haggling.New(4, 1000, placid.Secrets()), haggling.Perfect(haggling.Average)))
	if wrong >= best {
		t.Errorf("se tromper rapporte %v, et %v sans erreur", wrong, best)
	}
}

// Les discussions tirées au sort rapportent en moyenne ce qu'annonce le calcul.
func TestMeet(t *testing.T) {
	rng, choose := rand.New(rand.NewSource(1)), haggling.Perfect(haggling.Average)
	want, _ := haggling.Expected(usual(1000), choose)
	sum := 0.0
	const times = 5000
	for range times {
		steps := haggling.Meet(usual(1000), choose, rng)
		sum += float64(steps[len(steps)-1].Saved())
	}
	if got := sum / times; math.Abs(got-want) > 10 {
		t.Errorf("%.1f € au lieu de %.1f", got, want)
	}
}

// Une réponse impossible ne fait rien apprendre, et ne bloque rien.
func TestReplay(t *testing.T) {
	stubborn := haggling.Usual
	stubborn.Concession = 0
	real := haggling.New(4, 1000, stubborn.Secrets())
	rng := rand.New(rand.NewSource(3))
	steps := haggling.Meet(real, haggling.List(500, 550, 600), rng)
	after, ok := usual(1000).Replay(steps[len(steps)-1])
	if _, belief := after.Belief(); len(belief) != 8 {
		t.Errorf("%v %v", after.ID(), ok)
	}
	if _, ok := usual(1000).Replay(usual(1000).Offer(900).Close()); !ok {
		t.Error("l'acheteur a arrêté : le vendeur n'a rien dit d'impossible")
	}
}

func TestQuestions(t *testing.T) {
	s := usual(900)
	if s.CurrentActor() != haggling.Buyer || s.PreviousActor() != haggling.SellerActor || s.Evaluate() != decision.Undecided {
		t.Error("l'acheteur commence")
	}
	if s.Offer(500).CurrentActor() != haggling.SellerActor {
		t.Error("le vendeur répond")
	}
	// Un vélo à 1 000 € qui n'en vaut que 900 ne s'achète pas.
	if end := s.Close(); end.Bought() || end.Saved() != 0 || end.Evaluate() != decision.Stalemate || len(end.PossibleMoves()) != 0 {
		t.Errorf("fin : %v", end.ID())
	}
	for _, move := range s.PossibleMoves() {
		if offer := move.(*haggling.Sale).Talk().Offer; offer > 900 {
			t.Errorf("offre de %d €", offer)
		}
	}
	if policy, gains := (haggling.Money{}).Evaluate(s); len(policy) != len(s.PossibleMoves()) || gains[haggling.Buyer] != 0 {
		t.Errorf("avis %v %v", policy, gains)
	}
}
