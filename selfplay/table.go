package selfplay

import (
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
	base    mcts.Evaluator
	entries map[string]*entry
}

var _ mcts.TerminalEvaluator = (*Table)(nil)

// NewTable crée une table vide. base évalue les états inconnus et, s'il
// implémente [mcts.TerminalEvaluator], les états terminaux.
func NewTable(base mcts.Evaluator) *Table {
	return &Table{base: base, entries: make(map[string]*entry)}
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
	if te, ok := t.base.(mcts.TerminalEvaluator); ok {
		return te.EvaluateTerminal(state)
	}
	return nil
}

// learn rapproche l'entrée de l'exemple. Le pas vaut 1/n à la n-ième visite,
// soit une moyenne, sans descendre sous minRate : les premiers exemples,
// produits par une table ignorante, finissent ainsi par être oubliés.
func (t *Table) learn(ex example, minRate float64) {
	e, ok := t.entries[ex.id]
	if !ok {
		e = &entry{
			policy: make([]float64, len(ex.policy)),
			values: make(map[decision.ActorID]float64, len(ex.values)),
		}
		t.entries[ex.id] = e
	}
	e.count++
	rate := max(1/float64(e.count), minRate)
	for i, p := range ex.policy {
		e.policy[i] += rate * (p - e.policy[i])
	}
	for actor, v := range ex.values {
		e.values[actor] += rate * (v - e.values[actor])
	}
}
