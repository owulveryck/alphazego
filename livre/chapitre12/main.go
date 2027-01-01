// Le programme du chapitre 12 : le moteur demande un avis au lieu de finir au hasard.
// On compare plusieurs avis, sur le partage et sur le taquin.
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"runtime"
	"sync"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre10/taquin"
	"github.com/owulveryck/alphazego/livre/chapitre11/sharing"
	"github.com/owulveryck/alphazego/livre/chapitre12/mcts"
)

// limit est le nombre de coups que l'on s'autorise au taquin.
const limit = 50

// Share montre le carnet du partage à une seule offre, avec l'avis qui compte
// l'argent.
func Share(trials int) {
	root := mcts.Search(sharing.New(1), trials, Money{})
	fmt.Printf("Le partage, une seule offre, %d essais :\n A garde  essais  moyenne pour A\n", trials)
	for _, n := range root.Children() {
		fmt.Printf("%6d €  %6.0f  %14.2f\n", n.State.(sharing.Deal).OnTable(), n.Visits, n.Total/n.Visits)
	}
	fmt.Println("Choix :", root.Best().State)
}

// counter transmet les questions du moteur à un évaluateur, et compte au passage les
// essais qui arrivent à une fin.
type counter struct {
	mcts.Evaluator
	ends int
}

// Values compte, puis laisse l'évaluateur répondre.
func (c *counter) Values(s decision.State) map[decision.ActorID]float64 {
	if s.Evaluate() != decision.Undecided {
		c.ends++
	}
	return c.Evaluator.Values(s)
}

// Ends compte les essais qui arrivent à une fin, au partage, puis sur cent taquins,
// avec un avis qui répond « je ne sais pas » tant que ce n'est pas fini.
func Ends(t Table, distance, trials int, seed int64) {
	deal := &counter{Evaluator: Money{}}
	mcts.Search(sharing.New(1), 10000, deal)

	unknown := &counter{Evaluator: Glance(func(taquin.Puzzle) float64 { return 0.5 })}
	rng := rand.New(rand.NewSource(seed))
	for range 100 {
		mcts.Search(t.Pick(distance, rng), trials, unknown)
	}
	fmt.Println("Essais arrivés à une fin :")
	fmt.Printf("partage                   %6d sur %d\n", deal.ends, 10000)
	fmt.Printf("cent taquins, à %2d coups  %6d sur %d\n", distance, unknown.ends, 100*trials)
}

// Solve laisse le moteur jouer jusqu'à la fin, et retourne le dernier puzzle.
func Solve(p taquin.Puzzle, trials int, eval mcts.Evaluator) taquin.Puzzle {
	for p.Evaluate() == decision.Undecided {
		p = mcts.Search(p, trials, eval).Best().State.(taquin.Puzzle)
	}
	return p
}

// opinion est un avis à mettre à l'épreuve. Celui du hasard a besoin de tirages, d'où
// la fonction.
type opinion struct {
	name   string
	trials int
	eval   func(rng *rand.Rand) mcts.Evaluator
}

// Puzzles compte les puzzles rangés avec chaque avis, à chaque distance.
func Puzzles(t Table, opinions []opinion, distances []int, puzzles int, seed int64) {
	fmt.Printf("Puzzles rangés sur %d :\ndistance     ", puzzles)
	for _, d := range distances {
		fmt.Printf("%4d", d)
	}
	fmt.Println()
	for _, o := range opinions {
		fmt.Printf("%-13s", o.name)
		for _, d := range distances {
			fmt.Printf("%4d", count(t, o, d, puzzles, seed))
		}
		fmt.Printf("   (%d essais par coup)\n", o.trials)
	}
}

// count résout plusieurs puzzles en même temps, et compte ceux qui sont rangés.
func count(t Table, o opinion, distance, puzzles int, seed int64) (solved int) {
	results := make([]bool, puzzles)
	slots := make(chan bool, runtime.NumCPU())
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- true
			defer func() { <-slots }()
			rng := rand.New(rand.NewSource(seed*1000 + int64(i)))
			results[i] = Solve(t.Pick(distance, rng), o.trials, o.eval(rng)).Solved()
		}()
	}
	wg.Wait()
	for _, ok := range results {
		if ok {
			solved++
		}
	}
	return solved
}

// always donne le même avis quel que soit le hasard.
func always(g Glance) func(*rand.Rand) mcts.Evaluator {
	return func(*rand.Rand) mcts.Evaluator { return g }
}

func main() {
	seed := flag.Int64("seed", 1, "graine du hasard")
	trials := flag.Int("n", 2000, "nombre d'essais avant chaque coup, au taquin")
	flag.Parse()

	for _, n := range []int{10000, 1000000} {
		Share(n)
		fmt.Println()
	}

	t := NewTable(limit)
	Ends(t, 16, *trials, *seed)
	fmt.Println()

	shaky := t.Shaky(8, rand.New(rand.NewSource(*seed)))
	fmt.Println("Lequel de ces deux puzzles est le plus près ? Bonnes réponses sur 100 :")
	for _, g := range []struct {
		name string
		look Glance
	}{{"places", InPlace}, {"chemin", Path}, {"hésitant", shaky}, {"parfait", t.Perfect}} {
		fmt.Printf("%-8s %5.1f\n", g.name, 100*t.Judge(g.look, 100000, rand.New(rand.NewSource(*seed))))
	}
	fmt.Println()

	Puzzles(t, []opinion{
		{"au hasard", *trials, func(rng *rand.Rand) mcts.Evaluator {
			return mcts.Random{Rng: rng, Actors: []decision.ActorID{taquin.Solver}}
		}},
		{"places", *trials, always(InPlace)},
		{"chemin", *trials, always(Path)},
		{"hésitant", *trials, always(shaky)},
		{"hésitant", 100, always(shaky)},
		{"parfait", 100, always(t.Perfect)},
	}, []int{8, 12, 16, 20, 24}, 30, *seed)
}
