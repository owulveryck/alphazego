package mcts

import "github.com/owulveryck/alphazego/decision"

// Evaluator fournit une évaluation d'une position de jeu.
// Il est utilisé par le MCTS pour remplacer les rollouts aléatoires (values)
// et guider l'exploration (policy).
//
// Pour un MCTS pur, un évaluateur effectue des rollouts aléatoires avec
// une policy uniforme. Pour AlphaZero, un réseau de neurones fournit
// les deux en un seul appel.
type Evaluator interface {
	// Evaluate prend un état et retourne :
	//   - policy : probabilité a priori pour chaque action légale,
	//     dans le même ordre que [decision.State.PossibleMoves].
	//     La somme des éléments doit être égale à 1.
	//   - values : estimation de victoire pour chaque acteur, dans [-1, 1].
	//     La clé est l'[decision.ActorID], la valeur est l'estimation :
	//     1 signifie victoire certaine, -1 défaite certaine, 0 match nul.
	//     La map doit contenir au minimum les ActorIDs présents dans le
	//     problème (CurrentActor, PreviousActor, et tout autre acteur).
	//
	//   Exemples :
	//     - 2 joueurs somme nulle : {Cross: 0.8, Circle: -0.8}
	//     - 1 acteur :              {Player: 0.7}
	//     - 3 acteurs :             {A: 0.6, B: -0.3, C: -0.3}
	Evaluate(state decision.State) (policy []float64, values map[decision.ActorID]float64)
}

// TerminalEvaluator est une interface optionnelle qu'un [Evaluator] peut
// implémenter pour noter les états terminaux de façon graduée.
//
// Par défaut, un état terminal vaut 1 pour l'acteur désigné par
// [decision.State.Evaluate], -1 pour les autres et 0 en cas de match nul.
// C'est exact pour un jeu, dont les règles désignent le gagnant. Ce ne l'est
// pas quand « terminé » ne veut pas dire « réussi » : un raisonnement peut
// conclure à tort, une stratégie complète peut être mauvaise.
//
// Cette interface n'est utilisée que par un MCTS créé avec [NewAlphaMCTS].
type TerminalEvaluator interface {
	Evaluator

	// EvaluateTerminal retourne la valeur d'un état terminal pour chaque
	// acteur, dans [-1, 1], avec la même convention que [Evaluator.Evaluate].
	// Retourner nil laisse le moteur appliquer la valeur par défaut.
	//
	// Le moteur n'appelle cette méthode que sur un état dont Evaluate est
	// différent de [decision.Undecided], et une seule fois par nœud : le
	// résultat est conservé pour les visites suivantes.
	EvaluateTerminal(state decision.State) map[decision.ActorID]float64
}
