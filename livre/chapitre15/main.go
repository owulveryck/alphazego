// Le programme du chapitre 15 : un neurone qui estime des vélos, puis un réseau de
// neurones pour le morpion, et le contrôle de ses corrections.
package main

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre14/selfplay"
	"github.com/owulveryck/alphazego/livre/chapitre15/evaluator"
	"github.com/owulveryck/alphazego/livre/chapitre15/neural"
)

// Show montre ce qu'un évaluateur pense d'un plateau.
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

// Check bouge chaque nombre du réseau, un par un, d'un cent-millième. Elle regarde ce que
// fait la perte, et le compare avec ce qu'annonce un calcul du gradient. Elle retourne
// combien de nombres ne sont pas d'accord.
func Check(n *neural.Network, lessons []neural.Example, gradient func(*neural.Network, []neural.Example) *neural.Network) int {
	const nudge = 1e-5
	blame, wrong := gradient(n, lessons).Numbers(), 0
	for i, number := range n.Numbers() {
		old := *number
		*number = old + nudge
		up := n.Loss(lessons)
		*number = old - nudge
		down := n.Loss(lessons)
		*number = old
		if math.Abs((up-down)/(2*nudge)-*blame[i]) > 1e-6 {
			wrong++
		}
	}
	return wrong
}

// Broken est un calcul du gradient avec une erreur de signe : il corrige la première
// rangée à l'envers.
func Broken(n *neural.Network, lessons []neural.Example) *neural.Network {
	blame := n.Gradient(lessons)
	for i, neuron := range blame.Hidden {
		for j := range neuron.Weights {
			neuron.Weights[j] *= -1
		}
		blame.Hidden[i].Start *= -1
	}
	return blame
}

// Repeat montre la même leçon à deux réseaux jumeaux. L'un apprend avec le bon calcul,
// l'autre avec le calcul faux.
func Repeat(moments []int, lessons []neural.Example, seed int64) *evaluator.Net {
	good := evaluator.New(64, rand.New(rand.NewSource(seed)))
	bad := evaluator.New(64, rand.New(rand.NewSource(seed)))
	fmt.Println("corrections  perte  perte avec l'erreur de signe")
	seen := 0
	for _, moment := range moments {
		for ; seen < moment; seen++ {
			good.Network.Learn(lessons, 0.1)
			bad.Network.Correct(Broken(bad.Network, lessons), 0.1)
		}
		fmt.Printf("%11d  %5.3f  %5.3f\n", seen, math.Abs(good.Network.Loss(lessons)), math.Abs(bad.Network.Loss(lessons)))
	}
	return good
}

func main() {
	fmt.Println("Un neurone estime des vélos, en euros :")
	Bikes([]int{0, 1, 10, 100, 1000}, 1)

	// Le piège du chapitre 13, et ce qu'en dit le cahier du chapitre 14.
	trap := tictactoe.NewBoard().Play(0).Play(4).Play(8)
	page := selfplay.Example{
		State:  trap,
		Policy: []float64{0.12, 0.03, 0.33, 0.26, 0.05, 0.21},
		Values: map[decision.ActorID]float64{1: 0.61, 2: 0.39},
	}
	corner := tictactoe.NewBoard().Play(0)
	lessons := []neural.Example{evaluator.Lesson(page)}

	blank := evaluator.New(64, rand.New(rand.NewSource(1)))
	fmt.Printf("\nUn réseau de %d nombres, tirés au hasard. Le piège :\n", len(blank.Network.Numbers()))
	Show(blank, trap)
	fmt.Println("Le coin :")
	Show(blank, corner)

	fmt.Println("\nLe contrôle, nombre par nombre. Désaccords :")
	fmt.Println("le bon calcul   ", Check(blank.Network, lessons, (*neural.Network).Gradient))
	fmt.Println("l'erreur de signe", Check(blank.Network, lessons, Broken))

	fmt.Println("\nLa page du piège, montrée encore et encore :")
	net := Repeat([]int{0, 10, 100, 1000}, lessons, 1)
	fmt.Println("\nLe piège :")
	Show(net, trap)
	fmt.Println("Le coin, dont on ne lui a jamais parlé :")
	Show(net, corner)
}
