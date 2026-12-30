package mcts

import "github.com/owulveryck/alphazego/decision"

// SearchResult décrit ce qu'une recherche a appris sur les coups de la racine.
type SearchResult struct {
	// Moves contient les états atteignables depuis la racine, dans l'ordre de
	// [decision.State.PossibleMoves].
	Moves []decision.State
	// Visits contient le nombre de visites de chaque coup de Moves. Un coup
	// jamais exploré a 0 visite.
	Visits []float64
}

// Policy retourne la part des visites reçue par chaque coup. C'est la cible
// d'apprentissage de la policy dans AlphaZero. Retourne nil si aucun coup n'a
// été visité.
func (r SearchResult) Policy() []float64 {
	var total float64
	for _, v := range r.Visits {
		total += v
	}
	if total == 0 {
		return nil
	}
	policy := make([]float64, len(r.Visits))
	for i, v := range r.Visits {
		policy[i] = v / total
	}
	return policy
}

// Search effectue la même recherche que [MCTS.RunMCTS], mais retourne la
// répartition des visites entre les coups au lieu du seul meilleur coup. Les
// deux listes sont vides si s est terminal.
func (m *MCTS) Search(s decision.State, iterations int) SearchResult {
	root := m.search(s, iterations)
	if root.isTerminal() {
		return SearchResult{}
	}
	moves := root.getPossibleMoves()
	result := SearchResult{
		Moves:  append([]decision.State(nil), moves...),
		Visits: make([]float64, len(moves)),
	}
	// Les enfants sont créés dans l'ordre des coups : children[i] correspond
	// à moves[i], même si l'expansion est incomplète.
	for i, child := range root.children {
		result.Visits[i] = child.visits
	}
	return result
}
