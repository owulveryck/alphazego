// Le programme du chapitre 1 : décrire une décision avec cinq questions, puis
// dessiner son arbre. L'exemple est l'achat d'un vélo ; changez Bike pour décrire
// une décision à vous.
//
// Il n'utilise que la bibliothèque standard : on peut copier ce fichier seul,
// puis lancer « go run main.go ».
package main

import (
	"fmt"
	"strings"
)

// Situation est un moment de la décision. Ses champs répondent aux cinq questions.
type Situation struct {
	where   string   // où en est-on ?
	actor   string   // qui doit agir ?
	choices []Choice // que peut-il faire ? Aucun choix : c'est fini
	gain    int      // si c'est fini, qu'a-t-on gagné ? Ici, des euros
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

// Draw dessine l'arbre : une ligne par choix, décalée à chaque étage.
func (s *Situation) Draw() string {
	var out strings.Builder
	fmt.Fprintln(&out, s.where)
	var draw func(s *Situation, depth int)
	draw = func(s *Situation, depth int) {
		for _, c := range s.choices {
			fmt.Fprintf(&out, "%s%s : %s", strings.Repeat("   ", depth), s.actor, c.action)
			if c.next.Over() {
				fmt.Fprintf(&out, " -> %s, gain %d", c.next.where, c.next.gain)
			}
			fmt.Fprintln(&out)
			draw(c.next, depth+1)
		}
	}
	draw(s, 1)
	return out.String()
}

// Ends retourne les gains de toutes les fins que l'on peut encore atteindre.
func (s *Situation) Ends() []int {
	if s.Over() {
		return []int{s.gain}
	}
	var gains []int
	for _, c := range s.choices {
		gains = append(gains, c.next.Ends()...)
	}
	return gains
}

// Summary dit, pour chaque premier choix, où il peut encore mener.
func (s *Situation) Summary() string {
	var out strings.Builder
	for _, c := range s.choices {
		gains := c.next.Ends()
		low, high := gains[0], gains[0]
		for _, g := range gains {
			low, high = min(low, g), max(high, g)
		}
		fmt.Fprintf(&out, "%s : %d fins, gain de %d à %d\n", c.action, len(gains), low, high)
	}
	return out.String()
}

func main() {
	fmt.Println(Bike.Draw())
	fmt.Print(Bike.Summary())
}
