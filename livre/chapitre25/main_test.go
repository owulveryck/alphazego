package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const notebook = `conseil,prix affiché,prix payé
programme,1000,700
habitude,1000,750
programme,200,
habitude,80,60
`

func ExampleRead() {
	purchases, err := Read(strings.NewReader(notebook))
	for _, p := range purchases {
		fmt.Printf("%v %.2f\n", p.Program, p.Saved)
	}
	fmt.Println(err)
	// Output:
	// true 0.30
	// false 0.25
	// true 0.00
	// false 0.25
	// <nil>
}

func TestReadErrors(t *testing.T) {
	for _, text := range []string{"a,b,c\npile,1000,700\n", "a,b,c\nprogramme,mille,700\n", "a,b,c\nprogramme,1000,x\n", "a,b\n\"", "a,b\nprogramme,1000\n"} {
		if _, err := Read(strings.NewReader(text)); err == nil {
			t.Errorf("%q est accepté", text)
		}
	}
}

func ExampleVerdict() {
	fmt.Println(Verdict(-0.010, 0.016))
	fmt.Println(Verdict(0.050, 0.016))
	fmt.Println(Verdict(-0.050, 0.016))
	// Output:
	// on ne sait pas
	// le programme fait mieux
	// l'habitude fait mieux
}

// L'écart mesuré s'approche du vrai, et la marge dit de combien il s'en éloigne.
func TestCompare(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	purchases := make([]Purchase, 100000)
	for i := range purchases {
		purchases[i] = Market{0.02}.Buy(rng)
	}
	if gap, margin := Compare(purchases); math.Abs(gap-0.02) > 3*margin || margin > 0.001 {
		t.Errorf("%v ± %v", gap, margin)
	}
}

// Quand il n'y a rien à trouver, un essai se trompe rarement. Quand il y a beaucoup, il le voit.
func TestPower(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	if found := Power(0, []int{200}, 400, rng)[0]; found > 6 {
		t.Errorf("%v fausses alertes sur 100", found)
	}
	if found := Power(0.1, []int{400}, 100, rng)[0]; found < 95 {
		t.Errorf("trouvé %v fois sur 100", found)
	}
}

func TestReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "carnet.csv")
	if err := os.WriteFile(path, []byte(notebook), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Report(path); err != nil {
		t.Error(err)
	}
	if Report(path+".absent") == nil {
		t.Error("un carnet absent est accepté")
	}
}

func ExampleDraw() {
	rng, program := rand.New(rand.NewSource(1)), 0
	for range 1000 {
		if Draw(rng) {
			program++
		}
	}
	fmt.Println(program > 450 && program < 550)
	// Output: true
}
