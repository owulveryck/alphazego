package ebay

import (
	"math"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/samples/haggling"
)

// Invented retourne la réponse immédiate du vendeur inventé de [haggling] à chaque
// première offre, pour la comparer aux [Reactions] des vrais vendeurs. Un départ
// compte comme un refus. Le nombre de négociations et leur suite restent à 0, ainsi
// que les niveaux que l'acheteur de haggling n'essaie pas (Params.Lowest).
func Invented(p haggling.Params) ([]Reaction, error) {
	start, err := haggling.New(p)
	if err != nil {
		return nil, err
	}
	reactions := make([]Reaction, int(math.Round(1/Step))+1)
	for i := range reactions {
		reactions[i].Offer = float64(i) * Step
	}
	for _, move := range start.PossibleMoves() {
		offered := move.(*haggling.Haggling)
		offer, ok := offered.Offer()
		if !ok {
			continue // l'acheteur accepte le prix affiché
		}
		r := &reactions[int(math.Round(offer/Step))]
		for i, p := range offered.Probabilities() {
			switch answer := offered.PossibleMoves()[i].(*haggling.Haggling); {
			case answer.Bought():
				r.Accepted += p
			case answer.Evaluate() == decision.Undecided:
				r.Countered += p
			default:
				r.Declined += p
			}
		}
	}
	return reactions, nil
}
