// Le programme du chapitre 3 : dans une rue de dix restaurants inconnus, où
// dîner chaque soir ? Il compare trois façons de choisir, dont UCB1.
//
// Il n'utilise que la bibliothèque standard : on peut copier ce fichier seul,
// puis lancer « go run main.go ».
package main

import (
	"flag"
	"fmt"
	"math"
	"math/rand"
	"strings"
)

// Restaurant est un choix possible. chance est la probabilité d'y passer une
// bonne soirée, de 0 (jamais) à 1 (toujours) : 0.7 veut dire 7 soirées sur 10.
// C'est un secret : aucune stratégie n'a le droit de la lire.
type Restaurant struct {
	chance float64
}

// Dinner est un essai : dîner un soir dans ce restaurant. La réponse est tirée
// au sort : vrai si la soirée est bonne, faux si elle est ratée. Avec une chance
// de 0.7, un tirage de 0.42 donne une bonne soirée, et 0.85 une soirée ratée.
func (r Restaurant) Dinner(rng *rand.Rand) bool {
	return rng.Float64() < r.chance
}

// Record est une ligne du carnet : ce que l'on a vécu dans un restaurant.
type Record struct {
	visits float64 // nombre de soirées passées ici, par exemple 60
	good   float64 // parmi elles, nombre de bonnes, par exemple 36
}

// Average est la part de bonnes soirées, de 0 à 1, comme la chance cachée.
func (r Record) Average() float64 {
	return r.good / r.visits
}

// Strategy lit le carnet et répond par le numéro du prochain restaurant.
type Strategy func(notebook []Record) int

// inTurn va partout autant de fois.
func inTurn(notebook []Record) int {
	return highest(notebook, func(r Record) float64 { return -r.visits })
}

// bestSoFar essaie chaque restaurant une fois, puis retourne toujours à celui
// qui a la meilleure moyenne.
func bestSoFar(notebook []Record) int {
	return highest(notebook, func(r Record) float64 {
		if r.visits == 0 {
			return math.Inf(1)
		}
		return r.Average()
	})
}

// optimist retourne la stratégie UCB1. La théorie propose √2 pour la curiosité.
func optimist(curiosity float64) Strategy {
	return func(notebook []Record) int {
		total := 0.0
		for _, r := range notebook {
			total += r.visits
		}
		return highest(notebook, func(r Record) float64 { return ucb1(r, total, curiosity) })
	}
}

// ucb1 donne une note à un restaurant : sa moyenne, plus un bonus pour ce que
// l'on connaît mal.
func ucb1(r Record, total, curiosity float64) float64 {
	if r.visits == 0 {
		return math.Inf(1) // jamais essayé : à essayer d'abord
	}
	bonus := curiosity * math.Sqrt(math.Log(total)/r.visits)
	return r.Average() + bonus
}

// highest retourne le numéro de la meilleure note. À égalité, le premier gagne.
func highest[T any](list []T, score func(T) float64) int {
	best := 0
	for i := range list {
		if score(list[i]) > score(list[best]) {
			best = i
		}
	}
	return best
}

// favorite est la réponse à la fin du séjour : le restaurant le plus visité et,
// à égalité, celui qui a la meilleure moyenne.
func favorite(notebook []Record) int {
	return highest(notebook, func(r Record) float64 {
		if r.visits == 0 {
			return 0
		}
		return r.visits + r.Average()/2
	})
}

// Stay joue un séjour entier : chaque soir, choisir, dîner, noter. street est la
// liste des restaurants, nights le nombre de soirées. Le carnet retourné a une
// ligne par restaurant, dans le même ordre que street.
func Stay(street []Restaurant, choose Strategy, nights int, rng *rand.Rand) []Record {
	notebook := make([]Record, len(street))
	for range nights {
		i := choose(notebook)
		notebook[i].visits++
		if street[i].Dinner(rng) {
			notebook[i].good++
		}
	}
	return notebook
}

// Street est la rue du chapitre. Le meilleur restaurant est le septième.
var Street = []Restaurant{
	{0.35}, {0.50}, {0.20}, {0.60}, {0.45}, {0.30}, {0.70}, {0.40}, {0.55}, {0.25},
}

// Measure répète le séjour, et retourne la part moyenne de bonnes soirées, et la
// part des séjours qui désignent vraiment le meilleur restaurant.
func Measure(choose Strategy, nights, stays int, rng *rand.Rand) (good, found float64) {
	best := highest(Street, func(r Restaurant) float64 { return r.chance })
	for range stays {
		notebook := Stay(Street, choose, nights, rng)
		for _, r := range notebook {
			good += r.good
		}
		if favorite(notebook) == best {
			found++
		}
	}
	return good / float64(stays*nights), found / float64(stays)
}

// Report compare les trois stratégies, avec le même hasard de départ, et retourne
// le tableau des résultats.
func Report(nights, stays int, curiosity float64, seed int64) string {
	var table strings.Builder
	fmt.Fprintf(&table, "%d soirées, moyenne sur %d séjours\n\n", nights, stays)
	fmt.Fprintln(&table, "                    bonnes soirées   meilleur trouvé")
	for _, s := range []struct {
		name   string
		choose Strategy
	}{
		{"chacun son tour", inTurn},
		{"le meilleur connu", bestSoFar},
		{"UCB1", optimist(curiosity)},
	} {
		good, found := Measure(s.choose, nights, stays, rand.New(rand.NewSource(seed)))
		fmt.Fprintf(&table, "%-17s %14.1f %% %15.1f %%\n", s.name, 100*good, 100*found)
	}
	return table.String()
}

func main() {
	nights := flag.Int("nights", 1000, "nombre de soirées d'un séjour")
	stays := flag.Int("stays", 2000, "nombre de séjours, pour faire la moyenne")
	curiosity := flag.Float64("c", math.Sqrt2, "curiosité d'UCB1")
	seed := flag.Int64("seed", 1, "graine du hasard")
	flag.Parse()
	fmt.Print(Report(*nights, *stays, *curiosity, *seed))
}
