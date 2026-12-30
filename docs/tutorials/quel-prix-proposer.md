# Tutoriel : quel prix proposer ?

Un objet est affiché 100 €. Vous avez droit à trois offres. Laquelle faire en premier ?

Dans ce tutoriel, vous construisez un programme qui répond à cette question. Il n'y a pas d'adversaire qui réfléchit, comme au morpion, mais un vendeur dont on connaît seulement les habitudes. Ses réponses sont donc **tirées au sort**.

Les habitudes viennent de vraies négociations : ce sont les parts de vendeurs d'eBay qui acceptent tout de suite une première offre, [mesurées sur 28 millions de négociations](../explanation/vraies-negociations.md).

## Prérequis

Avoir suivi [Le morpion pas à pas](morpion-pas-a-pas.md), ou connaître l'interface [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State). Dans un dossier vide :

```bash
mkdir prix && cd prix
go mod init prix
go get github.com/owulveryck/alphazego
```

Tout le code va dans `main.go`. La commande `goimports -w main.go` ajoute les imports qui manquent.

## Étape 1 : décrire la négociation

L'acheteur propose, le vendeur accepte ou refuse. Après un refus, l'acheteur propose plus, s'il lui reste des offres.

```go
package main

import (
	"fmt"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/selfplay"
)

const Buyer decision.ActorID = 1

// Les offres possibles, en pourcentage du prix affiché, et la part des vendeurs
// qui acceptent chacune.
var (
	offers = []int{50, 55, 60, 65, 70, 75, 80, 85, 90}
	accept = []float64{0.20, 0.20, 0.27, 0.33, 0.36, 0.44, 0.50, 0.54, 0.58}
)

// Deal est une négociation en cours.
type Deal struct {
	left     int    // offres encore permises
	last     int    // position de la dernière offre dans offers, -1 au départ
	waiting  bool   // le vendeur doit répondre
	accepted bool   // il a dit oui
	history  string // tout ce qui s'est passé
}
```

## Étape 2 : qui décide ?

C'est la différence avec le morpion. Quand l'acheteur attend une réponse, personne ne décide : l'acteur courant est [`decision.Nature`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Nature), le hasard.

```go
func (d *Deal) CurrentActor() decision.ActorID {
	if d.waiting {
		return decision.Nature
	}
	return Buyer
}

// PreviousActor retourne celui qui a mené à cette situation.
func (d *Deal) PreviousActor() decision.ActorID {
	if d.waiting || d.last < 0 {
		return Buyer
	}
	return decision.Nature
}

// Evaluate : la négociation est finie si le vendeur accepte, ou s'il ne reste
// plus d'offre.
func (d *Deal) Evaluate() decision.ActorID {
	switch {
	case d.accepted:
		return Buyer
	case !d.waiting && d.left == 0:
		return decision.Stalemate
	}
	return decision.Undecided
}

func (d *Deal) ID() string { return d.history }
```

## Étape 3 : les suites possibles

Une offre mène à une attente. Une attente mène à un oui ou à un non. Comme au morpion, chaque suite est une nouvelle valeur : on ne modifie jamais `d`.

```go
func (d *Deal) PossibleMoves() []decision.State {
	if d.Evaluate() != decision.Undecided {
		return nil
	}
	if d.waiting {
		return []decision.State{
			&Deal{left: d.left, last: d.last, accepted: true, history: d.history + " oui"},
			&Deal{left: d.left, last: d.last, history: d.history + " non"},
		}
	}
	var moves []decision.State
	for i := d.last + 1; i < len(offers); i++ { // toujours plus que la fois d'avant
		moves = append(moves, &Deal{
			left: d.left - 1, last: i, waiting: true,
			history: fmt.Sprintf("%s %d", d.history, offers[i]),
		})
	}
	return moves
}

// Probabilities donne les chances du oui, puis du non : le même ordre que
// PossibleMoves. Elle retourne nil quand c'est à l'acheteur de décider.
func (d *Deal) Probabilities() []float64 {
	if !d.waiting {
		return nil
	}
	return []float64{accept[d.last], 1 - accept[d.last]}
}
```

Avec [`Probabilities`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState.Probabilities), `Deal` est un [`decision.ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState). La recherche s'en aperçoit toute seule.

## Étape 4 : ce que vaut un accord

Au morpion, gagner vaut 1. Ici, payer 90 € au lieu de 100 € n'est pas aussi bien que payer 60 €. Il faut donc noter la fin : l'accord vaut ce que l'on économise, et un échec vaut 0.

```go
// Savings note la fin de la négociation. Uniform dit que toutes les offres se
// valent au départ : le programme n'a aucune idée préconçue.
type Savings struct{ selfplay.Uniform }

func (Savings) EvaluateTerminal(s decision.State) map[decision.ActorID]float64 {
	d := s.(*Deal)
	if !d.accepted {
		return nil // pas d'accord : 0
	}
	return map[decision.ActorID]float64{Buyer: 1 - float64(offers[d.last])/100}
}
```

## Étape 5 : demander conseil

Le programme cherche la meilleure offre, on suppose que le vendeur refuse, et on recommence.

```go
func main() {
	for left := 1; left <= 3; left++ {
		var s decision.State = &Deal{left: left, last: -1}
		search := mcts.NewAlphaMCTS(Savings{}, 1.5, mcts.WithBestMoveBackup())
		for s.Evaluate() == decision.Undecided {
			s = search.RunMCTS(s, 20000) // la meilleure offre
			s = s.PossibleMoves()[1]     // le vendeur la refuse
		}
		fmt.Printf("%d offre(s) :%s\n", left, s.ID())
	}
}
```

```bash
go run .
```

```
1 offre(s) : 65 non
2 offre(s) : 50 non 65 non
3 offre(s) : 50 non 60 non 65 non
```

Avec une seule offre, il conseille 65 €. Avec trois, il commence à 50 €, puis monte. **Plus on a d'essais devant soi, plus on peut commencer bas.**

Deux réglages apparaissent dans [`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS) :

- **1.5** est [`cpuct`](../reference/glossaire.md#cpuct), la curiosité de la recherche : plus il est grand, plus elle essaie des offres que l'on connaît mal.
- **[`WithBestMoveBackup`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#WithBestMoveBackup)** dit qu'une situation vaut la meilleure des offres possibles, et non leur moyenne. Par exemple, si les offres rapportent 5, 8 et 11 €, la situation vaut 11 €, puisque l'on choisira la dernière. C'est le bon choix ici, parce que les notes sont exactes.

## Étape 6 : vérifier à la main

Avec une seule offre, l'économie moyenne est la chance d'accord multipliée par ce que l'on gagne :

| Offre | Chance d'accord | Économie si accord | Économie moyenne |
|---|---|---|---|
| 50 € | 20 % | 50 € | 10,00 € |
| 60 € | 27 % | 40 € | 10,80 € |
| **65 €** | **33 %** | **35 €** | **11,55 €** |
| 70 € | 36 % | 30 € | 10,80 € |
| 80 € | 50 % | 20 € | 10,00 € |

Le programme a trouvé la bonne ligne. Avec trois offres, le même calcul donne 25,39 € pour 50, 60, puis 65 €, le meilleur des plans possibles.

## Ce que ce modèle oublie

Il suppose qu'après un refus, le vendeur réagit à l'offre suivante comme à une première offre. En réalité, un vendeur qui vient de refuser 50 € n'a plus les mêmes chances d'accepter 60 €. Il peut aussi répondre par un autre prix, ou ne plus répondre du tout.

Ce tutoriel montre comment **poser** le problème. Ses offres ne sont pas un conseil d'achat.

## Pour continuer

- [Modéliser le hasard](../how-to/modeliser-le-hasard.md) : les règles à respecter, et les erreurs courantes
- [Préparer un achat](../how-to/preparer-un-achat.md) : le programme complet, avec contre-offres et vendeur qui se vexe
- [Un réseau qui répond comme un vrai vendeur](../explanation/vendeur-appris.md) : remplacer le tableau par ce qu'un réseau a appris de 33 millions de réponses
