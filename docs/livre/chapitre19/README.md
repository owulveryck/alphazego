# Chapitre 19. Le programme apprend à négocier

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** entraîner un réseau par auto-jeu, non sur une négociation, mais sur toute une famille : la patience, la solution de repli et le nombre d'offres changent à chaque partie. Deux choses changent par rapport au morpion. Le réseau prédit un gain pour chaque personne, et la recherche juge une situation sur son meilleur coup plutôt que sur la moyenne de ses essais.

**À la fin du chapitre, vous aurez** un programme qui négocie sans avoir jamais vu une solution. Dans 300 négociations nouvelles, sa première offre est parfaite 75 à 76 fois sur 100, contre 46 sans réseau.

**Vers le chapitre 20.** Ici, chacun connaît la patience et la solution de repli de l'autre. Le vendeur du vélo, lui, ne vous dira pas son prix minimum. Et il n'est pas parfait : il a des habitudes, et il peut se vexer.

## En attendant

Ce sujet est déjà traité dans la documentation du projet, sous une autre forme :

- [Un réseau qui apprend à négocier](../../explanation/negociation.md#un-réseau-qui-apprend-à-négocier)
- [Une valeur par acteur](../../explanation/reseau-et-gradients.md#une-valeur-par-acteur)
