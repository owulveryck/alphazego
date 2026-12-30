# Brancher un réseau de neurones

Ce guide montre comment relier un réseau de neurones à votre problème, pour qu'il guide la recherche. Il suppose que votre problème implémente déjà [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) ([comment faire](implementer-un-jeu.md)).

Le réseau reçoit des nombres et répond par des nombres. Il faut donc traduire dans les deux sens : la situation à l'entrée, les coups à la sortie.

## 1. Traduire la situation en nombres

Implémentez [`board.Tensorizable`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable) :

```go
// Features décrit la situation, du point de vue de celui qui doit jouer.
func (j *MonJeu) Features() []float32 {
	f := make([]float32, 2*N)
	for i, c := range j.plateau {
		switch decision.ActorID(c) {
		case j.CurrentActor():
			f[i] = 1 // mes pièces
		case j.PreviousActor():
			f[N+i] = 1 // celles de l'autre
		}
	}
	return f
}

// FeatureShape donne la forme de ces nombres : [plans, lignes, colonnes].
func (j *MonJeu) FeatureShape() [3]int { return [3]int{2, 1, N} }

// ActionSize est le nombre total de coups différents, permis ou non.
func (j *MonJeu) ActionSize() int { return N }
```

Trois règles :

- **Du point de vue de celui qui joue.** « Mes pièces » et « ses pièces », plutôt que « X » et « O » : le réseau apprend une seule fois ce qui sert aux deux.
- **Entre 0 et 1, ou entre -1 et 1.** Un prix de 1 000 à côté d'une case qui vaut 1 écraserait tout le reste. Divisez par le maximum.
- **Toujours la même longueur**, quelle que soit la situation.

## 2. Numéroter les coups

Le réseau a une sortie par coup. [`board.ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder) dit laquelle correspond à chaque suite :

```go
// LastAction retourne le coup qui a mené ici, de 0 à ActionSize()-1.
func (j *MonJeu) LastAction() int { return j.lastAction }
```

Un même coup doit garder le même numéro dans toutes les situations. Les coups interdits sont écartés automatiquement : leur probabilité est nulle.

## 3. Créer le réseau

```go
rng := rand.New(rand.NewSource(1))
network, err := neural.New(len(start.Features()), []int{64}, start.ActionSize(), 1, rng)
if err != nil {
	log.Fatal(err)
}
net := selfplay.NewNet(network)
```

Une couche de 64 neurones suffit pour le morpion. Pour un problème plus riche, essayez `[]int{64, 64}`.

La **valeur** est ce que le réseau pense de la situation, de -1 (perdu) à 1 (gagné). Combien en faut-il, et avec quelle fonction ?

| Votre problème | Valeurs | Fonction |
|---|---|---|
| Un seul acteur | 1 | [`selfplay.NewNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewNet) |
| Deux acteurs qui alternent, et le gain de l'un est la perte de l'autre | 1 | `selfplay.NewNet` |
| Tout autre cas, comme une négociation | Une par acteur | [`selfplay.NewActorNet(network, A, B)`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewActorNet) |

## 4. L'utiliser dans la recherche

```go
m := mcts.NewAlphaMCTS(net, 1.5)
best := m.RunMCTS(start, 200)
```

Le nombre 1.5 est [`cpuct`](../reference/glossaire.md#cpuct), la curiosité de la recherche. C'est la valeur habituelle.

Le programme marche dès maintenant, mais il joue mal : les poids sont tirés au hasard. Il reste à [l'entraîner](entrainer-un-reseau.md).

## 5. Vérifier

```go
func TestNetwork(t *testing.T) {
	policy, values := net.Evaluate(start)
	if len(policy) != len(start.PossibleMoves()) {
		t.Errorf("%d probabilités pour %d coups", len(policy), len(start.PossibleMoves()))
	}
	if _, ok := values[start.CurrentActor()]; !ok {
		t.Error("il manque la valeur de celui qui joue")
	}
	seen := map[int]bool{}
	for _, next := range start.PossibleMoves() {
		action := next.(board.ActionRecorder).LastAction()
		if action < 0 || action >= start.ActionSize() || seen[action] {
			t.Errorf("numéro de coup %d impossible, ou en double", action)
		}
		seen[action] = true
	}
}
```

## Utiliser un réseau fait ailleurs

Le package [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural) est petit et sans convolution. Pour un réseau entraîné avec un autre outil, écrivez votre propre [`mcts.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) : [Implémenter un Evaluator](implementer-evaluator.md#un-réseau-venu-dailleurs).

## En savoir plus

- [De MCTS à AlphaZero](../explanation/de-mcts-a-alphazero.md) : ce que le réseau change dans la recherche
- [Un réseau et ses gradients](../explanation/reseau-et-gradients.md) : ce qui se passe à l'intérieur
- [Référence des interfaces](../reference/interfaces-evaluator.md)
