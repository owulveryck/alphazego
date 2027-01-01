// Package mcts contient le moteur du chapitre 8, sans sa dernière trace de morpion :
// il ne sait plus combien de personnes agissent, ni dans quel ordre.
package mcts

import (
	"math"
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
)

// Node est une ligne d'un carnet : ce que l'on a vécu en arrivant dans une
// situation.
type Node struct {
	State    decision.State // la situation où mène ce choix
	Visits   float64        // nombre d'essais passés par ici, par exemple 10
	Wins     float64        // les points de celui qui a fait ce choix
	parent   *Node          // la ligne d'avant
	children []*Node        // le carnet d'après : une ligne par choix essayé
}

// ucb1 est la note du chapitre 3 : la moyenne, plus un bonus pour le doute.
func ucb1(n *Node) float64 {
	return n.Wins/n.Visits + math.Sqrt2*math.Sqrt(math.Log(n.parent.Visits)/n.Visits)
}

// descend suit les meilleures notes, tant que tous les choix ont déjà été essayés.
func descend(n *Node) *Node {
	for len(n.children) > 0 && len(n.children) == len(n.State.PossibleMoves()) {
		best := n.children[0]
		for _, child := range n.children {
			if ucb1(child) > ucb1(best) {
				best = child
			}
		}
		n = best
	}
	return n
}

// expand ajoute une ligne au carnet pour le premier choix jamais essayé.
func expand(n *Node) *Node {
	moves := n.State.PossibleMoves()
	if len(moves) == 0 {
		return n // c'est fini
	}
	next := moves[len(n.children)]
	child := &Node{
		State:  next,
		parent: n,
	}
	n.children = append(n.children, child)
	return child
}

// simulate finit au hasard, sans rien noter, et retourne le résultat.
func simulate(s decision.State, rng *rand.Rand) decision.ActorID {
	for moves := s.PossibleMoves(); len(moves) > 0; moves = s.PossibleMoves() {
		s = moves[rng.Intn(len(moves))]
	}
	return s.Evaluate()
}

// backpropagate remonte jusqu'au départ. Chaque ligne compte un essai de plus, et
// les points de celui qui a fait ce choix.
func backpropagate(n *Node, result decision.ActorID) {
	for ; n != nil; n = n.parent {
		n.Visits++
		switch result {
		case n.State.PreviousActor(): // celui qui vient d'agir
			n.Wins++
		case decision.Stalemate: // match nul
			n.Wins += 0.5
		}
	}
}

// Search fait des essais depuis une situation, et retourne la première page du
// carnet.
func Search(s decision.State, trials int, rng *rand.Rand) *Node {
	root := &Node{State: s}
	for range trials {
		n := expand(descend(root))
		backpropagate(n, simulate(n.State, rng))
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

// Children retourne la première page du carnet : une ligne par choix essayé.
func (n *Node) Children() []*Node {
	return n.children
}
