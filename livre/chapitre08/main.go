// Le programme du chapitre 8 : le moteur et le morpion, dans deux packages qui
// s'ignorent. Seul ce fichier connaît les deux, et les branche l'un sur l'autre.
//
// On peut jouer contre lui, ou vérifier avec -check qu'il joue comme avant.
package main

import (
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"slices"
	"strings"

	"github.com/owulveryck/alphazego/livre/chapitre08/decision"
	"github.com/owulveryck/alphazego/livre/chapitre08/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre08/tictactoe"
)

// think demande un coup au moteur. Il répond par une situation : c'est à nous, qui
// connaissons le morpion, d'y relire un plateau.
func think(b tictactoe.Board, trials int, rng *rand.Rand) tictactoe.Board {
	return mcts.Search(b, trials, rng).Best().State.(tictactoe.Board)
}

// played retrouve la case jouée entre deux plateaux.
func played(before, after tictactoe.Board) int {
	for _, cell := range before.Moves() {
		if before.Play(cell) == after {
			return cell
		}
	}
	return -1
}

// Match fait jouer une personne, avec les croix, contre le moteur.
func Match(in io.Reader, trials int, rng *rand.Rand) error {
	b := tictactoe.NewBoard()
	for !b.Over() {
		fmt.Printf("%sVous jouez X. Quelle case ? ", b)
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
		if !b.Over() {
			next := think(b, trials, rng)
			fmt.Printf("Le moteur joue en %d.\n", played(b, next)+1)
			b = next
		}
	}
	switch b.Winner() {
	case tictactoe.Cross:
		fmt.Printf("%sVous avez gagné.\n", b)
	case tictactoe.Nobody:
		fmt.Printf("%sMatch nul.\n", b)
	default:
		fmt.Printf("%sLe moteur a gagné.\n", b)
	}
	return nil
}

// AgainstRandom est l'épreuve du chapitre 6 : le moteur contre un joueur qui
// choisit au hasard. Il commence une partie sur deux.
func AgainstRandom(games, trials int, rng *rand.Rand) (won, drawn, lost int) {
	for game := range games {
		engine := tictactoe.Cross
		if game%2 == 1 {
			engine = tictactoe.Circle
		}
		b := tictactoe.NewBoard()
		for !b.Over() {
			if b.CurrentActor() == decision.ActorID(engine) {
				b = think(b, trials, rng)
			} else {
				moves := b.Moves()
				b = b.Play(moves[rng.Intn(len(moves))])
			}
		}
		switch b.Winner() {
		case engine:
			won++
		case tictactoe.Nobody:
			drawn++
		default:
			lost++
		}
	}
	return won, drawn, lost
}

// position est une situation où l'on peut se tromper, et ses coups parfaits.
type position struct {
	state decision.State
	best  []string // les ID des situations où mène un coup parfait
}

// Exam est l'arbitre du chapitre 7. Il ne connaît plus le morpion, lui non plus :
// il pose les quatre questions, et reconnaît par son ID une situation déjà vue.
func Exam(start decision.State) []position {
	var exam []position
	known := map[string]int{}
	var solve func(s decision.State) int
	solve = func(s decision.State) int {
		if value, ok := known[s.ID()]; ok {
			return value
		}
		value, best := 0, []string(nil)
		if winner := s.Evaluate(); winner > 0 {
			value = -1 // l'autre vient de gagner
		}
		moves := s.PossibleMoves()
		for i, next := range moves {
			mine := -solve(next) // ce que l'autre gagne, je le perds
			if i == 0 || mine > value {
				value, best = mine, nil
			}
			if mine == value {
				best = append(best, next.ID())
			}
		}
		if len(best) < len(moves) {
			exam = append(exam, position{s, best})
		}
		known[s.ID()] = value
		return value
	}
	solve(start)
	return exam
}

// Grade fait passer l'examen au moteur : la part de ses coups qui sont parfaits.
func Grade(exam []position, trials int, rng *rand.Rand) float64 {
	right := 0
	for _, p := range exam {
		if slices.Contains(p.best, mcts.Search(p.state, trials, rng).Best().State.ID()) {
			right++
		}
	}
	return float64(right) / float64(len(exam))
}

// Check refait les épreuves des chapitres 6 et 7, avec les mêmes tirages au sort.
// Chaque ligne s'affiche dès qu'elle est prête.
func Check(games int, matches, trials []int, seed int64) {
	fmt.Printf("Sur %d parties contre le hasard :\nessais  gagnées  nulles  perdues\n", games)
	rng := rand.New(rand.NewSource(seed))
	for _, n := range matches {
		won, drawn, lost := AgainstRandom(games, n, rng)
		fmt.Printf("%6d  %7d  %6d  %7d\n", n, won, drawn, lost)
	}
	exam := Exam(tictactoe.NewBoard())
	fmt.Printf("\nL'examen de l'arbitre, sur %d plateaux :\nessais  note sur 100\n", len(exam))
	for _, n := range trials {
		fmt.Printf("%6d  %12.1f\n", n, 100*Grade(exam, n, rand.New(rand.NewSource(seed))))
	}
}

func main() {
	trials := flag.Int("n", 1000, "nombre d'essais avant chaque coup")
	check := flag.Bool("check", false, "refaire les épreuves des chapitres 6 et 7")
	seed := flag.Int64("seed", 1, "graine du hasard")
	flag.Parse()
	if *check {
		Check(1000, []int{1, 10, 100, 1000}, []int{10, 30, 100, 300, 1000}, *seed)
		return
	}
	if err := Match(os.Stdin, *trials, rand.New(rand.NewSource(*seed))); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
