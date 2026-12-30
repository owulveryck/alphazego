// Commande imitation : une table apprend le morpion par auto-jeu, un réseau
// l'imite, puis les deux sont jugés sur les coups parfaits.
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"

	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
	"github.com/owulveryck/alphazego/exp/imitation"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/selfplay"
)

func main() {
	cfg := imitation.DefaultConfig()
	games := flag.Int("games", 5000, "parties d'auto-jeu de la table")
	hidden := flag.Float64("hidden", 0.2, "part des positions cachées au réseau")
	iterations := flag.Int("iterations", 30, "itérations de la recherche guidée")
	seed := flag.Int64("seed", 1, "graine aléatoire")
	flag.IntVar(&cfg.Hidden, "neurons", cfg.Hidden, "neurones de la couche cachée")
	flag.IntVar(&cfg.Epochs, "epochs", cfg.Epochs, "passages sur les exemples")
	flag.Parse()
	if *iterations < 2 {
		log.Fatal("-iterations doit être au moins 2")
	}

	table := selfplay.NewTable(selfplay.Uniform{})
	trainer, err := selfplay.NewTrainer(table, selfplay.DefaultConfig(), rand.New(rand.NewSource(*seed)))
	if err != nil {
		log.Fatal(err)
	}
	if err := trainer.Train(tictactoe.NewTicTacToe(), *games); err != nil {
		log.Fatal(err)
	}

	// Le réseau ne voit que des positions connues de la table, et aucune des
	// positions cachées ni de leurs symétries.
	rng := rand.New(rand.NewSource(*seed))
	seen, unseen := imitation.Split(imitation.Positions(), *hidden, rng)
	var shown []imitation.Position
	for _, p := range seen {
		if table.Knows(p.State) {
			shown = append(shown, p)
		}
	}
	samples, err := imitation.Samples(shown, imitation.From(table))
	if err != nil {
		log.Fatal(err)
	}
	net, err := imitation.Fit(samples, cfg, rng)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%d positions montrées, %d cachées\n\n", len(shown), len(unseen))
	fmt.Println("                          coups parfaits      erreur de valeur")
	fmt.Println("                          montrées  cachées   montrées  cachées")
	for _, row := range []struct {
		name string
		eval mcts.Evaluator
	}{
		{"hasard, valeur nulle", selfplay.Uniform{}},
		{"table", table},
		{"réseau", net},
		{"MCTS seul", imitation.Search{Guide: selfplay.Uniform{}, Iterations: *iterations}},
		{"MCTS + réseau", imitation.Search{Guide: net, Iterations: *iterations}},
	} {
		fmt.Printf("%-24s  %6.1f %%  %6.1f %%   %8.2f %8.2f\n", row.name,
			100*imitation.Accuracy(row.eval, shown), 100*imitation.Accuracy(row.eval, unseen),
			imitation.ValueError(row.eval, shown), imitation.ValueError(row.eval, unseen))
	}
}
