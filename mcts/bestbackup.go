package mcts

import (
	"math"

	"github.com/owulveryck/alphazego/decision"
)

// Option modifie le comportement d'un MCTS créé avec [NewAlphaMCTS].
type Option func(*MCTS)

// WithBestMoveBackup donne à chaque état la valeur de son meilleur coup
// exploré, du point de vue de l'acteur qui choisit. Par défaut, un état vaut la
// moyenne de tous les essais qui le traversent, y compris les mauvais coups
// explorés.
//
// La moyenne sous-estime les états qui demandent de bien jouer ensuite, ce qui
// peut inverser deux coups de valeurs proches. Cette option corrige ce biais,
// mais elle est plus sensible au bruit : retenir le maximum favorise les
// évaluations trop optimistes. Elle convient donc quand les gains terminaux
// sont exacts et que l'évaluateur est fiable, par exemple après entraînement.
//
// Si la suite d'un état est tirée au sort, il vaut la moyenne de ses suites, pesées
// par leur probabilité : on ne choisit pas sa chance.
//
// Elle suppose que [decision.State.PreviousActor] d'un état enfant est l'acteur
// courant de son parent, comme le demande le contrat de [decision.State].
func WithBestMoveBackup() Option {
	return func(m *MCTS) { m.bestMoveBackup = true }
}

// backpropagateBest met à jour les statistiques de ce nœud jusqu'à la racine.
// Ce nœud prend les valeurs données ; chaque ancêtre reprend celles de son
// meilleur enfant visité.
//
// wins est recalculé pour que wins/visits soit la valeur du nœud : puct() reste
// ainsi identique dans les deux modes.
//
// Un acteur absent de values est neutre (0), comme dans [backpropagateValue].
func (node *mctsNode) backpropagateBest(values map[decision.ActorID]float64) {
	for n := node; n != nil; n = n.parent {
		if n != node {
			if n.chances != nil {
				values = n.expectedValues()
			} else {
				values = n.bestChildValues()
			}
		}
		n.values = values
		n.visits++
		n.logVisits = fastLog(n.visits)
		n.sqrtVisits = fastSqrt(n.visits)
		n.wins = values[n.previousActor] * n.visits
	}
}

// bestChildValues retourne les valeurs de l'enfant visité que préfère l'acteur
// qui choisit. Au moins un enfant doit avoir été visité.
func (n *mctsNode) bestChildValues() map[decision.ActorID]float64 {
	best := math.Inf(-1)
	var values map[decision.ActorID]float64
	for _, child := range n.children {
		if child.visits == 0 {
			continue
		}
		if q := child.values[child.previousActor]; q > best {
			best, values = q, child.values
		}
	}
	return values
}

// outcomeValues retourne la valeur par défaut d'un nœud sans suite : 1 pour le
// gagnant, -1 pour les autres acteurs, 0 pour tous (nil) sans gagnant. Le
// résultat est caché dans values, car un nœud terminal est souvent revisité.
func (n *mctsNode) outcomeValues() map[decision.ActorID]float64 {
	winner := n.outcome()
	if winner == decision.Stalemate {
		return nil
	}
	if n.values == nil {
		n.values = make(map[decision.ActorID]float64)
		// Seuls les acteurs du chemin comptent : ce sont les seuls dont la
		// valeur est lue pendant la remontée.
		for a := n; a != nil; a = a.parent {
			n.values[a.previousActor] = -1
		}
		n.values[winner] = 1
	}
	return n.values
}
