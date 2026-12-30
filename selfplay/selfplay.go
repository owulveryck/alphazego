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
	// BestMoveBackup active [mcts.WithBestMoveBackup] pendant l'auto-jeu. La
	// recherche qui utilise ensuite la table devrait faire de même.
	BestMoveBackup bool
}

// DefaultConfig retourne des réglages adaptés aux petits problèmes.
func DefaultConfig() Config {
	return Config{Iterations: 200, Cpuct: 1.5, NoiseWeight: 0.25, NoiseAlpha: 0.5}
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
	}
	return nil
}

// Trainer améliore un [Learner] en le faisant jouer contre lui-même.
type Trainer struct {
	learner Learner
	cfg     Config
	rng     *rand.Rand
}

// NewTrainer crée un entraîneur. À rng et configuration identiques,
// l'entraînement est reproductible.
func NewTrainer(learner Learner, cfg Config, rng *rand.Rand) (*Trainer, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &Trainer{learner: learner, cfg: cfg, rng: rng}, nil
}

// Train joue games parties depuis start. Le [Learner] apprend après chacune.
//
// Les parties finissent par se ressembler, et le [Learner] ignore alors les états
// qu'elles évitent. Avec un réseau, préférer [Trainer.TrainFrom].
func (t *Trainer) Train(start decision.State, games int) error {
	return t.TrainFrom(func(*rand.Rand) decision.State { return start }, games)
}

// TrainFrom est comme [Trainer.Train], mais demande à next l'état de départ de
// chaque partie : une ouverture au hasard avec [RandomOpenings], ou un autre
// problème de la même famille. next doit tirer au sort avec le générateur reçu,
// pour que l'entraînement reste reproductible.
func (t *Trainer) TrainFrom(next func(*rand.Rand) decision.State, games int) error {
	for range games {
		examples, err := t.play(next(t.rng))
		if err != nil {
			return err
		}
		if err := t.learner.Learn(examples); err != nil {
			return err
		}
	}
	return nil
}

// play joue une partie et retourne un exemple par décision.
func (t *Trainer) play(state decision.State) ([]Example, error) {
	var examples []Example
	actors := map[decision.ActorID]bool{}
	var opts []mcts.Option
	if t.cfg.BestMoveBackup {
		opts = append(opts, mcts.WithBestMoveBackup())
	}
	for state.Evaluate() == decision.Undecided {
		eval := &rootNoise{Evaluator: t.learner, trainer: t}
		result := mcts.NewAlphaMCTS(eval, t.cfg.Cpuct, opts...).Search(state, t.cfg.Iterations)
		policy := result.Policy()
		if policy == nil {
			return nil, errors.New("selfplay: aucun coup exploré depuis un état non terminal")
		}
		examples = append(examples, Example{State: state, Policy: policy})
		actors[state.CurrentActor()] = true
		// Près de la fin, l'autre acteur peut ne plus avoir de coup à jouer.
		actors[state.PreviousActor()] = true
		// Le coup est tiré au sort selon les visites, pour varier les parties.
		state = result.Moves[t.sample(policy)]
	}
	values := t.outcome(state, actors)
	for i := range examples {
		examples[i].Values = values
	}
	return examples, nil
}

// outcome retourne la valeur de l'état terminal pour chaque acteur, avec la
// même convention que le moteur.
func (t *Trainer) outcome(state decision.State, actors map[decision.ActorID]bool) map[decision.ActorID]float64 {
	if values := evaluateTerminal(t.learner, state); values != nil {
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
	mcts.Evaluator
	trainer *Trainer
	done    bool
}

// Evaluate retourne l'évaluation d'origine, bruitée pour la racine.
func (r *rootNoise) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
	policy, values := r.Evaluator.Evaluate(state)
	if r.done {
		return policy, values
	}
	r.done = true
	w := r.trainer.cfg.NoiseWeight
	if w == 0 {
		return policy, values
	}
	noise := dirichlet(r.trainer.rng, r.trainer.cfg.NoiseAlpha, len(policy))
	noisy := make([]float64, len(policy)) // ne pas modifier la policy d'origine
	for i, p := range policy {
		noisy[i] = (1-w)*p + w*noise[i]
	}
	return noisy, values
}

// EvaluateTerminal transmet les notes de l'évaluateur d'origine, s'il en donne.
func (r *rootNoise) EvaluateTerminal(state decision.State) map[decision.ActorID]float64 {
	return evaluateTerminal(r.Evaluator, state)
}

// evaluateTerminal retourne les notes de e pour un état terminal, ou nil, donc
// la valeur par défaut du moteur, si e ne note pas les états terminaux.
func evaluateTerminal(e mcts.Evaluator, state decision.State) map[decision.ActorID]float64 {
	if te, ok := e.(mcts.TerminalEvaluator); ok {
		return te.EvaluateTerminal(state)
	}
	return nil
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
