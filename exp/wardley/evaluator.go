package wardley

import (
	"context"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/reasoning"
)

// ProgressInfo contient les informations de progression d'une évaluation MCTS.
type ProgressInfo struct {
	// EvalCount est le nombre d'états évalués (cartes finales comprises) depuis
	// la création de l'Evaluator ou le dernier appel à ResetCounters.
	EvalCount int
	// LLMCalls est le nombre total d'appels au Judge (LLM).
	LLMCalls int
	// CandidateCount est le nombre de candidats générés à cette expansion
	// (0 pour une carte finale).
	CandidateCount int
	// Value est le score de l'état courant (dans [-1, 1] après conversion).
	Value float64
}

// neutralScore est le score supposé quand le [reasoning.Judge] est en erreur.
// Il est converti en value 0 : une panne ne dit rien de la stratégie évaluée.
const neutralScore = 0.5

// Evaluator implémente [mcts.Evaluator] et [mcts.TerminalEvaluator] pour
// l'exploration stratégique Wardley. Il utilise les confidences cachées par
// [State.PossibleMoves] comme policy, et un [reasoning.Judge] pour estimer la
// value de l'état courant, y compris celle des cartes finales.
type Evaluator struct {
	judge     reasoning.Judge
	ctx       context.Context
	evalCount int
	llmCalls  int
	// Progress est appelé après chaque évaluation si non nil.
	Progress func(ProgressInfo)
}

// NewEvaluator crée un Evaluator qui utilise le [reasoning.Judge] donné.
func NewEvaluator(ctx context.Context, judge reasoning.Judge) *Evaluator {
	return &Evaluator{
		judge: judge,
		ctx:   ctx,
	}
}

// ResetCounters remet les compteurs à zéro (utile entre deux steps).
func (e *Evaluator) ResetCounters() {
	e.evalCount = 0
	e.llmCalls = 0
}

// Evaluate retourne la policy et les values pour un état de carte Wardley.
//
// La policy est construite à partir des scores de confiance des candidats
// générés par le [Proposer] (cachés dans l'état). La value est l'estimation
// de la qualité stratégique de l'état courant, convertie de [0, 1] vers
// [-1, 1] : value_mcts = value_judge * 2 - 1. Si le Judge est en erreur, la
// value est neutre (0).
func (e *Evaluator) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
	moves := state.PossibleMoves()
	n := len(moves)
	if n == 0 {
		return nil, map[decision.ActorID]float64{}
	}

	ws, ok := state.(*State)
	if !ok {
		policy := make([]float64, n)
		for i := range policy {
			policy[i] = 1.0 / float64(n)
		}
		return policy, map[decision.ActorID]float64{Player: 0.0}
	}

	e.evalCount++
	e.llmCalls++ // PossibleMoves a déjà fait 1 appel LLM (Proposer)

	policy := ws.CachedConfidences()
	sum := 0.0
	for _, p := range policy {
		sum += p
	}
	if sum > 0 {
		for i := range policy {
			policy[i] /= sum
		}
	}

	return policy, map[decision.ActorID]float64{Player: e.scoreState(ws, n)}
}

// EvaluateTerminal note une carte finale (profondeur maximale atteinte) avec le
// Judge. Sans cela, toutes les cartes finales vaudraient 0 et le dernier move
// serait choisi sur la seule confiance annoncée par le [Proposer].
//
// Implémente [mcts.TerminalEvaluator].
func (e *Evaluator) EvaluateTerminal(state decision.State) map[decision.ActorID]float64 {
	ws, ok := state.(*State)
	if !ok {
		return nil
	}
	e.evalCount++
	return map[decision.ActorID]float64{Player: e.scoreState(ws, 0)}
}

// scoreState demande au Judge la value de l'état, dans [-1, 1], et signale la
// progression.
func (e *Evaluator) scoreState(ws *State, candidateCount int) float64 {
	score, err := e.judge.Score(e.ctx, formatValuePrompt(ws.WTG2Text(), ws.Question(), ws.History()))
	if err != nil {
		score = neutralScore
	}
	value := score*2 - 1

	e.llmCalls++
	if e.Progress != nil {
		e.Progress(ProgressInfo{
			EvalCount:      e.evalCount,
			LLMCalls:       e.llmCalls,
			CandidateCount: candidateCount,
			Value:          value,
		})
	}
	return value
}
