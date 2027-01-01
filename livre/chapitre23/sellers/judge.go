package sellers

import (
	"math"
	"math/rand"
)

// Predictor annonce les chances de chaque réponse.
type Predictor func(Situation) []float64

// Surprise note un prédicteur : 0 s'il savait tout d'avance. Elle est grande quand ce qui
// arrive était jugé improbable. Par exemple, 0,69 si c'était jugé probable à 50 %, et 2,3
// à 10 %.
func Surprise(exam []Count, predict Predictor) float64 {
	sum, total := 0.0, 0.0
	for _, c := range exam {
		chances := predict(c.Situation)
		for reply, number := range c.Replies {
			if number > 0 {
				sum -= number * math.Log(chances[reply])
			}
		}
		total += c.Total
	}
	return sum / total
}

// Notebook est un cahier : une page par situation, avec les réponses comptées. Sans page,
// il donne la moyenne de toutes les situations où l'offre était la même.
func Notebook(study []Count) Predictor {
	pages, byOffer := map[Situation]Count{}, [Levels + 1]Count{}
	for _, c := range study {
		pages[c.Situation] = c
		o := &byOffer[c.Offer]
		o.Total += c.Total
		for reply, number := range c.Replies {
			o.Replies[reply] += number
		}
	}
	return func(s Situation) []float64 {
		open, possible := allowed(s), 0.0
		for _, ok := range open {
			if ok {
				possible++
			}
		}
		// Une réponse jamais vue garde une petite chance : rien n'est impossible.
		chances := make([]float64, Replies)
		mix := func(c Count, doubt float64, before func(int) float64) {
			next := make([]float64, Replies)
			for reply := range chances {
				if open[reply] {
					next[reply] = (c.Replies[reply] + doubt*before(reply)) / (c.Total + doubt)
				}
			}
			copy(chances, next)
		}
		mix(byOffer[s.Offer], 1, func(int) float64 { return 1 / possible })
		mix(pages[s], 5, func(reply int) float64 { return chances[reply] })
		return chances
	}
}

// Sample tire au sort un petit nombre de réponses parmi toutes celles que l'on connaît.
func Sample(counts []Count, number int, rng *rand.Rand) []Count {
	total := 0.0
	for _, c := range counts {
		total += c.Total
	}
	drawn := make([]Count, len(counts))
	for i, c := range counts {
		drawn[i].Situation = c.Situation
	}
	for range number {
		x := rng.Float64() * total
	search:
		for i, c := range counts {
			if x >= c.Total {
				x -= c.Total
				continue
			}
			for reply, n := range c.Replies {
				if x -= n; x < 0 {
					drawn[i].Replies[reply]++
					drawn[i].Total++
					break search
				}
			}
		}
	}
	var some []Count
	for _, c := range drawn {
		if c.Total > 0 {
			some = append(some, c)
		}
	}
	return some
}
