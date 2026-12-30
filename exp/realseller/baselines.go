package realseller

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"runtime"
	"sync"

	"github.com/owulveryck/alphazego/decision/samples/haggling"
)

// Predictor donne la probabilité de chaque réponse du vendeur, dans l'ordre de [Reply].
type Predictor func(Situation) []float64

// Table prédit la réponse moyenne observée dans des situations semblables : même niveau
// d'offre, même réponse précédente, et même prix demandé ou même offre précédente. Elle
// ignore l'objet et le vendeur. Un réseau qui ne la bat pas ne sert à rien.
type Table struct {
	exact, offer map[place]*[replies]float64
}

// place est une case du tableau, en pas.
type place struct {
	offer  int
	last   Reply // asks pour toutes les contre-offres
	detail int   // prix demandé, ou offre précédente ; 0 pour une première offre
}

// String nomme la case. Ces noms sont enregistrés, voir [Model.Seen].
func (p place) String() string {
	switch {
	case p.detail == 0:
		return fmt.Sprintf("offre %d %%", 100*p.offer/Steps)
	case p.last == asks:
		return fmt.Sprintf("offre %d %%, le vendeur demande %d %%", 100*p.offer/Steps, 100*p.detail/Steps)
	}
	return fmt.Sprintf("offre %d %%, le vendeur %s à %d %%", 100*p.offer/Steps, p.last, 100*p.detail/Steps)
}

func placeOf(s Situation) place {
	p := place{offer: toStep(float64(s.Offer))}
	if s.Round == 0 {
		return p
	}
	if ask, ok := s.Last.Price(); ok {
		p.last, p.detail = asks, toStep(ask)
	} else {
		p.last, p.detail = s.Last, toStep(float64(s.Previous))
	}
	return p
}

// NewTable compte les réponses des exemples.
func NewTable(examples []Example) *Table {
	t := &Table{exact: map[place]*[replies]float64{}, offer: map[place]*[replies]float64{}}
	count := func(m map[place]*[replies]float64, p place, r Reply) {
		if m[p] == nil {
			m[p] = new([replies]float64)
		}
		m[p][r]++
	}
	for _, e := range examples {
		p := placeOf(e.Situation)
		count(t.exact, p, e.Reply)
		count(t.offer, place{offer: p.offer}, e.Reply)
	}
	return t
}

// Predict est un [Predictor]. Une case peu remplie est complétée par celles du même
// niveau d'offre, pour qu'aucune réponse ne soit jugée impossible.
func (t *Table) Predict(s Situation) []float64 {
	p := make([]float64, replies)
	for r := range p {
		p[r] = 1 / float64(replies)
	}
	const weight = 25 // la case moins précise compte comme 25 exemples
	blend := func(counts *[replies]float64) {
		if counts == nil {
			return
		}
		var total float64
		for _, c := range counts {
			total += c
		}
		for r, c := range counts {
			p[r] = (c + weight*p[r]) / (total + weight)
		}
	}
	at := placeOf(s)
	blend(t.offer[place{offer: at.offer}])
	blend(t.exact[at])
	return p
}

// FitFormula cherche, pour la formule de [haggling], les habitudes qui expliquent le
// mieux les réponses aux premières offres des exemples. Il essaie tries vendeurs : la
// moitié au hasard, puis des variantes du meilleur.
func FitFormula(examples []Example, tries int, rng *rand.Rand) (haggling.Habits, error) {
	var counts [Steps][replies]float64
	var total float64
	for _, e := range examples {
		if step := toStep(float64(e.Offer)); e.Round == 0 && step < Steps {
			counts[step][grouped(e.Reply)]++
			total++
		}
	}
	if total == 0 {
		return haggling.Habits{}, errors.New("realseller: aucune première offre")
	}
	var best haggling.Habits
	bestFit := math.Inf(-1)
	for i := range tries {
		h := haggling.Habits{
			Floor:     [2]float64{0.05 + 0.9*rng.Float64(), 1},
			Anchoring: rng.Float64(), Concession: rng.Float64(), Impatience: rng.Float64(),
			Offense: rng.Float64(), Noise: 0.9 * rng.Float64(),
		}
		h.Floor[1] = h.Floor[0] + (1-h.Floor[0])*rng.Float64()
		if i >= tries/2 {
			// Des variantes de plus en plus proches du meilleur.
			width := 0.2 * (1 - float64(i-tries/2)/float64(tries-tries/2))
			near := func(x, low, high float64) float64 { return min(max(x+width*rng.NormFloat64(), low), high) }
			h = haggling.Habits{
				Floor:     [2]float64{near(best.Floor[0], 0.05, 1), near(best.Floor[1], 0.05, 1)},
				Anchoring: near(best.Anchoring, 0, 1), Concession: near(best.Concession, 0, 1),
				Impatience: near(best.Impatience, 0, 1), Offense: near(best.Offense, 0, 1),
				Noise: near(best.Noise, 0.01, 0.9),
			}
			h.Floor[1] = max(h.Floor[0], h.Floor[1])
		}
		formula, err := formulaReplies(h)
		if err != nil {
			return h, err
		}
		var fit float64
		for step := range counts {
			for r, c := range counts[step] {
				if c > 0 {
					fit += c * math.Log(max(formula[step][r], 1e-9))
				}
			}
		}
		if fit > bestFit {
			best, bestFit = h, fit
		}
	}
	return best, nil
}

// Invented retourne les habitudes du vendeur inventé de [haggling], avec un peu de flou :
// sans lui, il jugerait impossibles des réponses bien réelles.
func Invented() haggling.Habits {
	h := haggling.DefaultParams().Habits
	h.Noise = 0.2
	return h
}

// Formula retourne ce que prédit la formule de [haggling] pour une première offre
// inférieure au prix affiché. Pour elle, refuser, se taire et vendre à quelqu'un d'autre
// ne font qu'un : tout est compté dans [Refuses], voir [Grouped].
func Formula(h haggling.Habits) (Predictor, error) {
	table, err := formulaReplies(h)
	if err != nil {
		return nil, err
	}
	return func(s Situation) []float64 { return table[min(toStep(float64(s.Offer)), Steps-1)][:] }, nil
}

// formulaReplies retourne les réponses de la formule à chaque niveau de première offre.
func formulaReplies(h haggling.Habits) (*[Steps][replies]float64, error) {
	p := haggling.DefaultParams()
	p.Steps, p.Lowest, p.Habits = Steps, 1./Steps, h
	start, err := haggling.New(p)
	if err != nil {
		return nil, err
	}
	table := new([Steps][replies]float64)
	for _, move := range start.PossibleMoves() {
		offered := move.(*haggling.Haggling)
		offer, ok := offered.Offer()
		if !ok {
			continue // l'acheteur accepte le prix affiché
		}
		answers := offered.PossibleMoves()
		for i, probability := range offered.Probabilities() {
			answer, reply := answers[i].(*haggling.Haggling), Refuses
			if _, over := answer.Saving(); !over {
				reply = Asks(answer.Ask())
			} else if answer.Bought() {
				reply = Accepts
			}
			table[toStep(offer)][reply] += probability
		}
	}
	return table, nil
}

// grouped confond les trois façons de ne pas vendre.
func grouped(r Reply) Reply {
	if r == Silent || r == Gone {
		return Refuses
	}
	return r
}

// Grouped confond les trois façons de ne pas vendre dans [Refuses], pour comparer un
// prédicteur à [Formula].
func Grouped(p Predictor) Predictor {
	return func(s Situation) []float64 {
		merged := make([]float64, replies)
		for r, x := range p(s) {
			merged[grouped(Reply(r))] += x
		}
		return merged
	}
}

// GroupedExamples retourne les premières offres inférieures au prix affiché, les seules
// que la formule sait prédire, avec les réponses de [Grouped].
func GroupedExamples(examples []Example) []Example {
	var kept []Example
	for _, e := range examples {
		if e.Round == 0 && toStep(float64(e.Offer)) < Steps {
			e.Reply = grouped(e.Reply)
			kept = append(kept, e)
		}
	}
	return kept
}

// Surprise mesure l'erreur d'un prédicteur : la moyenne de -log(p), où p est la
// probabilité qu'il donnait à la vraie réponse. 0 serait un devin ; une surprise de 0,1 de
// moins veut dire que la vraie réponse était jugée 10 % plus probable. C'est la
// quantité que l'apprentissage diminue.
func Surprise(examples []Example, predict Predictor) float64 {
	return mean(examples, func(e Example) float64 { return -math.Log(max(predict(e.Situation)[e.Reply], 1e-9)) })
}

// mean calcule une moyenne sur les exemples.
func mean(examples []Example, of func(Example) float64) float64 {
	return sum(gather(examples, of)) / float64(len(examples))
}

// gather calcule of pour chaque exemple, dans l'ordre, avec tous les cœurs.
func gather[T any](examples []Example, of func(Example) T) []T {
	results := make([]T, len(examples))
	size := len(examples)/(8*runtime.GOMAXPROCS(0)) + 1
	free := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wait sync.WaitGroup
	for start := 0; start < len(examples); start += size {
		free <- struct{}{}
		wait.Go(func() {
			for i := start; i < min(start+size, len(examples)); i++ {
				results[i] = of(examples[i])
			}
			<-free
		})
	}
	wait.Wait()
	return results
}
