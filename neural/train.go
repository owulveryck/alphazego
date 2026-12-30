package neural

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"
)

// Sample est un exemple d'apprentissage.
type Sample struct {
	// Features est l'état, tel que fourni à [Network.Predict].
	Features []float32
	// Legal indique les actions permises.
	Legal []bool
	// Policy est la distribution à imiter (π), nulle pour les actions
	// illégales. Dans AlphaZero, c'est la répartition des visites du MCTS.
	Policy []float64
	// Values contient les résultats à prédire (z), dans [-1, 1], un par valeur
	// du réseau.
	Values []float64
}

// checkBatch vérifie que le lot est utilisable par le réseau. Les conditions
// sont écrites sous forme positive pour rejeter aussi NaN.
func (n *Network) checkBatch(batch []Sample) error {
	if len(batch) == 0 {
		return errors.New("neural: lot vide")
	}
	for i, s := range batch {
		if err := n.checkInput(s.Features, s.Legal); err != nil {
			return fmt.Errorf("exemple %d : %w", i, err)
		}
		if len(s.Policy) != n.actions {
			return fmt.Errorf("neural: exemple %d : policy de taille %d, %d attendue", i, len(s.Policy), n.actions)
		}
		var sum float64
		for k, p := range s.Policy {
			if !(p >= 0) || (p > 0 && !s.Legal[k]) {
				return fmt.Errorf("neural: exemple %d : probabilité %v invalide pour l'action %d", i, p, k)
			}
			sum += p
		}
		if !(math.Abs(sum-1) < 1e-6) {
			return fmt.Errorf("neural: exemple %d : policy de somme %v", i, sum)
		}
		if len(s.Values) != n.values {
			return fmt.Errorf("neural: exemple %d : %d valeurs, %d attendues", i, len(s.Values), n.values)
		}
		for _, v := range s.Values {
			if !(v >= -1 && v <= 1) {
				return fmt.Errorf("neural: exemple %d : valeur %v hors de [-1, 1]", i, v)
			}
		}
	}
	return nil
}

// Loss retourne la perte moyenne du réseau sur le lot :
//
//	(z-v)² - Σ π·log(p) + l2·‖θ‖²
//
// Avec plusieurs valeurs, (z-v)² est leur moyenne : l'importance de la policy ne
// dépend pas du nombre d'acteurs.
//
// Même un réseau parfait garde une perte non nulle si π hésite entre plusieurs
// coups : le deuxième terme ne descend pas sous l'entropie de π.
func (n *Network) Loss(batch []Sample, l2 float64) (float64, error) {
	if err := n.checkBatch(batch); err != nil {
		return 0, err
	}
	var loss float64
	for _, s := range batch {
		loss += sampleLoss(n.forward(s.Features, s.Legal), s)
	}
	return loss/float64(len(batch)) + l2*dot(n.params, n.params), nil
}

// sampleLoss retourne la perte d'une prédiction, sans régularisation.
func sampleLoss(a activations, s Sample) float64 {
	var loss float64
	for m, z := range s.Values {
		loss += (z - a.values[m]) * (z - a.values[m]) / float64(len(s.Values))
	}
	for k, p := range s.Policy {
		if p > 0 { // évite 0 × -Inf pour les actions illégales
			loss -= p * a.logPolicy[k]
		}
	}
	return loss
}

// Train effectue un pas de descente de gradient sur le lot et retourne la perte
// mesurée avant ce pas. rate est la longueur du pas, l2 le poids de la
// régularisation (1e-4 dans AlphaGo Zero).
//
// Un grand lot est réparti entre les cœurs de l'ordinateur. Le résultat ne dépend pas
// de leur nombre.
func (n *Network) Train(batch []Sample, rate, l2 float64) (float64, error) {
	if err := n.checkBatch(batch); err != nil {
		return 0, err
	}
	loss, grad := n.gradient(batch, l2)
	for i, g := range grad {
		n.params[i] -= rate * g
	}
	return loss, nil
}

// chunk est le nombre d'exemples confiés d'un coup à un cœur. Cette taille ne dépend
// pas de l'ordinateur : le résultat non plus, quel que soit son nombre de cœurs.
const chunk = 32

// gradient retourne la perte et sa dérivée par rapport à chaque paramètre, dans
// l'ordre de params. Le lot doit être valide. Au-delà de [chunk] exemples, le calcul
// est réparti entre les cœurs.
func (n *Network) gradient(batch []Sample, l2 float64) (float64, []float64) {
	scale := 1 / float64(len(batch))
	chunks := slices.Collect(slices.Chunk(batch, chunk))
	losses, grads := make([]float64, len(chunks)), make([][]float64, len(chunks))
	compute := func(c int) {
		grads[c] = make([]float64, len(n.params))
		g := n.view(grads[c])
		for _, s := range chunks[c] {
			a := n.forward(s.Features, s.Legal)
			losses[c] += scale * sampleLoss(a, s)
			n.backward(a, s, scale, g)
		}
	}
	var wait sync.WaitGroup
	for c := 1; c < len(chunks); c++ {
		wait.Go(func() { compute(c) })
	}
	compute(0)
	wait.Wait()

	// Les morceaux sont additionnés dans l'ordre, pas dans celui où ils finissent :
	// l'ordre change les arrondis.
	loss, grad := losses[0], grads[0]
	for c := 1; c < len(chunks); c++ {
		loss += losses[c]
		for i, x := range grads[c] {
			grad[i] += x
		}
	}
	for i, p := range n.params {
		grad[i] += 2 * l2 * p
	}
	return loss + l2*dot(n.params, n.params), grad
}

// backward ajoute à g le gradient d'un exemple, multiplié par scale. Le calcul
// remonte des sorties vers les entrées, en appliquant la règle de la chaîne.
func (n *Network) backward(a activations, s Sample, scale float64, g weights) {
	// deltaHidden accumule la dérivée de la perte par rapport à chaque neurone de
	// la dernière couche cachée. Les deux têtes y contribuent.
	top := a.hidden[len(a.hidden)-1]
	deltaHidden := make([]float64, len(top))

	// Tête policy. La dérivée de l'entropie croisée à travers le softmax se
	// simplifie en p - π. Elle est nulle pour une action illégale.
	for k := range a.policy {
		delta := scale * (a.policy[k] - s.Policy[k])
		if delta == 0 {
			continue
		}
		g.policyB[k] += delta
		for j, h := range top {
			g.policyW[k*len(top)+j] += delta * h
			deltaHidden[j] += delta * n.policyW[k*len(top)+j]
		}
	}

	// Tête value : dérivée du carré, puis de tanh, qui vaut 1 - tanh².
	for m, v := range a.values {
		delta := scale * 2 * (v - s.Values[m]) / float64(n.values) * (1 - v*v)
		g.valueB[m] += delta
		for j, h := range top {
			g.valueW[m*len(top)+j] += delta * h
			deltaHidden[j] += delta * n.valueW[m*len(top)+j]
		}
	}

	// Couches cachées, de la dernière à la première. Chacune transmet à la
	// précédente sa part de responsabilité. Un neurone éteint par ReLU ne
	// transmet aucun gradient.
	for l := len(a.hidden) - 1; l >= 0; l-- {
		in := a.inputs
		if l > 0 {
			in = a.hidden[l-1]
		}
		deltaIn := make([]float64, len(in))
		for j, h := range a.hidden[l] {
			if h <= 0 {
				continue
			}
			g.hiddenB[l][j] += deltaHidden[j]
			for i, x := range in {
				g.hiddenW[l][j*len(in)+i] += deltaHidden[j] * x
				deltaIn[i] += deltaHidden[j] * n.hiddenW[l][j*len(in)+i]
			}
		}
		deltaHidden = deltaIn
	}
}
