# Chapitre 12. Demander un avis

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** remplacer la partie au hasard par un avis. L'interface [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) en demande deux : ce que chacun peut espérer d'une situation (la [value](../../reference/glossaire.md#value)), et quels coups essayer d'abord (la [policy](../../reference/glossaire.md#policy)). Une interface voisine, [`TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator), note les fins : 800 € valent enfin plus que 200 €.

**À la fin du chapitre, vous aurez** deux évaluateurs écrits à la main : l'un compte les cases mal placées du taquin, l'autre donne les vrais gains de la négociation.

**Vers le chapitre 13.** La recherche reçoit maintenant deux avis, mais UCB1 ne sait se servir que du premier : il essaie encore chaque coup au moins une fois, même le plus absurde. Il faut une autre formule pour descendre dans l'arbre.

## En attendant

Ce sujet est déjà traité dans la documentation du projet, sous une autre forme :

- [Implémenter un Evaluator](../../how-to/implementer-evaluator.md)
