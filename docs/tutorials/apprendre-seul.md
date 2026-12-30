# Tutoriel : un réseau apprend le morpion seul

Dans ce tutoriel, un réseau de neurones part de zéro. Personne ne lui montre de bonne partie : il joue contre lui-même. Au départ, il perd 740 parties sur 1 000 contre un joueur qui joue au hasard. Une dizaine de secondes plus tard, il n'en perd plus aucune.

C'est la méthode d'AlphaZero, sur un jeu assez petit pour un ordinateur portable.

## Prérequis

Go 1.26 ou plus, et un dossier vide :

```bash
mkdir apprendre && cd apprendre
go mod init apprendre
go get github.com/owulveryck/alphazego
```

Tout le code va dans un seul fichier, `main.go`. À chaque étape, il y a du code à ajouter : les fonctions au-dessus de `main`, le reste à la fin de `main`. La commande `goimports -w main.go` ajoute les imports qui manquent.

## Étape 1 : un réseau qui ne sait rien

X vient de prendre un coin. O doit répondre au centre : partout ailleurs, X peut forcer la victoire. Demandons au réseau ce qu'il en pense.

```go
package main

import (
	"fmt"
	"log"
	"math/rand"

	"github.com/owulveryck/alphazego/decision"
	"github.com/owulveryck/alphazego/decision/board"
	"github.com/owulveryck/alphazego/decision/board/samples/tictactoe"
	"github.com/owulveryck/alphazego/mcts"
	"github.com/owulveryck/alphazego/neural"
	"github.com/owulveryck/alphazego/selfplay"
)

// show affiche la chance que l'évaluateur donne à chaque case.
func show(eval mcts.Evaluator, state decision.State) {
	policy, _ := eval.Evaluate(state)
	var cells [9]string
	for i := range cells {
		cells[i] = "  X "
	}
	for i, next := range state.PossibleMoves() {
		cells[next.(board.ActionRecorder).LastAction()] = fmt.Sprintf("%2.0f %%", 100*policy[i])
	}
	for row := 0; row < 9; row += 3 {
		fmt.Println(cells[row], cells[row+1], cells[row+2])
	}
	fmt.Println()
}

func main() {
	rng := rand.New(rand.NewSource(1))

	// 27 entrées, 64 neurones, 9 coups possibles, 1 valeur
	network, err := neural.New(27, []int{64}, 9, 1, rng)
	if err != nil {
		log.Fatal(err)
	}
	net := selfplay.NewNet(network)

	corner := tictactoe.NewTicTacToe()
	if err := corner.Play(0); err != nil { // X prend un coin
		log.Fatal(err)
	}
	show(net, corner)
}
```

```bash
go run .
```

```
  X  16 % 10 %
11 % 11 % 15 %
11 % 15 % 11 %
```

(Vos nombres peuvent différer un peu selon l'ordinateur.)

Le centre a 11 % de chances, ni plus ni moins que les autres cases. C'est normal : les poids du réseau ont été tirés au hasard.

## Étape 2 : mesurer son niveau

Pour savoir si le réseau progresse, il faut un adversaire qui ne change pas. Prenons le plus simple : un joueur qui joue au hasard. Le réseau joue O, donc en second.

Ajoutez au-dessus de `main` :

```go
// player choisit un coup.
type player func(decision.State) decision.State

// atRandom joue n'importe quel coup permis.
func atRandom(rng *rand.Rand) player {
	return func(s decision.State) decision.State {
		moves := s.PossibleMoves()
		return moves[rng.Intn(len(moves))]
	}
}

// instinct joue le coup préféré du réseau, sans réfléchir.
func instinct(eval mcts.Evaluator) player {
	return func(s decision.State) decision.State {
		policy, _ := eval.Evaluate(s)
		best := 0
		for i := range policy {
			if policy[i] > policy[best] {
				best = i
			}
		}
		return s.PossibleMoves()[best]
	}
}

// losses compte les défaites de O sur 1 000 parties.
func losses(x, o player) int {
	lost := 0
	for range 1000 {
		var s decision.State = tictactoe.NewTicTacToe()
		for s.Evaluate() == decision.Undecided {
			if s.CurrentActor() == tictactoe.Cross {
				s = x(s)
			} else {
				s = o(s)
			}
		}
		if s.Evaluate() == tictactoe.Cross {
			lost++
		}
	}
	return lost
}
```

Et à la fin de `main` :

```go
opponent := atRandom(rand.New(rand.NewSource(2)))
fmt.Println("défaites :", losses(opponent, instinct(net)))
```

```
défaites : 740
```

740 défaites sur 1 000, contre un adversaire qui ne réfléchit pas.

## Étape 3 : le faire jouer contre lui-même

À la fin de `main` :

```go
learner, err := selfplay.NewMemory(net, selfplay.DefaultMemoryConfig(), rng)
if err != nil {
	log.Fatal(err)
}
trainer, err := selfplay.NewTrainer(learner, selfplay.DefaultConfig(), rng)
if err != nil {
	log.Fatal(err)
}
openings := selfplay.RandomOpenings(tictactoe.NewTicTacToe(), 7)
for played := 500; played <= 2000; played += 500 {
	if err := trainer.TrainFrom(openings, 500); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("après %4d parties, défaites : %d\n", played, losses(opponent, instinct(net)))
}
```

```
après  500 parties, défaites : 20
après 1000 parties, défaites : 4
après 1500 parties, défaites : 0
après 2000 parties, défaites : 0
```

C'est l'**auto-jeu**. Trois objets font le travail :

- **[`Trainer`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer)** joue les parties. Avant chaque coup, il explore 200 suites possibles, guidé par le réseau. La recherche joue mieux que le réseau seul : elle lui sert donc de professeur.
- **[`Memory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Memory)** garde les 5 000 dernières situations. Le réseau révise des parties variées, pas seulement la dernière.
- **[`RandomOpenings`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#RandomOpenings)** commence chaque partie par quelques coups au hasard, de 0 à 7. Le réseau découvre ainsi des situations que de bons joueurs évitent.

## Étape 4 : regarder ce qu'il a compris

À la fin de `main` :

```go
show(net, corner)
```

```
  X   1 %  2 %
 3 % 87 %  1 %
 2 %  1 %  2 %
```

Le réseau joue maintenant au centre, avec 87 % de confiance. Personne ne lui a dit que c'était la bonne réponse.

## Étape 5 : le laisser réfléchir

Le réseau donne un instinct. La recherche peut s'en servir pour explorer quelques suites avant de jouer. À la fin de `main` :

```go
search := mcts.NewAlphaMCTS(net, 1.5).Search(corner, 30)
for i, next := range search.Moves {
	fmt.Printf("case %d : %2.0f essais\n", next.(board.ActionRecorder).LastAction(), search.Visits[i])
}
```

```
case 1 :  0 essais
case 2 :  0 essais
case 3 :  1 essais
case 4 : 28 essais
case 5 :  0 essais
case 6 :  0 essais
case 7 :  0 essais
case 8 :  0 essais
```

Le nombre 1.5 s'appelle [`cpuct`](../reference/glossaire.md#cpuct) : c'est la curiosité de la recherche. Plus il est grand, plus elle essaie des coups que l'on connaît mal.

Sur 30 essais, 28 vont au centre, la case 4. La recherche ne perd presque pas de temps ailleurs : c'est tout l'intérêt de l'instinct.

## Ce que vous avez construit

- Un réseau qui propose un coup
- Une recherche qui vérifie et corrige cette proposition
- Une boucle où la recherche enseigne au réseau, partie après partie

Ce programme ne contient aucune stratégie de morpion : seulement les règles, dans [`tictactoe`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/tictactoe).

## Pour continuer

- [Les mots du projet](../reference/glossaire.md) : policy, prior, gradient, chacun avec un exemple
- [Entraîner un réseau sur votre problème](../how-to/entrainer-un-reseau.md)
- [Enregistrer un réseau et le relire](../how-to/enregistrer-un-reseau.md), pour ne pas tout réapprendre à chaque fois
- [L'auto-jeu](../explanation/auto-jeu.md) : pourquoi cela marche, et ce qui se passe sans la mémoire ou sans les départs variés
