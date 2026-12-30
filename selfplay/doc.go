// Package selfplay implémente la boucle d'apprentissage d'AlphaZero : le MCTS
// joue contre lui-même, et ses parties améliorent l'évaluateur qui le guide.
//
// Chaque partie jouée par un [Trainer] suit les étapes de l'article :
//
//  1. À chaque état, une recherche MCTS guidée par le [Learner] courant, avec du
//     bruit sur les priors de la racine.
//  2. Le coup joué est tiré au sort selon les visites.
//  3. En fin de partie, chaque état rencontré donne un exemple : la répartition
//     des visites pour la policy, les gains obtenus pour les valeurs.
//  4. Le [Learner] apprend de ces exemples, et la partie suivante en profite.
//
// Les parties peuvent toutes partir du même état ([Trainer.Train]), ou d'états
// variés ([Trainer.TrainFrom]) pour que le [Learner] découvre aussi les situations
// que de bonnes parties évitent.
//
// Le cercle est vertueux parce que la recherche joue mieux que la policy qui la
// guide : l'imiter améliore donc la policy.
//
// # Table ou réseau
//
// Deux [Learner] sont fournis. La [Table] associe une policy et des valeurs à chaque état. Elle convient aux
// petits problèmes et rend l'apprentissage facile à observer. Contrairement à
// un réseau de neurones, elle ne généralise pas aux états jamais rencontrés.
// [Net] entraîne un tel réseau, mais demande des états convertibles en tenseur.
// [NewNet] convient aux jeux à somme nulle, [NewActorNet] aux autres. Une
// [Memory] améliore nettement l'apprentissage du réseau.
//
// Avec la [Table], le package fonctionne avec tout [decision.State], sans
// supposer un jeu à somme nulle ni à deux acteurs.
package selfplay
