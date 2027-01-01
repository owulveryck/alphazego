// Le programme du chapitre 19 : un réseau apprend à négocier contre lui-même. L'arbitre du
// chapitre 18 le note, mais ne lui apprend rien.
package main

import (
	"fmt"
	"math/rand"
	"sync"

	"github.com/owulveryck/alphazego/livre/chapitre09/decision"
	average "github.com/owulveryck/alphazego/livre/chapitre13/mcts"
	"github.com/owulveryck/alphazego/livre/chapitre14/selfplay"
	"github.com/owulveryck/alphazego/livre/chapitre18/negotiation"
	"github.com/owulveryck/alphazego/livre/chapitre19/mcts"
)

const (
	trials = 200   // les essais avant chaque choix
	daring = 0.25  // la part de hasard mêlée au premier instinct
	size   = 20000 // combien de leçons garde la mémoire
	steps  = 16    // les corrections après chaque négociation
	batch  = 32    // les leçons montrées avant chaque correction
	rate   = 0.3   // la taille d'une correction
)

// Search est une recherche : elle retourne la part des essais reçue par chaque choix.
type Search func(s decision.State, trials int, eval mcts.Evaluator) []float64

// Average juge une situation sur la moyenne des essais : c'est le moteur du chapitre 13.
func Average(s decision.State, trials int, eval mcts.Evaluator) []float64 {
	return selfplay.Shares(average.Search(s, trials, eval))
}

// Best juge une situation sur son meilleur choix : c'est le moteur de ce chapitre.
func Best(s decision.State, trials int, eval mcts.Evaluator) []float64 {
	return mcts.Search(s, trials, eval).Shares()
}

// favorite retourne le numéro de la plus grande part.
func favorite(policy []float64) int {
	best := 0
	for i, part := range policy {
		if part > policy[best] {
			best = i
		}
	}
	return best
}

// Offers montre la première offre que trouve la recherche, sans réseau, entre les deux
// artisans du chapitre 18.
func Offers(search Search, offers, numbers []int) {
	artisan := negotiation.Person{Patience: 0.9, Fallback: 150}
	for _, n := range offers {
		d := negotiation.New(negotiation.Rules{Offers: n, Step: 100, A: artisan, B: artisan})
		fmt.Printf("%6d  %5d €", n, d.Perfect().OnTable())
		for _, t := range numbers {
			fmt.Printf("  %7d €", 100*favorite(search(d, t, Money{})))
		}
		fmt.Println()
	}
}

// Score note des premières offres.
type Score struct {
	Perfect float64 // combien sont parfaites, sur 100
	Loss    float64 // ce qu'elles coûtent en moyenne, en euros
}

// Grade fait faire la première offre de chaque négociation, et la note. Les négociations
// de l'examen sont traitées en même temps.
func Grade(exam []negotiation.Deal, choose func(negotiation.Deal) int) Score {
	losses := make([]float64, len(exam))
	var wg sync.WaitGroup
	for i, d := range exam {
		wg.Add(1)
		go func() {
			defer wg.Done()
			losses[i] = d.Loss(choose(d))
		}()
	}
	wg.Wait()
	var s Score
	for _, loss := range losses {
		if loss < 1e-6 {
			s.Perfect += 100 / float64(len(exam))
		}
		s.Loss += loss / float64(len(exam))
	}
	return s
}

// String écrit les deux notes.
func (s Score) String() string { return fmt.Sprintf("%5.1f  %4.0f €", s.Perfect, s.Loss) }

// Alone est la réponse du réseau, sans recherche.
func Alone(net *Net) func(negotiation.Deal) int {
	return func(d negotiation.Deal) int {
		policy, _ := net.Evaluate(d)
		return favorite(policy)
	}
}

// Checked est la réponse de la recherche, conseillée par un évaluateur.
func Checked(search Search, eval mcts.Evaluator, trials int) func(negotiation.Deal) int {
	return func(d negotiation.Deal) int { return favorite(search(d, trials, eval)) }
}

// Exam tire au sort des négociations que personne n'a étudiées.
func Exam(n int) []negotiation.Deal {
	rng := rand.New(rand.NewSource(99))
	exam := make([]negotiation.Deal, n)
	for i := range exam {
		exam[i] = Random(rng)
	}
	return exam
}

// Method est une façon d'apprendre.
type Method struct {
	Name    string
	Search  Search
	Opening int
}

// Compare entraîne un réseau par méthode et par hasard, en même temps, et les note.
func Compare(methods []Method, exam []negotiation.Deal, games []int, seeds int) []*Net {
	reports, nets := make([]string, len(methods)*seeds), make([]*Net, len(methods)*seeds)
	var wg sync.WaitGroup
	for i := range reports {
		wg.Add(1)
		go func() {
			defer wg.Done()
			method, rng := methods[i/seeds], rand.New(rand.NewSource(int64(1+i%seeds)))
			l, played := &Learner{net: NewNet(64, rng), search: method.Search, opening: method.Opening, rng: rng}, 0
			for _, n := range games {
				for ; played < n; played++ {
					l.Round()
				}
				reports[i] += fmt.Sprintf("%7d  %s  %s\n", n, Grade(exam, Alone(l.net)), Grade(exam, Checked(method.Search, l.net, trials)))
			}
			nets[i] = l.net
		}()
	}
	wg.Wait()
	for i, report := range reports {
		fmt.Printf("\n%s (hasard %d)\n         seul           avec 200 essais\nparties  parfaites  perte  parfaites  perte\n%s", methods[i/seeds].Name, 1+i%seeds, report)
	}
	return nets
}

func main() {
	offers, numbers := []int{1, 2, 3, 5}, []int{200, 10000, 1000000}
	fmt.Println("Ce que A propose de garder, sans réseau.")
	for _, judge := range []struct {
		name   string
		search Search
	}{{"Une situation vaut la moyenne des essais :", Average}, {"Une situation vaut son meilleur choix :", Best}} {
		fmt.Println(judge.name + "\noffres  parfait        200     10 000  1 000 000 essais")
		Offers(judge.search, offers, numbers)
	}

	exam := Exam(300)
	fmt.Println("\nL'examen : la première offre de 300 négociations jamais vues, sans réseau.")
	fmt.Println("       essais  parfaites  perte")
	for _, n := range []int{200, 100000} {
		fmt.Printf("%13d  %s\n", n, Grade(exam, Checked(Best, Money{}, n)))
	}

	nets := Compare([]Method{
		{"Une situation vaut la moyenne des essais", Average, 4},
		{"Une situation vaut son meilleur choix", Best, 4},
	}, exam, []int{0, 300, 1000, 5000}, 2)

	fmt.Println("\nCe que A propose de garder, avec le troisième réseau et 200 essais.")
	fmt.Println("A                     B                     offres  parfait   réseau")
	calm, hurried := negotiation.Person{Patience: 0.9, Fallback: 150}, negotiation.Person{Patience: 0.6, Fallback: 150}
	strong := negotiation.Person{Patience: 0.9, Fallback: 350}
	names := map[negotiation.Person]string{calm: "patient", hurried: "pressé", strong: "patient, 350 € ailleurs"}
	for _, pair := range [][2]negotiation.Person{{calm, calm}, {hurried, calm}, {calm, strong}} {
		d := negotiation.New(negotiation.Rules{Offers: 3, Step: 100, A: pair[0], B: pair[1]})
		fmt.Printf("%-20s  %-24s  %d  %5d €  %5d €\n", names[pair[0]], names[pair[1]], 3,
			d.Perfect().OnTable(), 100*Checked(Best, nets[2], trials)(d))
	}
}
