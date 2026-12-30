// Commande negotiation : deux IA MCTS négocient un partage, puis le résultat
// est comparé à l'équilibre exact. Avec -train, les IA s'entraînent d'abord par
// auto-jeu.
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/samples/negotiation"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/selfplay"
)

func main() {
	var p negotiation.Params
	flag.IntVar(&p.Units, "units", 10, "nombre d'unités à partager")
	flag.IntVar(&p.MaxRounds, "rounds", 3, "nombre maximal d'offres")
	flag.Float64Var(&p.Discount[0], "discount-a", 0.9, "facteur d'actualisation de A, dans ]0, 1]")
	flag.Float64Var(&p.Discount[1], "discount-b", 0.9, "facteur d'actualisation de B, dans ]0, 1]")
	flag.Float64Var(&p.BATNA[0], "batna-a", 0.15, "gain de A sans accord, dans [0, 1]")
	flag.Float64Var(&p.BATNA[1], "batna-b", 0.15, "gain de B sans accord, dans [0, 1]")
	iterations := flag.Int("iterations", 50000, "itérations MCTS par décision")
	cpuct := flag.Float64("cpuct", 1.5, "constante d'exploration PUCT")
	games := flag.Int("train", 0, "parties d'auto-jeu avant de négocier (0 = sans apprentissage)")
	seed := flag.Int64("seed", 1, "graine aléatoire de l'entraînement")
	best := flag.Bool("best", false, "un état vaut son meilleur coup, au lieu de la moyenne des essais")
	flag.Parse()

	n, err := negotiation.New(p)
	if err != nil {
		log.Fatal(err)
	}

	table := selfplay.NewTable(negotiation.Evaluator{})
	if *games > 0 {
		cfg := selfplay.DefaultConfig()
		cfg.Cpuct = *cpuct
		cfg.BestMoveBackup = *best
		trainer, err := selfplay.NewTrainer(table, cfg, rand.New(rand.NewSource(*seed)))
		if err != nil {
			log.Fatal(err)
		}
		if err := trainer.Train(n, *games); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Entraînement : %d parties, %d états appris\n\n", *games, table.Len())
	}

	var opts []mcts.Option
	if *best {
		opts = append(opts, mcts.WithBestMoveBackup())
	}

	fmt.Println("=== Négociation MCTS contre MCTS ===")
	var state decision.State = n
	for state.Evaluate() == decision.Undecided {
		next := mcts.NewAlphaMCTS(table, *cpuct, opts...).RunMCTS(state, *iterations)
		if next == state {
			log.Fatal("MCTS n'a pas trouvé de coup : augmenter -iterations")
		}
		state = next
		fmt.Println(state)
	}

	fmt.Println()
	report("MCTS      ", state.(*negotiation.Negotiation))
	report("Équilibre ", n.Equilibrium())
}

// report affiche une issue et les gains associés.
func report(label string, outcome *negotiation.Negotiation) {
	payoffs, _ := outcome.Payoffs()
	fmt.Printf("%s: %v (gains A=%.3f B=%.3f)\n", label, outcome, payoffs[0], payoffs[1])
}
