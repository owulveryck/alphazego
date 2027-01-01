// Package mcts contient le moteur du chapitre 19, qui accepte maintenant une part de
// hasard : quelqu'un dont on connaît les réponses possibles, et leurs chances.
package mcts

import (
	"math"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	before "github.com/owulveryck/alphazego/livre/chapitre19/mcts"
)

// Curiosity dose la curiosité, comme au chapitre 13.
const Curiosity = before.Curiosity

// Evaluator donne deux avis sur une situation : c'est l'interface du chapitre 13.
type Evaluator = before.Evaluator

// Gains est ce que chacun peut espérer, entre 0 et 1.
type Gains = before.Gains

// Chance est une situation dont la suite ne se choisit pas : elle se tire au sort.
type Chance interface {
	decision.State
	// Probabilities retourne les chances de chaque suite, dans l'ordre de PossibleMoves.
	// Leur somme fait 1. Elle retourne nil quand quelqu'un choisit.
	Probabilities() []float64
}

// Node est une ligne d'un carnet.
type Node struct {
	State    decision.State // la situation où mène ce choix
	Prior    float64        // ce que l'instinct pense de ce choix, ou ses chances d'arriver
	Visits   float64        // nombre d'essais passés par ici
	Gains    Gains          // ce que chacun peut espérer ici
	chance   bool           // la suite se tire au sort
	parent   *Node          // la ligne d'avant
	children []*Node        // le carnet d'après : une ligne par suite
}

// worth est ce que ce choix promet à celui qui le fait.
func (n *Node) worth() float64 { return n.Gains[n.State.PreviousActor()] }

// puct est la note du chapitre 19.
func puct(n *Node) float64 {
	return n.worth() + Curiosity*n.Prior*math.Sqrt(n.parent.Visits)/(1+n.Visits)
}

// late dit de combien d'essais une suite tirée au sort est en retard sur ses chances.
func late(n *Node) float64 { return n.Prior*n.parent.Visits - n.Visits }

// descend suit les meilleures notes quand quelqu'un choisit, et les chances quand la suite
// se tire au sort, jusqu'à une situation jamais ouverte.
func descend(n *Node) *Node {
	for len(n.children) > 0 {
		score := puct
		if n.chance {
			score = late
		}
		best := n.children[0]
		for _, child := range n.children {
			if score(child) > score(best) {
				best = child
			}
		}
		n = best
	}
	return n
}

// expand écrit toutes les lignes du carnet. Si la suite se tire au sort, les chances
// remplacent l'instinct.
func expand(n *Node, policy []float64) {
	if s, ok := n.State.(Chance); ok {
		if chances := s.Probabilities(); chances != nil {
			policy, n.chance = chances, true
		}
	}
	for i, next := range n.State.PossibleMoves() {
		n.children = append(n.children, &Node{State: next, Prior: policy[i], parent: n})
	}
}

// best retourne les gains du meilleur choix déjà essayé.
func (n *Node) best() Gains {
	var best *Node
	for _, child := range n.children {
		if child.Visits > 0 && (best == nil || child.worth() > best.worth()) {
			best = child
		}
	}
	return best.Gains
}

// average retourne la moyenne des gains des suites déjà essayées, où chacune compte
// selon ses chances.
func (n *Node) average() Gains {
	gains, sum := Gains{}, 0.0
	for _, child := range n.children {
		if child.Visits > 0 {
			sum += child.Prior
			for who, gain := range child.Gains {
				gains[who] += child.Prior * gain
			}
		}
	}
	for who := range gains {
		gains[who] /= sum
	}
	return gains
}

// backpropagate remonte jusqu'au départ.
func backpropagate(n *Node, gains Gains) {
	n.Visits++
	n.Gains = gains
	for n = n.parent; n != nil; n = n.parent {
		n.Visits++
		if n.chance {
			n.Gains = n.average()
		} else {
			n.Gains = n.best()
		}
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

// Children retourne la première page du carnet : une ligne par suite.
func (n *Node) Children() []*Node { return n.children }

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
