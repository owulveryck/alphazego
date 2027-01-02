// Package neural contient un réseau de neurones écrit en entier, sans bibliothèque. Il
// reçoit des nombres, et répond par des nombres. Il ne sait rien du morpion.
package neural

import (
	"math"
	"math/rand"
)

// Neuron fait une somme : chaque entrée multipliée par son poids, plus un nombre de
// départ.
type Neuron struct {
	Weights []float64 // un poids par entrée
	Start   float64   // le nombre de départ, avant toute entrée
}

// Sum calcule la somme. Par exemple, avec les poids 2 et 3, le départ 1 et les entrées
// 1 et 0, elle vaut 1 + 2×1 + 3×0 = 3.
func (n Neuron) Sum(inputs []float64) float64 {
	sum := n.Start
	for i, x := range inputs {
		sum += n.Weights[i] * x
	}
	return sum
}

// Network est un réseau à deux rangées. La première cherche des motifs dans les entrées.
// La seconde répond : une note par action, puis une dernière pour la valeur.
type Network struct {
	Hidden []Neuron // la première rangée : 64 neurones pour le morpion
	Output []Neuron // la seconde : 10 pour le morpion
}

// New retourne un réseau dont tous les poids sont tirés au hasard : il ne sait rien.
func New(inputs, hidden, actions int, rng *rand.Rand) *Network {
	row := func(neurons, inputs int, size float64) []Neuron {
		neuron := make([]Neuron, neurons)
		for i := range neuron {
			neuron[i].Weights = make([]float64, inputs)
			for j := range neuron[i].Weights {
				neuron[i].Weights[j] = size * rng.NormFloat64()
			}
		}
		return neuron
	}
	// Plus un neurone a d'entrées, plus ses poids de départ sont petits. Sinon, sa somme
	// serait trop grande pour que le réseau apprenne.
	return &Network{
		Hidden: row(hidden, inputs, math.Sqrt(2/float64(inputs))),
		Output: row(actions+1, hidden, math.Sqrt(1/float64(hidden))),
	}
}

// Numbers retourne tous les nombres réglables du réseau, toujours dans le même ordre.
func (n *Network) Numbers() []*float64 {
	var all []*float64
	for _, row := range [][]Neuron{n.Hidden, n.Output} {
		for i := range row {
			for j := range row[i].Weights {
				all = append(all, &row[i].Weights[j])
			}
			all = append(all, &row[i].Start)
		}
	}
	return all
}

// signals retourne ce que dit chaque neurone de la première rangée. Une somme négative
// ne dit rien : elle devient 0.
func (n *Network) signals(inputs []float64) []float64 {
	signals := make([]float64, len(n.Hidden))
	for i, neuron := range n.Hidden {
		signals[i] = max(0, neuron.Sum(inputs))
	}
	return signals
}

// answer transforme les signaux en réponses.
func (n *Network) answer(signals []float64, allowed []bool) (policy []float64, value float64) {
	last := len(n.Output) - 1
	scores := make([]float64, last)
	for i := range scores {
		scores[i] = n.Output[i].Sum(signals)
	}
	return Shares(scores, allowed), Squash(n.Output[last].Sum(signals))
}

// Predict retourne l'instinct et la valeur. L'instinct a une part par action, et la
// somme fait 1. Une action interdite a 0. La valeur est entre 0 et 1.
func (n *Network) Predict(inputs []float64, allowed []bool) (policy []float64, value float64) {
	return n.answer(n.signals(inputs), allowed)
}

// Shares transforme des notes en parts, dont la somme fait 1. Une note plus haute d'un
// point donne une part 2,7 fois plus grande. Par exemple, 2, 1 et 0 donnent 67 %, 24 %
// et 9 %.
func Shares(scores []float64, allowed []bool) []float64 {
	top := math.Inf(-1)
	for i, score := range scores {
		if allowed[i] {
			top = max(top, score)
		}
	}
	shares, sum := make([]float64, len(scores)), 0.0
	for i, score := range scores {
		if allowed[i] {
			shares[i] = math.Exp(score - top)
			sum += shares[i]
		}
	}
	for i := range shares {
		shares[i] /= sum
	}
	return shares
}

// Squash ramène n'importe quelle note entre 0 et 1. Par exemple, 0 donne 0,5, et 2
// donne 0,88.
func Squash(score float64) float64 {
	return 1 / (1 + math.Exp(-score))
}
