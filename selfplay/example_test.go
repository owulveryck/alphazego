package selfplay_test

import (
	"fmt"
	"math/rand"

	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
	"github.com/owulveryck/alphazego/decision/samples/negotiation"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/neural"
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

// Un réseau apprend le morpion par auto-jeu, avec une mémoire de 100 exemples.
func ExampleNewMemory() {
	rng := rand.New(rand.NewSource(1))
	network, err := neural.New(27, []int{16}, 9, 1, rng)
	if err != nil {
		fmt.Println(err)
		return
	}
	cfg := selfplay.MemoryConfig{Capacity: 100, Batch: 16, Steps: 4}
	memory, err := selfplay.NewMemory(selfplay.NewNet(network), cfg, rng)
	if err != nil {
		fmt.Println(err)
		return
	}
	trainer, err := selfplay.NewTrainer(memory, selfplay.DefaultConfig(), rng)
	if err != nil {
		fmt.Println(err)
		return
	}
	if err := trainer.Train(tictactoe.NewTicTacToe(), 30); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("exemples en mémoire :", memory.Len())
	// Output: exemples en mémoire : 100
}

// Chaque partie part d'une position différente, au lieu du plateau vide.
func ExampleRandomOpenings() {
	next := selfplay.RandomOpenings(tictactoe.NewTicTacToe(), 7)

	rng := rand.New(rand.NewSource(1))
	starts := map[string]bool{}
	for range 1000 {
		starts[next(rng).ID()] = true
	}
	fmt.Println("départs différents sur 1000 :", len(starts))

	table := selfplay.NewTable(selfplay.Uniform{})
	trainer, err := selfplay.NewTrainer(table, selfplay.DefaultConfig(), rng)
	if err != nil {
		fmt.Println(err)
		return
	}
	if err := trainer.TrainFrom(next, 20); err != nil {
		fmt.Println(err)
	}
	// Output: départs différents sur 1000 : 648
}
