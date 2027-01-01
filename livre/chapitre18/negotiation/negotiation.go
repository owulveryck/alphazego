// Package negotiation décrit un partage de 1 000 €, comme au chapitre 11, avec deux
// nouveautés : attendre coûte de l'argent, et les deux personnes peuvent être différentes.
// Il contient aussi un arbitre, qui calcule ce que feraient deux négociateurs parfaits.
package negotiation

import (
	"fmt"
	"math"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
)

// Les deux personnes. A fait la première offre.
const (
	A decision.ActorID = 1
	B decision.ActorID = 2
)

// Total est la somme à partager, en euros.
const Total = 1000

// Person décrit ce qui compte pour quelqu'un.
type Person struct {
	// Patience est ce qu'il reste d'un euro après chaque refus. Par exemple, avec 0,9,
	// 800 € n'en valent plus que 720 après un refus, puis 648 après deux.
	Patience float64
	// Fallback est ce que cette personne gagnera sans accord, en euros : sa BATNA.
	Fallback float64
}

// Rules décrit une négociation.
type Rules struct {
	Offers int // le nombre d'offres possibles, en tout
	Step   int // on négocie de 100 € en 100 €, par exemple
	A, B   Person
}

// stage dit où en est la discussion.
type stage int

const (
	proposing stage = iota // quelqu'un doit faire une offre
	answering              // quelqu'un doit répondre
	agreed                 // c'est accepté
	failed                 // plus d'offre possible : pas d'accord
)

// Deal est une situation : l'offre sur la table, et qui doit parler.
type Deal struct {
	rules    *Rules
	stage    stage
	forA     int // ce que A recevrait avec l'offre sur la table. B reçoit le reste
	refusals int // combien de refus depuis le début
	current  decision.ActorID
	previous decision.ActorID
}

// New commence une négociation.
func New(r Rules) Deal { return Deal{rules: &r, current: A, previous: B} }

// other retourne l'autre personne.
func other(who decision.ActorID) decision.ActorID { return A + B - who }

// Offer propose un partage : keep est ce que garde celui qui propose.
func (d Deal) Offer(keep int) Deal {
	d.forA = keep
	if d.current == B {
		d.forA = Total - keep
	}
	d.stage = answering
	d.previous, d.current = d.current, other(d.current)
	return d
}

// Accept accepte l'offre sur la table.
func (d Deal) Accept() Deal {
	d.stage = agreed
	d.previous, d.current = d.current, other(d.current)
	return d
}

// Refuse refuse l'offre. Celui qui refuse propose à son tour, s'il reste une offre.
func (d Deal) Refuse() Deal {
	d.previous = d.current
	d.refusals++
	d.forA = 0
	d.stage = proposing
	if d.refusals == d.rules.Offers {
		d.stage = failed
	}
	return d
}

// Rules retourne la description de la négociation.
func (d Deal) Rules() Rules { return *d.rules }

// Refusals retourne le nombre de refus depuis le début.
func (d Deal) Refusals() int { return d.refusals }

// OnTable donne ce que A recevrait avec l'offre sur la table.
func (d Deal) OnTable() int { return d.forA }

// Answering dit si quelqu'un doit répondre à une offre.
func (d Deal) Answering() bool { return d.stage == answering }

// Agreed dit si la négociation a abouti.
func (d Deal) Agreed() bool { return d.stage == agreed }

// Worth donne ce que vaudrait l'offre sur la table pour quelqu'un, s'il y avait accord
// maintenant : sa part, diminuée par l'attente.
func (d Deal) Worth(who decision.ActorID) float64 {
	share, person := float64(d.forA), d.rules.A
	if who == B {
		share, person = Total-share, d.rules.B
	}
	return share * math.Pow(person.Patience, float64(d.refusals))
}

// Gain donne, à la fin, ce que gagne quelqu'un, en euros d'aujourd'hui.
func (d Deal) Gain(who decision.ActorID) float64 {
	if d.stage == agreed {
		return d.Worth(who)
	}
	if who == A {
		return d.rules.A.Fallback
	}
	return d.rules.B.Fallback
}

// Les réponses aux questions du moteur.

// CurrentActor répond à « qui doit agir ? ».
func (d Deal) CurrentActor() decision.ActorID { return d.current }

// PreviousActor répond à « qui vient d'agir ? ».
func (d Deal) PreviousActor() decision.ActorID { return d.previous }

// PossibleMoves répond à « que peut-on faire ? » : les offres, de tout donner à tout
// garder, ou bien accepter puis refuser.
func (d Deal) PossibleMoves() []decision.State {
	switch d.stage {
	case proposing:
		var moves []decision.State
		for keep := 0; keep <= Total; keep += d.rules.Step {
			moves = append(moves, d.Offer(keep))
		}
		return moves
	case answering:
		return []decision.State{d.Accept(), d.Refuse()}
	}
	return nil
}

// Evaluate répond à « est-ce fini, et qui gagne ? ». Un accord n'a pas de gagnant.
func (d Deal) Evaluate() decision.ActorID {
	if d.stage == agreed || d.stage == failed {
		return decision.Stalemate
	}
	return decision.Undecided
}

// ID répond à « où en est-on ? ».
func (d Deal) ID() string {
	return fmt.Sprintf("étape %d, %d € pour A, %d refus, à %d", d.stage, d.forA, d.refusals, d.current)
}

// String raconte la situation.
func (d Deal) String() string {
	name := map[decision.ActorID]string{A: "A", B: "B"}
	switch d.stage {
	case proposing:
		return name[d.current] + " doit proposer"
	case answering:
		return fmt.Sprintf("%s propose : %d € pour A, %d € pour B", name[d.previous], d.forA, Total-d.forA)
	case agreed:
		return fmt.Sprintf("%s accepte : %d € pour A, %d € pour B", name[d.previous], d.forA, Total-d.forA)
	}
	return name[d.previous] + " refuse, pas d'accord"
}
