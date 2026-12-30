# Du par cœur à la généralisation

La [table de l'auto-jeu](auto-jeu.md) retient ce qu'elle a vu, et rien d'autre. Un [réseau](reseau-et-gradients.md) devrait faire mieux : reconnaître dans une position nouvelle des motifs déjà rencontrés. L'expérience [`exp/imitation`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/imitation) le vérifie, avant de confier l'auto-jeu au réseau.

C'est la différence entre apprendre par cœur et comprendre. Par exemple, un élève qui a retenu « 7 × 8 = 56 » ne sait pas répondre à 7 × 9. Celui qui a compris la multiplication, si. On dit qu'il **généralise**.

## L'expérience

1. Une table apprend le morpion en 5 000 parties d'auto-jeu.
2. Environ 20 % des positions sont **cachées** au réseau.
3. Le réseau (64 neurones) apprend à imiter la table sur les autres positions qu'elle connaît.
4. On compare tout le monde aux **coups parfaits**, car le morpion se résout exactement.

Deux précautions rendent la mesure honnête :

- **Les symétries sont cachées ensemble.** Une position tournée ou reflétée est la même pour un humain. En montrer une et cacher l'autre reviendrait à donner la réponse.
- **Seules comptent les positions où l'on peut se tromper.** Dans 1 329 positions sur 4 520, tous les coups se valent.

## Résultats

L'expérience est refaite avec trois [graines](../reference/glossaire.md#graine) (`-seed 1`, `2` et `3`), c'est-à-dire trois hasards différents, d'où les fourchettes. Trente itérations sont trente suites de coups essayées par la recherche.


| Joueur | Coups parfaits, positions montrées | Coups parfaits, positions cachées |
|---|---|---|
| Hasard | 38 à 39 % | 40 à 42 % |
| Table | 99,5 à 99,7 % | 62 à 70 % |
| Réseau, sans recherche | 96 à 98 % | **92 à 95 %** |
| MCTS seul, 30 itérations | 89 à 90 % | 92 à 93 % |
| MCTS + réseau, 30 itérations | 99 à 100 % | **plus de 99 %** |

- **Le réseau généralise.** Il est presque aussi bon sur les positions cachées que sur les autres. La table, elle, dépasse le hasard seulement parce que l'auto-jeu lui avait montré une partie de ces positions.
- **Il a moins bonne mémoire.** Sur les positions montrées, il fait un peu moins bien que son professeur. C'est normal : la table a une page par position, le réseau doit tout faire tenir dans 2 442 nombres.
- **Réseau et recherche se complètent.** Le réseau propose, MCTS vérifie. C'est l'idée centrale d'AlphaZero.

## Le point faible : la valeur

La valeur est le résultat que le réseau annonce, de -1 (perdu) à 1 (gagné). Par exemple, annoncer 0,6 pour une position gagnée est une erreur de 0,4.

L'erreur moyenne de valeur sur les positions cachées est de 0,42 à 0,50. Répondre toujours « match nul » donnerait 0,73 à 0,83. Le réseau a donc appris quelque chose, mais il prédit le résultat bien moins sûrement que le bon coup.

La cause est le professeur, pas la taille du réseau. Si le même réseau apprend la solution exacte ([`imitation.Perfect`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/imitation#Perfect)), son erreur sur les positions cachées tombe à 0,20 à 0,23. La table a vu trop peu de parties passer par les positions rares pour bien les évaluer.

L'auto-jeu a le même défaut quand il part toujours du plateau vide : voir [Varier les départs](auto-jeu.md#varier-les-départs).

## Essayer

```bash
go run ./exp/imitation/cmd                 # environ 10 s
go run ./exp/imitation/cmd -neurons 16     # un réseau trop petit
go run ./exp/imitation/cmd -iterations 100
```

## Utiliser un réseau dans MCTS

[`selfplay.NewNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewNet) relie un réseau au moteur, pour tout état qui sait se décrire avec des nombres ([`board.Tensorizable`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable)) :

```go
network, err := neural.New(27, []int{64}, 9, 1, rng) // 27 entrées, une couche de 64 neurones, 9 actions, 1 valeur
// gérer err, puis entraîner avec des exemples de selfplay.NewSample
best := mcts.NewAlphaMCTS(selfplay.NewNet(network), 1.5).RunMCTS(state, 100)
```

Ce réseau ne donne qu'une valeur, pour celui qui doit jouer, et l'adversaire reçoit l'opposé. Cela convient au morpion, mais pas à la négociation : voir [Une valeur par acteur](reseau-et-gradients.md#une-valeur-par-acteur).
