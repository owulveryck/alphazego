package negotiation_test

import (
	"fmt"

	"github.com/owulveryck/alphazego/decision/samples/negotiation"
	"github.com/owulveryck/alphazego/mcts"
)

// À la dernière offre, A propose juste assez pour battre la BATNA de B.
func ExampleNegotiation_Equilibrium() {
	n, err := negotiation.New(negotiation.Params{
		Units:     10,
		MaxRounds: 1,
		Discount:  [2]float64{0.9, 0.9},
		BATNA:     [2]float64{0.15, 0.35},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(n.Equilibrium())
	// Output: tour 1 : B accepte A=6 B=4
}

// Quand les BATNA dépassent ensemble la valeur à partager, aucun accord ne
// convient aux deux parties.
func ExampleNegotiation_Equilibrium_noDeal() {
	n, err := negotiation.New(negotiation.Params{
		Units:     10,
		MaxRounds: 1,
		Discount:  [2]float64{1, 1},
		BATNA:     [2]float64{0.55, 0.55},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(n.Equilibrium())
	// Output: tour 1 : B refuse, échec de la négociation
}

// Le MCTS choisit la première offre de A.
func ExampleEvaluator() {
	n, err := negotiation.New(negotiation.Params{
		Units:     4,
		MaxRounds: 1,
		Discount:  [2]float64{1, 1},
		BATNA:     [2]float64{0, 0.4},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(n)
	fmt.Println(mcts.NewAlphaMCTS(negotiation.Evaluator{}, 1.5).RunMCTS(n, 10000))
	// Output:
	// tour 1 : A doit proposer
	// tour 1 : A propose A=2 B=2
}
