# Modéliser le hasard

Un dé, une panne, la réponse d'une personne dont on ne connaît que les habitudes : dans ces moments-là, aucun acteur ne décide. Ce guide montre comment le dire à la recherche. Pour un exemple complet, suivez [le tutoriel sur les prix](../tutorials/quel-prix-proposer.md).

## Faut-il du hasard, ou un adversaire ?

La question à se poser : **l'autre cherche-t-il à me faire perdre ?**

| L'autre | Comment le représenter |
|---|---|
| Réfléchit, et choisit ce qui l'arrange | Un acteur de plus. La recherche suppose qu'il joue au mieux |
| A des habitudes que l'on peut chiffrer | Le hasard, avec des probabilités |
| Est un dé, la météo, une panne | Le hasard, avec des probabilités |

Un vendeur traité comme un adversaire parfait saurait tout de vous et ne se tromperait jamais. Un vrai vendeur a plutôt des habitudes.

## 1. Séparer la décision et le hasard

Il faut deux sortes de situations : celles où quelqu'un décide, et celles où l'on attend le sort. Exemple : lancer un dé une dernière fois, ou s'arrêter là. Un 1 fait tout perdre.

```go
const Player decision.ActorID = 1

type phase int

const (
	choosing phase = iota // le joueur décide
	rolling               // le dé est en l'air
	stopped               // le joueur s'est arrêté
	rolled                // le dé est tombé
)

type Dice struct {
	points int
	phase  phase
}

func (d *Dice) CurrentActor() decision.ActorID {
	if d.phase == rolling {
		return decision.Nature // personne ne décide
	}
	return Player
}

func (d *Dice) PreviousActor() decision.ActorID {
	if d.phase == rolled {
		return decision.Nature // c'est le dé qui a mené ici
	}
	return Player
}
```

[`Evaluate`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate) et [`ID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.ID) s'écrivent comme pour tout autre problème.

## 2. Donner les suites et leurs probabilités

[`Probabilities`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState.Probabilities) suit **le même ordre** que [`PossibleMoves`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves), et sa somme vaut 1. Elle retourne `nil` quand un acteur décide.

```go
func (d *Dice) PossibleMoves() []decision.State {
	switch d.phase {
	case choosing:
		return []decision.State{
			&Dice{points: d.points, phase: stopped},
			&Dice{points: d.points, phase: rolling},
		}
	case rolling:
		return []decision.State{
			&Dice{points: 0, phase: rolled},            // un 1
			&Dice{points: d.points + 4, phase: rolled}, // de 2 à 6 : 4 en moyenne
		}
	}
	return nil // c'est fini
}

func (d *Dice) Probabilities() []float64 {
	if d.phase != rolling {
		return nil
	}
	return []float64{1.0 / 6, 5.0 / 6}
}
```

Les cinq bonnes faces sont regroupées en une seule suite. C'est permis tant que cela ne change pas la décision, et la recherche y gagne beaucoup de temps.

`Dice` est maintenant un [`decision.ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState). Il n'y a rien à activer : la recherche et l'auto-jeu le détectent.

## 3. Vérifier

```go
func TestProbabilities(t *testing.T) {
	s := &Dice{points: 10, phase: rolling}
	p := decision.Chances(s)
	if len(p) != len(s.PossibleMoves()) {
		t.Fatalf("%d probabilités pour %d suites", len(p), len(s.PossibleMoves()))
	}
	sum := 0.0
	for _, x := range p {
		sum += x
	}
	if math.Abs(sum-1) > 1e-9 {
		t.Errorf("la somme vaut %v", sum)
	}
}
```

Après une recherche, [`m.ExpandErrors()`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#MCTS.ExpandErrors) doit valoir 0. Sinon, une liste de probabilités n'a pas la bonne longueur.

## Erreurs courantes

| Erreur | Conséquence |
|---|---|
| Oublier [`Nature`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Nature) comme [`CurrentActor`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.CurrentActor) | La recherche croit que quelqu'un choisit |
| Tirer au sort dans [`PossibleMoves`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves) | Les suites changent d'un appel à l'autre, et les résultats n'ont plus de sens |
| Trop de suites peu probables | Les essais se dispersent : regroupez ce qui mène à la même décision |
| Croire que les probabilités sont vraies | La recherche trouve le meilleur choix **pour ces probabilités**. Si elles sont fausses, le conseil l'est aussi ([mesure](../explanation/vendeur-inconnu.md)) |

## En savoir plus

- [Référence de `ChanceState`](../reference/interfaces-evaluator.md#interface-chancestate) : ce que fait la recherche à chaque étape
- [Acheter à un vendeur dont on ignore le secret](../explanation/vendeur-inconnu.md) : le hasard dans MCTS
