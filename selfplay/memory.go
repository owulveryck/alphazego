package selfplay

import (
	"errors"
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
)

// Memory donne à un [Learner] une mémoire des parties récentes. Après chaque
// partie, il apprend de lots d'exemples tirés au hasard dans cette mémoire, au
// lieu de la seule partie qui vient de finir.
//
// Les états d'une partie se ressemblent et partagent le même résultat. Un réseau
// qui n'apprend que d'eux ajuste tout à cette partie, au détriment des autres.
// Des lots variés évitent cet effet. C'est le « replay buffer » d'AlphaZero.
//
// Une [Table] n'en a pas besoin : apprendre un état n'y modifie pas les autres.
type Memory struct {
	Learner
	cfg      MemoryConfig
	rng      *rand.Rand
	examples []Example
	next     int // case du plus ancien exemple, une fois la mémoire pleine
}

// MemoryConfig règle une [Memory].
type MemoryConfig struct {
	// Capacity est le nombre d'exemples retenus. Au-delà, chaque nouvel
	// exemple remplace le plus ancien : les parties des débuts, mal jouées,
	// finissent par disparaître.
	Capacity int
	// Batch est le nombre d'exemples par lot.
	Batch int
	// Steps est le nombre de lots appris après chaque partie.
	Steps int
}

// DefaultMemoryConfig retourne des réglages adaptés aux petits problèmes.
func DefaultMemoryConfig() MemoryConfig {
	return MemoryConfig{Capacity: 5000, Batch: 32, Steps: 8}
}

// NewMemory ajoute une mémoire à learner. Un même rng peut servir au [Trainer].
func NewMemory(learner Learner, cfg MemoryConfig, rng *rand.Rand) (*Memory, error) {
	if cfg.Capacity < 1 || cfg.Batch < 1 || cfg.Steps < 1 {
		return nil, errors.New("selfplay: Capacity, Batch et Steps doivent être au moins 1")
	}
	return &Memory{Learner: learner, cfg: cfg, rng: rng}, nil
}

// Len retourne le nombre d'exemples en mémoire.
func (m *Memory) Len() int { return len(m.examples) }

// Learn retient les exemples de la partie, puis fait apprendre des lots tirés de
// la mémoire. Un exemple peut apparaître plusieurs fois dans un lot.
func (m *Memory) Learn(game []Example) error {
	for _, ex := range game {
		if len(m.examples) < m.cfg.Capacity {
			m.examples = append(m.examples, ex)
			continue
		}
		m.examples[m.next] = ex
		m.next = (m.next + 1) % m.cfg.Capacity
	}
	if len(m.examples) == 0 {
		return nil
	}
	batch := make([]Example, m.cfg.Batch)
	for range m.cfg.Steps {
		for i := range batch {
			batch[i] = m.examples[m.rng.Intn(len(m.examples))]
		}
		if err := m.Learner.Learn(batch); err != nil {
			return err
		}
	}
	return nil
}

// EvaluateTerminal transmet les notes du [Learner], s'il en donne.
func (m *Memory) EvaluateTerminal(state decision.State) map[decision.ActorID]float64 {
	return evaluateTerminal(m.Learner, state)
}
