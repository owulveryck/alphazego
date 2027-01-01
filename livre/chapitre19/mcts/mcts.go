// Package mcts contient le moteur du chapitre 13, avec un changement : une situation est
// jugée sur son meilleur choix, et non plus sur la moyenne de tous les essais.
package mcts

import (
	"math"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	before "github.com/owulveryck/alphazego/livre/chapitre13/mcts"
)

// Curiosity dose la curiosité, comme au chapitre 13.
const Curiosity = before.Curiosity

// Evaluator donne deux avis sur une situation : c'est l'interface du chapitre 13.
type Evaluator = before.Evaluator

// Gains est ce que chacun peut espérer, entre 0 et 1.
type Gains = map[decision.ActorID]float64

// Node est une ligne d'un carnet.
type Node struct {
	State    decision.State // la situation où mène ce choix
	Prior    float64        // ce que l'instinct pense de ce choix, entre 0 et 1
	Visits   float64        // nombre d'essais passés par ici
	Gains    Gains          // ce que chacun peut espérer ici, si chacun choisit au mieux
	parent   *Node          // la ligne d'avant
	children []*Node        // le carnet d'après : une ligne par choix
}

// worth est ce que ce choix promet à celui qui le fait. Un choix jamais essayé vaut 0.
func (n *Node) worth() float64 { return n.Gains[n.State.PreviousActor()] }

// puct est la note d'AlphaZero, avec ce que promet le choix à la place de la moyenne.
func puct(n *Node) float64 {
	return n.worth() + Curiosity*n.Prior*math.Sqrt(n.parent.Visits)/(1+n.Visits)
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
func expand(n *Node, policy []float64) {
	for i, next := range n.State.PossibleMoves() {
		n.children = append(n.children, &Node{State: next, Prior: policy[i], parent: n})
	}
}

// best retourne ce que chacun peut espérer du meilleur choix déjà essayé : le meilleur
// pour celui qui choisit.
func (n *Node) best() Gains {
	var best *Node
	for _, child := range n.children {
		if child.Visits > 0 && (best == nil || child.worth() > best.worth()) {
			best = child
		}
	}
	return best.Gains
}

// backpropagate remonte jusqu'au départ. À chaque étape, la situation prend les gains de
// son meilleur choix.
func backpropagate(n *Node, gains Gains) {
	n.Visits++
	n.Gains = gains
	for n = n.parent; n != nil; n = n.parent {
		n.Visits++
		n.Gains = n.best()
	}
}

// Search fait des essais depuis une situation, et retourne la première page du carnet.
func Search(s decision.State, trials int, eval Evaluator) *Node {
	root := &Node{State: s}
	for range trials {
		n := descend(root)
		policy, gains := eval.Evaluate(n.State)
		expand(n, policy)
		backpropagate(n, gains)
	}
	return root
}

// Children retourne la première page du carnet : une ligne par choix.
func (n *Node) Children() []*Node { return n.children }

// Shares retourne la part des essais reçue par chaque choix.
func (n *Node) Shares() []float64 {
	shares := make([]float64, len(n.children))
	for i, child := range n.children {
		shares[i] = child.Visits / (n.Visits - 1)
	}
	return shares
}
