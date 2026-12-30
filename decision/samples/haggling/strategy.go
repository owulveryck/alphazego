package haggling

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
)

// Strategy choisit une suite de [Haggling.PossibleMoves] quand l'acheteur doit
// décider.
type Strategy func(*Haggling) decision.State

// Search retourne la stratégie d'une recherche MCTS relancée à chaque décision.
// Elle ne connaît du vendeur que les probabilités de ses réponses.
//
// Un état y vaut son meilleur coup ([mcts.WithBestMoveBackup]) : les gains sont
// exacts, et la moyenne ferait payer à une offre les mauvaises décisions essayées
// après elle.
func Search(iterations int) Strategy {
	return func(h *Haggling) decision.State {
		return mcts.NewAlphaMCTS(Evaluator{}, 2, mcts.WithBestMoveBackup()).RunMCTS(h, iterations)
	}
}

// Voss retourne la règle du livre « Never Split the Difference » de Chris Voss,
// dite d'Ackerman : offrir 65, 85, 95 puis 100 % d'un prix cible, donné ici en
// fraction du prix affiché. L'acheteur accepte le prix du vendeur dès qu'il ne
// dépasse pas l'offre prévue, ou après la dernière offre s'il est dans son budget.
//
// Le livre y ajoute l'empathie et les questions ouvertes, que ce modèle ignore.
func Voss(target float64) Strategy {
	raises := []float64{0.65, 0.85, 0.95, 1}
	return func(h *Haggling) decision.State {
		if h.offers >= len(raises) {
			return h.accept()
		}
		return h.closest(h.params.steps(target * raises[h.offers]))
	}
}

// SplitDifference retourne la stratégie qui commence par first, en fraction du prix
// affiché, puis coupe toujours la poire en deux entre sa dernière offre et le prix
// du vendeur.
func SplitDifference(first float64) Strategy {
	return func(h *Haggling) decision.State {
		if h.offers == 0 {
			return h.closest(h.params.steps(first))
		}
		return h.closest((h.last + h.ask) / 2)
	}
}

// Believing retourne ce que joue un acheteur qui se trompe peut-être de vendeur : il
// suit strategy en croyant négocier dans believed, l'état initial d'un marchandage
// aux autres paramètres, et interprète les réponses avec [Haggling.Observe]. Les
// deux marchandages doivent avoir les mêmes prix, budget et nombre d'offres.
func Believing(believed *Haggling, strategy Strategy) Strategy {
	return func(h *Haggling) decision.State {
		// Rejouer l'historique réel dans le marchandage imaginé.
		b := believed
		for _, round := range strings.Split(strings.TrimSuffix(h.history, ";"), ";") {
			var offer, ask int
			if _, err := fmt.Sscanf(round, "%d?%d", &offer, &ask); err != nil {
				break // aucun échange
			}
			b, _ = b.offer(offer).Observe(float64(ask) / float64(h.params.Steps))
		}
		choice := strategy(b).(*Haggling)
		if choice.phase != answering {
			return h.accept()
		}
		return h.closest(choice.last)
	}
}

// accept retourne la dernière suite de l'acheteur : accepter le prix demandé, ou
// s'en aller s'il dépasse le budget.
func (h *Haggling) accept() decision.State {
	moves := h.buyerMoves()
	return moves[len(moves)-1]
}

// closest retourne l'offre permise la plus proche de steps. Si steps atteint le
// prix demandé, ou si aucune offre n'est permise, c'est accept.
func (h *Haggling) closest(steps int) decision.State {
	moves := h.buyerMoves()
	offers := moves[:len(moves)-1]
	if steps >= h.ask || len(offers) == 0 {
		return h.accept()
	}
	lowest := offers[0].(*Haggling).last
	return offers[min(max(steps-lowest, 0), len(offers)-1)]
}

// Seller est un vendeur simulé, avec son secret.
type Seller struct {
	floor int
	rng   *rand.Rand
}

// NewSeller tire un vendeur au hasard parmi ceux que décrit start, l'état initial
// du marchandage.
func NewSeller(start *Haggling, rng *rand.Rand) *Seller {
	low := start.params.steps(start.params.Floor[0])
	return &Seller{floor: low + rng.Intn(len(start.belief)), rng: rng}
}

// Floor retourne le prix minimum du vendeur, en fraction du prix affiché, avant
// tout ancrage. L'acheteur ne le connaît pas.
func (s *Seller) Floor(h *Haggling) float64 { return float64(s.floor) / float64(h.params.Steps) }

// Answer retourne l'état après la réponse du vendeur à l'offre en attente. h doit
// attendre une réponse : son acteur courant est [decision.Nature].
func (s *Seller) Answer(h *Haggling) *Haggling {
	ask, accepted, rupture := h.answer(s.floor)
	want := deciding
	switch {
	case accepted:
		want = bought
	case s.rng.Float64() < rupture:
		want = broken
	}
	for _, m := range h.PossibleMoves() {
		if next := m.(*Haggling); next.phase == want && (want != deciding || next.ask == ask) {
			return next
		}
	}
	panic("haggling: ce vendeur ne fait pas partie de ceux du marchandage")
}
