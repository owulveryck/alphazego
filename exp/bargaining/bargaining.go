// Package bargaining entraîne un réseau de neurones à négocier par auto-jeu, et
// mesure ce qu'il a appris sur des négociations jamais vues.
//
// Le réseau n'apprend pas une négociation, mais une famille ([Family]) : horizon,
// patience et solution de repli changent à chaque partie. L'équilibre exact ne sert
// qu'à noter le résultat, jamais à l'entraînement.
package bargaining

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/samples/negotiation"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/neural"
	"github.com/owulveryck/alphazego/selfplay"
)

// Family décrit un ensemble de négociations.
type Family struct {
	Units     int        // unités à partager, les mêmes pour toute la famille
	MaxRounds int        // chaque négociation permet de 1 à MaxRounds offres
	Discount  [2]float64 // bornes du facteur d'actualisation de chaque partie
	BATNA     [2]float64 // bornes de la BATNA de chaque partie
}

// DefaultFamily retourne les négociations à 10 unités et 4 offres au plus.
func DefaultFamily() Family {
	return Family{Units: 10, MaxRounds: 4, Discount: [2]float64{0.5, 1}, BATNA: [2]float64{0, 0.4}}
}

// Random tire une négociation de la famille.
//
// Panique si la famille contient des paramètres invalides : c'est une erreur de
// programmation.
func (f Family) Random(rng *rand.Rand) *negotiation.Negotiation {
	if f.MaxRounds < 1 {
		panic(fmt.Sprintf("bargaining: MaxRounds = %d", f.MaxRounds))
	}
	between := func(bounds [2]float64) float64 {
		return bounds[0] + rng.Float64()*(bounds[1]-bounds[0])
	}
	n, err := negotiation.New(negotiation.Params{
		Units:     f.Units,
		MaxRounds: 1 + rng.Intn(f.MaxRounds),
		Discount:  [2]float64{between(f.Discount), between(f.Discount)},
		BATNA:     [2]float64{between(f.BATNA), between(f.BATNA)},
	})
	if err != nil {
		panic(err)
	}
	return n
}

// Starts retourne une source d'états de départ pour [selfplay.Trainer.TrainFrom] :
// une négociation au hasard, où jusqu'à openings offres et réponses au hasard ont
// déjà eu lieu. Sans elles, le réseau verrait peu ce qui suit un refus, car de
// bonnes négociations se concluent tout de suite.
func (f Family) Starts(openings int) func(*rand.Rand) decision.State {
	return func(rng *rand.Rand) decision.State {
		return selfplay.RandomOpenings(f.Random(rng), openings)(rng)
	}
}

// NewLearner crée un réseau vierge pour la famille, avec une mémoire des parties
// récentes. hidden donne la taille de chaque couche cachée.
func NewLearner(f Family, hidden []int, rng *rand.Rand) (*selfplay.Memory, error) {
	sample := f.Random(rand.New(rand.NewSource(0))) // pour ses dimensions seulement
	network, err := neural.New(len(sample.Features()), hidden, sample.ActionSize(), 2, rng)
	if err != nil {
		return nil, err
	}
	net, err := selfplay.NewActorNet(network, negotiation.PartyA, negotiation.PartyB)
	if err != nil {
		return nil, err
	}
	net.Terminal = negotiation.Evaluator{}
	return selfplay.NewMemory(net, selfplay.MemoryConfig{Capacity: 20000, Batch: 32, Steps: 16}, rng)
}

// SelfPlayConfig retourne les réglages d'auto-jeu. Un état y vaut son meilleur
// coup : avec la moyenne des essais, le réseau apprend des offres trop prudentes.
func SelfPlayConfig() selfplay.Config {
	cfg := selfplay.DefaultConfig()
	cfg.BestMoveBackup = true
	return cfg
}

// Choose retourne l'indice du coup choisi, dans l'ordre de
// [decision.State.PossibleMoves] : le préféré de l'évaluateur si iterations est
// nul, sinon le plus visité d'une recherche MCTS qu'il guide.
func Choose(e mcts.Evaluator, state decision.State, iterations int) int {
	policy, _ := e.Evaluate(state)
	if iterations > 0 {
		m := mcts.NewAlphaMCTS(e, SelfPlayConfig().Cpuct, mcts.WithBestMoveBackup())
		policy = m.Search(state, iterations).Policy()
	}
	best := 0
	for i, p := range policy {
		if p > policy[best] {
			best = i
		}
	}
	return best
}

// Loss retourne ce que le coup fait perdre à l'acteur courant par rapport au
// meilleur, si la suite est jouée à l'équilibre. C'est une fraction de la valeur à
// partager, nulle pour un coup optimal.
func Loss(state *negotiation.Negotiation, move int) float64 {
	gain := func(s decision.State) float64 {
		payoffs, _ := s.(*negotiation.Negotiation).Equilibrium().Payoffs()
		return payoffs[state.CurrentActor()-negotiation.PartyA]
	}
	best := math.Inf(-1)
	moves := state.PossibleMoves()
	for _, m := range moves {
		best = max(best, gain(m))
	}
	return best - gain(moves[move])
}

// Score résume la qualité de premières offres.
type Score struct {
	Optimal float64 // part des offres qui ne font rien perdre
	Loss    float64 // perte moyenne, en fraction de la valeur à partager
}

// FirstOffers note la première offre de l'évaluateur dans chaque négociation. Voir
// [Choose] pour iterations.
func FirstOffers(e mcts.Evaluator, tests []*negotiation.Negotiation, iterations int) Score {
	var s Score
	for _, n := range tests {
		loss := Loss(n, Choose(e, n, iterations))
		if loss < 1e-9 {
			s.Optimal += 1 / float64(len(tests))
		}
		s.Loss += loss / float64(len(tests))
	}
	return s
}
