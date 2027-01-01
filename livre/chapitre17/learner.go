package main

import (
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre15/neural"
)

// Memory garde les dernières leçons. Quand elle est pleine, les plus anciennes sortent.
type Memory struct {
	lessons []neural.Example
	size    int // combien de leçons elle garde, par exemple 5 000
}

// Add range de nouvelles leçons.
func (m *Memory) Add(lessons []neural.Example) {
	m.lessons = append(m.lessons, lessons...)
	if extra := len(m.lessons) - m.size; extra > 0 {
		m.lessons = m.lessons[extra:]
	}
}

// Draw tire des leçons au sort. La même peut sortir deux fois.
func (m *Memory) Draw(n int, rng *rand.Rand) []neural.Example {
	some := make([]neural.Example, n)
	for i := range some {
		some[i] = m.lessons[rng.Intn(len(m.lessons))]
	}
	return some
}

// Opening joue quelques coups au hasard, de 0 à most, et retourne la situation obtenue.
// Elle s'arrête avant un coup qui finirait la partie.
func Opening(s decision.State, most int, rng *rand.Rand) decision.State {
	for range rng.Intn(most + 1) {
		moves := s.PossibleMoves()
		next := moves[rng.Intn(len(moves))]
		if next.Evaluate() != decision.Undecided {
			break
		}
		s = next
	}
	return s
}
