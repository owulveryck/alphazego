package haggling

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/owulveryck/alphazego/decision"
)

// Buyer est le seul décideur. Les réponses du vendeur viennent de
// [decision.Nature] : on n'en connaît que les probabilités.
const Buyer decision.ActorID = 1

// Params décrit un achat et les vendeurs que l'on peut rencontrer. Les prix sont
// des fractions du prix affiché.
type Params struct {
	// Steps est le nombre de pas entre 0 et le prix affiché : 20 donne des
	// offres de 5 % en 5 %.
	Steps int
	// MaxOffers est le nombre d'offres que l'acheteur peut faire. À la dernière,
	// le vendeur sait que c'est la fin et donne son meilleur prix, que l'acheteur
	// accepte ou non.
	MaxOffers int
	// Budget est le prix le plus élevé que l'acheteur accepterait de payer. Il
	// dépasse 1 s'il tient à cet achat au point de payer plus que le prix
	// affiché : il prend alors moins de risques. Ce
	// qu'il paie en moins est son gain. Sans achat, il ne gagne rien.
	Budget float64
	// Lowest est la première offre la plus basse envisagée.
	Lowest float64

	// Floor donne les bornes du prix minimum du vendeur. Toutes les valeurs
	// entre les deux sont équiprobables. C'est son secret.
	Floor [2]float64
	// Anchoring est l'influence de la première offre sur ce minimum. À 0, elle
	// n'en a aucune. À 0.3, le vendeur parcourt 30 % du chemin entre son
	// minimum et une première offre plus basse.
	Anchoring float64
	// Concession est la part du chemin vers son minimum que le vendeur
	// parcourt à chaque contre-offre.
	Concession float64
	// Impatience est la probabilité que le vendeur mette fin à la discussion
	// après n'importe quelle offre refusée.
	Impatience float64
	// Offense est la probabilité supplémentaire de rupture pour une offre
	// vexante. Elle est proportionnelle à l'écart avec son minimum : une offre
	// à la moitié du minimum ajoute Offense/2.
	Offense float64
}

// DefaultParams retourne un vendeur plausible, mais inventé : ces nombres ne
// viennent d'aucune donnée réelle.
func DefaultParams() Params {
	return Params{
		Steps: 20, MaxOffers: 4, Budget: 1, Lowest: 0.3,
		Floor: [2]float64{0.6, 0.95}, Anchoring: 0.3, Concession: 0.4,
		Impatience: 0.05, Offense: 0.5,
	}
}

// validate vérifie la cohérence des paramètres. Les conditions sont écrites sous
// forme positive pour rejeter aussi NaN.
func (p Params) validate() error {
	in := func(x, low, high float64) bool { return x >= low && x <= high }
	switch {
	case p.Steps < 2 || p.MaxOffers < 1:
		return errors.New("haggling: il faut au moins 2 pas et 1 offre")
	case !in(p.Budget, 0, 10) || !in(p.Lowest, 0, 1):
		return errors.New("haggling: Budget doit être dans [0, 10] et Lowest dans [0, 1]")
	case !(p.Floor[0] > 0) || !in(p.Floor[1], p.Floor[0], 1):
		return fmt.Errorf("haggling: Floor = %v doit être croissant et dans ]0, 1]", p.Floor)
	case p.steps(p.Floor[1]) < p.steps(p.Floor[0]) || p.steps(p.Floor[0]) < 1:
		return fmt.Errorf("haggling: Floor = %v est plus fin que les pas", p.Floor)
	case !in(p.Anchoring, 0, 1) || !in(p.Concession, 0, 1) || !in(p.Impatience, 0, 1) || !in(p.Offense, 0, 1):
		return errors.New("haggling: Anchoring, Concession, Impatience et Offense doivent être dans [0, 1]")
	}
	return nil
}

// steps convertit une fraction du prix affiché en pas.
func (p Params) steps(x float64) int { return int(math.Round(x * float64(p.Steps))) }

// phase est l'étape courante du marchandage.
type phase uint8

const (
	deciding  phase = iota // l'acheteur propose, accepte ou s'en va
	answering              // le vendeur va répondre à l'offre
	bought                 // affaire conclue
	broken                 // pas de vente
)

// Haggling est un marchandage vu par l'acheteur : ce qu'il a proposé, ce que le
// vendeur a répondu, et ce qu'il peut en déduire. Il est immuable et implémente
// [decision.ChanceState].
type Haggling struct {
	params *Params // partagé entre les états, jamais modifié
	phase  phase
	offers int // offres déjà faites
	first  int // première offre, en pas
	last   int // dernière offre, ou prix payé après un achat
	ask    int // dernier prix demandé par le vendeur
	// belief est la probabilité de chaque minimum possible, du plus bas au plus
	// haut, d'après les réponses reçues. Sa somme est 1.
	belief  []float64
	history string
}

var _ decision.ChanceState = (*Haggling)(nil)

// New crée un marchandage où l'acheteur va faire sa première offre.
func New(p Params) (*Haggling, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	belief := make([]float64, p.steps(p.Floor[1])-p.steps(p.Floor[0])+1)
	for i := range belief {
		belief[i] = 1 / float64(len(belief))
	}
	return &Haggling{params: &p, ask: p.Steps, belief: belief}, nil
}

// CurrentActor retourne [Buyer], ou [decision.Nature] quand on attend la réponse
// du vendeur.
func (h *Haggling) CurrentActor() decision.ActorID {
	if h.phase == answering {
		return decision.Nature
	}
	return Buyer
}

// PreviousActor retourne l'auteur du dernier événement. Pour l'état initial, c'est
// [decision.Nature] : le vendeur a affiché son prix.
func (h *Haggling) PreviousActor() decision.ActorID {
	if h.phase == answering || h.closedByBuyer() {
		return Buyer
	}
	return decision.Nature
}

// closedByBuyer indique si l'acheteur a mis fin au marchandage, en acceptant le
// prix du vendeur ou en s'en allant.
func (h *Haggling) closedByBuyer() bool {
	return (h.phase == bought && h.last == h.ask) || (h.phase == broken && h.history[len(h.history)-1] == 'x')
}

// Evaluate retourne [decision.Undecided] tant que le marchandage est en cours, puis
// [decision.Stalemate] : personne n'a gagné, mais l'acheteur a un gain, donné par
// [Haggling.Saving].
func (h *Haggling) Evaluate() decision.ActorID {
	if h.phase == bought || h.phase == broken {
		return decision.Stalemate
	}
	return decision.Undecided
}

// PossibleMoves retourne les suites possibles.
//
// Pour l'acheteur : des offres croissantes, toujours supérieures à la précédente
// et inférieures au prix demandé, puis accepter ce prix, ou s'en aller s'il
// dépasse son budget.
//
// Pour le vendeur : accepter, contre-proposer, du plus bas au plus haut, ou mettre
// fin à la discussion. Leurs probabilités sont données par
// [Haggling.Probabilities].
func (h *Haggling) PossibleMoves() []decision.State {
	switch h.phase {
	case deciding:
		return h.buyerMoves()
	case answering:
		moves, _ := h.answers()
		return moves
	}
	return nil
}

func (h *Haggling) buyerMoves() []decision.State {
	budget := int(math.Floor(h.params.Budget*float64(h.params.Steps) + 1e-9))
	var moves []decision.State
	if h.offers < h.params.MaxOffers {
		from := max(h.last+1, h.params.steps(h.params.Lowest), 1)
		for offer := from; offer < h.ask && offer <= budget; offer++ {
			moves = append(moves, h.offer(offer))
		}
	}
	next := *h
	if h.ask <= budget {
		next.phase, next.last = bought, h.ask
		next.history += "="
	} else {
		next.phase = broken
		next.history += "x"
	}
	return append(moves, &next)
}

// offer retourne l'état après une offre de l'acheteur.
func (h *Haggling) offer(steps int) *Haggling {
	next := *h
	next.phase = answering
	next.offers++
	next.last = steps
	if h.offers == 0 {
		next.first = steps
	}
	next.history += strconv.Itoa(steps) + "?"
	return &next
}

// Probabilities retourne la probabilité de chaque réponse du vendeur, d'après ce
// que l'acheteur sait de lui, ou nil si c'est à l'acheteur de décider.
func (h *Haggling) Probabilities() []float64 {
	if h.phase != answering {
		return nil
	}
	_, probabilities := h.answers()
	return probabilities
}

// answers retourne les réponses possibles à l'offre en attente et leurs
// probabilités. Chaque réponse met à jour ce que l'acheteur sait du vendeur (règle
// de Bayes) : une contre-offre à 90 % exclut les minimums qui auraient mené à une
// autre réponse.
func (h *Haggling) answers() (moves []decision.State, probabilities []float64) {
	accept := make([]float64, len(h.belief))
	leave := make([]float64, len(h.belief))
	counters := make([][]float64, h.ask+1) // par prix demandé
	for i, b := range h.belief {
		if b == 0 {
			continue
		}
		price, accepted, rupture := h.answer(h.params.steps(h.params.Floor[0]) + i)
		if accepted {
			accept[i] = b
			continue
		}
		if counters[price] == nil {
			counters[price] = make([]float64, len(h.belief))
		}
		counters[price][i] = b * (1 - rupture)
		leave[i] = b * rupture
	}
	add := func(weights []float64, phase phase, ask int, mark string) {
		var total float64
		for _, w := range weights {
			total += w
		}
		if total == 0 {
			return
		}
		next := *h
		next.phase, next.ask = phase, ask
		next.belief = make([]float64, len(weights))
		for i, w := range weights {
			next.belief[i] = w / total
		}
		next.history += mark
		moves = append(moves, &next)
		probabilities = append(probabilities, total)
	}
	add(accept, bought, h.ask, "=")
	for ask, weights := range counters {
		add(weights, deciding, ask, strconv.Itoa(ask)+";")
	}
	add(leave, broken, h.ask, "!")
	return moves, probabilities
}

// Observe retourne l'état après une contre-offre réelle du vendeur, en fraction du
// prix affiché. h doit attendre une réponse, et ask se trouver entre l'offre et le
// dernier prix demandé ; il y est ramené sinon.
//
// Un vrai vendeur ne suit pas exactement le modèle. Le prix retenu est le sien,
// arrondi au pas supérieur pour ne jamais le sous-estimer, mais ce que l'on en déduit vient de la réponse prévue la plus proche.
// expected est faux si cet écart existe : les conseils suivants sont alors moins
// sûrs.
func (h *Haggling) Observe(ask float64) (next *Haggling, expected bool) {
	price := int(math.Ceil(min(max(ask, 0), 1)*float64(h.params.Steps) - 1e-9))
	price = min(max(price, h.last+1), h.ask)
	next = &Haggling{}
	*next = *h // si le modèle n'attendait aucune contre-offre, on n'apprend rien
	gap := math.MaxInt
	moves, _ := h.answers()
	for _, m := range moves {
		m := m.(*Haggling)
		if d := max(m.ask-price, price-m.ask); m.phase == deciding && d < gap {
			gap = d
			*next = *m
		}
	}
	next.phase, next.ask = deciding, price
	next.history = h.history + strconv.Itoa(price) + ";"
	return next, gap == 0
}

// Offer retourne la dernière offre de l'acheteur, en fraction du prix affiché. ok
// est faux s'il n'en a pas encore fait.
func (h *Haggling) Offer() (offer float64, ok bool) {
	return float64(h.last) / float64(h.params.Steps), h.offers > 0
}

// Ask retourne le dernier prix demandé par le vendeur, en fraction du prix affiché.
func (h *Haggling) Ask() float64 { return float64(h.ask) / float64(h.params.Steps) }

// Bought indique si l'affaire est conclue.
func (h *Haggling) Bought() bool { return h.phase == bought }

// String décrit l'état en français.
func (h *Haggling) String() string {
	percent := func(steps int) string {
		return strconv.Itoa(int(math.Round(100*float64(steps)/float64(h.params.Steps)))) + " %"
	}
	switch h.phase {
	case answering:
		return "l'acheteur offre " + percent(h.last)
	case bought:
		return "achat à " + percent(h.last)
	case broken:
		return "pas de vente"
	}
	return "le vendeur demande " + percent(h.ask)
}

// answer retourne la réponse à l'offre en attente d'un vendeur dont le minimum est
// floor, en pas : son nouveau prix, s'il accepte l'offre, et sinon la probabilité
// qu'il mette fin à la discussion.
func (h *Haggling) answer(floor int) (ask int, accepted bool, rupture float64) {
	p := h.params
	low := float64(floor) - p.Anchoring*float64(max(0, floor-h.first))
	concession := p.Concession
	if h.offers == p.MaxOffers {
		concession = 1 // dernière chance : il donne son meilleur prix
	}
	// Arrondi au pas supérieur : il ne descend jamais sous son minimum.
	ask = int(math.Ceil(float64(h.ask) - concession*(float64(h.ask)-low) - 1e-9))
	ask = min(ask, h.ask)
	if h.last >= ask {
		return ask, true, 0
	}
	insult := float64(max(0, floor-h.last)) / float64(floor)
	return ask, false, min(1, p.Impatience+p.Offense*insult)
}

// ID retourne un identifiant unique de l'état : l'historique des échanges. Il ne
// vaut que pour des paramètres donnés.
func (h *Haggling) ID() string { return h.history }

// Saving retourne le gain de l'acheteur, en fraction du prix affiché : son budget
// moins le prix payé, ou 0 sans achat. ok est faux si le marchandage est en cours.
func (h *Haggling) Saving() (saving float64, ok bool) {
	switch h.phase {
	case bought:
		return h.params.Budget - float64(h.last)/float64(h.params.Steps), true
	case broken:
		return 0, true
	}
	return 0, false
}
