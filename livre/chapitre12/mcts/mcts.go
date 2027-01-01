// Package mcts contient le moteur du chapitre 9, avec un seul changement : au lieu
// de finir la partie au hasard, il demande un avis.
package mcts

import (
	"math"
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
)

// Evaluator donne un avis sur une situation.
type Evaluator interface {
	// Values dit ce que la situation vaut pour chacun, entre 0, le pire, et 1, le
	// mieux. Par exemple {1: 0.8, 2: 0.2}.
	Values(s decision.State) map[decision.ActorID]float64
}

// Node est une ligne d'un carnet : ce que l'on a vécu en arrivant dans une
// situation.
type Node struct {
	State    decision.State // la situation où mène ce choix
	Visits   float64        // nombre d'essais passés par ici, par exemple 10
	Total    float64        // la somme des avis, pour celui qui a fait ce choix
	parent   *Node          // la ligne d'avant
	children []*Node        // le carnet d'après : une ligne par choix essayé
}

// ucb1 est la note du chapitre 3 : la moyenne, plus un bonus pour le doute.
func ucb1(n *Node) float64 {
	return n.Total/n.Visits + math.Sqrt2*math.Sqrt(math.Log(n.parent.Visits)/n.Visits)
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
		n := expand(descend(root))
		backpropagate(n, eval.Values(n.State))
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

// Random est l'avis que nous utilisions depuis le chapitre 4, sans le savoir : finir
// au hasard, et regarder qui a gagné.
type Random struct {
	Rng    *rand.Rand
	Actors []decision.ActorID // tous ceux qui participent, pour le match nul
}

// Values joue une partie au hasard. Le gagnant a 1, et les autres 0. Sans gagnant,
// chacun a 0,5.
func (r Random) Values(s decision.State) map[decision.ActorID]float64 {
	for moves := s.PossibleMoves(); len(moves) > 0; moves = s.PossibleMoves() {
		s = moves[r.Rng.Intn(len(moves))]
	}
	values := map[decision.ActorID]float64{}
	if winner := s.Evaluate(); winner != decision.Stalemate {
		values[winner] = 1
		return values
	}
	for _, actor := range r.Actors {
		values[actor] = 0.5
	}
	return values
}
