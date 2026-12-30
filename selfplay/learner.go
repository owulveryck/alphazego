package selfplay

import (
	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
)

// Learner est un évaluateur qui apprend de ses parties. C'est ce qu'un [Trainer]
// entraîne : une [Table], un [Net], ou toute autre implémentation.
//
// S'il implémente aussi [mcts.TerminalEvaluator], ses notes des états terminaux
// servent de gains à la recherche et à l'apprentissage.
type Learner interface {
	mcts.Evaluator

	// Learn met l'évaluateur à jour. Le [Trainer] l'appelle après chaque
	// partie, avec ses exemples dans l'ordre du jeu. Une [Memory] l'appelle
	// avec des exemples de parties différentes, sans ordre. Learn ne doit pas
	// modifier les exemples.
	Learn(examples []Example) error
}

// Example est ce qu'une partie d'auto-jeu enseigne sur un état.
type Example struct {
	// State est l'état où une décision a été prise.
	State decision.State
	// Policy est la répartition des visites entre les coups, dans l'ordre de
	// [decision.State.PossibleMoves].
	Policy []float64
	// Values est le gain de chaque acteur à la fin de la partie, dans [-1, 1].
	// La map est partagée entre les exemples d'une même partie.
	Values map[decision.ActorID]float64
}

var (
	_ Learner = (*Table)(nil)
	_ Learner = (*Net)(nil)
	_ Learner = (*Memory)(nil)
)
