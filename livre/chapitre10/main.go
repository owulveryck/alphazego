// Le programme du chapitre 10 : le moteur du chapitre 9, tel quel, seul face à un
// puzzle. Il mesure jusqu'où les parties au hasard suffisent.
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"runtime"
	"sync"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre10/taquin"
)

// limit est le nombre de coups que l'on s'autorise.
const limit = 50

// Solve laisse le moteur jouer jusqu'à la fin, et retourne le dernier puzzle.
func Solve(p taquin.Puzzle, trials int, rng *rand.Rand) taquin.Puzzle {
	for p.Evaluate() == decision.Undecided {
		p = mcts.Search(p, trials, rng).Best().State.(taquin.Puzzle)
	}
	return p
}

// Luck mesure la chance : la part des essais au hasard, depuis ce puzzle, qui
// finissent par le ranger.
func Luck(p taquin.Puzzle, tries int, rng *rand.Rand) float64 {
	solved := 0
	for range tries {
		q := p
		for q.Evaluate() == decision.Undecided {
			cells := q.Neighbors()
			q = q.Slide(cells[rng.Intn(len(cells))])
		}
		if q.Solved() {
			solved++
		}
	}
	return float64(solved) / float64(tries)
}

// ByDistance range tous les puzzles d'une taille selon leur distance : le plus petit
// nombre de coups pour les résoudre. On part du puzzle rangé, et l'on fait un pas de
// plus à chaque tour.
func ByDistance(rows, cols int) [][]taquin.Puzzle {
	start := taquin.New(rows, cols, limit)
	seen := map[[25]uint8]bool{start.Layout(): true}
	levels := [][]taquin.Puzzle{{start}}
	for {
		var next []taquin.Puzzle
		for _, p := range levels[len(levels)-1] {
			for _, cell := range p.Neighbors() {
				if q := p.Slide(cell).Shuffle(0, nil); !seen[q.Layout()] {
					seen[q.Layout()] = true
					next = append(next, q)
				}
			}
		}
		if len(next) == 0 {
			return levels
		}
		levels = append(levels, next)
	}
}

// Count fait résoudre plusieurs puzzles en même temps, et retourne combien sont
// rangés, et combien de coups il a fallu en moyenne pour ceux-là.
func Count(puzzles, trials int, seed int64, pick func(rng *rand.Rand) taquin.Puzzle) (solved int, moves float64) {
	results := make([]taquin.Puzzle, puzzles)
	slots := make(chan bool, runtime.NumCPU())
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- true
			defer func() { <-slots }()
			rng := rand.New(rand.NewSource(seed*1000 + int64(i)))
			results[i] = Solve(pick(rng), trials, rng)
		}()
	}
	wg.Wait()
	for _, p := range results {
		if p.Solved() {
			solved++
			moves += float64(p.Played())
		}
	}
	return solved, moves / float64(max(solved, 1))
}

// Sizes compte les puzzles rangés, selon la taille et le nombre de glissements au
// hasard qui les ont mélangés.
func Sizes(sizes [][2]int, puzzles, trials int, seed int64) {
	fmt.Println("taille  15 glissements  40 glissements  100 glissements")
	for _, size := range sizes {
		fmt.Printf(" %d x %d ", size[1], size[0])
		for i, times := range []int{15, 40, 100} {
			solved, _ := Count(puzzles, trials, seed, func(rng *rand.Rand) taquin.Puzzle {
				return taquin.New(size[0], size[1], limit).Shuffle(times, rng)
			})
			fmt.Printf("%*d", []int{15, 16, 17}[i], solved)
		}
		fmt.Println()
	}
}

// Distances compte les puzzles rangés selon leur distance, et mesure la chance d'un
// essai au hasard.
func Distances(levels [][]taquin.Puzzle, puzzles, trials int, seed int64) {
	fmt.Println("distance  essais au hasard qui réussissent  rangés  coups joués")
	for d := 4; d <= 24 && d < len(levels); d += 4 {
		pick := func(rng *rand.Rand) taquin.Puzzle { return levels[d][rng.Intn(len(levels[d]))] }
		rng, luck := rand.New(rand.NewSource(seed)), 0.0
		for range 100 {
			luck += Luck(pick(rng), 2000, rng) // 100 puzzles : la somme est un pourcentage
		}
		solved, moves := Count(puzzles, trials, seed, pick)
		fmt.Printf("%8d  %30.3f %%  %6d  %11.0f\n", d, luck, solved, moves)
	}
}

func main() {
	trials := flag.Int("n", 2000, "nombre d'essais avant chaque coup")
	puzzles := flag.Int("puzzles", 30, "nombre de puzzles par mesure")
	seed := flag.Int64("seed", 1, "graine du hasard")
	flag.Parse()

	fmt.Printf("Puzzles rangés sur %d, %d essais par coup, %d coups au plus :\n", *puzzles, *trials, limit)
	Sizes([][2]int{{2, 3}, {3, 3}, {5, 5}}, *puzzles, *trials, *seed)
	levels := ByDistance(3, 3)
	fmt.Printf("\nLe 3 x 3, selon la distance (la plus grande est %d) :\n", len(levels)-1)
	Distances(levels, *puzzles, *trials, *seed)
}
