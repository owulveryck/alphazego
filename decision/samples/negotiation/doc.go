// Package negotiation modélise un marchandage bilatéral à offres alternées
// (Ståhl 1972, Rubinstein 1982) comme un [decision.State].
//
// Deux parties se partagent une valeur découpée en unités. À chaque tour,
// l'une propose un partage et l'autre accepte ou refuse. Après un refus, c'est
// la partie qui vient de refuser qui propose. Le temps coûte : chaque refus
// réduit la valeur du futur accord, selon le facteur d'actualisation de chaque
// partie. À l'échéance, sans accord, chacune se rabat sur sa BATNA (meilleure
// solution de repli).
//
// # Pourquoi cet exemple
//
// Contrairement au morpion, la négociation n'est pas à somme nulle : un échec
// peut faire perdre les deux parties. Il n'y a donc pas de gagnant, seulement
// un gain par partie, que [Evaluator] transmet au moteur MCTS.
//
// L'information est parfaite et les coups sont séquentiels. L'équilibre parfait
// en sous-jeux se calcule donc exactement par induction à rebours, avec
// [Negotiation.Equilibrium], ce qui permet de vérifier le résultat du MCTS.
//
// # Limites
//
// Sans connaissance préalable, le MCTS converge lentement ici : il explore peu
// les offres ambitieuses et propose des partages plus proches de 50/50 que
// l'équilibre. Un réseau entraîné par auto-jeu réduit cet écart : voir
// exp/bargaining, et docs/explanation/negociation.md pour les mesures.
//
// Chaque partie connaît la BATNA et l'impatience de l'autre. Le bluff et les
// informations privées demandent des ensembles d'information, que
// [decision.State] ne représente pas.
package negotiation
