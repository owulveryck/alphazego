// Commande autojeu : un réseau apprend le morpion seul, par auto-jeu, et ses
// progrès sont mesurés sur les coups parfaits.
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"

	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
	"github.com/owulveryck/alphazego/exp/imitation"
	"github.com/owulveryck/alphazego/neural"
	"github.com/owulveryck/alphazego/selfplay"
)

func main() {
	games := flag.Int("games", 3000, "parties d'auto-jeu")
	every := flag.Int("every", 500, "parties entre deux mesures")
	neurons := flag.Int("neurons", 64, "neurones de la couche cachée")
	openings := flag.Int("openings", 7, "coups joués au hasard avant chaque partie, au plus (0 = toujours partir du plateau vide)")
	noMemory := flag.Bool("no-memory", false, "apprendre de la dernière partie seulement")
	seed := flag.Int64("seed", 1, "graine aléatoire")
	flag.Parse()
	if *every < 1 {
		log.Fatal("-every doit être au moins 1")
	}

	rng := rand.New(rand.NewSource(*seed))
	start := tictactoe.NewTicTacToe()
	network, err := neural.New(len(start.Features()), []int{*neurons}, start.ActionSize(), 1, rng)
	if err != nil {
		log.Fatal(err)
	}
	var learner selfplay.Learner = selfplay.NewNet(network)
	if !*noMemory {
		learner, err = selfplay.NewMemory(learner, selfplay.DefaultMemoryConfig(), rng)
		if err != nil {
			log.Fatal(err)
		}
	}
	trainer, err := selfplay.NewTrainer(learner, selfplay.DefaultConfig(), rng)
	if err != nil {
		log.Fatal(err)
	}

	next := selfplay.RandomOpenings(start, *openings)
	positions := imitation.Positions()
	fmt.Println("parties   coups parfaits   avec MCTS (30)   erreur de valeur")
	for played := 0; ; {
		fmt.Printf("%7d %14.1f %% %14.1f %% %18.2f\n", played,
			100*imitation.Accuracy(learner, positions),
			100*imitation.Accuracy(imitation.Search{Guide: learner, Iterations: 30}, positions),
			imitation.ValueError(learner, positions))
		if played >= *games {
			return
		}
		batch := min(*every, *games-played)
		if err := trainer.TrainFrom(next, batch); err != nil {
			log.Fatal(err)
		}
		played += batch
	}
}
