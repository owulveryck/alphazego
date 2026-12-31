# Chapitre 20. L'autre a un secret

> **In progress.** Ce chapitre est en cours d'écriture. Voici ce qu'il contiendra.

**Dans ce chapitre, nous allons voir comment** représenter quelqu'un qui n'est pas un adversaire. Ses réponses sont tirées au sort selon ses habitudes, grâce à [`ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState), et la recherche apprend à faire la moyenne au lieu d'espérer la meilleure réponse. Son secret se devine peu à peu : chaque réponse écarte des prix minimums devenus improbables. C'est la [règle de Bayes](../../reference/glossaire.md#règle-de-bayes).

**À la fin du chapitre, vous aurez** un premier conseiller d'achat : une offre, puis une autre selon la réponse. Face à ce vendeur inventé, il atteint la meilleure stratégie possible, soit 165 € économisés en moyenne sur 1 000 €, contre 145 € en coupant la poire en deux.

**Vers le chapitre 21.** Le conseiller connaît les habitudes du vendeur. S'il se trompe sur elles, il s'effondre : face à un vendeur susceptible qu'il croit placide, il économise 53 € au lieu de 135 €. Peut-on deviner ces habitudes ?

## En attendant

Ce sujet est déjà traité dans la documentation du projet, sous une autre forme :

- [Acheter à un vendeur dont on ignore le secret](../../explanation/vendeur-inconnu.md)
- [Modéliser le hasard](../../how-to/modeliser-le-hasard.md)
