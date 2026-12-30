package imitation

import (
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/neural"
	"github.com/owulveryck/alphazego/selfplay"
)

// Perfect est un professeur qui connaît la solution : il répartit la policy
// entre les coups parfaits et donne la valeur exacte. Le comparer à la table
// distingue les limites du réseau des erreurs de son professeur.
func Perfect(p Position) (policy []float64, value float64) {
	policy = make([]float64, len(p.Best))
	var count float64
	for _, best := range p.Best {
		if best {
			count++
		}
	}
	for i, best := range p.Best {
		if best {
			policy[i] = 1 / count
		}
	}
	return policy, p.Value
}

// From retourne un professeur qui répète les réponses d'un évaluateur.
func From(e mcts.Evaluator) func(Position) ([]float64, float64) {
	return func(p Position) ([]float64, float64) {
		policy, values := e.Evaluate(p.State)
		return policy, values[p.State.CurrentActor()]
	}
}

// Samples convertit les positions en exemples, étiquetés par le professeur.
func Samples(positions []Position, teacher func(Position) ([]float64, float64)) ([]neural.Sample, error) {
	samples := make([]neural.Sample, len(positions))
	for i, p := range positions {
		policy, value := teacher(p)
		s, err := selfplay.NewSample(p.State, policy, value)
		if err != nil {
			return nil, err
		}
		samples[i] = s
	}
	return samples, nil
}

// Config règle l'apprentissage supervisé.
type Config struct {
	Hidden int     // neurones de la couche cachée
	Epochs int     // passages complets sur les exemples
	Batch  int     // exemples par pas de gradient
	Rate   float64 // longueur du pas, divisée par 10 pour le dernier quart
	L2     float64 // régularisation
}

// DefaultConfig retourne des réglages adaptés au morpion.
func DefaultConfig() Config {
	return Config{Hidden: 64, Epochs: 100, Batch: 32, Rate: 0.1, L2: 1e-5}
}

// Fit entraîne un nouveau réseau sur les exemples, mélangés à chaque passage.
func Fit(samples []neural.Sample, cfg Config, rng *rand.Rand) (*selfplay.Net, error) {
	game := tictactoe.NewTicTacToe()
	network, err := neural.New(len(game.Features()), []int{cfg.Hidden}, game.ActionSize(), 1, rng)
	if err != nil {
		return nil, err
	}
	batch := make([]neural.Sample, 0, cfg.Batch)
	for epoch := range cfg.Epochs {
		rate := cfg.Rate
		if epoch >= cfg.Epochs*3/4 {
			rate /= 10 // pas plus fins pour finir de converger
		}
		order := rng.Perm(len(samples))
		for len(order) > 0 {
			size := min(max(cfg.Batch, 1), len(order))
			batch = batch[:0]
			for _, i := range order[:size] {
				batch = append(batch, samples[i])
			}
			order = order[size:]
			if _, err := network.Train(batch, rate, cfg.L2); err != nil {
				return nil, err
			}
		}
	}
	return selfplay.NewNet(network), nil
}

// Search est un évaluateur dont la policy est celle d'une recherche MCTS guidée
// par Guide. Il permet de mesurer avec [Accuracy] ce que l'évaluateur apporte à
// la recherche.
type Search struct {
	Guide      mcts.Evaluator
	Iterations int // au moins 2 : la première ne visite que la racine
}

// Evaluate retourne la répartition des visites, et les valeurs de Guide.
func (s Search) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
	_, values := s.Guide.Evaluate(state)
	return mcts.NewAlphaMCTS(s.Guide, 1.5).Search(state, s.Iterations).Policy(), values
}
