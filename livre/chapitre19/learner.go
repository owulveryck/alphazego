package main

import (
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre14/selfplay"
	"github.com/owulveryck/alphazego/livre/chapitre15/neural"
	"github.com/owulveryck/alphazego/livre/chapitre18/negotiation"
)

// Lesson est une leçon pour les deux réseaux : ce que la recherche a préféré, et ce que
// chacun a gagné à la fin.
type Lesson struct{ Mine, Theirs neural.Lesson }

// Daring mêle un quart de hasard au premier instinct demandé, comme au chapitre 14.
type Daring struct {
	mcts.Evaluator
	rng  *rand.Rand
	done bool
}

// Evaluate répond au moteur.
func (d *Daring) Evaluate(s decision.State) ([]float64, map[decision.ActorID]float64) {
	policy, values := d.Evaluator.Evaluate(s)
	if d.done {
		return policy, values
	}
	d.done = true
	noise := selfplay.Noise(len(policy), d.rng)
	mixed := make([]float64, len(policy))
	for i := range mixed {
		mixed[i] = (1-daring)*policy[i] + daring*noise[i]
	}
	return mixed, values
}

// Learner est un réseau qui négocie contre lui-même.
type Learner struct {
	net     *Net
	search  Search
	opening int // combien de coups au hasard avant de commencer, au plus
	memory  []Lesson
	rng     *rand.Rand
}

// Random tire au sort une négociation : de 1 à 4 offres, et deux personnes plus ou moins
// pressées, avec un meilleur ou un moins bon autre client.
func Random(rng *rand.Rand) negotiation.Deal {
	person := func() negotiation.Person {
		return negotiation.Person{
			Patience: 0.5 + 0.5*rng.Float64(),
			Fallback: 400 * rng.Float64(),
		}
	}
	return negotiation.New(negotiation.Rules{Offers: 1 + rng.Intn(4), Step: 100, A: person(), B: person()})
}

// Play fait négocier le réseau contre lui-même, et retourne une leçon par choix.
func (l *Learner) Play() []Lesson {
	var s decision.State = Random(l.rng)
	for range l.rng.Intn(l.opening + 1) {
		moves := s.PossibleMoves()
		if next := moves[l.rng.Intn(len(moves))]; next.Evaluate() == decision.Undecided {
			s = next
		}
	}
	var deals []negotiation.Deal
	var policies [][]float64
	for s.Evaluate() == decision.Undecided {
		policy := l.search(s, trials, &Daring{Evaluator: l.net, rng: l.rng})
		deals, policies = append(deals, s.(negotiation.Deal)), append(policies, policy)
		s = s.PossibleMoves()[selfplay.Draw(policy, l.rng)]
	}
	lessons := make([]Lesson, len(deals))
	for i, d := range deals {
		lessons[i] = Translate(d, policies[i], s.(negotiation.Deal))
	}
	return lessons
}

// Translate écrit une leçon en nombres : la situation, ce que la recherche y a préféré, et
// ce que chacun a gagné à la fin.
func Translate(d negotiation.Deal, policy []float64, end negotiation.Deal) Lesson {
	all := make([]float64, actions)
	copy(all[numbers(d)[0]:], policy)
	inputs, me := Inputs(d), d.CurrentActor()
	return Lesson{
		Mine:   neural.Lesson{Inputs: inputs, Allowed: allowed(d), Policy: all, Value: end.Gain(me) / negotiation.Total},
		Theirs: neural.Lesson{Inputs: inputs, Allowed: single, Policy: []float64{1}, Value: end.Gain(3-me) / negotiation.Total},
	}
}

// Round joue une négociation, puis corrige les deux réseaux avec des leçons tirées de la
// mémoire, comme au chapitre 17.
func (l *Learner) Round() {
	l.memory = append(l.memory, l.Play()...)
	if extra := len(l.memory) - size; extra > 0 {
		l.memory = l.memory[extra:]
	}
	for range steps {
		mine, theirs := make([]neural.Lesson, batch), make([]neural.Lesson, batch)
		for i := range batch {
			lesson := l.memory[l.rng.Intn(len(l.memory))]
			mine[i], theirs[i] = lesson.Mine, lesson.Theirs
		}
		l.net.Mine.Learn(mine, rate)
		l.net.Theirs.Learn(theirs, rate)
	}
}
