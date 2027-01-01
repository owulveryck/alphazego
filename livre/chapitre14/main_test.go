package main

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
)

// Un cahier vide ne sait rien, et le dit. Une page retient la moyenne des exemples.
func ExampleTable() {
	table := NewTable()
	// Les croix ont les cases 1 et 2, les ronds 4 et 5 : aux croix.
	b := tictactoe.NewBoard().Play(0).Play(3).Play(1).Play(4)
	Show(table, b)
	won := map[decision.ActorID]float64{1: 1}
	lost := map[decision.ActorID]float64{2: 1}
	table.Learn([]Example{{b, []float64{0.9, 0.1, 0, 0, 0}, won}})
	table.Learn([]Example{{b, []float64{0.7, 0.3, 0, 0, 0}, lost}})
	Show(table, b)
	fmt.Println("pages :", table.Len())
	// Output:
	// case         3    6    7    8    9
	// instinct   20%  20%  20%  20%  20%
	// valeur    croix 0.50, ronds 0.50
	// case         3    6    7    8    9
	// instinct   80%  20%   0%   0%   0%
	// valeur    croix 0.50, ronds 0.50
	// pages : 1
}

// Une partie contre soi-même donne un exemple par coup, avec le même résultat.
func TestPlay(t *testing.T) {
	game := Play(tictactoe.NewBoard(), NewTable(), 50, daring, rand.New(rand.NewSource(1)))
	if len(game) < 5 || len(game) > 9 {
		t.Fatalf("une partie a de 5 à 9 coups, pas %d", len(game))
	}
	for _, ex := range game {
		sum := 0.0
		for _, part := range ex.Policy {
			sum += part
		}
		if len(ex.Policy) != len(ex.State.PossibleMoves()) || math.Abs(sum-1) > 1e-9 {
			t.Errorf("instinct %v", ex.Policy)
		}
		if ex.Values[1]+ex.Values[2] != 1 {
			t.Errorf("valeurs %v", ex.Values)
		}
	}
}

// Après 50 exemples, une page n'oublie jamais complètement les nouveaux.
func TestTable_Learn_forget(t *testing.T) {
	table, b := NewTable(), tictactoe.NewBoard()
	for range 1000 {
		table.Learn([]Example{{b, mcts.Uniform(9), map[decision.ActorID]float64{1: 1}}})
	}
	table.Learn([]Example{{b, mcts.Uniform(9), map[decision.ActorID]float64{2: 1}}})
	if _, values := table.Evaluate(b); math.Abs(values[1]-(1-Forget)) > 1e-9 {
		t.Errorf("croix %v, attendu %v", values[1], 1-Forget)
	}
}

// L'audace ne change que la première réponse, et ne touche pas au cahier.
func TestDaring(t *testing.T) {
	table, b := NewTable(), tictactoe.NewBoard()
	policy := make([]float64, 9)
	policy[0] = 1
	table.Learn([]Example{{b, policy, map[decision.ActorID]float64{1: 1}}})
	d := &Daring{Evaluator: table, share: 0.25, rng: rand.New(rand.NewSource(1))}
	first, _ := d.Evaluate(b)
	sum := 0.0
	for _, part := range first {
		if part <= 0 {
			t.Errorf("un choix est encore fermé : %v", first)
		}
		sum += part
	}
	if first[0] < 0.75 || math.Abs(sum-1) > 1e-9 {
		t.Errorf("mélange %v", first)
	}
	if second, _ := d.Evaluate(b); second[0] != 1 || second[1] != 0 {
		t.Errorf("la deuxième réponse devrait être celle du cahier : %v", second)
	}
}

// Draw respecte les parts, et reste dans la liste malgré les arrondis.
func TestDraw(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	count := 0
	for range 10000 {
		if Draw([]float64{0.25, 0.75}, rng) == 1 {
			count++
		}
	}
	if count < 7300 || count > 7700 {
		t.Errorf("%d tirages sur 10 000, attendu environ 7 500", count)
	}
	if got := Draw([]float64{0, 0}, rng); got != 1 {
		t.Errorf("Draw = %d, attendu le dernier choix", got)
	}
}

// Quelques parties suffisent pour que le cahier batte un cahier vide.
func ExampleProgress() {
	table := Progress([]int{0, 100}, 1)
	fmt.Println("moins de défaites qu'un cahier vide :", Losses(Alone(table), 1) < Losses(Alone(NewTable()), 1))
	fmt.Println("encore moins avec 30 essais :", Losses(Checked(table, 30), 1) < Losses(Alone(table), 1))
	// Output:
	// L'examen : 3191 plateaux. Coups parfaits sur 100, sans recherche :
	// parties  pages  à l'examen  avec page  sans page  contre lui-même
	//       0      0           0          -       41.4            croix
	//     100    422         282       93.6       42.0            croix
	// moins de défaites qu'un cahier vide : true
	// encore moins avec 30 essais : true
}

// Après 200 parties, ces cahiers croient encore que les croix ont l'avantage.
func ExampleBeliefs() {
	Beliefs(Learners(3, 200, daring))
	// Output:
	// hasard  pages  croix  ronds
	//      1    643   0.65   0.35
	//      2    577   0.60   0.40
	//      3    688   0.71   0.29
}
