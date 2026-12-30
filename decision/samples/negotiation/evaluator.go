package negotiation

import (
	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
)

// Evaluator relie la négociation au MCTS. Il n'apporte aucune connaissance
// stratégique : priors uniformes et valeur neutre pour les états en cours. Seuls
// les gains des états terminaux guident la recherche.
//
// Il implémente [mcts.TerminalEvaluator] et n'accepte que des états de type
// *[Negotiation].
type Evaluator struct{}

var _ mcts.TerminalEvaluator = Evaluator{}

// Evaluate retourne une policy uniforme et une valeur neutre pour chaque partie.
func (Evaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
	n := state.(*Negotiation)
	var count int
	switch n.phase {
	case proposing:
		count = n.params.Units + 1
	case responding:
		count = 2
	}
	policy := make([]float64, count)
	for i := range policy {
		policy[i] = 1 / float64(count)
	}
	return policy, map[decision.ActorID]float64{PartyA: 0, PartyB: 0}
}

// EvaluateTerminal retourne le gain de chaque partie, ramené de [0, 1] à
// l'intervalle [-1, 1] attendu par le moteur.
func (Evaluator) EvaluateTerminal(state decision.State) map[decision.ActorID]float64 {
	payoffs, ok := state.(*Negotiation).Payoffs()
	if !ok {
		return nil
	}
	return map[decision.ActorID]float64{
		PartyA: 2*payoffs[0] - 1,
		PartyB: 2*payoffs[1] - 1,
	}
}
