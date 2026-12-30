package selfplay_test

import (
	"fmt"
	"math/rand"

	"github.com/owulveryck/alphazego/decision/samples/negotiation"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/selfplay"
)

// Avec le même budget de recherche, l'auto-jeu fait trouver l'équilibre.
func ExampleTrainer_Train() {
	n, err := negotiation.New(negotiation.Params{
		Units:     10,
		MaxRounds: 1,
		Discount:  [2]float64{0.9, 0.9},
		BATNA:     [2]float64{0.15, 0.15},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	table := selfplay.NewTable(negotiation.Evaluator{})
	fmt.Println("avant :", mcts.NewAlphaMCTS(table, 1.5).RunMCTS(n, 1000))

	trainer, err := selfplay.NewTrainer(table, selfplay.DefaultConfig(), rand.New(rand.NewSource(1)))
	if err != nil {
		fmt.Println(err)
		return
	}
	if err := trainer.Train(n, 3000); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("après :", mcts.NewAlphaMCTS(table, 1.5).RunMCTS(n, 1000))
	fmt.Println("équilibre :", n.Equilibrium())
	// Output:
	// avant : tour 1 : A propose A=7 B=3
	// après : tour 1 : A propose A=8 B=2
	// équilibre : tour 1 : B accepte A=8 B=2
}
