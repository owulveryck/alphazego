// Package sharing décrit une première négociation : deux personnes se partagent
// 1 000 €, par tranches de 100 €. Chacune propose à son tour, et l'autre accepte ou
// refuse.
package sharing

import (
	"fmt"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
)

// Les deux personnes. A fait la première offre.
const (
	A decision.ActorID = 1
	B decision.ActorID = 2
)

const (
	Total    = 1000 // la somme à partager, en euros
	Step     = 100  // on négocie de 100 € en 100 €
	Fallback = 150  // ce que chacun gagne sans accord : son autre client
)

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
	stage    stage
	forA     int // ce que A recevrait avec l'offre sur la table. B reçoit le reste
	left     int // combien d'offres restent possibles
	current  decision.ActorID
	previous decision.ActorID
}

// New commence une négociation, avec un nombre maximal d'offres.
func New(offers int) Deal {
	return Deal{left: offers, current: A, previous: B}
}

// other retourne l'autre personne.
func other(who decision.ActorID) decision.ActorID { return A + B - who }

// Offer propose un partage : keep est ce que garde celui qui propose.
func (d Deal) Offer(keep int) Deal {
	d.forA = keep
	if d.current == B {
		d.forA = Total - keep
	}
	d.left--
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

// Refuse refuse l'offre. Celui qui refuse propose à son tour, s'il reste une offre :
// il agit donc deux fois de suite.
func (d Deal) Refuse() Deal {
	d.previous = d.current
	d.stage = proposing
	if d.left == 0 {
		d.stage = failed
	}
	return d
}

// OnTable donne ce que A recevrait avec l'offre sur la table.
func (d Deal) OnTable() int { return d.forA }

// Agreed dit si la négociation a abouti.
func (d Deal) Agreed() bool { return d.stage == agreed }

// Gains donne, à la fin, ce que chacun gagne en euros. Le moteur ne pose pas cette
// question : il ne sait même pas qu'elle existe.
func (d Deal) Gains() (a, b int) {
	if d.stage == agreed {
		return d.forA, Total - d.forA
	}
	return Fallback, Fallback
}

// Les réponses aux questions.

// CurrentActor répond à « qui doit agir ? ».
func (d Deal) CurrentActor() decision.ActorID { return d.current }

// PreviousActor répond à « qui vient d'agir ? ». Après un refus, c'est la même
// personne que celle qui doit agir.
func (d Deal) PreviousActor() decision.ActorID { return d.previous }

// PossibleMoves répond à « que peut-on faire ? » : faire une des onze offres, de
// tout donner à tout garder, ou bien accepter ou refuser.
func (d Deal) PossibleMoves() []decision.State {
	switch d.stage {
	case proposing:
		var moves []decision.State
		for keep := 0; keep <= Total; keep += Step {
			moves = append(moves, d.Offer(keep))
		}
		return moves
	case answering:
		return []decision.State{d.Accept(), d.Refuse()}
	}
	return nil
}

// Evaluate répond à « est-ce fini, et qui gagne ? ». Un accord n'a pas de gagnant :
// à la fin, il ne reste que « match nul ».
func (d Deal) Evaluate() decision.ActorID {
	if d.stage == agreed || d.stage == failed {
		return decision.Stalemate
	}
	return decision.Undecided
}

// ID répond à « où en est-on ? ».
func (d Deal) ID() string {
	return fmt.Sprintf("étape %d, %d € pour A, %d offres, à %d", d.stage, d.forA, d.left, d.current)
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
	return fmt.Sprintf("%s refuse, pas d'accord : %d € chacun", name[d.previous], Fallback)
}
