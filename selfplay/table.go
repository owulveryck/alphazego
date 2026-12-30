package selfplay

import (
	"fmt"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
)

// entry est ce que la table a appris sur un état.
type entry struct {
	policy []float64
	values map[decision.ActorID]float64
	count  int
}

// Table est un [mcts.Evaluator] qui retient une policy et des valeurs par état,
// indexées par [decision.State.ID]. Elle joue le rôle du réseau de neurones
// d'AlphaZero, sans généraliser : elle ne sait rien d'un état jamais rencontré,
// pour lequel elle s'en remet à un évaluateur de base.
//
// Une Table n'est pas utilisable par plusieurs goroutines pendant un
// entraînement.
type Table struct {
	// MinRate est le pas d'apprentissage minimal, dans [0, 1]. Le pas vaut 1/n
	// au n-ième exemple d'un état, soit une moyenne, sans descendre sous
	// MinRate : les premiers exemples, produits par une table ignorante,
	// finissent ainsi par être oubliés. [NewTable] choisit 0.02.
	MinRate float64

	base    mcts.Evaluator
	entries map[string]*entry
}

var _ mcts.TerminalEvaluator = (*Table)(nil)

// NewTable crée une table vide. base évalue les états inconnus et, s'il
// implémente [mcts.TerminalEvaluator], les états terminaux.
func NewTable(base mcts.Evaluator) *Table {
	return &Table{MinRate: 0.02, base: base, entries: make(map[string]*entry)}
}

// Len retourne le nombre d'états appris.
func (t *Table) Len() int { return len(t.entries) }

// Knows indique si la table a appris quelque chose sur cet état. Sinon, Evaluate
// s'en remet à l'évaluateur de base.
func (t *Table) Knows(state decision.State) bool {
	_, ok := t.entries[state.ID()]
	return ok
}

// Evaluate retourne la policy et les valeurs apprises pour l'état, ou celles de
// l'évaluateur de base si l'état est inconnu.
func (t *Table) Evaluate(state decision.State) ([]float64, map[decision.ActorID]float64) {
	if e, ok := t.entries[state.ID()]; ok {
		return e.policy, e.values
	}
	return t.base.Evaluate(state)
}

// EvaluateTerminal délègue à l'évaluateur de base. Retourne nil, donc la valeur
// par défaut du moteur, s'il ne note pas les états terminaux.
func (t *Table) EvaluateTerminal(state decision.State) map[decision.ActorID]float64 {
	return evaluateTerminal(t.base, state)
}

// Learn rapproche la table de chaque exemple (voir [Table.MinRate]).
func (t *Table) Learn(game []Example) error {
	if !(t.MinRate >= 0 && t.MinRate <= 1) {
		return fmt.Errorf("selfplay: MinRate = %v hors de [0, 1]", t.MinRate)
	}
	for _, ex := range game {
		t.learn(ex)
	}
	return nil
}

// learn rapproche l'entrée de l'état de l'exemple.
func (t *Table) learn(ex Example) {
	id := ex.State.ID()
	e, ok := t.entries[id]
	if !ok {
		e = &entry{
			policy: make([]float64, len(ex.Policy)),
			values: make(map[decision.ActorID]float64, len(ex.Values)),
		}
		t.entries[id] = e
	}
	e.count++
	rate := max(1/float64(e.count), t.MinRate)
	for i, p := range ex.Policy {
		e.policy[i] += rate * (p - e.policy[i])
	}
	for actor, v := range ex.Values {
		e.values[actor] += rate * (v - e.values[actor])
	}
}
