// Le programme du chapitre 23 : un réseau apprend à répondre comme de vrais vendeurs.
package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"sync"

	"github.com/owulveryck/alphazego/livre/chapitre20/haggling"
	"github.com/owulveryck/alphazego/livre/chapitre23/sellers"
)

// short résume des réponses en trois nombres, sur 100 : oui, non, un autre prix.
func short(chances []float64) [3]float64 {
	s := [3]float64{100 * chances[sellers.Yes], 100 * chances[sellers.No]}
	for _, chance := range chances[sellers.No+1:] {
		s[2] += 100 * chance
	}
	return s
}

// invented est la réponse du vendeur du chapitre 20 à une première offre.
func invented(level int) [3]float64 {
	sale := haggling.New(4, haggling.Price, haggling.Usual.Secrets()).Offer(level * haggling.Step)
	answers, chances := sale.Answers()
	var s [3]float64
	for i, answer := range answers {
		switch {
		case answer.Bought():
			s[0] += 100 * chances[i]
		case answer.Evaluate() != 0:
			s[1] += 100 * chances[i]
		default:
			s[2] += 100 * chances[i]
		}
	}
	return s
}

// real est la réponse des vrais vendeurs à une première offre, quel que soit le prix.
func real(counts []sellers.Count, level int) [3]float64 {
	var sum sellers.Count
	for _, c := range counts {
		if c.Before == sellers.Nothing && c.Offer == level {
			sum.Total += c.Total
			for reply, number := range c.Replies {
				sum.Replies[reply] += number
			}
		}
	}
	chances := sum.Replies[:]
	for reply := range chances {
		chances[reply] /= sum.Total
	}
	return short(chances)
}

// Train entraîne trois réseaux, plus ou moins longtemps, et garde celui qui prédit le
// mieux d'autres réponses des mêmes vendeurs, tirées au sort.
func Train(study, aside []sellers.Count, seed int64) (best *sellers.Net, steps int) {
	least := math.Inf(1)
	for _, n := range []int{1000, 5000, 20000} {
		rng := rand.New(rand.NewSource(seed))
		net := sellers.New(32, rng)
		net.Learn(study, n, rng)
		if surprise := sellers.Surprise(aside, net.Predict); surprise < least {
			best, steps, least = net, n, surprise
		}
	}
	return best, steps
}

// Progress compare le réseau au cahier, selon le nombre de réponses étudiées. Elle
// retourne le réseau qui les a toutes étudiées.
func Progress(study, exam []sellers.Count, numbers []int) *sellers.Net {
	lines, nets := make([]string, len(numbers)+1), make([]*sellers.Net, len(numbers)+1)
	var wg sync.WaitGroup
	for i := range lines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewSource(1))
			some, aside, name := study, sellers.Sample(study, 100000, rng), "toutes"
			if i < len(numbers) {
				some, aside = sellers.Sample(study, numbers[i], rng), sellers.Sample(study, numbers[i]/4, rng)
				name = fmt.Sprint(numbers[i])
			}
			net, steps := Train(some, aside, 1)
			nets[i] = net
			lines[i] = fmt.Sprintf("%8s  %6d  %6.3f  %6.3f  %11d", name, len(some),
				sellers.Surprise(exam, sellers.Notebook(some)), sellers.Surprise(exam, net.Predict), steps)
		}()
	}
	wg.Wait()
	fmt.Println("La surprise, devant des vendeurs jamais étudiés :\nréponses   pages  cahier  réseau  corrections")
	for _, line := range lines {
		fmt.Println(line)
	}
	return nets[len(numbers)]
}

// Honest compare les chances de oui annoncées à ce qui est arrivé, par tranches de 10 %, avec le nombre
// de réponses de chaque tranche, en milliers.
func Honest(exam []sellers.Count, predict sellers.Predictor) {
	var announced, happened, total [10]float64
	for _, c := range exam {
		yes := predict(c.Situation)[sellers.Yes]
		i := min(int(10*yes), 9)
		announced[i] += yes * c.Total
		happened[i] += c.Replies[sellers.Yes]
		total[i] += c.Total
	}
	fmt.Print("annoncé    ")
	for i := range total {
		if total[i] > 0 {
			fmt.Printf("%4.0f%%", 100*announced[i]/total[i])
		}
	}
	fmt.Print("\narrivé     ")
	for i := range total {
		if total[i] > 0 {
			fmt.Printf("%4.0f%%", 100*happened[i]/total[i])
		}
	}
	fmt.Print("\nmilliers   ")
	for i := range total {
		if total[i] > 0 {
			fmt.Printf("%5.0f", total[i]/1000)
		}
	}
	fmt.Println()
}

func main() {
	study, exam, err := sellers.Read()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("La réponse à une première offre, sur 100 :\n         vendeur inventé        vrais vendeurs\noffre   oui   non   prix      oui   non   prix")
	for _, level := range []int{8, 10, 12, 14, 16} {
		a, b := invented(level), real(study, level)
		fmt.Printf("%3d %%  %4.0f  %4.0f   %4.0f     %4.0f  %4.0f   %4.0f\n", 5*level, a[0], a[1], a[2], b[0], b[1], b[2])
	}
	fmt.Println()

	net := Progress(study, exam, []int{300, 1000, 10000, 100000})

	fmt.Println("\nLes chances de oui, devant des vendeurs jamais étudiés :")
	Honest(exam, net.Predict)

	fmt.Println("\nUn objet affiché 1 000 $. Ce que le réseau annonce :      oui   non   prix")
	for _, line := range []struct {
		name string
		s    sellers.Situation
	}{
		{"première offre à 60 %", sellers.Situation{Band: 3, Offer: 12}},
		{"première offre à 80 %", sellers.Situation{Band: 3, Offer: 16}},
		{"60 % refusés, puis 80 %", sellers.Situation{Band: 3, Before: sellers.Refused, Level: 12, Offer: 16}},
		{"il demande 90 %, j'offre 80 %", sellers.Situation{Band: 3, Before: sellers.Asked, Level: 18, Offer: 16}},
	} {
		c := short(net.Predict(line.s))
		fmt.Printf("%-56s %4.0f  %4.0f   %4.0f\n", line.name, c[0], c[1], c[2])
	}
}
