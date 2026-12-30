package mcts

import (
	"math"

	"github.com/owulveryck/alphazego/decision"
)

// expandChance développe ce nœud si sa suite est tirée au sort
// ([decision.ChanceState]), et indique si c'est le cas. Toutes les suites sont
// créées d'un coup : leurs probabilités sont connues, il n'y a rien à évaluer.
func (node *mctsNode) expandChance() (bool, error) {
	probabilities := decision.Chances(node.state)
	if probabilities == nil {
		return false, nil
	}
	if err := node.expandAll(probabilities); err != nil {
		return true, err
	}
	node.chances = probabilities
	return true, nil
}

// selectByChance retourne la suite la plus en retard sur sa probabilité : après N
// visites, une suite de probabilité p en a reçu environ p·N. La moyenne des essais
// tend ainsi vers l'espérance plus vite qu'avec un tirage au sort, et la recherche
// reste reproductible.
func (node *mctsNode) selectByChance() *mctsNode {
	var latest *mctsNode
	late := math.Inf(-1)
	for i, child := range node.children {
		if l := node.chances[i]*(node.visits+1) - child.visits; l > late {
			late, latest = l, child
		}
	}
	return latest
}

// expectedValues retourne la moyenne des valeurs des suites déjà visitées, pesées
// par leur probabilité. Au moins une suite doit avoir été visitée.
func (node *mctsNode) expectedValues() map[decision.ActorID]float64 {
	values := make(map[decision.ActorID]float64)
	var total float64
	for i, child := range node.children {
		if child.visits == 0 {
			continue
		}
		total += node.chances[i]
		for actor, v := range child.values {
			values[actor] += node.chances[i] * v
		}
	}
	for actor := range values {
		values[actor] /= total
	}
	return values
}
