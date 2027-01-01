package neural

import "math"

// Example est une question, avec la réponse que l'on voudrait.
type Example struct {
	Inputs  []float64
	Allowed []bool    // les actions permises
	Policy  []float64 // l'instinct attendu : une part par action
	Value   float64   // la valeur attendue, entre 0 et 1
}

// Loss note les erreurs du réseau sur des exemples, en moyenne. 0 est une note parfaite :
// toutes les réponses sont celles que l'on attendait.
func (n *Network) Loss(examples []Example) float64 {
	loss := 0.0
	for _, ex := range examples {
		policy, value := n.Predict(ex.Inputs, ex.Allowed)
		for i, expected := range ex.Policy {
			loss += gap(expected, policy[i])
		}
		loss += gap(ex.Value, value) + gap(1-ex.Value, 1-value)
	}
	return loss / float64(len(examples))
}

// gap compare une part attendue et la part donnée. L'écart coûte cher quand on attendait
// beaucoup, et que le réseau a donné presque rien.
func gap(expected, given float64) float64 {
	if expected == 0 {
		return 0
	}
	return expected * math.Log(expected/given)
}

// Gradient retourne, pour chaque nombre du réseau, dans quel sens et à quel point il a
// contribué aux erreurs. Le résultat a la même forme que le réseau.
func (n *Network) Gradient(examples []Example) *Network {
	blame := n.zero()
	for _, ex := range examples {
		signals := n.signals(ex.Inputs)
		policy, value := n.answer(signals, ex.Allowed)

		// L'erreur de chaque réponse : ce qu'elle a dit, moins ce qu'elle aurait dû dire.
		errors := make([]float64, len(n.Output))
		for i := range policy {
			errors[i] = policy[i] - ex.Policy[i]
		}
		errors[len(policy)] = value - ex.Value

		// L'erreur de chaque neurone de la première rangée : sa part dans les erreurs des
		// réponses. Un neurone qui n'a rien dit n'y est pour rien.
		hidden := make([]float64, len(n.Hidden))
		for i, signal := range signals {
			if signal > 0 {
				for j, neuron := range n.Output {
					hidden[i] += errors[j] * neuron.Weights[i]
				}
			}
		}

		share(blame.Output, errors, signals, len(examples))
		share(blame.Hidden, hidden, ex.Inputs, len(examples))
	}
	return blame
}

// share répartit l'erreur de chaque neurone entre ses poids, selon ce qui est entré par
// chacun : l'erreur multipliée par l'entrée.
func share(row []Neuron, errors, inputs []float64, examples int) {
	for i, e := range errors {
		if e == 0 {
			continue
		}
		e /= float64(examples)
		for j, x := range inputs {
			row[i].Weights[j] += e * x
		}
		row[i].Start += e
	}
}

// zero retourne un réseau de la même forme, avec des zéros partout.
func (n *Network) zero() *Network {
	empty := func(row []Neuron) []Neuron {
		zeros := make([]Neuron, len(row))
		for i := range row {
			zeros[i].Weights = make([]float64, len(row[i].Weights))
		}
		return zeros
	}
	return &Network{Hidden: empty(n.Hidden), Output: empty(n.Output)}
}

// Correct déplace chaque nombre un peu, dans le sens qui réduit l'erreur. rate est la
// taille du pas, par exemple 0,1.
func (n *Network) Correct(blame *Network, rate float64) {
	correct(n.Hidden, blame.Hidden, rate)
	correct(n.Output, blame.Output, rate)
}

// correct déplace les nombres d'une rangée.
func correct(row, blame []Neuron, rate float64) {
	for i := range row {
		for j, b := range blame[i].Weights {
			row[i].Weights[j] -= rate * b
		}
		row[i].Start -= rate * blame[i].Start
	}
}

// Learn montre des exemples au réseau, et le corrige une fois.
func (n *Network) Learn(examples []Example, rate float64) {
	n.Correct(n.Gradient(examples), rate)
}
