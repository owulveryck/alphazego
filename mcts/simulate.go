package mcts

import (
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
)

// simulate performs a random playthrough from the current state until a terminal state is reached.
// It selects moves randomly and advances the state until it can be evaluated as a win, lose, or draw.
// The random generator comes from the parent MCTS instance (if available),
// enabling reproducibility via a fixed seed.
//
// If the state implements [decision.RandomMover], RandomMove is used instead
// of PossibleMoves to reduce allocations (N → 1 per rollout step).
//
// La suite d'un [decision.ChanceState] est tirée selon ses probabilités. S'il
// implémente aussi RandomMover, c'est à RandomMove de les respecter.
func (node *mctsNode) simulate() decision.ActorID {
	// Fallback sur le générateur global pour les tests unitaires qui
	// construisent des nœuds sans instance MCTS. En production, node.mcts
	// est toujours non-nil (créé par newNode).
	rng, float := rand.Intn, rand.Float64
	if node.mcts != nil && node.mcts.rng != nil {
		rng, float = node.mcts.rng.Intn, node.mcts.rng.Float64
	}

	currentState := node.state

	// Vérifier une seule fois si l'état implémente RandomMover.
	// En pratique, tous les états d'un même jeu ont le même type concret :
	// si le premier l'implémente, les suivants aussi.
	if _, ok := currentState.(decision.RandomMover); ok {
		for {
			result := currentState.Evaluate()
			if result != decision.Undecided {
				return result
			}
			currentState = currentState.(decision.RandomMover).RandomMove(rng)
		}
	}

	_, chancy := currentState.(decision.ChanceState)
	for {
		result := currentState.Evaluate()
		if result != decision.Undecided {
			return result
		}
		possibleMoves := currentState.PossibleMoves()
		if len(possibleMoves) == 0 {
			// Malformed State: Evaluate() says Undecided but no moves available.
			// Treat as stalemate to avoid panic.
			return decision.Stalemate
		}
		if chancy {
			if p := decision.Chances(currentState); p != nil {
				currentState = possibleMoves[decision.Draw(p, float())]
				continue
			}
		}
		currentState = possibleMoves[rng(len(possibleMoves))]
	}
}
