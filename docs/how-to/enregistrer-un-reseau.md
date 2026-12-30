# Enregistrer un réseau et le relire

Un entraînement peut durer des heures. Ce guide montre comment garder le résultat, le réutiliser, et reprendre l'apprentissage plus tard.

## Enregistrer

Un [`neural.Network`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network) s'enregistre en JSON :

```go
data, err := json.Marshal(network)
if err != nil {
	log.Fatal(err) // un poids n'est plus un nombre : l'apprentissage a divergé
}
if err := os.WriteFile("morpion.json", data, 0o644); err != nil {
	log.Fatal(err)
}
```

## Relire

```go
data, err := os.ReadFile("morpion.json")
if err != nil {
	log.Fatal(err)
}
network := new(neural.Network)
if err := json.Unmarshal(data, network); err != nil {
	log.Fatal(err)
}
net := selfplay.NewNet(network)
best := mcts.NewAlphaMCTS(net, 1.5).RunMCTS(state, 100)
```

Le réseau relu donne exactement les mêmes réponses. Il peut aussi **reprendre son apprentissage** : donnez-le à un [`Memory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Memory) et à un [`Trainer`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer), comme un réseau neuf. La mémoire des parties, elle, repart vide.

## Enregistrer aussi le sens des nombres

Le fichier contient les poids, pas ce que signifient les entrées. Si vous changez l'ordre ou l'échelle de [`Features`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable.Features) après l'entraînement, le réseau relu répondra n'importe quoi, **sans aucune erreur**.

Dès que le réseau doit servir longtemps, enregistrez ce sens à côté des poids :

```go
type savedModel struct {
	Inputs  []string        `json:"inputs"`  // le nom de chaque entrée, dans l'ordre
	Trained string          `json:"trained"` // sur quoi, et combien de parties
	Network *neural.Network `json:"network"`
}
```

À la lecture, comparez les noms avec ceux du programme, et refusez le fichier s'ils diffèrent. C'est ce que fait [`exp/realseller`](https://github.com/owulveryck/alphazego/blob/main/exp/realseller/model.go) pour son vendeur appris.

## Bon à savoir

- **Enregistrez pendant l'entraînement**, toutes les quelques centaines de parties. Une coupure ne fait alors pas tout perdre.
- **Une [`Table`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Table) ne s'enregistre pas.** Elle sert aux petits problèmes, qui se réapprennent vite.
- **Le fichier est petit** : environ 0,5 Mo pour le réseau vendeur, entraîné sur 33 millions de réponses.
