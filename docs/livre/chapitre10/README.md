# Chapitre 10. Seul face au puzzle

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** brancher le taquin sur le moteur sans y changer une ligne. Il n'y a plus d'adversaire : un seul acteur, et une limite de coups pour que les parties au hasard se terminent.

**À la fin du chapitre, vous aurez** un programme qui range les petits puzzles, et une mesure de sa limite. Voici les puzzles résolus sur 30, en 50 coups au plus et avec 2 000 essais par coup :

| Plateau | Mélangé de 15 coups | De 40 coups | De 100 coups |
|---|---|---|---|
| 3 × 2 | 30 | 30 | 30 |
| 3 × 3 | 30 | 26 | 10 |
| 5 × 5 | 26 | 3 | 0 |

**Vers le chapitre 11.** Quand la solution est loin, une partie au hasard ne la rencontre presque jamais : la recherche avance dans le noir. Gardons ce problème en tête, et faisons un second essai, plus proche du vélo : deux personnes à mettre d'accord.

## En attendant

Le code du projet est déjà là :

- Le package [`taquin`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/taquin)
