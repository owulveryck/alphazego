# Chapitre 13. Écouter l'instinct, puis vérifier

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** la formule [PUCT](../../reference/glossaire.md#puct) donne plus d'essais aux coups conseillés, puis de moins en moins à mesure qu'on les connaît. C'est la formule d'AlphaZero, et le chapitre raconte aussi le chemin qui y mène depuis AlphaGo, en 2016.

**À la fin du chapitre, vous aurez** le second mode du moteur, [`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS). Sur le partage à une seule offre, il consacre 9 759 essais sur 10 000 au partage 7/3 : il a enfin une préférence. Ce n'est pas encore la bonne, qui est 8/2, mais il en est tout près.

**Vers le chapitre 14.** Un bon avis change tout, mais qui l'écrit ? Il faudrait un expert par problème. Or la recherche joue mieux que l'avis qu'elle reçoit, puisqu'elle le vérifie. Et si elle devenait le professeur ?

## En attendant

Ce sujet est déjà traité dans la documentation du projet, sous une autre forme :

- [De MCTS à AlphaZero](../../explanation/de-mcts-a-alphazero.md)
- [AlphaGo et les réseaux de neurones](../../explanation/alphago-et-reseaux-de-neurones.md)
