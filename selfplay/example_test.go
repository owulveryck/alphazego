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
	network, err := neural.New(27, 16, 9, 1, rng)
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

// À nombre de parties égal, des ouvertures au hasard font découvrir plus d'états,
// alors que les parties sont plus courtes.
func ExampleRandomOpenings() {
	start := tictactoe.NewTicTacToe()
	learn := func(openings int) int {
		table := selfplay.NewTable(selfplay.Uniform{})
		trainer, err := selfplay.NewTrainer(table, selfplay.DefaultConfig(), rand.New(rand.NewSource(1)))
		if err != nil {
			fmt.Println(err)
			return 0
		}
		if err := trainer.TrainFrom(selfplay.RandomOpenings(start, openings), 300); err != nil {
			fmt.Println(err)
		}
		return table.Len()
	}
	fmt.Println("toujours du plateau vide :", learn(0), "états")
	fmt.Println("jusqu'à 7 coups au hasard :", learn(7), "états")
	// Output:
	// toujours du plateau vide : 608 états
	// jusqu'à 7 coups au hasard : 849 états
}
