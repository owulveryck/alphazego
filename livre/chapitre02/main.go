// Le programme du chapitre 2 : trouver le meilleur choix en partant de la fin, sur
// une fin de partie de morpion, puis sur le vélo du chapitre 1. Il calcule aussi
// combien de temps il faudrait pour regarder toutes les positions d'un jeu.
//
// Il n'utilise que la bibliothèque standard : on peut copier ce fichier seul,
// puis lancer « go run main.go ».
package main

import (
	"flag"
	"fmt"
	"math"
	"strings"
)

// Situation est un moment de la décision. Ses champs répondent aux cinq questions.
type Situation struct {
	where   string   // où en est-on ?
	actor   string   // qui doit agir ?
	choices []Choice // que peut-il faire ? Aucun choix : c'est fini
	gain    int      // si c'est fini, qu'avez-vous gagné ?
}

// Choice est un choix possible, et la situation où il mène.
type Choice struct {
	action string
	next   *Situation
}

// Over répond à « est-ce fini ? » : oui, s'il n'y a plus rien à choisir.
func (s *Situation) Over() bool {
	return len(s.choices) == 0
}

// end est une fin : plus personne n'agit, et l'on compte ce que l'on a gagné.
func end(where string, gain int) *Situation {
	return &Situation{where: where, gain: gain}
}

// EndGame est la fin de partie du chapitre. Il reste trois cases, et c'est à vous,
// avec les croix. Le gain est 1 si vous gagnez, 0 au match nul, -1 si vous perdez.
//
//	1 X 3
//	4 O X
//	X O O
var EndGame = &Situation{where: "il reste 1, 3 et 4", actor: "vous", choices: []Choice{
	{"jouer en 1", &Situation{where: "il reste 3 et 4", actor: "l'autre", choices: []Choice{
		{"jouer en 3", &Situation{where: "il reste 4", actor: "vous", choices: []Choice{
			{"jouer en 4", end("vous alignez 1, 4, 7", 1)},
		}}},
		{"jouer en 4", &Situation{where: "il reste 3", actor: "vous", choices: []Choice{
			{"jouer en 3", end("vous alignez 1, 2, 3", 1)},
		}}},
	}}},
	{"jouer en 3", &Situation{where: "il reste 1 et 4", actor: "l'autre", choices: []Choice{
		{"jouer en 1", end("il aligne 1, 5, 9", -1)},
		{"jouer en 4", &Situation{where: "il reste 1", actor: "vous", choices: []Choice{
			{"jouer en 1", end("vous alignez 1, 2, 3", 1)},
		}}},
	}}},
	{"jouer en 4", &Situation{where: "il reste 1 et 3", actor: "l'autre", choices: []Choice{
		{"jouer en 1", end("il aligne 1, 5, 9", -1)},
		{"jouer en 3", &Situation{where: "il reste 1", actor: "vous", choices: []Choice{
			{"jouer en 1", end("vous alignez 1, 4, 7", 1)},
		}}},
	}}},
}}

// Bike est l'achat du vélo, affiché 1 000 €. Le gain est ce que l'on économise sur
// ce prix, et 0 si l'on repart sans vélo. Les réponses du vendeur sont inventées.
var Bike = &Situation{where: "le vélo est affiché 1 000 €", actor: "vous", choices: []Choice{
	{"proposer 500 €", &Situation{where: "vous proposez 500 €", actor: "le vendeur", choices: []Choice{
		{"ne plus répondre", end("pas de vélo", 0)},
		{"contre-proposer 950 €", &Situation{where: "il contre-propose 950 €", actor: "vous", choices: []Choice{
			{"accepter", end("payé 950 €", 50)},
			{"partir", end("pas de vélo", 0)},
		}}},
	}}},
	{"proposer 700 €", &Situation{where: "vous proposez 700 €", actor: "le vendeur", choices: []Choice{
		{"accepter", end("payé 700 €", 300)},
		{"contre-proposer 850 €", &Situation{where: "il contre-propose 850 €", actor: "vous", choices: []Choice{
			{"accepter", end("payé 850 €", 150)},
			{"proposer 800 €", &Situation{where: "vous proposez 800 €", actor: "le vendeur", choices: []Choice{
				{"accepter", end("payé 800 €", 200)},
				{"refuser", end("pas de vélo", 0)},
			}}},
			{"partir", end("pas de vélo", 0)},
		}}},
	}}},
	{"proposer 850 €", &Situation{where: "vous proposez 850 €", actor: "le vendeur", choices: []Choice{
		{"accepter", end("payé 850 €", 150)},
		{"contre-proposer 900 €", &Situation{where: "il contre-propose 900 €", actor: "vous", choices: []Choice{
			{"accepter", end("payé 900 €", 100)},
			{"partir", end("pas de vélo", 0)},
		}}},
	}}},
}}

// value est ce que vous obtiendrez à partir d'une situation, si chacun joue au
// mieux : vous choisissez la plus grande valeur, l'autre choisit la plus petite.
func value(s *Situation) int {
	if s.Over() {
		return s.gain
	}
	best := value(s.choices[0].next)
	for _, c := range s.choices[1:] {
		if s.actor == "vous" {
			best = max(best, value(c.next))
		} else {
			best = min(best, value(c.next))
		}
	}
	return best
}

// Perfect retourne les coups parfaits : ceux après lesquels la situation vaut
// autant qu'avant.
func Perfect(s *Situation) []string {
	var actions []string
	for _, c := range s.choices {
		if value(c.next) == value(s) {
			actions = append(actions, c.action)
		}
	}
	return actions
}

// Report donne la valeur de chaque premier choix, et les coups parfaits.
func Report(s *Situation) string {
	var out strings.Builder
	fmt.Fprintln(&out, s.where)
	for _, c := range s.choices {
		fmt.Fprintf(&out, "   %s : %d\n", c.action, value(c.next))
	}
	fmt.Fprintln(&out, "   coup parfait :", strings.Join(Perfect(s), ", "))
	return out.String()
}

// games donne le nombre de positions de quelques jeux.
var games = []struct {
	name      string
	positions float64
}{
	{"morpion", 5478},
	{"puissance 4", 4.531985219092e12},
	{"dames (8 x 8)", 5.00995484682338672639e20},
	{"échecs", 4.8e44},
	{"go", 2.08168199382e170},
}

// Duration écrit une durée en secondes, ou en années si elle est longue.
func Duration(seconds float64) string {
	const hour, year = 3600, 365.25 * 24 * 3600
	switch {
	case seconds < 1:
		return "moins d'une seconde"
	case seconds < 48*hour:
		return fmt.Sprintf("%.1f heures", seconds/hour)
	case seconds < 1e6*year:
		return fmt.Sprintf("%.0f ans", seconds/year)
	}
	return fmt.Sprintf("10^%.0f ans", math.Floor(math.Log10(seconds/year)))
}

// Sizes dit combien de temps il faut pour regarder toutes les positions de chaque
// jeu, à la vitesse donnée, en positions par seconde.
func Sizes(speed float64) string {
	var out strings.Builder
	fmt.Fprintf(&out, "À %.0e positions par seconde :\n", speed)
	for _, g := range games {
		fmt.Fprintf(&out, "   %-14s %s\n", g.name, Duration(g.positions/speed))
	}
	return out.String()
}

func main() {
	speed := flag.Float64("speed", 1e9, "positions regardées par seconde")
	flag.Parse()
	fmt.Println(Report(EndGame))
	fmt.Println(Report(Bike))
	fmt.Print(Sizes(*speed))
}
