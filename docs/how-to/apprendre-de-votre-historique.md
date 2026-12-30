# Apprendre de votre historique de négociations

Vous avez gardé la trace de négociations passées : des devis de fournisseurs, des achats entre entreprises. Ce guide construit un programme qui apprend comment vos fournisseurs répondent, puis conseille l'offre à faire. C'est la méthode [essayée sur eBay](../explanation/vendeur-appris.md), écrite pour vos données.

Tout reste sur votre ordinateur : aucune donnée n'est envoyée.

## Avez-vous ce qu'il faut ?

- **Les offres et les réponses**, une par une. Le prix final seul ne suffit pas : il ne dit pas ce que le fournisseur a refusé.
- **Les échecs aussi.** Avec les seuls accords, le programme croirait que tout le monde dit oui. C'est le [biais du survivant](../reference/glossaire.md#biais-du-survivant).
- **Assez d'exemples.** Le programme ne conseille une offre que s'il en connaît au moins 50 cas, à ce tour de la négociation. Il en faut donc beaucoup au total.

Combien ? On l'a mesuré avec un historique inventé (étape 8), où les offres vont de 30 à 95 % du devis. Le gain est compté en points : 1 point vaut 1 % du devis, soit 100 € pour 10 000 €.

| Réponses apprises | Gain moyen du programme |
|---|---|
| 1 000 | 3 à 9 points |
| 2 000 | 12 |
| 3 000 | 12 à 15 |
| 6 000 | 17 à 18 |
| 12 000 | 18 |
| Aucune : proposer toujours 50, puis 65, puis 80 % | 14 |

**En dessous de 3 000 réponses environ, une règle simple fait mieux.** Il en faut moins si vos offres tombent toujours sur les mêmes niveaux, par exemple 80, 85 et 90 %. Selon ce que vous avez :

| Vous avez | À faire |
|---|---|
| Quelques dizaines de négociations avec un même fournisseur | Deviner ses habitudes, avec [`-past`](preparer-un-achat.md#tenir-compte-de-ce-que-vous-savez-du-vendeur) |
| Moins de 3 000 réponses, de fournisseurs variés | Suivre ce guide pour connaître vos chances d'obtenir un oui, avec l'option `-offre`. Garder une règle simple pour décider |
| Davantage | Tout ce guide |

## 1. Préparer le fichier

Créez `historique.csv`, un fichier texte à colonnes que tout tableur sait enregistrer. Une ligne par offre, dans l'ordre où elles ont été faites :

```
fournisseur,devis,montant,offre,reponse
Durand,D-101,12000,9000,10800
Durand,D-101,12000,10000,oui
Martin,D-102,3500,2100,non
Martin,D-102,3500,2600,fin
```

La réponse est l'un de ces quatre cas :

| Réponse | Sens | Par exemple |
|---|---|---|
| `oui` | Il accepte | 10 000 € pour un devis de 12 000 € : affaire conclue |
| `non` | Il refuse, mais l'on peut continuer | « Je ne peux pas descendre à ce prix » |
| `fin` | Il arrête la discussion, ou ne répond plus | Relancé deux fois, silence |
| un prix | Il demande ce prix | `10800` : il baisse son devis de 12 000 à 10 800 € |

Écrivez les montants sans espace ni « € », avec un point pour les centimes. Si votre tableur sépare les colonnes par des points-virgules, voir [Adapter à votre cas](#adapter-à-votre-cas). Si ces fournisseurs sont des personnes, remplacez leurs noms par des numéros.

## 2. Lire l'historique

Il faut Go 1.26 ou plus. Dans un dossier vide :

```bash
mkdir devis && cd devis
go mod init devis
go get github.com/owulveryck/alphazego
```

Le code de ce guide va dans `main.go`, bloc après bloc. Les prix sont comptés en pourcentage du devis, de 5 % en 5 % : un devis de 500 € et un autre de 50 000 € deviennent comparables.

```go
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"hash/fnv"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/neural"
	"github.com/owulveryck/alphazego/selfplay"
)

const (
	maxOffers = 3  // offres au plus pour un même devis
	enough    = 50 // cas nécessaires pour croire une prédiction
)

// Les réponses possibles du fournisseur.
const (
	yes     = iota // il accepte
	no             // il refuse, mais on peut continuer
	over           // il arrête la discussion
	counter        // il demande 50 % du devis ; counter+1 : 55 %, etc. jusqu'à 95 %

	replies = counter + 10
)

// asked retourne le prix demandé par une réponse, en % du devis.
func asked(reply int) int { return 50 + 5*(reply-counter) }

// percent donne un prix en % du devis, arrondi à 5 % près.
func percent(price, quote float64) int { return 5 * int(math.Round(20*price/quote)) }

// Situation est ce que l'on sait quand le fournisseur doit répondre. Les prix sont en %
// du devis.
type Situation struct {
	Quote float64 // montant du devis, en euros
	Round int     // offres déjà refusées
	Last  int     // l'offre d'avant, 0 s'il n'y en a pas
	Ask   int     // ce qu'il demande : 100 au départ
	Offer int     // l'offre à laquelle il doit répondre
}

// Example est une situation passée, et la réponse obtenue.
type Example struct {
	Situation
	Supplier string
	Reply    int
}

// parse traduit une réponse écrite : oui, non, fin, ou le prix demandé.
func (s Situation) parse(word string) (int, error) {
	switch word {
	case "oui":
		return yes, nil
	case "non":
		return no, nil
	case "fin":
		return over, nil
	}
	price, err := strconv.ParseFloat(word, 64)
	if err != nil {
		return 0, fmt.Errorf("réponse %q inconnue", word)
	}
	switch ask := max(percent(price, s.Quote), 50); {
	case ask >= s.Ask:
		return no, nil // il ne baisse pas : c'est un refus
	case ask <= s.Offer:
		return yes, nil
	default:
		return counter + (ask-50)/5, nil
	}
}

// after retourne la situation après un refus ou un nouveau prix.
func (s Situation) after(reply int) Situation {
	s.Round, s.Last = s.Round+1, s.Offer
	if reply >= counter {
		s.Ask = asked(reply)
	}
	return s
}

// read lit le fichier. Colonnes : fournisseur, devis, montant, offre, réponse.
func read(path string) ([]Example, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	var examples []Example
	open := map[string]Situation{} // où en est chaque devis
	for i, row := range rows {
		if i == 0 {
			continue // les titres des colonnes
		}
		if len(row) < 5 {
			return nil, fmt.Errorf("ligne %d : il faut 5 colonnes", i+1)
		}
		quote, err1 := strconv.ParseFloat(row[2], 64)
		offer, err2 := strconv.ParseFloat(row[3], 64)
		if err1 != nil || err2 != nil || quote <= 0 {
			return nil, fmt.Errorf("ligne %d : montant ou offre illisible", i+1)
		}
		s, ok := open[row[1]]
		if !ok {
			s = Situation{Quote: quote, Ask: 100}
		}
		s.Offer = percent(offer, quote)
		reply, err := s.parse(row[4])
		if err != nil {
			return nil, fmt.Errorf("ligne %d : %w", i+1, err)
		}
		examples = append(examples, Example{s, row[0], reply})
		open[row[1]] = s.after(reply)
	}
	return examples, nil
}
```

## 3. Mettre des fournisseurs de côté

Pour savoir si le programme prédit bien, on le teste sur des fournisseurs **qu'il n'a jamais vus**. Le tester sur d'autres devis des mêmes serait trop facile : il les connaîtrait déjà.

```go
// split met un fournisseur sur cinq de côté. Il ne servira qu'à vérifier.
func split(examples []Example) (train, test []Example) {
	for _, e := range examples {
		h := fnv.New32a()
		h.Write([]byte(e.Supplier))
		if h.Sum32()%5 == 0 {
			test = append(test, e)
		} else {
			train = append(train, e)
		}
	}
	return train, test
}
```

## 4. Compter : le tableau de moyennes

Commencez par la méthode la plus simple. Dans les cas semblables, qu'a-t-on répondu ? Par exemple, à une première offre de 60 %, 27 % des vendeurs d'eBay disent oui. Si le réseau ne fait pas mieux que ce tableau, il ne sert à rien.

```go
// Predictor donne la probabilité de chaque réponse.
type Predictor func(Situation) []float64

// kind regroupe les situations qui se ressemblent : même offre, même numéro d'essai.
type kind struct{ offer, round int }

func (s Situation) kind() kind { return kind{s.Offer, min(s.Round, maxOffers-1)} }

// legal écarte les réponses absurdes : demander moins que l'offre, ou autant qu'avant.
func (s Situation) legal() []bool {
	ok := make([]bool, replies)
	ok[yes], ok[no], ok[over] = true, true, true
	for r := counter; r < replies; r++ {
		ok[r] = asked(r) > s.Offer && asked(r) < s.Ask
	}
	return ok
}

// newTable prédit en comptant les cas semblables.
func newTable(examples []Example) Predictor {
	all := make([]float64, replies)
	cases := map[kind][]float64{}
	for _, e := range examples {
		k := e.kind()
		if cases[k] == nil {
			cases[k] = make([]float64, replies)
		}
		cases[k][e.Reply]++
		all[e.Reply]++
	}
	return func(s Situation) []float64 {
		p, legal := make([]float64, replies), s.legal()
		var total float64
		for r := range p {
			if !legal[r] {
				continue
			}
			// Peu de cas ? La moyenne de tous les exemples complète, et compte pour 10.
			p[r] = 10 * (all[r] + 1) / float64(len(examples)+replies)
			if c := cases[s.kind()]; c != nil {
				p[r] += c[r]
			}
			total += p[r]
		}
		for r := range p {
			p[r] /= total
		}
		return p
	}
}

// surprise note un Predictor : 0 pour un devin, plus grand quand il se trompe.
func surprise(examples []Example, predict Predictor) float64 {
	var sum float64
	for _, e := range examples {
		sum -= math.Log(max(predict(e.Situation)[e.Reply], 1e-9))
	}
	return sum / float64(len(examples))
}
```

## 5. Entraîner le réseau

Le tableau traite chaque sorte de cas à part. Un réseau relie les cas voisins : ce qu'il apprend à 60 % l'aide à 65 %. Le package [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural) en fournit un.

`features` traduit la situation en nombres. **C'est la fonction à enrichir** avec ce que vous savez : le délai demandé, la fin de trimestre, l'ancienneté du fournisseur.

```go
// features décrit la situation au réseau, avec des nombres entre 0 et 1 environ.
func (s Situation) features() []float32 {
	f := make([]float32, 5+maxOffers)
	f[0] = float32(s.Offer) / 100
	f[1] = float32(s.Ask) / 100
	f[2] = float32(s.Last) / 100
	f[3] = float32(s.Ask-s.Offer) / 100
	f[4] = float32(math.Log10(s.Quote)) / 6 // 1 pour un devis d'un million
	f[5+min(s.Round, maxOffers-1)] = 1      // première offre, deuxième, etc.
	return f
}

// learn entraîne un réseau à répondre comme les fournisseurs.
func learn(examples []Example, rng *rand.Rand) (Predictor, error) {
	const epochs, size = 20, 32 // passages sur l'historique, exemples appris ensemble
	inputs := len(Situation{Quote: 1}.features())
	network, err := neural.New(inputs, []int{32}, replies, 1, rng)
	if err != nil {
		return nil, err
	}
	for epoch := range epochs {
		order := rng.Perm(len(examples))
		rate := 0.1 * (1 - float64(epoch)/epochs) // des pas de plus en plus petits
		for len(order) > 0 {
			n := min(size, len(order))
			batch := make([]neural.Sample, n)
			for i, index := range order[:n] {
				e := examples[index]
				policy := make([]float64, replies)
				policy[e.Reply] = 1 // la réponse à imiter
				batch[i] = neural.Sample{
					Features: e.features(), Legal: e.legal(), Policy: policy,
					Values: []float64{0}, // la seconde sortie du réseau ne sert pas ici
				}
			}
			if _, err := network.Train(batch, rate, 1e-4); err != nil {
				return nil, err
			}
			order = order[n:]
		}
	}
	return func(s Situation) []float64 {
		p, _ := network.Predict(s.features(), s.legal())
		return p
	}, nil
}
```

Dans AlphaZero, la [policy](../reference/glossaire.md#policy) dit quel coup jouer. Ici, elle dit comment le fournisseur va répondre : c'est la même sortie du réseau, avec un autre sens.

## 6. Décrire la négociation à la recherche

L'acheteur décide, puis le fournisseur répond **au hasard**, avec les probabilités prédites. C'est un [`decision.ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState), expliqué dans [Modéliser le hasard](modeliser-le-hasard.md).

```go
const Buyer decision.ActorID = 1

// Rules est ce qui ne change pas pendant la négociation.
type Rules struct {
	Predict Predictor
	Seen    map[kind]int // cas connus de chaque sorte
	Else    int          // ce que coûterait l'autre solution, en % du devis
}

// Purchase est une négociation en cours.
type Purchase struct {
	*Rules
	now     Situation
	last    decision.ActorID // qui vient d'agir
	waiting bool             // le fournisseur doit répondre
	done    bool
	paid    int // prix payé, en % du devis, 0 sans accord
	history string
}

func (p *Purchase) CurrentActor() decision.ActorID {
	if p.waiting {
		return decision.Nature
	}
	return Buyer
}

func (p *Purchase) PreviousActor() decision.ActorID { return p.last }

func (p *Purchase) Evaluate() decision.ActorID {
	if p.done {
		return decision.Stalemate // pas de gagnant : c'est Gain qui note la fin
	}
	return decision.Undecided
}

func (p *Purchase) ID() string { return p.history }

// PossibleMoves : l'acheteur propose plus qu'avant, accepte le prix demandé, ou s'en va.
// Puis le fournisseur répond.
func (p *Purchase) PossibleMoves() []decision.State {
	if p.done {
		return nil
	}
	var moves []decision.State
	if p.waiting {
		for reply, chance := range p.Predict(p.now) {
			if chance > 0 {
				moves = append(moves, p.answered(reply))
			}
		}
		return moves
	}
	for offer := p.now.Last + 5; offer < p.now.Ask && p.now.Round < maxOffers; offer += 5 {
		next := *p
		next.now.Offer, next.waiting, next.last = offer, true, Buyer
		next.history += fmt.Sprintf(" %d", offer)
		if p.Seen[next.now.kind()] >= enough { // seulement ce que l'historique connaît
			moves = append(moves, &next)
		}
	}
	accept, leave := *p, *p
	accept.done, accept.last, accept.history = true, Buyer, p.history+" accepter"
	accept.paid = p.now.Ask
	leave.done, leave.last, leave.history = true, Buyer, p.history+" partir"
	return append(moves, &accept, &leave)
}

// answered retourne la négociation après une réponse du fournisseur.
func (p *Purchase) answered(reply int) *Purchase {
	next := *p
	next.waiting, next.last = false, decision.Nature
	next.history += fmt.Sprintf("/%d", reply)
	switch reply {
	case yes:
		next.done, next.paid = true, p.now.Offer
	case over:
		next.done = true
	default:
		next.now = p.now.after(reply)
	}
	return &next
}

// Probabilities suit l'ordre de PossibleMoves.
func (p *Purchase) Probabilities() []float64 {
	if !p.waiting {
		return nil
	}
	var chances []float64
	for _, chance := range p.Predict(p.now) {
		if chance > 0 {
			chances = append(chances, chance)
		}
	}
	return chances
}
```

**La ligne `p.Seen[...] >= enough` est la plus importante.** Elle interdit les offres que presque personne n'a tentées. Sans elle, la recherche trouve surtout les erreurs du réseau : sur eBay, elle conseillait d'offrir 5 %, puis 65 % ([l'histoire complète](../explanation/vendeur-appris.md#le-piège--un-acheteur-qui-exploite-les-erreurs-du-réseau)).

## 7. Demander conseil

Que vaut un accord ? Ce qu'il fait gagner **par rapport à votre autre solution**, votre [BATNA](../reference/glossaire.md#batna). Par exemple, si un concurrent vous coûterait 95 % du devis, un accord à 80 % vaut 15 points, et un accord à 100 % est une perte.

```go
// Gain note la fin : ce que l'on économise par rapport à l'autre solution.
type Gain struct{ selfplay.Uniform }

func (Gain) EvaluateTerminal(s decision.State) map[decision.ActorID]float64 {
	p := s.(*Purchase)
	if p.paid == 0 {
		return nil // pas d'accord : on prend l'autre solution, gain 0
	}
	return map[decision.ActorID]float64{Buyer: float64(p.Else-p.paid) / 100}
}

// advise cherche la meilleure décision.
func advise(p *Purchase) *Purchase {
	search := mcts.NewAlphaMCTS(Gain{}, 4, mcts.WithBestMoveBackup())
	return search.RunMCTS(p, 100_000).(*Purchase)
}

func main() {
	path := flag.String("historique", "historique.csv", "négociations passées")
	quote := flag.Float64("devis", 10000, "montant du devis, en euros")
	other := flag.Int("sinon", 95, "ce que coûterait l'autre solution, en % du devis")
	offer := flag.Int("offre", 0, "donne seulement les chances de cette première offre, en % du devis")
	flag.Parse()

	examples, err := read(*path)
	if err != nil {
		log.Fatal(err)
	}
	train, test := split(examples)
	if len(train) == 0 || len(test) == 0 {
		log.Fatal("il faut des exemples d'au moins une dizaine de fournisseurs")
	}
	table := newTable(train)
	network, err := learn(train, rand.New(rand.NewSource(1)))
	if err != nil {
		log.Fatal(err)
	}
	a, b := surprise(test, table), surprise(test, network)
	fmt.Printf("%d réponses apprises, %d pour vérifier\n", len(train), len(test))
	fmt.Printf("surprise : %.2f pour le tableau, %.2f pour le réseau\n", a, b)

	rules := &Rules{Predict: network, Seen: map[kind]int{}, Else: *other}
	if a < b {
		rules.Predict = table // le plus simple gagne
	}
	for _, e := range train {
		rules.Seen[e.kind()]++
	}
	p := &Purchase{Rules: rules, last: Buyer, now: Situation{Quote: *quote, Ask: 100}}
	if *offer > 0 {
		p.now.Offer = *offer
		fmt.Printf("%d %% du devis : %.0f %% de chances d'un oui\n", *offer, 100*p.Predict(p.now)[yes])
		return
	}
	for !p.done {
		p = advise(p)
		switch {
		case p.waiting:
			fmt.Printf("→ Proposez %.0f € (%.0f %% de chances d'un oui). Sa réponse : ",
				*quote*float64(p.now.Offer)/100, 100*p.Predict(p.now)[yes])
			p = p.answered(listen(p.now))
		case p.paid > 0:
			fmt.Printf("→ Acceptez %.0f €.\n", *quote*float64(p.paid)/100)
		default:
			fmt.Println("→ Arrêtez là : l'autre solution vaut mieux.")
		}
	}
}

// listen lit la réponse du fournisseur au clavier.
func listen(s Situation) int {
	for {
		var word string
		if _, err := fmt.Scan(&word); err != nil {
			log.Fatal("plus de réponse")
		}
		reply, err := s.parse(word)
		if err == nil {
			return reply
		}
		fmt.Printf("%v. Tapez oui, non, fin, ou un prix : ", err)
	}
}
```

Le deuxième argument de [`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS) est la curiosité de la recherche, [`cpuct`](../reference/glossaire.md#cpuct). Elle est plus haute que d'habitude, 4 au lieu de 1,5. Une bonne offre paraît d'abord mauvaise, tant que la recherche n'a pas trouvé quoi faire après un refus : il faut donc insister. Avec 1, le conseil faisait perdre jusqu'à 5 points de gain. Avec 4, il était égal à la meilleure solution, calculée exactement, dans les 20 cas testés.

## 8. Essayer sans données

Pour voir le programme marcher avant de préparer votre fichier, fabriquez un historique **inventé**. Mettez ceci dans `exemple/main.go` :

```go
// Commande exemple : fabrique un historique inventé de 5 000 devis.
package main

import (
	"fmt"
	"log"
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/samples/haggling"
)

func main() {
	rng := rand.New(rand.NewSource(1))
	fmt.Println("fournisseur,devis,montant,offre,reponse")
	quotes := 0
	for supplier, habits := range haggling.Population(200, rng) { // 200 fournisseurs
		params := haggling.DefaultParams()
		params.MaxOffers, params.Habits = 3, habits
		start, err := haggling.New(params)
		if err != nil {
			log.Fatal(err)
		}
		for range 25 {
			quotes++
			amount := float64(1+rng.Intn(200)) * 100
			state, seller := start, haggling.NewSeller(start, rng)
			for state.Evaluate() == decision.Undecided {
				moves := state.PossibleMoves()
				next := moves[rng.Intn(len(moves))].(*haggling.Haggling)
				if next.CurrentActor() != decision.Nature {
					break // l'acheteur accepte le prix demandé, ou s'en va
				}
				state = seller.Answer(next)
				reply := fmt.Sprintf("%.0f", amount*state.Ask())
				if state.Bought() {
					reply = "oui"
				} else if state.Evaluate() != decision.Undecided {
					reply = "fin"
				}
				offer, _ := next.Offer()
				fmt.Printf("F%03d,D%04d,%.0f,%.0f,%s\n", supplier, quotes, amount, amount*offer, reply)
			}
		}
	}
}
```

```bash
go run ./exemple > historique.csv
go run . -devis 10000 -sinon 95
```

Vous tapez les réponses, ici `8500`, `7000`, puis `oui` :

```
5966 réponses apprises, 1521 pour vérifier
surprise : 1.62 pour le tableau, 1.53 pour le réseau
→ Proposez 5000 € (0 % de chances d'un oui). Sa réponse : 8500
→ Proposez 5500 € (2 % de chances d'un oui). Sa réponse : 7000
→ Proposez 6000 € (71 % de chances d'un oui). Sa réponse : oui
```

**Pourquoi proposer 5 000 € avec 0 % de chances ?** Pour faire baisser le prix demandé avant l'offre qui compte, la troisième. Ces fournisseurs inventés baissent leur prix à chaque tour, et davantage après une première offre basse : c'est l'[ancrage](../reference/glossaire.md#ancrage). Sur eBay, cet effet n'apparaît pas à objet égal. Chez vous, c'est votre historique qui le dira.

La [surprise](../reference/glossaire.md#surprise) note les erreurs de prédiction. Celle du réseau est plus petite : c'est donc lui qui joue le fournisseur pendant la recherche. Les nombres peuvent varier un peu d'un ordinateur à l'autre.

Pour connaître seulement les chances d'une première offre, ajoutez `-offre` :

```bash
go run . -devis 10000 -offre 80
```

```
80 % du devis : 21 % de chances d'un oui
```

C'est cohérent avec le fichier : 21,7 % des premières offres à 80 % y ont été acceptées.

Les fournisseurs viennent du [vendeur simulé](../explanation/vendeur-inconnu.md) du projet. Ils servent à vérifier que tout marche, pas à apprendre à négocier.

## 9. Vérifier avant de s'y fier

**Le programme est trop optimiste.** Il choisit l'offre dont il attend le plus, donc souvent celle où il se trompe en votre faveur. On l'a mesuré avec 6 000 réponses inventées, face à 4 000 fournisseurs jamais vus, quand l'autre solution coûte 95 % du devis :

| Stratégie | Gain moyen, en points du devis |
|---|---|
| Une règle simple : 50, puis 65, puis 80 % | 14,2 |
| Le programme, d'après lui-même | 18,4 à 20,3 |
| **Le programme, face à eux** | **17,4 à 17,6** |
| Le meilleur plan fixe, trouvé après coup | 17,7 |

Il apprend donc bien, mais ne croyez pas le gain qu'il annonce. Et ce monde inventé lui est favorable. **Sur les vraies données d'eBay, rien ne montre que son conseil de première offre batte une règle simple.**

La seule preuve qui compte est un essai chez vous :

1. Choisissez votre règle habituelle, par exemple « 80 %, puis on coupe la poire en deux ».
2. Pour chaque nouveau devis, **tirez à pile ou face** : le programme, ou la règle. Sans tirage au sort, vous garderiez le programme pour les cas faciles, et la comparaison ne vaudrait rien.
3. Notez tout dans `historique.csv`, échecs compris. Le programme apprend de ces essais.
4. Comparez le gain moyen des deux après plusieurs dizaines de devis. Un petit écart ne prouve rien : pour distinguer 3 points d'écart, il en faut des centaines.

## Adapter à votre cas

| Votre cas | À changer |
|---|---|
| Des colonnes séparées par des points-virgules | Dans `read` : `r := csv.NewReader(f)`, `r.Comma = ';'`, puis `r.ReadAll()` |
| Plus de trois offres par devis | `maxOffers`. Mettez le maximum de votre historique : la dernière offre est particulière, car le fournisseur y donne souvent son meilleur prix. Mélangée aux autres, elle trompe le programme |
| Il ne conseille aucune offre, ou toujours la même | `enough` est trop haut pour votre historique. À 50, une part observée se trompe souvent de 7 points : ne descendez pas beaucoup plus bas |
| D'autres informations sur le devis | Ajoutez-les à `Situation`, à `read` et à `features` |
| Un gros historique, long à apprendre | [Enregistrez le réseau](enregistrer-un-reseau.md) |
| C'est vous qui vendez | Le programme est écrit pour l'acheteur. Il faut l'inverser : des offres qui baissent, et un gain qui est le prix moins votre coût |

## Ce que cette méthode ne sait pas

- **Une corrélation n'est pas une [cause](../reference/glossaire.md#corrélation-et-cause).** Vous avez peut-être offert peu quand le devis était gonflé. Le programme croit alors que les offres basses marchent toujours. Le tirage au sort de l'étape 9 corrige cela peu à peu.
- **Un seul enjeu, le prix.** Le délai, la garantie et le volume se négocient aussi.
- **La relation.** Le programme ne voit pas qu'un fournisseur pressé à chaque devis finira par gonfler les suivants.

## En savoir plus

- [Un réseau qui répond comme un vrai vendeur](../explanation/vendeur-appris.md) : la même méthode sur 33 millions de réponses
- [`exp/realseller`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller) : son code, avec les contrôles et l'enregistrement du réseau
- [Deviner les habitudes d'un vendeur](../explanation/habitudes-vendeur.md) : quand on a peu d'exemples d'un même fournisseur
