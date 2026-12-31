// Le programme du chapitre 4 : dans une maison où deux joueurs ouvrent des portes
// chacun leur tour, laquelle ouvrir en premier ? Il compare la méthode du
// chapitre 3 et MCTS, qui tient un carnet à chaque carrefour.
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

// Place est un lieu de la maison. S'il a des portes, il faut en ouvrir une. S'il
// n'en a pas, la partie est finie : il cache une récompense, ou rien.
type Place struct {
	name   string
	doors  []*Place
	reward bool // vrai s'il y a une récompense : vous gagnez
}

// House est la maison du chapitre. Vous ouvrez la première porte, l'adversaire la
// deuxième, et vous la troisième. Vous gagnez si vous arrivez à une récompense.
//
// Le nom d'une porte commence par celui de la porte d'avant : on arrive à B.2.1 en
// ouvrant B, puis B.2, puis B.2.1.
var House = &Place{name: "départ", doors: []*Place{
	{name: "A", doors: []*Place{
		{name: "A.1", reward: true},
		{name: "A.2", reward: true},
		{name: "A.3"},
	}},
	{name: "B", doors: []*Place{
		{name: "B.1", doors: []*Place{{name: "B.1.1"}, {name: "B.1.2", reward: true}}},
		{name: "B.2", doors: []*Place{{name: "B.2.1", reward: true}, {name: "B.2.2"}}},
	}},
}}

// Node est un nœud de l'arbre, donc une ligne d'un carnet : ce que l'on a vécu en
// ouvrant une porte. Chaque lieu qui a des portes a son carnet, qui sert au joueur
// dont c'est le tour.
type Node struct {
	place    *Place
	yours    bool    // vrai si c'est vous qui ouvrez la porte menant ici
	visits   float64 // nombre d'essais passés par ici, par exemple 10
	wins     float64 // parmi eux, ceux que gagne le joueur qui ouvre cette porte
	parent   *Node   // la ligne de la porte d'avant
	children []*Node // le carnet de derrière : une ligne par porte essayée
}

// ucb1 est la note du chapitre 3 : la moyenne, plus un bonus pour le doute.
func ucb1(n *Node, curiosity float64) float64 {
	return n.wins/n.visits + curiosity*math.Sqrt(math.Log(n.parent.visits)/n.visits)
}

// descend suit les meilleures notes, tant que toutes les portes du lieu ont déjà
// été essayées. Il s'arrête à un lieu où il reste une porte neuve, ou à la fin.
func descend(n *Node, curiosity float64) *Node {
	for len(n.place.doors) > 0 && len(n.children) == len(n.place.doors) {
		best := n.children[0]
		for _, child := range n.children {
			if ucb1(child, curiosity) > ucb1(best, curiosity) {
				best = child
			}
		}
		n = best
	}
	return n
}

// expand ouvre la première porte jamais essayée, et lui ajoute une ligne au carnet.
// Si la partie est finie, il n'y a rien à ajouter.
func expand(n *Node) *Node {
	if len(n.place.doors) == 0 {
		return n
	}
	child := &Node{place: n.place.doors[len(n.children)], yours: !n.yours, parent: n}
	n.children = append(n.children, child)
	return child
}

// simulate finit la partie au hasard, sans rien noter, et retourne le dernier lieu.
func simulate(p *Place, rng *rand.Rand) *Place {
	for len(p.doors) > 0 {
		p = p.doors[rng.Intn(len(p.doors))]
	}
	return p
}

// backpropagate remonte jusqu'au départ. Chaque ligne compte un essai de plus, et
// une victoire de plus si le joueur qui a ouvert cette porte a gagné.
func backpropagate(n *Node, youWin bool) {
	for ; n != nil; n = n.parent {
		n.visits++
		if n.yours == youWin {
			n.wins++
		}
	}
}

// Trial est un essai complet, dans l'ordre : descendre, ouvrir, finir au hasard,
// remonter. Si grow est faux, l'arbre ne pousse pas au-delà des premières portes :
// c'est la méthode du chapitre 3.
func Trial(root *Node, grow bool, curiosity float64, rng *rand.Rand) (n *Node, last *Place) {
	n = descend(root, curiosity)
	if grow || n == root {
		n = expand(n)
	}
	last = simulate(n.place, rng)
	backpropagate(n, last.reward)
	return n, last
}

// Search fait des essais, puis répond par la première porte la plus essayée.
func Search(house *Place, trials int, grow bool, curiosity float64, rng *rand.Rand) *Node {
	root := &Node{place: house}
	for range trials {
		Trial(root, grow, curiosity, rng)
	}
	return favorite(root)
}

// favorite retourne la porte la plus essayée. À égalité, la première.
func favorite(n *Node) *Node {
	best := n.children[0]
	for _, child := range n.children {
		if child.visits > best.visits {
			best = child
		}
	}
	return best
}

// Trace déroule les premiers essais, un par ligne, avec les compteurs de A et de B.
func Trace(trials int, curiosity float64, seed int64) string {
	var table strings.Builder
	fmt.Fprintln(&table, "essai  chemin  fin au hasard  résultat     A      B")
	root, rng := &Node{place: House}, rand.New(rand.NewSource(seed))
	for i := range trials {
		n, last := Trial(root, true, curiosity, rng)
		result, end := "perdu", "-"
		if last.reward {
			result = "gagné"
		}
		if last != n.place {
			end = last.name
		}
		fmt.Fprintf(&table, "%5d  %-6s  %-13s  %-8s", i+1, n.place.name, end, result)
		for _, child := range root.children {
			fmt.Fprintf(&table, "  %5s", fmt.Sprintf("%g/%g", child.wins, child.visits))
		}
		fmt.Fprintln(&table)
	}
	return table.String()
}

// Report compare les deux méthodes : sur 1 000 recherches, combien répondent B, la
// bonne porte, selon le nombre d'essais.
func Report(curiosity float64, seed int64) string {
	const searches = 1000
	var table strings.Builder
	fmt.Fprintln(&table, "essais   sans arbre   avec l'arbre")
	for _, trials := range []int{10, 30, 100, 300, 1000} {
		fmt.Fprintf(&table, "%6d", trials)
		for _, grow := range []bool{false, true} {
			rng, right := rand.New(rand.NewSource(seed)), 0
			for range searches {
				if Search(House, trials, grow, curiosity, rng).place.name == "B" {
					right++
				}
			}
			fmt.Fprintf(&table, "  %9.1f %%", 100*float64(right)/searches)
		}
		fmt.Fprintln(&table)
	}
	return table.String()
}

func main() {
	show := flag.Int("show", 8, "nombre d'essais à dérouler")
	curiosity := flag.Float64("c", math.Sqrt2, "curiosité d'UCB1")
	seed := flag.Int64("seed", 5, "graine du hasard")
	flag.Parse()
	fmt.Println(Trace(*show, *curiosity, *seed))
	fmt.Println("Recherches qui répondent B, la bonne porte :")
	fmt.Print(Report(*curiosity, *seed))
}
