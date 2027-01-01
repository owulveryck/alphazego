// Le programme du chapitre 25 : préparer un essai honnête, combien d'achats il demande, et
// ce que l'on a le droit d'en conclure.
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"
)

// Power dit, pour plusieurs tailles d'essai, combien de fois sur 100 il conclut que le
// programme fait mieux.
func Power(better float64, sizes []int, trials int, rng *rand.Rand) []float64 {
	found := make([]float64, len(sizes))
	for i, size := range sizes {
		for range trials {
			purchases := make([]Purchase, size)
			for j := range purchases {
				purchases[j] = Market{better}.Buy(rng)
			}
			if Verdict(Compare(purchases)) == "le programme fait mieux" {
				found[i] += 100 / float64(trials)
			}
		}
	}
	return found
}

// Report lit un carnet et dit ce que l'on peut en conclure.
func Report(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	purchases, err := Read(file)
	if err != nil {
		return err
	}
	gap, margin := Compare(purchases)
	fmt.Printf("%d achats. Le programme fait économiser %+.1f ± %.1f points : %s.\n",
		len(purchases), 100*gap, 100*margin, Verdict(gap, margin))
	return nil
}

func main() {
	draw := flag.Bool("sort", false, "tirer au sort qui conseille la prochaine offre")
	path := flag.String("carnet", "", "lire ce carnet, et conclure")
	flag.Parse()
	switch {
	case *draw:
		if Draw(rand.New(rand.NewSource(time.Now().UnixNano()))) {
			fmt.Println("programme")
		} else {
			fmt.Println("habitude")
		}
		return
	case *path != "":
		if err := Report(*path); err != nil {
			log.Fatal(err)
		}
		return
	}

	rng := rand.New(rand.NewSource(1))
	fmt.Println("Un essai où le programme fait vraiment économiser 2 points de plus :")
	var purchases []Purchase
	for _, n := range []int{10, 30, 100, 300, 1000, 3000} {
		for len(purchases) < n {
			purchases = append(purchases, Market{0.02}.Buy(rng))
		}
		gap, margin := Compare(purchases)
		fmt.Printf("%5d achats : %+5.1f ± %.1f points, %s\n", n, 100*gap, 100*margin, Verdict(gap, margin))
	}

	sizes := []int{30, 100, 300, 1000, 3000}
	fmt.Print("\nSur 100 essais, combien concluent que le programme fait mieux ?\nachats               ")
	for _, n := range sizes {
		fmt.Printf("%6d", n)
	}
	fmt.Println()
	for _, better := range []float64{0, 0.01, 0.02, 0.05} {
		fmt.Printf("s'il gagne %.0f points  ", 100*better)
		for _, found := range Power(better, sizes, 1000, rng) {
			fmt.Printf("%6.0f", found)
		}
		fmt.Println()
	}
}
