package negotiation

import (
	"math"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board"
)

// Taille des features, voir [Negotiation.Features].
const (
	roundFeatures = 5 // offres restantes après celle-ci : 0, 1, 2, 3, 4 ou plus
	partyFeatures = 5
	featureCount  = 1 + roundFeatures + 2*partyFeatures
)

var (
	_ board.Tensorizable   = (*Negotiation)(nil)
	_ board.ActionRecorder = (*Negotiation)(nil)
)

// Features décrit la négociation à un réseau de neurones, avec ses paramètres :
// un même réseau peut donc apprendre toute une famille de négociations. Il y a
// 16 nombres, tous dans [0, 1] :
//
//   - 1 si l'acteur courant doit répondre à une offre, 0 s'il doit en faire une ;
//   - le nombre d'offres encore possibles après celle-ci, une case par nombre, la
//     dernière regroupant 4 et plus ;
//   - pour l'acteur courant, puis pour l'autre partie : son facteur
//     d'actualisation, ce que vaut pour elle la totalité si l'accord a lieu à ce
//     tour, puis au tour suivant, sa BATNA, et son gain si l'offre en attente est
//     acceptée (0 sans offre).
//
// L'acteur courant vient toujours en premier. Le réseau n'a donc pas à apprendre
// séparément le rôle de A et celui de B.
func (n *Negotiation) Features() []float32 {
	f := make([]float32, 1+roundFeatures, featureCount)
	if n.phase == responding {
		f[0] = 1
	}
	left := max(0, n.params.MaxRounds-n.round-1)
	f[1+min(left, roundFeatures-1)] = 1
	gains := n.agreementPayoffs()
	for _, actor := range []decision.ActorID{n.current, other(n.current)} {
		i := actor - PartyA
		worth := math.Pow(n.params.Discount[i], float64(n.round))
		var offered float64
		if n.phase == responding {
			offered = gains[i]
		}
		for _, x := range []float64{
			n.params.Discount[i], worth, worth * n.params.Discount[i], n.params.BATNA[i], offered,
		} {
			f = append(f, float32(x))
		}
	}
	return f
}

// FeatureShape retourne [16, 1, 1] : les nombres n'ont pas de disposition dans
// l'espace.
func (n *Negotiation) FeatureShape() [3]int { return [3]int{featureCount, 1, 1} }

// ActionSize retourne Units+3 : garder de 0 à Units unités, accepter, refuser.
// Un réseau ne convient donc qu'aux négociations de même finesse.
func (n *Negotiation) ActionSize() int { return n.params.Units + 3 }

// LastAction retourne l'action qui a mené à cet état : le nombre d'unités
// gardées par la partie qui propose, Units+1 pour une acceptation, ou Units+2
// pour un refus. La valeur n'est pas significative pour l'état initial.
func (n *Negotiation) LastAction() int {
	switch n.phase {
	case responding:
		if n.previous == PartyA {
			return n.shareA
		}
		return n.params.Units - n.shareA
	case agreed:
		return n.params.Units + 1
	}
	return n.params.Units + 2
}
