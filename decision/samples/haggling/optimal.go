package haggling

import "github.com/owulveryck/alphazego/decision"

// Solver calcule la solution exacte d'un marchandage, en examinant toutes ses
// suites. C'est possible ici parce que les règles du vendeur sont connues et les
// prix peu nombreux. Il sert à juger les autres méthodes.
//
// Il retient les états déjà résolus et ne doit donc servir que pour des états
// issus du même [New].
type Solver struct{ values map[string]float64 }

// NewSolver crée un solveur vierge.
func NewSolver() *Solver { return &Solver{values: map[string]float64{}} }

// Len retourne le nombre d'états résolus.
func (s *Solver) Len() int { return len(s.values) }

// Value retourne le gain moyen de l'acheteur depuis cet état, s'il décide toujours
// au mieux.
func (s *Solver) Value(h *Haggling) float64 {
	if saving, ok := h.Saving(); ok {
		return saving
	}
	if v, ok := s.values[h.ID()]; ok {
		return v
	}
	var v float64
	if h.phase == answering {
		moves, probabilities := h.answers()
		for i, m := range moves {
			v += probabilities[i] * s.Value(m.(*Haggling))
		}
	} else {
		_, v = s.Best(h)
	}
	s.values[h.ID()] = v
	return v
}

// Best retourne la meilleure décision de l'acheteur et son gain moyen. À égalité,
// c'est la première dans l'ordre de [Haggling.PossibleMoves].
func (s *Solver) Best(h *Haggling) (*Haggling, float64) {
	var best *Haggling
	var value float64
	for _, m := range h.buyerMoves() {
		if v := s.Value(m.(*Haggling)); best == nil || v > value+1e-12 {
			best, value = m.(*Haggling), v
		}
	}
	return best, value
}

// Strategy est la meilleure stratégie possible, voir [Solver.Best].
func (s *Solver) Strategy(h *Haggling) decision.State {
	best, _ := s.Best(h)
	return best
}

// Outcome résume ce que donne une stratégie en moyenne.
type Outcome struct {
	Saving float64 // gain de l'acheteur, voir [Haggling.Saving]
	Deal   float64 // probabilité que l'achat se fasse
}

// Expected retourne le résultat moyen d'une stratégie depuis cet état, toutes les
// réponses du vendeur étant pesées par leur probabilité.
func Expected(h *Haggling, choose Strategy) Outcome {
	switch h.phase {
	case bought:
		saving, _ := h.Saving()
		return Outcome{Saving: saving, Deal: 1}
	case broken:
		return Outcome{}
	case deciding:
		return Expected(choose(h).(*Haggling), choose)
	}
	var total Outcome
	moves, probabilities := h.answers()
	for i, m := range moves {
		o := Expected(m.(*Haggling), choose)
		total.Saving += probabilities[i] * o.Saving
		total.Deal += probabilities[i] * o.Deal
	}
	return total
}
