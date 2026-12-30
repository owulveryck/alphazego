package negotiation

import (
	"errors"
	"fmt"
	"math"

	"github.com/owulveryck/alphazego/decision"
)

// Les deux parties de la négociation. [PartyA] fait la première offre.
const (
	PartyA decision.ActorID = 1
	PartyB decision.ActorID = 2
)

// Params décrit une négociation. Dans les tableaux, l'indice 0 correspond à
// [PartyA] et l'indice 1 à [PartyB].
type Params struct {
	// Units est le nombre d'unités à partager. C'est la finesse des offres.
	Units int
	// MaxRounds est le nombre maximal d'offres avant l'échec.
	MaxRounds int
	// Discount est le facteur d'actualisation de chaque partie, dans ]0, 1].
	// Plus il est faible, plus la partie est pressée de conclure.
	Discount [2]float64
	// BATNA est le gain de chaque partie en l'absence d'accord, en fraction de
	// la valeur totale, dans [0, 1]. Ce gain est perçu à l'échéance et n'est
	// pas actualisé.
	BATNA [2]float64
}

// validate vérifie la cohérence des paramètres. Les conditions sont écrites
// sous forme positive pour rejeter aussi NaN.
func (p Params) validate() error {
	if p.Units < 1 {
		return errors.New("negotiation: Units doit être au moins 1")
	}
	if p.MaxRounds < 1 {
		return errors.New("negotiation: MaxRounds doit être au moins 1")
	}
	for i := range 2 {
		if !(p.Discount[i] > 0 && p.Discount[i] <= 1) {
			return fmt.Errorf("negotiation: Discount[%d] = %v hors de ]0, 1]", i, p.Discount[i])
		}
		if !(p.BATNA[i] >= 0 && p.BATNA[i] <= 1) {
			return fmt.Errorf("negotiation: BATNA[%d] = %v hors de [0, 1]", i, p.BATNA[i])
		}
	}
	return nil
}

// phase est l'étape courante de la négociation.
type phase uint8

const (
	proposing  phase = iota // l'acteur courant doit faire une offre
	responding              // l'acteur courant doit répondre à l'offre
	agreed                  // offre acceptée
	failed                  // échéance atteinte sans accord
)

// Negotiation est un état de la négociation. Il est immuable et implémente
// [decision.State].
type Negotiation struct {
	params   *Params // partagé entre les états, jamais modifié
	phase    phase
	round    int // nombre de refus depuis le début
	shareA   int // unités pour PartyA dans la dernière offre
	current  decision.ActorID
	previous decision.ActorID
}

// New crée une négociation où [PartyA] fait la première offre.
func New(p Params) (*Negotiation, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	return &Negotiation{params: &p, current: PartyA, previous: PartyB}, nil
}

// CurrentActor retourne la partie qui doit proposer ou répondre.
func (n *Negotiation) CurrentActor() decision.ActorID { return n.current }

// PreviousActor retourne la partie qui vient d'agir. Après un refus, c'est
// aussi l'acteur courant : la partie qui refuse fait la contre-offre.
func (n *Negotiation) PreviousActor() decision.ActorID { return n.previous }

// Evaluate retourne [decision.Undecided] tant que la négociation est en cours,
// puis [decision.Stalemate], y compris en cas d'accord : une négociation n'a
// pas de gagnant. Les gains sont donnés par [Negotiation.Payoffs].
//
// Un MCTS pur ne verrait donc que des matchs nuls. Il faut utiliser
// mcts.NewAlphaMCTS avec [Evaluator].
func (n *Negotiation) Evaluate() decision.ActorID {
	if n.phase == agreed || n.phase == failed {
		return decision.Stalemate
	}
	return decision.Undecided
}

// PossibleMoves retourne les offres possibles, par part croissante de la partie
// qui propose, ou bien les deux réponses : acceptation puis refus.
func (n *Negotiation) PossibleMoves() []decision.State {
	switch n.phase {
	case proposing:
		moves := make([]decision.State, 0, n.params.Units+1)
		for keep := 0; keep <= n.params.Units; keep++ {
			moves = append(moves, n.propose(keep))
		}
		return moves
	case responding:
		return []decision.State{n.accept(), n.reject()}
	}
	return nil
}

// propose retourne l'état après une offre où l'acteur courant garde keep unités.
func (n *Negotiation) propose(keep int) *Negotiation {
	next := *n
	next.phase = responding
	next.shareA = keep
	if n.current == PartyB {
		next.shareA = n.params.Units - keep
	}
	next.previous, next.current = n.current, other(n.current)
	return &next
}

// accept retourne l'état après l'acceptation de l'offre.
func (n *Negotiation) accept() *Negotiation {
	next := *n
	next.phase = agreed
	next.previous, next.current = n.current, other(n.current)
	return &next
}

// reject retourne l'état après le refus de l'offre : contre-offre de la même
// partie, ou échec si l'échéance est atteinte.
func (n *Negotiation) reject() *Negotiation {
	next := *n
	next.round++
	next.shareA = 0
	next.previous = n.current
	next.phase = proposing
	if next.round >= n.params.MaxRounds {
		next.phase = failed
	}
	return &next
}

// ID retourne un identifiant unique de l'état, acteur courant compris.
func (n *Negotiation) ID() string {
	return fmt.Sprintf("%d:%d:%d:%d", n.phase, n.round, n.shareA, n.current)
}

// Round retourne le numéro du tour, à partir de 1. Après un échec, c'est le
// numéro du dernier tour joué.
func (n *Negotiation) Round() int {
	return min(n.round+1, n.params.MaxRounds)
}

// Agreed indique si un accord a été trouvé.
func (n *Negotiation) Agreed() bool { return n.phase == agreed }

// Offer retourne les unités attribuées à [PartyA] et à [PartyB] par l'offre en
// attente ou acceptée. ok est faux s'il n'y a pas d'offre sur la table.
func (n *Negotiation) Offer() (shares [2]int, ok bool) {
	if n.phase != responding && n.phase != agreed {
		return shares, false
	}
	return [2]int{n.shareA, n.params.Units - n.shareA}, true
}

// Payoffs retourne le gain de chaque partie, dans [0, 1] : la part actualisée
// en cas d'accord, la BATNA en cas d'échec. ok est faux si la négociation est
// en cours.
func (n *Negotiation) Payoffs() (payoffs [2]float64, ok bool) {
	switch n.phase {
	case agreed:
		return n.agreementPayoffs(), true
	case failed:
		return n.params.BATNA, true
	}
	return payoffs, false
}

// agreementPayoffs retourne les gains si l'offre courante est acceptée.
func (n *Negotiation) agreementPayoffs() [2]float64 {
	units := float64(n.params.Units)
	return [2]float64{
		math.Pow(n.params.Discount[0], float64(n.round)) * float64(n.shareA) / units,
		math.Pow(n.params.Discount[1], float64(n.round)) * float64(n.params.Units-n.shareA) / units,
	}
}

// String décrit l'état en français.
func (n *Negotiation) String() string {
	shares := [2]int{n.shareA, n.params.Units - n.shareA}
	switch n.phase {
	case proposing:
		return fmt.Sprintf("tour %d : %s doit proposer", n.Round(), name(n.current))
	case responding:
		return fmt.Sprintf("tour %d : %s propose A=%d B=%d", n.Round(), name(n.previous), shares[0], shares[1])
	case agreed:
		return fmt.Sprintf("tour %d : %s accepte A=%d B=%d", n.Round(), name(n.previous), shares[0], shares[1])
	}
	return fmt.Sprintf("tour %d : %s refuse, échec de la négociation", n.Round(), name(n.previous))
}

// other retourne la partie adverse.
func other(a decision.ActorID) decision.ActorID { return PartyA + PartyB - a }

// name retourne le nom court d'une partie.
func name(a decision.ActorID) string {
	if a == PartyA {
		return "A"
	}
	return "B"
}
