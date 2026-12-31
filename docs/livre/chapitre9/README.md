# Chapitre 9. Qui décide ?

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** remplacer « le joueur » par « l'acteur », un simple numéro : l'[`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID). C'est au problème, et non au moteur, de dire qui [vient d'agir](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor). Il peut y avoir un seul acteur, deux, ou davantage, et le même peut agir deux fois de suite.

**À la fin du chapitre, vous aurez** un moteur qui ne sait ni combien ils sont, ni dans quel ordre ils agissent. Il sait seulement à qui attribuer une victoire.

**Vers le chapitre 10.** Une abstraction tirée d'un seul exemple n'est qu'une promesse. Pour la tenir, il faut un problème qui ne ressemble pas au morpion.

## En attendant

Ce sujet est déjà traité dans la documentation du projet, sous une autre forme :

- [Qu'est-ce qu'un ActorID ?](../../explanation/agent.md)
