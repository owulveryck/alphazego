// Le programme du chapitre 5 : les règles du morpion. Deux personnes peuvent y
// jouer dans un terminal, et l'option -count vérifie les règles en comptant
// toutes les parties possibles.
//
// Il n'utilise que la bibliothèque standard : on peut copier ce fichier seul,
// puis lancer « go run main.go ».
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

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

// Count est le bilan de toutes les parties possibles à partir d'un plateau.
type Count struct {
	paths [10]int        // paths[n] : le nombre de chemins de n coups
	games map[Player]int // les parties finies, selon le gagnant
}

// CountAll suit toutes les parties possibles, coup après coup.
func CountAll(b Board) Count {
	count := Count{games: map[Player]int{}}
	var visit func(b Board, depth int)
	visit = func(b Board, depth int) {
		count.paths[depth]++
		if b.Over() {
			count.games[b.Winner()]++
		}
		for _, cell := range b.Moves() {
			visit(b.Play(cell), depth+1)
		}
	}
	visit(b, 0)
	return count
}

// Report présente le bilan.
func (c Count) Report() string {
	var s strings.Builder
	total := 0
	fmt.Fprintln(&s, "coup   chemins")
	for depth, n := range c.paths[1:] {
		fmt.Fprintf(&s, "%4d  %8d\n", depth+1, n)
		total += n
	}
	fmt.Fprintf(&s, "tout  %8d\n\n", total)
	fmt.Fprintf(&s, "Parties finies : %d\n", c.games[Cross]+c.games[Circle]+c.games[Nobody])
	fmt.Fprintf(&s, "  gagnées par X : %6d\n", c.games[Cross])
	fmt.Fprintf(&s, "  gagnées par O : %6d\n", c.games[Circle])
	fmt.Fprintf(&s, "  match nul     : %6d\n", c.games[Nobody])
	return s.String()
}

// Match fait jouer deux personnes, chacune à son tour, jusqu'à la fin.
func Match(in io.Reader) error {
	b := NewBoard()
	for !b.Over() {
		fmt.Printf("%sAu tour de %s. Quelle case ? ", b, b.next)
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
	if winner := b.Winner(); winner != Nobody {
		fmt.Printf("%s%s a gagné.\n", b, winner)
	} else {
		fmt.Printf("%sMatch nul.\n", b)
	}
	return nil
}

func main() {
	count := flag.Bool("count", false, "compter toutes les parties possibles")
	flag.Parse()
	if *count {
		fmt.Print(CountAll(NewBoard()).Report())
		return
	}
	if err := Match(os.Stdin); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
