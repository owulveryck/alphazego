// Le programme du chapitre 17 : un réseau de neurones apprend le morpion en jouant contre
// lui-même, sans aucun professeur. C'est AlphaZero, en petit.
package main

import (
	"fmt"
	"math/rand"
	"sync"

	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre14/selfplay"
	"github.com/owulveryck/alphazego/livre/chapitre15/evaluator"
	"github.com/owulveryck/alphazego/livre/chapitre15/neural"
)

const (
	trials = 200  // les essais avant chaque coup
	daring = 0.25 // la part de hasard mêlée au premier instinct
	steps  = 8    // les corrections après chaque partie
	batch  = 32   // les leçons montrées avant chaque correction
	rate   = 0.1  // la taille d'une correction
)

// Method est une façon d'apprendre.
type Method struct {
	Name    string
	Memory  int // combien de leçons on garde ; 0 pour la dernière partie seulement
	Opening int // combien de coups au hasard avant de commencer, au plus
}

// Learner est un réseau qui joue contre lui-même, et apprend de ses parties.
type Learner struct {
	net    *evaluator.Net
	method Method
	memory Memory
	seen   map[string]bool // les plateaux où il a joué
	rng    *rand.Rand
}

// NewLearner retourne un réseau qui ne sait rien. Le même hasard donne le même réseau.
func NewLearner(method Method, seed int64) *Learner {
	rng := rand.New(rand.NewSource(seed))
	return &Learner{
		net:    evaluator.New(64, rng),
		method: method,
		memory: Memory{size: method.Memory},
		seen:   map[string]bool{},
		rng:    rng,
	}
}

// Round joue une partie, puis corrige le réseau.
func (l *Learner) Round() {
	start := Opening(tictactoe.NewBoard(), l.method.Opening, l.rng)
	var lessons []neural.Lesson
	for _, lesson := range selfplay.Play(start, l.net, trials, daring, l.rng) {
		lessons = append(lessons, evaluator.Translate(lesson))
		l.seen[lesson.State.ID()] = true
	}
	l.memory.Add(lessons)
	for range steps {
		if l.method.Memory > 0 {
			lessons = l.memory.Draw(batch, l.rng)
		}
		l.net.Network.Learn(lessons, rate)
	}
}

// Report retourne quatre mesures : les plateaux où il a joué, les défaites en 1 000
// parties contre le hasard, et les coups parfaits sur 100 à l'examen, sans recherche puis
// avec 30 essais.
func (l *Learner) Report(exam []selfplay.Position) string {
	return fmt.Sprintf("%8d  %8d  %6.1f  %13.1f",
		len(l.seen),
		selfplay.Losses(selfplay.Alone(l.net), 1),
		selfplay.Grade(exam, selfplay.Alone(l.net)),
		selfplay.Grade(exam, selfplay.Checked(l.net, 30)))
}

// Compare entraîne un réseau par méthode, en même temps, et montre leurs progrès. Elle
// retourne les réseaux.
func Compare(methods []Method, games []int, seed int64) []*evaluator.Net {
	exam := selfplay.Exam(tictactoe.NewBoard())
	nets, reports := make([]*evaluator.Net, len(methods)), make([]string, len(methods))
	var wg sync.WaitGroup
	for i, method := range methods {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l, played := NewLearner(method, seed), 0
			for _, n := range games {
				for ; played < n; played++ {
					l.Round()
				}
				reports[i] += fmt.Sprintf("%7d  %s\n", n, l.Report(exam))
			}
			nets[i] = l.net
		}()
	}
	wg.Wait()
	for i, method := range methods {
		fmt.Printf("\n%s\nparties  plateaux  défaites  examen  avec 30 essais\n%s", method.Name, reports[i])
	}
	return nets
}

// Show montre ce que le réseau pense d'un plateau.
func Show(net *evaluator.Net, b tictactoe.Board) {
	policy, values := net.Evaluate(b)
	fmt.Print("case     ")
	for _, cell := range b.Moves() {
		fmt.Printf("%5d", cell+1)
	}
	fmt.Print("\ninstinct ")
	for _, part := range policy {
		fmt.Printf("%4.0f%%", 100*part)
	}
	fmt.Printf("\nvaleur    croix %.2f, ronds %.2f\n", values[1], values[2])
}

func main() {
	methods := []Method{
		{"1. La dernière partie seulement, depuis la feuille vide :", 0, 0},
		{"2. Avec une mémoire de 5 000 leçons :", 5000, 0},
		{"3. Avec la mémoire, et des départs variés :", 5000, 7},
	}
	fmt.Println("Trois réseaux jouent contre eux-mêmes.")
	nets := Compare(methods, []int{0, 100, 500, 1000, 3000}, 1)

	corner := tictactoe.NewBoard().Play(0)
	fmt.Println("\nLes croix ont pris le coin 1. Le troisième réseau, avant :")
	Show(NewLearner(methods[2], 1).net, corner)
	fmt.Println("Après 3 000 parties :")
	Show(nets[2], corner)
	fmt.Println("Et le piège du chapitre 13 :")
	Show(nets[2], tictactoe.NewBoard().Play(0).Play(4).Play(8))
}
