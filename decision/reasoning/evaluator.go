package reasoning

import (
	"context"
	"math"

	"github.com/owulveryck/alphazego/decision"
)

// neutralScore est le score supposé quand le [Judge] est en erreur. Il est
// converti en value 0 : une panne n'est ni une réussite ni un échec du
// raisonnement évalué.
const neutralScore = 0.5

// Evaluator implémente [mcts.Evaluator] et [mcts.TerminalEvaluator] pour le
// raisonnement par décomposition. Il utilise un [Judge] pour estimer la qualité
// de chaque chemin de raisonnement (policy), la progression vers la solution
// (value) et la justesse des conclusions (value terminale).
type Evaluator struct {
	judge Judge
	ctx   context.Context
}

// NewEvaluator crée un Evaluator qui utilise le [Judge] donné pour évaluer
// les chemins de raisonnement.
func NewEvaluator(ctx context.Context, judge Judge) *Evaluator {
	return &Evaluator{
		judge: judge,
		ctx:   ctx,
	}
}

// Evaluate retourne la policy et les values pour un état de raisonnement.
//
// La policy est construite en demandant au [Judge] de scorer chaque état
// enfant (étape candidate). Les scores sont normalisés pour sommer à 1.
//
// La value est l'estimation de progression de l'état courant vers la solution.
// Le [Judge] retourne un score dans [0, 1] qui est converti en [-1, 1] pour
// la backpropagation MCTS : value_mcts = value_judge * 2 - 1
// (0 → -1, 0.5 → 0, 1 → +1). Si le [Judge] est en erreur, la value est neutre (0).
//
// Si l'état n'est pas un *[State] (type assertion échoue), une policy uniforme
// et une value neutre (0.0) sont retournées en fallback.
func (e *Evaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
	moves := state.PossibleMoves()
	n := len(moves)
	if n == 0 {
		return nil, map[decision.ActorID]float64{}
	}

	rs, ok := state.(*State)
	if !ok {
		// fallback : policy uniforme, value neutre
		policy := make([]float64, n)
		for i := range policy {
			policy[i] = 1.0 / float64(n)
		}
		return policy, map[decision.ActorID]float64{Player: 0.0}
	}

	// Policy : scorer chaque candidat
	policy := make([]float64, n)
	for i, move := range moves {
		child, ok := move.(*State)
		if !ok {
			policy[i] = 1.0 / float64(n)
			continue
		}
		prompt := formatJudgePrompt(child.question, child.criterion, child.steps)
		score, err := e.judge.Score(e.ctx, prompt)
		if err != nil {
			score = 1.0 / float64(n) // fallback uniforme
		}
		policy[i] = math.Max(score, 1e-8) // éviter les zéros
	}

	// Normaliser la policy
	sum := 0.0
	for _, p := range policy {
		sum += p
	}
	for i := range policy {
		policy[i] /= sum
	}

	// Value : scorer l'état courant
	valuePrompt := formatValuePrompt(rs.question, rs.criterion, rs.steps)
	value, err := e.judge.Score(e.ctx, valuePrompt)
	if err != nil {
		value = neutralScore
	}

	return policy, map[decision.ActorID]float64{Player: toValue(value)}
}

// EvaluateTerminal note un raisonnement conclu en demandant au [Judge] d'en
// évaluer la qualité. Sans cela, le MCTS créditerait toute conclusion d'une
// victoire, même fausse. Si le [Judge] est en erreur, la value est neutre (0).
//
// Retourne nil, sans appeler le [Judge], pour un raisonnement arrêté à la
// profondeur maximale : il n'a pas de réponse à noter et garde la valeur
// neutre d'un [decision.Stalemate].
//
// Implémente [mcts.TerminalEvaluator].
func (e *Evaluator) EvaluateTerminal(state decision.State) map[decision.ActorID]float64 {
	rs, ok := state.(*State)
	if !ok || rs.Evaluate() != Player {
		return nil
	}
	score, err := e.judge.Score(e.ctx, formatJudgePrompt(rs.question, rs.criterion, rs.steps))
	if err != nil {
		score = neutralScore
	}
	return map[decision.ActorID]float64{Player: toValue(score)}
}

// toValue convertit un score du [Judge] dans [0, 1] en value MCTS dans [-1, 1].
func toValue(score float64) float64 {
	return score*2 - 1
}
