// Package decision contient les questions que le moteur pose à un problème, et rien
// d'autre : ni règles, ni recherche. C'est la grille du chapitre 1, devenue du code.
package decision

// ActorID est le numéro de quelqu'un qui agit, par exemple 1 pour les croix. Les
// numéros positifs sont libres : chaque problème choisit les siens.
type ActorID int

const (
	Undecided ActorID = 0  // ce n'est pas fini
	Stalemate ActorID = -1 // c'est fini, sans gagnant : un match nul
)

// State est une situation. Tout problème qui sait répondre à ces quatre questions
// peut être confié au moteur.
type State interface {
	// CurrentActor répond à « qui doit agir ? ».
	CurrentActor() ActorID
	// PossibleMoves répond à « que peut-il faire ? », par la liste des situations
	// qui peuvent suivre. Elle est vide si c'est fini.
	PossibleMoves() []State
	// Evaluate répond à « est-ce fini ? » et à « qu'a-t-on gagné ? » : Undecided si
	// ce n'est pas fini, sinon le numéro du gagnant, ou Stalemate.
	Evaluate() ActorID
	// ID répond à « où en est-on ? », par un texte. Deux situations identiques
	// donnent le même texte.
	ID() string
}
