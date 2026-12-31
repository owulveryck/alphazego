// Le programme du chapitre 6 : un moteur MCTS qui joue au morpion, et rien
// d'autre. Il reprend les règles du chapitre 5 et les quatre gestes du chapitre 4.
// On peut jouer contre lui, ou le mesurer contre le hasard avec -match.
//
// Il n'utilise que la bibliothèque standard : on peut copier ce fichier seul,
// puis lancer « go run main.go ».
package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"slices"
	"strings"
)

// Les règles du chapitre 5, sans changement.

// Player est un joueur, ou personne.
type Player int

const (
	Nobody Player = 0 // personne : une case vide, ou une partie sans gagnant
	Cross  Player = 1 // les croix, qui commencent
	Circle Player = 2 // les ronds
)

// String donne le signe du joueur, tel qu'on l'écrit sur le plateau.
func (p Player) String() string {
	return [...]string{".", "X", "O"}[p]
}

// opponent retourne l'autre joueur.
func (p Player) opponent() Player {
	if p == Cross {
		return Circle
	}
	return Cross
}

// Board est une feuille de papier : les neuf cases, et à qui le tour. Les cases
// vont de 0 à 8, de gauche à droite puis de haut en bas.
type Board struct {
	cells [9]Player
	next  Player
}

// NewBoard retourne une feuille vide. Les croix commencent.
func NewBoard() Board {
	return Board{next: Cross}
}

// lines donne les huit façons d'aligner trois signes.
var lines = [8][3]int{
	{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, // les rangées
	{0, 3, 6}, {1, 4, 7}, {2, 5, 8}, // les colonnes
	{0, 4, 8}, {2, 4, 6}, // les diagonales
}

// Winner répond à « qui a gagné ? » : celui qui a aligné trois signes, ou personne.
func (b Board) Winner() Player {
	for _, l := range lines {
		p := b.cells[l[0]]
		if p != Nobody && p == b.cells[l[1]] && p == b.cells[l[2]] {
			return p
		}
	}
	return Nobody
}

// Over répond à « la partie est-elle finie ? » : oui si quelqu'un a gagné, ou s'il
// ne reste aucune case vide.
func (b Board) Over() bool {
	return b.Winner() != Nobody || !slices.Contains(b.cells[:], Nobody)
}

// Moves répond à « quels coups sont permis ? » : les cases vides, ou rien si la
// partie est finie.
func (b Board) Moves() []int {
	var moves []int
	if b.Over() {
		return moves
	}
	for cell, p := range b.cells {
		if p == Nobody {
			moves = append(moves, cell)
		}
	}
	return moves
}

// Play joue dans une case, et retourne le plateau d'après. Go passe b par copie :
// le plateau d'origine ne change pas.
func (b Board) Play(cell int) Board {
	b.cells[cell] = b.next
	b.next = b.next.opponent()
	return b
}

// String dessine le plateau. Une case vide montre son numéro, de 1 à 9.
func (b Board) String() string {
	var s strings.Builder
	for cell, p := range b.cells {
		if p == Nobody {
			fmt.Fprintf(&s, " %d", cell+1)
		} else {
			fmt.Fprintf(&s, " %s", p)
		}
		if cell%3 == 2 {
			fmt.Fprintln(&s)
		}
	}
	return s.String()
}

// Le moteur : les quatre gestes du chapitre 4.

// Node est un nœud de l'arbre, donc une ligne d'un carnet : ce que l'on a vécu en
// jouant un coup.
type Node struct {
	board    Board   // le plateau après ce coup
	cell     int     // la case jouée
	player   Player  // celui qui a joué ce coup
	visits   float64 // nombre d'essais passés par ici, par exemple 10
	wins     float64 // les points de player dans ces essais : 1 ou 0,5 par partie
	parent   *Node   // la ligne du coup d'avant
	children []*Node // le carnet d'après : une ligne par coup essayé
}

// newRoot retourne la racine : le plateau d'où part la recherche.
func newRoot(b Board) *Node {
	return &Node{board: b, player: b.next.opponent()}
}

// ucb1 est la note du chapitre 3 : la moyenne, plus un bonus pour le doute.
func ucb1(n *Node) float64 {
	return n.wins/n.visits + math.Sqrt2*math.Sqrt(math.Log(n.parent.visits)/n.visits)
}

// descend suit les meilleures notes, tant que tous les coups permis ont déjà été
// essayés. Il s'arrête là où il reste un coup neuf, ou à la fin de la partie.
func descend(n *Node) *Node {
	for len(n.children) > 0 && len(n.children) == len(n.board.Moves()) {
		best := n.children[0]
		for _, child := range n.children {
			if ucb1(child) > ucb1(best) {
				best = child
			}
		}
		n = best
	}
	return n
}

// expand joue le premier coup jamais essayé, et lui ajoute une ligne au carnet. Si
// la partie est finie, il n'y a rien à ajouter.
func expand(n *Node) *Node {
	moves := n.board.Moves()
	if len(moves) == 0 {
		return n
	}
	cell := moves[len(n.children)]
	child := &Node{
		board:  n.board.Play(cell),
		cell:   cell,
		player: n.board.next,
		parent: n,
	}
	n.children = append(n.children, child)
	return child
}

// simulate finit la partie au hasard, sans rien noter, et retourne le gagnant.
func simulate(b Board, rng *rand.Rand) Player {
	for moves := b.Moves(); len(moves) > 0; moves = b.Moves() {
		b = b.Play(moves[rng.Intn(len(moves))])
	}
	return b.Winner()
}

// backpropagate remonte jusqu'à la racine. Chaque ligne compte un essai de plus. Le
// joueur de la ligne marque 1 point s'il a gagné, et un demi-point au match nul.
func backpropagate(n *Node, winner Player) {
	for ; n != nil; n = n.parent {
		n.visits++
		switch winner {
		case n.player:
			n.wins++
		case Nobody:
			n.wins += 0.5
		}
	}
}

// Search fait des essais depuis un plateau, et retourne la racine de l'arbre.
func Search(b Board, trials int, rng *rand.Rand) *Node {
	root := newRoot(b)
	for range trials {
		n := expand(descend(root))
		backpropagate(n, simulate(n.board, rng))
	}
	return root
}

// Best retourne le coup le plus essayé. À égalité, le premier.
func (n *Node) Best() *Node {
	best := n.children[0]
	for _, child := range n.children {
		if child.visits > best.visits {
			best = child
		}
	}
	return best
}

// Notebook montre le premier carnet : pour chaque coup, les essais et les points.
func (n *Node) Notebook() string {
	var s strings.Builder
	fmt.Fprintln(&s, "case  essais  points")
	for _, child := range n.children {
		fmt.Fprintf(&s, "%4d  %6g  %4.0f %%\n", child.cell+1, child.visits, 100*child.wins/child.visits)
	}
	return s.String()
}

// Match fait jouer une personne contre le moteur, jusqu'à la fin.
func Match(in io.Reader, human Player, trials int, rng *rand.Rand) error {
	b := NewBoard()
	for !b.Over() {
		if b.next != human {
			root := Search(b, trials, rng)
			b = root.Best().board
			fmt.Printf("%sLe moteur joue en %d.\n", root.Notebook(), root.Best().cell+1)
			continue
		}
		fmt.Printf("%sVous jouez %s. Quelle case ? ", b, human)
		var answer string
		if _, err := fmt.Fscan(in, &answer); err != nil {
			return fmt.Errorf("partie interrompue : %w", err)
		}
		cell := strings.Index("123456789", answer)
		if len(answer) != 1 || !slices.Contains(b.Moves(), cell) {
			fmt.Println("Coup impossible : tapez le numéro d'une case vide.")
			continue
		}
		b = b.Play(cell)
	}
	switch b.Winner() {
	case human:
		fmt.Printf("%sVous avez gagné.\n", b)
	case Nobody:
		fmt.Printf("%sMatch nul.\n", b)
	default:
		fmt.Printf("%sLe moteur a gagné.\n", b)
	}
	return nil
}

// AgainstRandom fait jouer le moteur contre un joueur qui choisit au hasard. Le
// moteur commence une partie sur deux.
func AgainstRandom(games, trials int, rng *rand.Rand) (won, drawn, lost int) {
	for game := range games {
		engine := Cross
		if game%2 == 1 {
			engine = Circle
		}
		b := NewBoard()
		for !b.Over() {
			if b.next == engine {
				b = Search(b, trials, rng).Best().board
			} else {
				moves := b.Moves()
				b = b.Play(moves[rng.Intn(len(moves))])
			}
		}
		switch b.Winner() {
		case engine:
			won++
		case Nobody:
			drawn++
		default:
			lost++
		}
	}
	return won, drawn, lost
}

// Report mesure le moteur contre le hasard, selon le nombre d'essais. Chaque ligne
// s'affiche dès qu'elle est prête.
func Report(games int, trials []int, rng *rand.Rand) {
	fmt.Printf("Sur %d parties contre le hasard :\nessais  gagnées  nulles  perdues\n", games)
	for _, n := range trials {
		won, drawn, lost := AgainstRandom(games, n, rng)
		fmt.Printf("%6d  %7d  %6d  %7d\n", n, won, drawn, lost)
	}
}

func main() {
	trials := flag.Int("n", 1000, "nombre d'essais avant chaque coup")
	second := flag.Bool("second", false, "laisser le moteur commencer")
	match := flag.Bool("match", false, "mesurer le moteur contre le hasard")
	seed := flag.Int64("seed", 1, "graine du hasard")
	flag.Parse()
	rng := rand.New(rand.NewSource(*seed))
	if *match {
		Report(1000, []int{1, 10, 100, 1000}, rng)
		return
	}
	human := Cross
	if *second {
		human = Circle
	}
	if err := Match(os.Stdin, human, *trials, rng); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
