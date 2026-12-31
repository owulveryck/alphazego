# Chapitre 11. Partager 1 000 €

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** décrire une première négociation : A propose un partage, B accepte, ou refuse et propose à son tour. Sans accord, chacun se rabat sur son autre option, sa [BATNA](../../reference/glossaire.md#batna). Par exemple, un autre client qui rapporterait 150 €. L'abstraction tient, même quand la même personne refuse puis propose.

**À la fin du chapitre, vous aurez** un problème bien décrit et un échec net. Le moteur a 10 000 essais pour choisir entre onze partages, et il essaie chacun 909 ou 910 fois : il n'a aucune préférence. Pour lui, gagner 800 € ou 200 €, c'est toujours « match nul ».

**Vers le chapitre 12.** Au taquin, les essais au hasard ne trouvent rien. Ici, ils trouvent, mais le moteur ne sait pas lire le résultat. Les deux échecs ont le même remède : il faut quelqu'un pour dire ce que vaut une situation.

## En attendant

Ce sujet est déjà traité dans la documentation du projet, sous une autre forme :

- [Négocier avec MCTS](../../explanation/negociation.md#relier-la-négociation-au-moteur)
- Le package [`negotiation`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation)
