package sellers

import (
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre15/neural"
)

// Net est un vendeur appris. Le réseau est celui du chapitre 15 : l'instinct, qui disait
// quel coup jouer, dit maintenant ce que le vendeur va répondre.
type Net struct{ Network *neural.Network }

// inputs est le nombre d'entrées du réseau.
const inputs = 5 + 3 + Levels + Levels + 3

// New retourne un vendeur qui ne sait rien.
func New(neurons int, rng *rand.Rand) *Net {
	return &Net{neural.New(inputs, neurons, Replies, rng)}
}

// Inputs décrit une situation en nombres. La plupart répondent à une question par oui, 1,
// ou par non, 0. Par exemple : l'offre est-elle de 65 % ?
func Inputs(s Situation) []float64 {
	in := make([]float64, inputs)
	in[s.Band] = 1
	in[5+int(s.Before)] = 1
	in[8+s.Offer-1] = 1
	last := in[8+2*Levels:]
	last[0] = float64(s.Offer) / Levels
	switch s.Before {
	case Refused:
		last[1] = float64(s.Level) / Levels
		last[2] = float64(s.Offer-s.Level) / Levels // de combien l'acheteur est monté
	case Asked:
		in[8+Levels+s.Level-1] = 1
	}
	return in
}

// allowed dit quelles réponses sont possibles : un vendeur ne demande pas moins que ce
// qu'on lui offre.
func allowed(s Situation) []bool {
	open := make([]bool, Replies)
	for reply := range open {
		open[reply] = reply <= No || AskedLevel(reply) >= s.Offer
	}
	return open
}

// Predict retourne les chances de chaque réponse.
func (n *Net) Predict(s Situation) []float64 {
	chances, _ := n.Network.Predict(Inputs(s), allowed(s))
	return chances
}

// saving est ce qu'économise, en moyenne, un acheteur qui accepte le prix demandé, en part
// du prix affiché.
func saving(s Situation, chances []float64) float64 {
	sum := 0.0
	for reply, chance := range chances {
		switch {
		case reply == Yes:
			sum += chance * (1 - float64(s.Offer)/Levels)
		case reply != No:
			sum += chance * (1 - float64(AskedLevel(reply))/Levels)
		}
	}
	return sum
}

// Learn montre au réseau des situations tirées au sort, chacune d'autant plus souvent
// qu'elle est fréquente, et le corrige avec ce que les vendeurs ont répondu. Le pas
// diminue peu à peu.
func (n *Net) Learn(counts []Count, steps int, rng *rand.Rand) {
	lessons := make([]neural.Lesson, len(counts))
	until := make([]float64, len(counts)) // les totaux, additionnés au fur et à mesure
	sum := 0.0
	for i, c := range counts {
		shares := make([]float64, Replies)
		for reply, number := range c.Replies {
			shares[reply] = number / c.Total
		}
		lessons[i] = neural.Lesson{
			Inputs: Inputs(c.Situation), Allowed: allowed(c.Situation), Policy: shares, Value: saving(c.Situation, shares),
		}
		sum += c.Total
		until[i] = sum
	}
	batch := make([]neural.Lesson, 32)
	for step := range steps {
		for i := range batch {
			x := rng.Float64() * sum
			low, high := 0, len(until)-1
			for low < high {
				if middle := (low + high) / 2; until[middle] <= x {
					low = middle + 1
				} else {
					high = middle
				}
			}
			batch[i] = lessons[low]
		}
		n.Network.Learn(batch, 0.3*(1-0.95*float64(step)/float64(steps)))
	}
}
