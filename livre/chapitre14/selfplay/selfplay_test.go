package selfplay

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	"github.com/owulveryck/alphazego/livre/chapitre09/tictactoe"
	"github.com/owulveryck/alphazego/livre/chapitre13/mcts"
)

// Une partie contre soi-même donne une leçon par coup, avec le même résultat.
func TestPlay(t *testing.T) {
	game := Play(tictactoe.NewBoard(), NewTable(), 50, 0.25, rand.New(rand.NewSource(1)))
	if len(game) < 5 || len(game) > 9 {
		t.Fatalf("une partie a de 5 à 9 coups, pas %d", len(game))
	}
	for _, lesson := range game {
		sum := 0.0
		for _, part := range lesson.Policy {
			sum += part
		}
		if len(lesson.Policy) != len(lesson.State.PossibleMoves()) || math.Abs(sum-1) > 1e-9 {
			t.Errorf("instinct %v", lesson.Policy)
		}
		if lesson.Values[1]+lesson.Values[2] != 1 {
			t.Errorf("valeurs %v", lesson.Values)
		}
	}
}

// Après 50 leçons, une page n'oublie jamais complètement les nouvelles.
func TestTable_Learn_forget(t *testing.T) {
	table, b := NewTable(), tictactoe.NewBoard()
	for range 1000 {
		table.Learn([]Lesson{{b, mcts.Uniform(9), map[decision.ActorID]float64{1: 1}}})
	}
	table.Learn([]Lesson{{b, mcts.Uniform(9), map[decision.ActorID]float64{2: 1}}})
	if _, values := table.Evaluate(b); math.Abs(values[1]-(1-Forget)) > 1e-9 {
		t.Errorf("croix %v, attendu %v", values[1], 1-Forget)
	}
}

// L'audace ne change que la première réponse, et ne touche pas au cahier.
func TestDaring(t *testing.T) {
	table, b := NewTable(), tictactoe.NewBoard()
	policy := make([]float64, 9)
	policy[0] = 1
	table.Learn([]Lesson{{b, policy, map[decision.ActorID]float64{1: 1}}})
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

// L'examen compte 3 191 plateaux. Un cahier entraîné y fait mieux qu'un cahier vide, et
// mieux encore avec quelques essais.
func ExampleGrade() {
	table := NewTable()
	Train(tictactoe.NewBoard(), table, 100, 50, 0.25, rand.New(rand.NewSource(1)))
	exam := Exam(tictactoe.NewBoard())
	blank, alone, checked := Grade(exam, Alone(NewTable())), Grade(exam, Alone(table)), Grade(exam, Checked(table, 30))
	fmt.Println(len(exam), "plateaux,", table.Len() > 300, blank < alone, alone < checked)
	fmt.Println("la feuille vide a une page :", table.Knows(tictactoe.NewBoard()))
	// Output:
	// 3191 plateaux, true true true
	// la feuille vide a une page : true
}
