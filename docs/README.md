# Documentation AlphaZeGo

AlphaZero est le programme qui a appris seul les échecs et le jeu de go. Ce projet le reconstruit pas à pas, en langage Go, pour comprendre comment il marche, puis pour lui faire négocier un prix.

Il est fait de quatre couches :

1. **Le problème** ([`decision`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision)) dit qui doit jouer, quels coups sont possibles, et quand c'est fini.
2. **L'évaluation** ([`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural), ou tout [`mcts.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator)) donne un avis immédiat sur chaque coup.
3. **La recherche** ([`mcts`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts)) explore des suites de coups, en commençant par les plus prometteuses.
4. **L'apprentissage** ([`selfplay`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay)) fait jouer le programme contre lui-même, pour améliorer l'évaluation.

La [page d'accueil du site](https://owulveryck.github.io/alphazego/) les montre à l'œuvre sur un exemple. Cette documentation suit la [structure Divio](https://docs.divio.com/documentation-system/).

## Le livre

Le même chemin, raconté depuis le début, pour qui découvre le sujet.

- [Décider : du joueur au négociateur](livre/README.md) -- Un livre en cours d'écriture : le sommaire complet, et quatorze chapitres à lire sur vingt-cinq, et la conclusion

## Tutoriels

Apprendre en construisant, étape par étape.

- [Le morpion pas à pas](tutorials/morpion-pas-a-pas.md) -- Écrire les règles du jeu, puis jouer contre une IA qui les explore
- [Un réseau apprend le morpion seul](tutorials/apprendre-seul.md) -- Il perd 740 parties sur 1 000 au départ, et plus aucune après une dizaine de secondes d'entraînement
- [Quel prix proposer ?](tutorials/quel-prix-proposer.md) -- Un programme qui conseille trois offres, face à un vendeur dont on connaît les habitudes

## Guides pratiques (How-to)

Des recettes pour un besoin précis.

- [Implémenter un nouveau jeu](how-to/implementer-un-jeu.md) -- Décrire son propre problème avec `decision.State`
- [Modéliser le hasard](how-to/modeliser-le-hasard.md) -- Un dé, une panne, ou une personne aux réponses incertaines
- [Implémenter un Evaluator](how-to/implementer-evaluator.md) -- Guider la recherche avec une règle, des essais au hasard, ou un réseau venu d'ailleurs
- [Brancher un réseau de neurones](how-to/integrer-reseau-neurones.md) -- Traduire une situation en nombres, et les réponses du réseau en coups
- [Entraîner sur votre problème par auto-jeu](how-to/entrainer-un-reseau.md) -- Table ou réseau, réglages, et que faire si cela n'apprend pas
- [Enregistrer un réseau et le relire](how-to/enregistrer-un-reseau.md) -- Garder un entraînement, et le reprendre plus tard
- [Préparer un achat](how-to/preparer-un-achat.md) -- Demander conseil au programme pendant une négociation, et savoir jusqu'où le croire
- [Apprendre de votre historique de négociations](how-to/apprendre-de-votre-historique.md) -- Vos devis et vos achats passés, échecs compris, pour prédire les réponses et choisir l'offre
- [Ajouter un problème au benchmark](how-to/ajouter-probleme-benchmark.md) -- Créer un nouveau problème d'ordonnancement pour les LLM

## Comprendre (Explanation)

Les idées, les mesures, et ce qui n'a pas marché. Dans chaque thème, les numéros donnent l'ordre de lecture. La négociation s'appuie sur les deux premiers thèmes.

### MCTS

Comment le programme cherche le bon coup, et pourquoi cela marche au-delà des jeux.

1. [L'algorithme MCTS](explanation/mcts.md) -- Explorer des suites de coups, et revenir vers celles qui réussissent
2. [Un framework générique de décision](explanation/framework-generique.md) -- Ce qu'un morpion, une négociation et un diagnostic ont en commun
3. [Qu'est-ce qu'un ActorID ?](explanation/agent.md) -- Celui qui décide : un joueur, un acheteur, un planificateur, ou le hasard

### AlphaZero

Un réseau de neurones donne de l'intuition à la recherche, et apprend de ses propres parties.

1. [AlphaGo et les réseaux de neurones](explanation/alphago-et-reseaux-de-neurones.md) -- Comment un réseau a donné de l'intuition à la recherche, d'AlphaGo à MuZero
2. [De MCTS à AlphaZero](explanation/de-mcts-a-alphazero.md) -- Ce qu'un réseau change dans la recherche, étape par étape
3. [L'auto-jeu](explanation/auto-jeu.md) -- Apprendre en jouant contre soi-même, avec un cahier ou un réseau
4. [Un réseau et ses gradients](explanation/reseau-et-gradients.md) -- Comment un réseau corrige ses erreurs, et comment vérifier qu'il le fait bien
5. [Du par cœur à la généralisation](explanation/imitation.md) -- Le réseau joue bien des positions qu'il n'a jamais vues

### Négociation

D'abord deux négociateurs parfaits, puis un vendeur qui cache son prix, puis les vrais vendeurs d'eBay.

1. [Négocier avec MCTS](explanation/negociation.md) -- Se partager une somme en proposant chacun son tour : la solution exacte, et ce que trouve le programme
2. [Acheter à un vendeur dont on ignore le secret](explanation/vendeur-inconnu.md) -- Quelle offre faire, puis la suivante, quand le vendeur cache son prix minimum
3. [Deviner les habitudes d'un vendeur](explanation/habitudes-vendeur.md) -- Ce que ses négociations passées apprennent, combien il en faut, et pourquoi il faut aussi noter les échecs
4. [Ce que font les vrais vendeurs](explanation/vraies-negociations.md) -- 28 millions de négociations eBay : la première offre qui rapporte, l'ancrage, et comment on vérifie nos mesures
5. [Un réseau qui répond comme un vrai vendeur](explanation/vendeur-appris.md) -- 33 millions de réponses apprises, la comparaison avec le vendeur inventé, et le piège d'une recherche qui exploite les erreurs du réseau
6. [L'animation « Le prix caché »](animation/README.md) -- L'achat d'un vélo en trois minutes et demie : imiter un vendeur, s'entraîner contre lui, conseiller, vérifier
7. [Bilan : ce que l'on a montré](explanation/bilan.md) -- Ce qui est prouvé, ce qui ne l'est pas, et la façon dont le programme apprend : par renforcement ou supervisée

### Raisonnement

À part, et expérimental : la même recherche aide un modèle de langage à raisonner.

1. [MCTS + IA générative](explanation/mcts-genai.md) -- Coupler MCTS et LLM pour améliorer le raisonnement des petits modèles (expérimental)
2. [Les problèmes du benchmark](explanation/problemes-benchmark.md) -- Les 10 problèmes d'ordonnancement, leur structure, leur chemin critique et leur intérêt

## Référence

Les définitions exactes, à consulter au besoin.

- [Les mots du projet](reference/glossaire.md) -- MCTS, cpuct, BATNA, gradient : chaque mot technique en quelques lignes, avec un exemple
- [ActorID](reference/agent-et-result.md) -- Type, constantes, conventions et exemples d'implémentation
- [Formules mathématiques](reference/formules.md) -- UCB1, PUCT, la perte, le partage de Rubinstein, la réponse du vendeur simulé : chacune avec un exemple chiffré
- [Architecture du réseau de neurones](reference/architecture-reseau.md) -- Le grand réseau d'AlphaGo Zero, étage par étage
- [Interfaces Go pour le réseau](reference/interfaces-evaluator.md) -- Spécification des interfaces `State`, `Evaluator` et `Tensorizable`
- [Performances de MCTS](reference/benchmark-mcts-performances.md) -- Le temps et la mémoire de 10 000 itérations, avant et après optimisation
