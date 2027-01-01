package main

import (
	"math/rand"
	"slices"

	"github.com/owulveryck/alphazego/livre/chapitre20/haggling"
)

// Profile est ce que l'on croit des habitudes d'un vendeur : une liste de vendeurs
// imaginés, et les chances de chacun d'être le bon.
type Profile struct {
	Habits  []haggling.Habits
	Chances []float64 // leur somme fait 1
}

// Imagine retourne tous les vendeurs que l'on envisage, avec la même chance pour chacun.
func Imagine() *Profile {
	var all []haggling.Habits
	for _, concession := range []float64{0.2, 0.4, 0.6, 0.8} {
		for _, influence := range []float64{0, 0.2, 0.4, 0.6} {
			for _, impatience := range []float64{0, 0.05, 0.1, 0.15} {
				for _, offense := range []float64{0, 0.25, 0.5, 0.75, 1} {
					all = append(all, haggling.Habits{
						Concession: concession, Influence: influence,
						Impatience: impatience, Offense: offense,
					})
				}
			}
		}
	}
	chances := make([]float64, len(all))
	for i := range chances {
		chances[i] = 1 / float64(len(all))
	}
	return &Profile{all, chances}
}

// sale commence une discussion avec l'un de ces vendeurs, sans savoir lequel. Chacun peut
// avoir n'importe quel prix minimum.
func (p *Profile) sale() *haggling.Sale {
	var sellers []haggling.Seller
	var belief []float64
	for i, habits := range p.Habits {
		secrets := habits.Secrets()
		for range secrets {
			belief = append(belief, p.Chances[i]/float64(len(secrets)))
		}
		sellers = append(sellers, secrets...)
	}
	return haggling.NewBelieving(offers, haggling.Price, sellers, belief)
}

// Learn rejoue une discussion passée avec chaque vendeur imaginé. Ceux qui n'auraient pas
// répondu ainsi perdent leurs chances.
func (p *Profile) Learn(past *haggling.Sale) {
	after, ok := p.sale().Replay(past)
	if !ok {
		return // personne n'aurait répondu ainsi : cette discussion ne nous apprend rien
	}
	_, belief := after.Belief()
	each := len(belief) / len(p.Habits) // les prix minimums possibles de chaque vendeur
	for i := range p.Chances {
		p.Chances[i] = 0
		for _, chance := range belief[i*each : (i+1)*each] {
			p.Chances[i] += chance
		}
	}
}

// Likely retourne les vendeurs les plus probables.
func (p *Profile) Likely(n int) *Profile {
	order := make([]int, len(p.Habits))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if p.Chances[a] > p.Chances[b] {
			return -1
		}
		if p.Chances[a] < p.Chances[b] {
			return 1
		}
		return 0
	})
	few, sum := &Profile{}, 0.0
	for _, i := range order[:n] {
		if p.Chances[i] > 0 {
			few.Habits = append(few.Habits, p.Habits[i])
			few.Chances = append(few.Chances, p.Chances[i])
			sum += p.Chances[i]
		}
	}
	for i := range few.Chances {
		few.Chances[i] /= sum
	}
	return few
}

// Guess retourne la valeur la plus probable d'une habitude, et ses chances.
func (p *Profile) Guess(habit func(haggling.Habits) float64) (value, chance float64) {
	sums := map[float64]float64{}
	for i, h := range p.Habits {
		sums[habit(h)] += p.Chances[i]
	}
	for v, c := range sums {
		if c > chance || c == chance && v < value {
			value, chance = v, c
		}
	}
	return value, chance
}

// Memory dit quelles discussions passées nous sont parvenues.
type Memory int

const (
	Everything Memory = iota // toutes
	OnlyDeals                // seulement celles qui ont fini par une vente
	OnlyHigh                 // seulement celles qui commençaient à 750 € ou plus
)

// Past invente des discussions passées de ce vendeur, avec des acheteurs qui proposent un
// peu n'importe quoi.
func Past(habits haggling.Habits, n int, memory Memory, rng *rand.Rand) []*haggling.Sale {
	lowest := haggling.Lowest
	if memory == OnlyHigh {
		lowest = 750
	}
	anyone := func(s *haggling.Sale) *haggling.Sale {
		moves := s.PossibleMoves()
		first := s.Talk().Offer == 0
		if first {
			moves = moves[(lowest-haggling.Lowest)/haggling.Step:]
		}
		if len(moves) == 1 || !first && rng.Float64() < 0.3 {
			return s.Close()
		}
		return moves[rng.Intn(len(moves)-1)].(*haggling.Sale)
	}
	var past []*haggling.Sale
	for tries := 0; len(past) < n && tries < 100*n; tries++ {
		seller := haggling.Seller{Habits: habits, Floor: 600 + haggling.Step*rng.Intn(8)}
		steps := haggling.Meet(haggling.New(offers, haggling.Price, []haggling.Seller{seller}), anyone, rng)
		if end := steps[len(steps)-1]; memory != OnlyDeals || end.Bought() {
			past = append(past, end)
		}
	}
	return past
}
