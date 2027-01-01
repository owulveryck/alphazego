package main

import (
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre10/taquin"
	"github.com/owulveryck/alphazego/livre/chapitre11/sharing"
)

// Money est l'avis pour le partage. À la fin, il compte l'argent. Avant, il dit
// honnêtement qu'il ne sait pas : 0,5 pour chacun.
type Money struct{}

// Values donne la part de chacun, entre 0 et 1.
func (Money) Values(s decision.State) map[decision.ActorID]float64 {
	d := s.(sharing.Deal)
	if d.Evaluate() == decision.Undecided {
		return map[decision.ActorID]float64{sharing.A: 0.5, sharing.B: 0.5}
	}
	a, b := d.Gains()
	return map[decision.ActorID]float64{
		sharing.A: float64(a) / sharing.Total,
		sharing.B: float64(b) / sharing.Total,
	}
}

// Glance est un avis sur un puzzle : une fonction qui le regarde, et estime ce qu'il
// vaut entre 0 et 1.
type Glance func(p taquin.Puzzle) float64

// Values vérifie d'abord si c'est fini. Rangé vaut 1, abandonné vaut 0. Sinon, il
// donne l'estimation.
func (g Glance) Values(s decision.State) map[decision.ActorID]float64 {
	p := s.(taquin.Puzzle)
	switch p.Evaluate() {
	case taquin.Solver:
		return map[decision.ActorID]float64{taquin.Solver: 1}
	case decision.Stalemate:
		return map[decision.ActorID]float64{taquin.Solver: 0}
	}
	return map[decision.ActorID]float64{taquin.Solver: g(p)}
}

// InPlace compte les nombres à leur place : 8 sur 8 serait un puzzle rangé.
func InPlace(p taquin.Puzzle) float64 {
	good := 0
	for i, n := range p.Layout() {
		if int(n) == i+1 {
			good++
		}
	}
	return float64(good) / 9
}

// Path additionne le chemin que chaque nombre doit parcourir jusqu'à sa place, en
// cases. Moins il en reste, mieux c'est.
func Path(p taquin.Puzzle) float64 {
	steps := 0
	for i, n := range p.Layout() {
		if n > 0 {
			goal := int(n) - 1
			steps += abs(i/3-goal/3) + abs(i%3-goal%3)
		}
	}
	return 1 - float64(steps)/24
}

func abs(n int) int { return max(n, -n) }

// Table est la liste de tous les puzzles de 3 sur 3, avec leur distance.
type Table struct {
	Levels   [][]taquin.Puzzle // les puzzles à chaque distance
	distance map[[25]uint8]int
}

// NewTable part du puzzle rangé, et fait un pas de plus à chaque tour, comme au
// chapitre 10.
func NewTable(limit int) Table {
	start := taquin.New(3, 3, limit)
	t := Table{Levels: [][]taquin.Puzzle{{start}}, distance: map[[25]uint8]int{start.Layout(): 0}}
	for {
		var next []taquin.Puzzle
		for _, p := range t.Levels[len(t.Levels)-1] {
			for _, cell := range p.Neighbors() {
				q := p.Slide(cell).Shuffle(0, nil)
				if _, known := t.distance[q.Layout()]; !known {
					t.distance[q.Layout()] = len(t.Levels)
					next = append(next, q)
				}
			}
		}
		if len(next) == 0 {
			return t
		}
		t.Levels = append(t.Levels, next)
	}
}

// Perfect est l'avis de quelqu'un qui connaît toutes les distances.
func (t Table) Perfect(p taquin.Puzzle) float64 {
	return 1 - float64(t.distance[p.Layout()])/32
}

// Shaky est l'avis de quelqu'un qui connaît les distances, mais se trompe au hasard,
// de plusieurs coups en plus ou en moins. Sur un même puzzle, il se trompe toujours
// de la même façon.
func (t Table) Shaky(mistake int, rng *rand.Rand) Glance {
	guess := map[[25]uint8]int{}
	for distance, level := range t.Levels {
		for _, p := range level {
			guess[p.Layout()] = distance + rng.Intn(2*mistake+1) - mistake
		}
	}
	return func(p taquin.Puzzle) float64 {
		return max(0, min(1, 1-float64(guess[p.Layout()])/32))
	}
}

// Pick tire au sort un puzzle à une distance donnée.
func (t Table) Pick(distance int, rng *rand.Rand) taquin.Puzzle {
	return t.Levels[distance][rng.Intn(len(t.Levels[distance]))]
}

// Judge montre deux puzzles à un avis, et lui demande lequel est le plus près d'être
// rangé. Il retourne la part de bonnes réponses. Hésiter compte pour une moitié.
func (t Table) Judge(g Glance, pairs int, rng *rand.Rand) float64 {
	right := 0.0
	for range pairs {
		near, far := 4+rng.Intn(20), 0
		far = near + 1 + rng.Intn(24-near)
		a, b := g(t.Pick(near, rng)), g(t.Pick(far, rng))
		if a > b {
			right++
		} else if a == b {
			right += 0.5
		}
	}
	return right / float64(pairs)
}
