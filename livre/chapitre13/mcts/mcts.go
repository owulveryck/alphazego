// Package mcts contient le moteur du chapitre 12, qui demande maintenant deux avis :
// ce que vaut une situation, et quels choix regarder d'abord.
package mcts

import (
	"math"
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
)

// Curiosity dose la curiosité : à 0, le moteur ne suit que la moyenne. Plus le nombre
// est grand, plus il écoute l'instinct et le doute.
const Curiosity = 1.5

// Evaluator donne deux avis sur une situation.
type Evaluator interface {
	// Evaluate retourne l'instinct et la valeur.
	//
	// L'instinct (policy) a un nombre par choix, dans l'ordre de PossibleMoves. Leur
	// somme fait 1. Par exemple {0.7, 0.2, 0.1} : « regardez surtout le premier ».
	//
	// La valeur (values) est celle du chapitre 12 : ce que chacun peut espérer, entre
	// 0 et 1.
	Evaluate(s decision.State) (
		policy []float64,
		values map[decision.ActorID]float64,
	)
}

// Node est une ligne d'un carnet.
type Node struct {
	State    decision.State // la situation où mène ce choix
	Prior    float64        // ce que l'instinct pense de ce choix, entre 0 et 1
	Visits   float64        // nombre d'essais passés par ici, par exemple 10
	Total    float64        // la somme des avis, pour celui qui a fait ce choix
	parent   *Node          // la ligne d'avant
	children []*Node        // le carnet d'après : une ligne par choix
}

// puct est la note d'AlphaZero : la moyenne, plus l'instinct, qui pèse de moins en
// moins à mesure que l'on essaie ce choix.
func puct(n *Node) float64 {
	mean := 0.0
	if n.Visits > 0 {
		mean = n.Total / n.Visits
	}
	return mean + Curiosity*n.Prior*math.Sqrt(n.parent.Visits)/(1+n.Visits)
}

// descend suit les meilleures notes, jusqu'à une situation jamais ouverte.
func descend(n *Node) *Node {
	for len(n.children) > 0 {
		best := n.children[0]
		for _, child := range n.children {
			if puct(child) > puct(best) {
				best = child
			}
		}
		n = best
	}
	return n
}

// expand écrit d'un coup toutes les lignes du carnet, avec ce qu'en pense l'instinct.
// Aucune n'est encore essayée.
func expand(n *Node, policy []float64) {
	for i, next := range n.State.PossibleMoves() {
		n.children = append(n.children, &Node{State: next, Prior: policy[i], parent: n})
	}
}

// backpropagate remonte jusqu'au départ. Chaque ligne compte un essai de plus, et
// ajoute ce que l'avis promet à celui qui a fait ce choix.
func backpropagate(n *Node, values map[decision.ActorID]float64) {
	for ; n != nil; n = n.parent {
		n.Visits++
		n.Total += values[n.State.PreviousActor()]
	}
}

// Search fait des essais depuis une situation, et retourne la première page du
// carnet.
func Search(s decision.State, trials int, eval Evaluator) *Node {
	root := &Node{State: s}
	for range trials {
		n := descend(root)
		policy, values := eval.Evaluate(n.State)
		expand(n, policy)
		backpropagate(n, values)
	}
	return root
}

// Best retourne le choix le plus essayé. À égalité, le premier.
func (n *Node) Best() *Node {
	best := n.children[0]
	for _, child := range n.children {
		if child.Visits > best.Visits {
			best = child
		}
	}
	return best
}

// Children retourne la première page du carnet : une ligne par choix.
func (n *Node) Children() []*Node {
	return n.children
}

// Uniform est l'instinct de celui qui n'en a pas : la même part pour chaque choix.
func Uniform(moves int) []float64 {
	policy := make([]float64, moves)
	for i := range policy {
		policy[i] = 1 / float64(moves)
	}
	return policy
}

// Playout finit la partie au hasard, comme depuis le chapitre 4. Le gagnant a 1, et
// les autres 0. Sans gagnant, chacun a 0,5.
func Playout(s decision.State, actors []decision.ActorID, rng *rand.Rand) map[decision.ActorID]float64 {
	for moves := s.PossibleMoves(); len(moves) > 0; moves = s.PossibleMoves() {
		s = moves[rng.Intn(len(moves))]
	}
	values := map[decision.ActorID]float64{}
	for _, actor := range actors {
		switch s.Evaluate() {
		case actor:
			values[actor] = 1
		case decision.Stalemate:
			values[actor] = 0.5
		}
	}
	return values
}
