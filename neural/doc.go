// Package neural implémente un petit réseau de neurones à deux têtes, policy et
// value, comme celui d'AlphaZero mais sans convolution. Il est écrit en Go pur,
// pour que chaque étape du calcul soit lisible.
//
// # Architecture
//
//	entrées ──> couches cachées (ReLU) ──┬──> policy : un logit par action, softmax
//	                                     └──> value  : des nombres dans [-1, 1], tanh
//
// Les deux têtes partagent les couches cachées : ce qui aide à prédire le résultat
// aide aussi à choisir un coup.
//
// # Conventions
//
// Le réseau prédit une ou plusieurs valeurs : une seule suffit pour un jeu à
// somme nulle, sinon il en faut une par acteur. C'est l'appelant qui leur donne un
// sens ; selfplay.Net met toujours en premier l'acteur qui doit jouer. Les actions
// illégales sont exclues du softmax : leur probabilité est exactement 0.
//
// # Apprentissage
//
// [Network.Train] effectue un pas de descente de gradient sur la perte
// d'AlphaZero, (z-v)² - Σ π·log(p) + c·‖θ‖². Les gradients sont calculés par
// rétropropagation, et les tests les comparent à un calcul numérique.
//
// # Enregistrer et relire
//
// Un [Network] s'enregistre avec encoding/json, seul ou dans une structure plus
// grande. Le réseau relu prédit exactement la même chose et peut continuer à
// apprendre.
//
// Le package ne dépend ni des jeux ni du moteur MCTS.
package neural
