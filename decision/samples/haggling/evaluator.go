package haggling

import (
	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
)

// Evaluator relie le marchandage au MCTS sans aucun conseil : toutes les offres se
// valent au départ, et une situation en cours vaut 0, comme un achat manqué. Seuls
// les gains obtenus guident la recherche.
//
// Il n'accepte que des états de type *[Haggling].
type Evaluator struct{}

var _ mcts.TerminalEvaluator = Evaluator{}

// Evaluate retourne une policy uniforme et une valeur nulle.
func (Evaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
	policy := make([]float64, len(state.PossibleMoves()))
	for i := range policy {
		policy[i] = 1 / float64(len(policy))
	}
	return policy, map[decision.ActorID]float64{Buyer: 0}
}

// EvaluateTerminal retourne le gain de l'acheteur, voir [Haggling.Saving], ramené à
// 1 au plus : c'est une part du budget si celui-ci dépasse le prix affiché.
func (Evaluator) EvaluateTerminal(state decision.State) map[decision.ActorID]float64 {
	h := state.(*Haggling)
	saving, ok := h.Saving()
	if !ok {
		return nil
	}
	return map[decision.ActorID]float64{Buyer: saving / max(1, h.params.Budget)}
}
