package main

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"testing"
)

// Après cinq essais, A semble parfaite. Au sixième, l'adversaire trouve A3.
func ExampleTrace() {
	fmt.Print(Trace(8, math.Sqrt2, 5))
	// Output:
	// essai  chemin          fin au hasard  résultat     A      B
	//     1  A               A1             gagné       1/1
	//     2  B               B1b            gagné       1/1    1/1
	//     3  A > A1          -              gagné       2/2    1/1
	//     4  B > B1          B1a            perdu       2/2    1/2
	//     5  A > A2          -              gagné       3/3    1/2
	//     6  A > A3          -              perdu       3/4    1/2
	//     7  B > B2          B2b            perdu       3/4    1/3
	//     8  A > A3          -              perdu       3/5    1/3
}

// Sans arbre, on suppose que l'adversaire joue au hasard, et l'on tombe dans le
// piège. Avec l'arbre, on trouve la bonne porte.
func ExampleSearch() {
	rng := rand.New(rand.NewSource(1))
	fmt.Println("sans arbre :", Search(House, 1000, false, math.Sqrt2, rng).place.name)
	fmt.Println("avec l'arbre :", Search(House, 1000, true, math.Sqrt2, rng).place.name)
	// Output:
	// sans arbre : A
	// avec l'arbre : B
}

// Le même résultat est une victoire pour l'un, et une défaite pour l'autre.
func TestBackpropagate(t *testing.T) {
	root := &Node{place: House}
	a := expand(root)
	a1 := expand(a)
	backpropagate(a1, true)
	if a.wins != 1 || a1.wins != 0 {
		t.Errorf("vous gagnez : A = %g, A1 = %g, attendu 1 et 0", a.wins, a1.wins)
	}
	if root.visits != 1 || a.visits != 1 || a1.visits != 1 {
		t.Errorf("visites : %g %g %g, attendu 1 partout", root.visits, a.visits, a1.visits)
	}
}

// Une fois la maison entière dans le carnet, plus aucune page ne s'ajoute.
func TestTreeStopsGrowing(t *testing.T) {
	root, rng := &Node{place: House}, rand.New(rand.NewSource(1))
	for range 1000 {
		Trial(root, true, math.Sqrt2, rng)
	}
	var count func(n *Node) int
	count = func(n *Node) int {
		total := 1
		for _, child := range n.children {
			total += count(child)
		}
		return total
	}
	if got := count(root); got != 12 {
		t.Errorf("%d pages, attendu 12", got)
	}
}

func TestReport(t *testing.T) {
	report := Report(math.Sqrt2, 5)
	if !strings.Contains(report, "  1000        0.0 %      100.0 %") {
		t.Errorf("résultat inattendu :\n%s", report)
	}
}
