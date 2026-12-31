# Chapitre 18. Deux négociateurs parfaits

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** calculer ce que feraient deux personnes qui ne se trompent jamais. On part de la dernière offre et l'on remonte. Ce calcul démasque les bluffs : une menace que l'on n'aurait pas intérêt à tenir ne compte pas. Les économistes parlent d'[équilibre parfait en sous-jeux](../../reference/glossaire.md#équilibre-parfait-en-sous-jeux).

**À la fin du chapitre, vous aurez** un nouvel arbitre, [`Equilibrium()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation.Equilibrium), qui note les négociateurs comme le calcul complet notait les joueurs de morpion. Et vous saurez que celui qui peut attendre obtient plus.

**Vers le chapitre 19.** L'arbitre est sévère. Avec trois offres possibles, la solution est 8/2. La recherche sans réseau propose 6/4, même après 10 millions d'essais. En trichant, c'est-à-dire en lui soufflant quelles offres essayer, elle atteint 7/3 en 10 000 essais. Elle manque donc d'instinct, et nous savons maintenant en fabriquer un.

## En attendant

Ce sujet est déjà traité dans la documentation du projet, sous une autre forme :

- [Négocier avec MCTS](../../explanation/negociation.md#léquilibre-exact)
- [Le partage de Rubinstein](../../reference/formules.md#partage-de-rubinstein)
