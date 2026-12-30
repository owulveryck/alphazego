package selfplay

import (
	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
)

// Uniform est un [mcts.Evaluator] sans aucune connaissance : tous les coups se
// valent et tous les états sont neutres. C'est le point de départ « tabula
// rasa » d'AlphaZero, à donner à [NewTable] pour un jeu dont les règles
// désignent le gagnant.
type Uniform struct{}

var _ mcts.Evaluator = Uniform{}

// Evaluate retourne une policy uniforme et une valeur nulle pour chaque acteur.
func (Uniform) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
	policy := make([]float64, len(state.PossibleMoves()))
	for i := range policy {
		policy[i] = 1 / float64(len(policy))
	}
	return policy, map[decision.ActorID]float64{state.CurrentActor(): 0, state.PreviousActor(): 0}
}
