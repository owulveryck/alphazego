// Commande bargaining : un réseau apprend à négocier par auto-jeu. Ses progrès
// sont mesurés sur des négociations jamais vues, puis quelques-unes de ses offres
// sont comparées à l'équilibre exact.
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/samples/negotiation"
	"github.com/owulveryck/alphazego/exp/bargaining"
	"github.com/owulveryck/alphazego/selfplay"
)

func main() {
	family := bargaining.DefaultFamily()
	games := flag.Int("games", 5000, "négociations d'auto-jeu")
	every := flag.Int("every", 1000, "négociations entre deux mesures")
	openings := flag.Int("openings", 4, "offres et réponses au hasard avant chaque négociation, au plus")
	neurons := flag.Int("neurons", 64, "neurones par couche cachée")
	layers := flag.Int("layers", 2, "nombre de couches cachées")
	iterations := flag.Int("iterations", 200, "itérations de la recherche guidée, pour les mesures")
	count := flag.Int("tests", 300, "négociations de test, jamais vues")
	seed := flag.Int64("seed", 1, "graine aléatoire de l'entraînement")
	flag.IntVar(&family.MaxRounds, "rounds", family.MaxRounds, "nombre maximal d'offres")
	flag.Parse()
	if *every < 1 || *layers < 1 || *iterations < 2 || *count < 1 || family.MaxRounds < 1 {
		log.Fatal("-every, -layers, -tests et -rounds doivent être au moins 1, et -iterations au moins 2")
	}

	rng := rand.New(rand.NewSource(*seed))
	hidden := make([]int, *layers)
	for i := range hidden {
		hidden[i] = *neurons
	}
	learner, err := bargaining.NewLearner(family, hidden, rng)
	if err != nil {
		log.Fatal(err)
	}
	trainer, err := selfplay.NewTrainer(learner, bargaining.SelfPlayConfig(), rng)
	if err != nil {
		log.Fatal(err)
	}

	// Les tests sont les mêmes quelle que soit la graine de l'entraînement.
	testRng := rand.New(rand.NewSource(-1))
	tests := make([]*negotiation.Negotiation, *count)
	for i := range tests {
		tests[i] = family.Random(testRng)
	}

	fmt.Printf("Première offre dans %d négociations jamais vues : part d'offres optimales, et\n", *count)
	fmt.Println("perte moyenne en points (1 point = 1 % de la valeur à partager).")
	fmt.Printf("\n%14s   %-18s   %s\n", "", "réseau seul", "avec MCTS")
	fmt.Println("négociations     optimales   perte    optimales   perte")
	report := func(played int) {
		alone, guided := bargaining.FirstOffers(learner, tests, 0), bargaining.FirstOffers(learner, tests, *iterations)
		fmt.Printf("%-14d %9.0f %% %7.1f %8.0f %% %7.1f\n", played,
			100*alone.Optimal, 100*alone.Loss, 100*guided.Optimal, 100*guided.Loss)
	}
	// Sans réseau, toutes les offres se valent : seule la recherche peut choisir.
	search := bargaining.FirstOffers(negotiation.Evaluator{}, tests, *iterations)
	fmt.Printf("%-35s %7.0f %% %7.1f\n", "sans réseau", 100*search.Optimal, 100*search.Loss)
	for played := 0; ; {
		report(played)
		if played >= *games {
			break
		}
		batch := min(*every, *games-played)
		if err := trainer.TrainFrom(family.Starts(*openings), batch); err != nil {
			log.Fatal(err)
		}
		played += batch
	}

	fmt.Println("\nExemples (MCTS + réseau, puis équilibre) :")
	for _, n := range tests[:min(5, len(tests))] {
		var state decision.State = n
		for state.Evaluate() == decision.Undecided {
			state = state.PossibleMoves()[bargaining.Choose(learner, state, *iterations)]
		}
		fmt.Printf("  %v  |  %v\n", state, n.Equilibrium())
	}
}
