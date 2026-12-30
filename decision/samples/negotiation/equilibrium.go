package negotiation

// Equilibrium retourne l'issue d'un équilibre parfait en sous-jeux depuis cet
// état, calculée exactement par induction à rebours : chaque partie joue au
// mieux à chaque étape, en anticipant que l'autre fera de même.
//
// En cas d'indifférence, la partie qui répond accepte, et celle qui propose
// préfère conclure. D'autres équilibres peuvent exister avec d'autres
// conventions, car les offres sont discrètes.
func (n *Negotiation) Equilibrium() *Negotiation {
	switch n.phase {
	case proposing:
		return n.bestProposal(n.propose(0).reject().Equilibrium())
	case responding:
		return n.bestResponse(n.reject().Equilibrium())
	}
	return n
}

// bestProposal retourne l'issue de la meilleure offre, sachant que tout refus
// mène à afterReject. La suite d'un refus ne dépend pas de l'offre refusée :
// la calculer une seule fois rend l'induction linéaire en nombre de tours.
func (n *Negotiation) bestProposal(afterReject *Negotiation) *Negotiation {
	me := n.current - PartyA
	best := afterReject
	bestPayoffs, _ := best.Payoffs()
	for keep := 0; keep <= n.params.Units; keep++ {
		outcome := n.propose(keep).bestResponse(afterReject)
		if outcome == afterReject {
			continue // offre refusée
		}
		payoffs, _ := outcome.Payoffs()
		if atLeast(payoffs[me], bestPayoffs[me]) {
			best, bestPayoffs = outcome, payoffs
		}
	}
	return best
}

// bestResponse retourne l'issue de la meilleure réponse à l'offre courante.
func (n *Negotiation) bestResponse(afterReject *Negotiation) *Negotiation {
	me := n.current - PartyA
	rejectPayoffs, _ := afterReject.Payoffs()
	if atLeast(n.agreementPayoffs()[me], rejectPayoffs[me]) {
		return n.accept()
	}
	return afterReject
}

// atLeast indique si le gain a vaut au moins b, aux arrondis près. La tolérance
// est relative, car l'actualisation rend les gains tardifs très petits.
func atLeast(a, b float64) bool { return a >= b*(1-1e-9) }
