// Le programme du chapitre 7 : un arbitre, qui connaît tous les coups parfaits du
// morpion, note le moteur du chapitre 6. Il note aussi deux versions fausses, avec
// les deux vraies erreurs de ce projet.
//
// Il n'utilise que la bibliothèque standard : on peut copier ce fichier seul,
// puis lancer « go run main.go ».
package main

import (
	"flag"
	"fmt"
	"math"
	"math/rand"
	"slices"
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

// Le moteur du chapitre 6, avec un interrupteur pour chaque erreur.

// Mistake est une erreur que l'on ajoute au moteur, exprès.
type Mistake int

const (
	None        Mistake = iota // aucune : le moteur du chapitre 6
	WrongWinner                // le point de la victoire va au mauvais joueur
	SharedNodes                // deux chemins partagent la même ligne de carnet
)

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
//
// Avec l'erreur SharedNodes, un plateau déjà rencontré par un autre chemin reprend
// la ligne existante. Elle garde son premier parent : c'est là qu'est l'erreur.
func expand(n *Node, mistake Mistake, known map[Board]*Node) *Node {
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
	if mistake == SharedNodes {
		if twin, ok := known[child.board]; ok {
			child = twin
		}
		known[child.board] = child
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
//
// Avec l'erreur WrongWinner, le point va à celui dont c'est le tour.
func backpropagate(n *Node, winner Player, mistake Mistake) {
	for ; n != nil; n = n.parent {
		n.visits++
		owner := n.player
		if mistake == WrongWinner {
			owner = n.board.next
		}
		switch winner {
		case owner:
			n.wins++
		case Nobody:
			n.wins += 0.5
		}
	}
}

// Search fait des essais depuis un plateau, et retourne la racine de l'arbre.
func Search(b Board, trials int, mistake Mistake, rng *rand.Rand) *Node {
	root, known := newRoot(b), map[Board]*Node{}
	for range trials {
		n := expand(descend(root), mistake, known)
		backpropagate(n, simulate(n.board, rng), mistake)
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

// L'arbitre.

// Position est un plateau en cours de partie, avec sa solution exacte.
type Position struct {
	board Board
	value int   // pour celui qui joue : 1 il gagne, 0 match nul, -1 il perd
	best  []int // les coups parfaits : ceux qui obtiennent ce résultat
}

// Decisive dit si l'on peut se tromper ici, donc si un coup permis n'est pas parfait.
func (p Position) Decisive() bool {
	return len(p.best) < len(p.board.Moves())
}

// Solve calcule la solution de toutes les positions en cours que l'on peut
// atteindre depuis un plateau, en supposant que chacun joue au mieux.
func Solve(start Board) []Position {
	var positions []Position
	known := map[Board]int{}
	var solve func(b Board) int
	solve = func(b Board) int {
		if value, ok := known[b]; ok {
			return value
		}
		value, best := 0, []int(nil)
		if b.Winner() != Nobody {
			value = -1 // l'autre vient d'aligner trois signes
		}
		for i, cell := range b.Moves() {
			mine := -solve(b.Play(cell)) // ce que l'autre gagne, je le perds
			if i == 0 || mine > value {
				value, best = mine, nil
			}
			if mine == value {
				best = append(best, cell)
			}
		}
		if len(best) > 0 {
			positions = append(positions, Position{b, value, best})
		}
		known[b] = value
		return value
	}
	solve(start)
	return positions
}

// Exam garde les positions où l'on peut se tromper.
func Exam(positions []Position) []Position {
	var exam []Position
	for _, p := range positions {
		if p.Decisive() {
			exam = append(exam, p)
		}
	}
	return exam
}

// Grade fait passer l'examen au moteur : la part de ses coups qui sont parfaits.
func Grade(exam []Position, trials int, mistake Mistake, rng *rand.Rand) float64 {
	right := 0
	for _, p := range exam {
		if slices.Contains(p.best, Search(p.board, trials, mistake, rng).Best().cell) {
			right++
		}
	}
	return float64(right) / float64(len(exam))
}

// Chance est la note d'un joueur qui répond au hasard.
func Chance(exam []Position) float64 {
	total := 0.0
	for _, p := range exam {
		total += float64(len(p.best)) / float64(len(p.board.Moves()))
	}
	return total / float64(len(exam))
}

// AgainstRandom fait jouer le moteur contre un joueur qui choisit au hasard. Le
// moteur commence une partie sur deux.
func AgainstRandom(games, trials int, mistake Mistake, rng *rand.Rand) (won, drawn, lost int) {
	for game := range games {
		engine := Cross
		if game%2 == 1 {
			engine = Circle
		}
		b := NewBoard()
		for !b.Over() {
			if b.next == engine {
				b = Search(b, trials, mistake, rng).Best().board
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

// Duel fait jouer un moteur contre lui-même : d'un côté beaucoup d'essais, de
// l'autre peu. Le résultat est celui du côté qui a le plus d'essais, et qui commence
// une partie sur deux. Aucun arbitre n'est nécessaire.
func Duel(games, long, short int, mistake Mistake, rng *rand.Rand) (won, drawn, lost int) {
	for game := range games {
		patient := Cross
		if game%2 == 1 {
			patient = Circle
		}
		b := NewBoard()
		for !b.Over() {
			trials := short
			if b.next == patient {
				trials = long
			}
			b = Search(b, trials, mistake, rng).Best().board
		}
		switch b.Winner() {
		case patient:
			won++
		case Nobody:
			drawn++
		default:
			lost++
		}
	}
	return won, drawn, lost
}

// mistakes donne les trois moteurs, dans l'ordre des colonnes, et names leurs noms.
var (
	mistakes = []Mistake{None, WrongWinner, SharedNodes}
	names    = []string{"juste", "erreur 1", "erreur 2"}
)

// ReportRandom compare les trois moteurs contre un joueur au hasard.
func ReportRandom(games, trials int, seed int64) {
	fmt.Printf("Sur %d parties contre le hasard, avec %d essais :\n", games, trials)
	fmt.Println("moteur    gagnées  nulles  perdues")
	for i, mistake := range mistakes {
		won, drawn, lost := AgainstRandom(games, trials, mistake, rand.New(rand.NewSource(seed)))
		fmt.Printf("%-8s  %7d  %6d  %7d\n", names[i], won, drawn, lost)
	}
}

// ReportDuel fait jouer chacun des trois moteurs contre lui-même.
func ReportDuel(games, long, short int, seed int64) {
	fmt.Printf("Le même moteur, %d essais contre %d, sur %d parties :\n", long, short, games)
	fmt.Println("moteur    gagnées  nulles  perdues")
	for i, mistake := range mistakes {
		won, drawn, lost := Duel(games, long, short, mistake, rand.New(rand.NewSource(seed)))
		fmt.Printf("%-8s  %7d  %6d  %7d\n", names[i], won, drawn, lost)
	}
}

// ReportGrades donne la note des trois moteurs, selon le nombre d'essais. Chaque
// ligne s'affiche dès qu'elle est prête.
func ReportGrades(exam []Position, trials []int, seed int64) {
	fmt.Printf("Coups parfaits (au hasard : %.0f %%)\n", 100*Chance(exam))
	fmt.Println("essais    juste  erreur 1  erreur 2")
	for _, n := range trials {
		fmt.Printf("%6d", n)
		for _, mistake := range mistakes {
			grade := Grade(exam, n, mistake, rand.New(rand.NewSource(seed)))
			fmt.Printf("  %5.1f %%", 100*grade)
		}
		fmt.Println()
	}
}

func main() {
	seed := flag.Int64("seed", 1, "graine du hasard")
	flag.Parse()
	ReportRandom(1000, 100, *seed)
	positions := Solve(NewBoard())
	exam := Exam(positions)
	fmt.Printf("\n%d positions, dont %d où l'on peut se tromper.\n", len(positions), len(exam))
	ReportGrades(exam, []int{10, 30, 100, 300, 1000}, *seed)
	fmt.Println()
	ReportDuel(1000, 300, 30, *seed)
}
