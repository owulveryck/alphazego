package purchase_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre20/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre23/sellers"
	"github.com/owulveryck/alphazego/livre/chapitre24/purchase"
)

// fixed est un vendeur écrit à la main : il accepte 60 % et plus, une fois sur deux. Le
// reste du temps, il demande 90 %, ou refuse.
func fixed(s sellers.Situation) []float64 {
	chances := make([]float64, sellers.Replies)
	if s.Offer >= 12 {
		chances[sellers.Yes] = 0.5
	}
	if s.Offer < 18 {
		chances[sellers.Ask(18)] = 0.25
	}
	chances[sellers.No] = 1 - chances[sellers.Yes] - chances[sellers.Ask(18)]
	return chances
}

// Une offre à 60 % : 40 % d'économie une fois sur deux, et 10 % une fois sur quatre.
func ExampleBest() {
	p := purchase.New(purchase.Rules{Seller: fixed, Band: 3, Offers: 1})
	choice, saved := purchase.Best(p)
	fmt.Printf("%d %% : %.3f\n", 5*choice.Level(), saved)
	// Output: 60 % : 0.225
}

func ExamplePlan() {
	levels, _ := purchase.Plan(purchase.New(purchase.Rules{Seller: fixed, Band: 3, Offers: 2}))
	fmt.Println(levels)
	// Output: [12 13]
}

// La recherche trouve l'offre que donne le calcul entier.
func TestSearch(t *testing.T) {
	p := purchase.New(purchase.Rules{Seller: fixed, Band: 3, Offers: 1})
	if got := mcts.Search(p, 20000, purchase.Money{}).Best().State.(*purchase.Purchase).Level(); got != 12 {
		t.Errorf("offre à %d %%", 5*got)
	}
}

// La règle ferme les offres jamais observées, et laisse toujours payer le prix.
func TestKnown(t *testing.T) {
	p := purchase.New(purchase.Rules{Seller: fixed, Band: 3, Offers: 2, Known: func(s sellers.Situation) bool { return s.Offer == 10 }})
	if moves := p.PossibleMoves(); len(moves) != 2 || moves[0].(*purchase.Purchase).Level() != 10 {
		t.Errorf("%d choix", len(moves))
	}
	if after := p.Offer(10).Hear(sellers.No).PossibleMoves(); len(after) != 1 || after[0].Evaluate() == decision.Undecided {
		t.Errorf("%d choix après un refus", len(after))
	}
}

func TestQuestions(t *testing.T) {
	p := purchase.New(purchase.Rules{Seller: fixed, Band: 3, Offers: 2})
	asked := p.Offer(8)
	if p.CurrentActor() != purchase.Buyer || asked.CurrentActor() != purchase.Seller || asked.PreviousActor() != purchase.Buyer {
		t.Error("qui agit ?")
	}
	sum := 0.0
	for _, chance := range asked.Probabilities() {
		sum += chance
	}
	if math.Abs(sum-1) > 1e-9 || len(asked.Probabilities()) != len(asked.PossibleMoves()) || p.Probabilities() != nil {
		t.Errorf("chances %v", asked.Probabilities())
	}
	countered := asked.Hear(sellers.Ask(18))
	if end := countered.Close(); math.Abs(end.Saved()-0.1) > 1e-9 || end.ID() != "40% ? 90%. fin" || len(end.PossibleMoves()) != 0 {
		t.Errorf("%s : %v", end.ID(), end.Saved())
	}
	if bought := asked.Hear(sellers.Yes); math.Abs(bought.Saved()-0.6) > 1e-9 || p.Saved() != 0 {
		t.Errorf("acheté : %v", bought.Saved())
	}
}
