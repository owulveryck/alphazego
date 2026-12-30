// Package neural implémente un petit réseau de neurones à deux têtes, policy et
// value, comme celui d'AlphaZero mais sans convolution. Il est écrit en Go pur,
// pour que chaque étape du calcul soit lisible.
//
// # Architecture
//
//	entrées ──> couche cachée (ReLU) ──┬──> policy : un logit par action, softmax
//	                                   └──> value  : un nombre dans [-1, 1], tanh
//
// Les deux têtes partagent la couche cachée : ce qui aide à prédire le résultat
// aide aussi à choisir un coup.
//
// # Conventions
//
// La value est donnée du point de vue de l'acteur qui doit jouer. Les actions
// illégales sont exclues du softmax : leur probabilité est exactement 0.
//
// # Apprentissage
//
// [Network.Train] effectue un pas de descente de gradient sur la perte
// d'AlphaZero, (z-v)² - Σ π·log(p) + c·‖θ‖². Les gradients sont calculés par
// rétropropagation, et les tests les comparent à un calcul numérique.
//
// Le package ne dépend ni des jeux ni du moteur MCTS.
package neural
