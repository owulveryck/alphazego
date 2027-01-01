package negotiation

import "github.com/owulveryck/alphazego/livre/chapitre09/decision"

// Perfect retourne la fin à laquelle arrivent deux négociateurs parfaits, à partir de
// cette situation. Elle part de la fin, et remonte : c'est l'arbitre du livre.
func (d Deal) Perfect() Deal {
	switch d.stage {
	case answering:
		return d.answer(d.Refuse().Perfect())
	case proposing:
		// Ce qui suit un refus ne dépend pas de l'offre refusée : un seul calcul suffit.
		refused := d.Offer(0).Refuse().Perfect()
		best := refused
		for keep := 0; keep <= Total; keep += d.rules.Step {
			end := d.Offer(keep).answer(refused)
			if end.Agreed() && atLeast(end.Gain(d.current), best.Gain(d.current)) {
				best = end
			}
		}
		return best
	}
	return d
}

// answer est la meilleure réponse à l'offre sur la table : accepter, si cela rapporte au
// moins autant que ce qui suivrait un refus.
func (d Deal) answer(refused Deal) Deal {
	if atLeast(d.Worth(d.current), refused.Gain(d.current)) {
		return d.Accept()
	}
	return refused
}

// atLeast compare deux gains, sans se laisser tromper par les arrondis de l'ordinateur.
func atLeast(a, b float64) bool { return a >= b-1e-9*Total }

// Loss retourne ce que coûte un choix à celui qui le fait, en euros, si la suite est
// parfaite. Un choix parfait coûte 0. Le choix est un numéro dans PossibleMoves.
func (d Deal) Loss(move int) float64 {
	moves := d.PossibleMoves()
	after := func(s decision.State) float64 { return s.(Deal).Perfect().Gain(d.current) }
	best := after(moves[0])
	for _, s := range moves {
		best = max(best, after(s))
	}
	return best - after(moves[move])
}
