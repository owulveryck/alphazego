package selfplay

import (
	"errors"
	"math"
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
)

// Config règle l'auto-jeu.
type Config struct {
	// Iterations est le nombre d'itérations MCTS par coup.
	Iterations int
	// Cpuct est la constante d'exploration de PUCT.
	Cpuct float64
	// NoiseWeight est la part de bruit de Dirichlet mélangée aux priors de la
	// racine, dans [0, 1]. AlphaZero utilise 0.25. Sans bruit, un coup écarté
	// trop tôt ne serait plus jamais essayé.
	NoiseWeight float64
	// NoiseAlpha est la concentration du bruit : plus elle est faible, plus le
	// bruit se concentre sur quelques coups.
	NoiseAlpha float64
	// MinRate est le pas d'apprentissage minimal, dans [0, 1].
	MinRate float64
	// BestMoveBackup active [mcts.WithBestMoveBackup] pendant l'auto-jeu. La
	// recherche qui utilise ensuite la table devrait faire de même.
	BestMoveBackup bool
}

// DefaultConfig retourne des réglages adaptés aux petits problèmes.
func DefaultConfig() Config {
	return Config{Iterations: 200, Cpuct: 1.5, NoiseWeight: 0.25, NoiseAlpha: 0.5, MinRate: 0.02}
}

func (c Config) validate() error {
	switch {
	case c.Iterations < 2:
		// La première itération ne fait que développer la racine.
		return errors.New("selfplay: Iterations doit être au moins 2")
	case !(c.Cpuct > 0):
		return errors.New("selfplay: Cpuct doit être strictement positif")
	case !(c.NoiseWeight >= 0 && c.NoiseWeight <= 1):
		return errors.New("selfplay: NoiseWeight doit être dans [0, 1]")
	case c.NoiseWeight > 0 && !(c.NoiseAlpha > 0):
		return errors.New("selfplay: NoiseAlpha doit être strictement positif")
	case !(c.MinRate >= 0 && c.MinRate <= 1):
		return errors.New("selfplay: MinRate doit être dans [0, 1]")
	}
	return nil
}

// Trainer améliore une [Table] en la faisant jouer contre elle-même.
type Trainer struct {
	table *Table
	cfg   Config
	rng   *rand.Rand
}

// NewTrainer crée un entraîneur. À rng et configuration identiques,
// l'entraînement est reproductible.
func NewTrainer(table *Table, cfg Config, rng *rand.Rand) (*Trainer, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &Trainer{table: table, cfg: cfg, rng: rng}, nil
}

// example est un exemple d'apprentissage : pour un état, les coups que la
// recherche a préférés et les gains obtenus en fin de partie.
type example struct {
	id     string
	policy []float64
	values map[decision.ActorID]float64
}

// Train joue games parties depuis start et met la table à jour après chacune.
func (t *Trainer) Train(start decision.State, games int) error {
	for range games {
		examples, err := t.play(start)
		if err != nil {
			return err
		}
		for _, ex := range examples {
			t.table.learn(ex, t.cfg.MinRate)
		}
	}
	return nil
}

// play joue une partie et retourne un exemple par décision.
func (t *Trainer) play(state decision.State) ([]example, error) {
	var examples []example
	actors := map[decision.ActorID]bool{}
	var opts []mcts.Option
	if t.cfg.BestMoveBackup {
		opts = append(opts, mcts.WithBestMoveBackup())
	}
	for state.Evaluate() == decision.Undecided {
		eval := &rootNoise{Table: t.table, trainer: t}
		result := mcts.NewAlphaMCTS(eval, t.cfg.Cpuct, opts...).Search(state, t.cfg.Iterations)
		policy := result.Policy()
		if policy == nil {
			return nil, errors.New("selfplay: aucun coup exploré depuis un état non terminal")
		}
		examples = append(examples, example{id: state.ID(), policy: policy})
		actors[state.CurrentActor()] = true
		// Le coup est tiré au sort selon les visites, pour varier les parties.
		state = result.Moves[t.sample(policy)]
	}
	values := t.outcome(state, actors)
	for i := range examples {
		examples[i].values = values
	}
	return examples, nil
}

// outcome retourne la valeur de l'état terminal pour chaque acteur, avec la
// même convention que le moteur.
func (t *Trainer) outcome(state decision.State, actors map[decision.ActorID]bool) map[decision.ActorID]float64 {
	if values := t.table.EvaluateTerminal(state); values != nil {
		return values
	}
	winner := state.Evaluate()
	values := make(map[decision.ActorID]float64, len(actors))
	for actor := range actors {
		switch winner {
		case decision.Stalemate:
			values[actor] = 0
		case actor:
			values[actor] = 1
		default:
			values[actor] = -1
		}
	}
	return values
}

// sample tire un indice selon la distribution policy.
func (t *Trainer) sample(policy []float64) int {
	r := t.rng.Float64()
	last := 0
	for i, p := range policy {
		if p == 0 {
			continue
		}
		last = i
		if r -= p; r < 0 {
			break
		}
	}
	return last // couvre aussi les arrondis, sans choisir un coup non visité
}

// rootNoise ajoute du bruit aux priors du premier état évalué, qui est toujours
// la racine de la recherche. Il ne sert qu'à une seule recherche.
type rootNoise struct {
	*Table
	trainer *Trainer
	done    bool
}

// Evaluate retourne l'évaluation de la table, bruitée pour la racine.
func (r *rootNoise) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
	policy, values := r.Table.Evaluate(state)
	if r.done {
		return policy, values
	}
	r.done = true
	w := r.trainer.cfg.NoiseWeight
	if w == 0 {
		return policy, values
	}
	noise := dirichlet(r.trainer.rng, r.trainer.cfg.NoiseAlpha, len(policy))
	noisy := make([]float64, len(policy)) // ne pas modifier la table
	for i, p := range policy {
		noisy[i] = (1-w)*p + w*noise[i]
	}
	return noisy, values
}

// dirichlet tire un vecteur de n probabilités selon une loi de Dirichlet
// symétrique, en normalisant n tirages de loi gamma.
func dirichlet(rng *rand.Rand, alpha float64, n int) []float64 {
	out := make([]float64, n)
	var sum float64
	for i := range out {
		out[i] = gamma(rng, alpha)
		sum += out[i]
	}
	for i := range out {
		if sum == 0 { // alpha minuscule : tous les tirages valent 0
			out[i] = 1 / float64(n)
		} else {
			out[i] /= sum
		}
	}
	return out
}

// gamma tire un nombre selon une loi gamma de forme alpha et d'échelle 1
// (méthode de Marsaglia et Tsang).
func gamma(rng *rand.Rand, alpha float64) float64 {
	if alpha < 1 {
		return gamma(rng, alpha+1) * math.Pow(rng.Float64(), 1/alpha)
	}
	d := alpha - 1.0/3
	c := 1 / math.Sqrt(9*d)
	for {
		x := rng.NormFloat64()
		v := 1 + c*x
		v = v * v * v
		if v > 0 && math.Log(1-rng.Float64()) < x*x/2+d-d*v+d*math.Log(v) {
			return d * v
		}
	}
}
