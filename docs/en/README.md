# AlphaZeGo documentation

AlphaZero is the program that taught itself chess and the game of Go. This project rebuilds it step by step, in the Go language, to understand how it works, and then to have it negotiate a price.

It is made of four layers:

1. **The problem** ([`decision`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision)) says whose turn it is, which moves are possible, and when it is over.
2. **The evaluation** ([`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural), or any [`mcts.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator)) gives an immediate opinion on each move.
3. **The search** ([`mcts`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts)) explores sequences of moves, starting with the most promising ones.
4. **The learning** ([`selfplay`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay)) has the program play against itself, to improve the evaluation.

The [home page of the site](https://owulveryck.github.io/alphazego/en/) shows them at work on an example. This documentation follows the [Divio structure](https://docs.divio.com/documentation-system/).

## The book

The same journey, told from the beginning, for those who are new to the subject.

- [Deciding: from player to negotiator](livre/README.md) -- A book being written: the full contents, and seventeen chapters to read out of twenty-five, and the conclusion

## Tutorials

Learn by building, step by step.

- [Tic-tac-toe step by step](tutorials/morpion-pas-a-pas.md) -- Write the rules of the game, then play against an AI that explores them
- [A network learns tic-tac-toe on its own](tutorials/apprendre-seul.md) -- It loses 740 games out of 1,000 at first, and none after about ten seconds of training
- [What price should you offer?](tutorials/quel-prix-proposer.md) -- A program that recommends three offers, facing a seller whose habits are known

## How-to guides

Recipes for a specific need.

- [Implement a new game](how-to/implementer-un-jeu.md) -- Describe your own problem with `decision.State`
- [Model chance](how-to/modeliser-le-hasard.md) -- A die, a breakdown, or a person whose answers are uncertain
- [Implement an Evaluator](how-to/implementer-evaluator.md) -- Guide the search with a rule, random trials, or a network from elsewhere
- [Plug in a neural network](how-to/integrer-reseau-neurones.md) -- Turn a situation into numbers, and the network's answers into moves
- [Train on your problem by self-play](how-to/entrainer-un-reseau.md) -- Table or network, settings, and what to do if it does not learn
- [Save a network and load it back](how-to/enregistrer-un-reseau.md) -- Keep a training run, and pick it up later
- [Prepare a purchase](how-to/preparer-un-achat.md) -- Ask the program for advice during a negotiation, and know how far to trust it
- [Learn from your negotiation history](how-to/apprendre-de-votre-historique.md) -- Your past quotes and purchases, failures included, to predict answers and choose the offer
- [Add a problem to the benchmark](how-to/ajouter-probleme-benchmark.md) -- Create a new scheduling problem for LLMs

## Understanding (Explanation)

The ideas, the measurements, and what did not work. Within each theme, the numbers give the reading order. Negotiation builds on the first two themes.

### MCTS

How the program looks for the right move, and why it works beyond games.

1. [The MCTS algorithm](explanation/mcts.md) -- Explore sequences of moves, and come back to the ones that succeed
2. [A generic decision framework](explanation/framework-generique.md) -- What tic-tac-toe, a negotiation and a diagnosis have in common
3. [What is an ActorID?](explanation/agent.md) -- The one who decides: a player, a buyer, a planner, or chance

### AlphaZero

A neural network gives the search some intuition, and learns from its own games.

1. [AlphaGo and neural networks](explanation/alphago-et-reseaux-de-neurones.md) -- How a network gave the search some intuition, from AlphaGo to MuZero
2. [From MCTS to AlphaZero](explanation/de-mcts-a-alphazero.md) -- What a network changes in the search, step by step
3. [Self-play](explanation/auto-jeu.md) -- Learning by playing against yourself, with a notebook or a network
4. [A network and its gradients](explanation/reseau-et-gradients.md) -- How a network corrects its mistakes, and how to check that it does so properly
5. [From memorizing to generalizing](explanation/imitation.md) -- The network plays well in positions it has never seen

### Negotiation

First two perfect negotiators, then a seller who hides their price, then the real sellers of eBay.

1. [Negotiating with MCTS](explanation/negociation.md) -- Splitting a sum by making offers in turn: the exact solution, and what the program finds
2. [Buying from a seller whose secret you don't know](explanation/vendeur-inconnu.md) -- Which offer to make, then the next one, when the seller hides their minimum price
3. [Guessing a seller's habits](explanation/habitudes-vendeur.md) -- What their past negotiations teach, how many are needed, and why failures must be recorded too
4. [What real sellers do](explanation/vraies-negociations.md) -- 28 million eBay negotiations: the first offer that pays, anchoring, and how we check our measurements
5. [A network that answers like a real seller](explanation/vendeur-appris.md) -- 33 million answers learned, the comparison with the invented seller, and the trap of a search that exploits the network's errors
6. [The "Hidden price" animation](animation/README.md) -- Buying a bike in three and a half minutes: imitate a seller, train against them, advise, verify
7. [Summary: what has been shown](explanation/bilan.md) -- What is proven, what is not, and how the program learns: by reinforcement or supervised

### Reasoning

On the side, and experimental: the same search helps a language model reason.

1. [MCTS + generative AI](explanation/mcts-genai.md) -- Coupling MCTS and LLMs to improve the reasoning of small models (experimental)
2. [The benchmark problems](explanation/problemes-benchmark.md) -- The 10 scheduling problems, their structure, their critical path and why they are interesting

## Reference

The exact definitions, to look up when needed.

- [The words of the project](reference/glossaire.md) -- MCTS, cpuct, BATNA, gradient: each technical word in a few lines, with an example
- [ActorID](reference/agent-et-result.md) -- Type, constants, conventions and implementation examples
- [Mathematical formulas](reference/formules.md) -- UCB1, PUCT, the loss, Rubinstein's split, the simulated seller's answer: each with a worked example
- [Neural network architecture](reference/architecture-reseau.md) -- The large AlphaGo Zero network, layer by layer
- [Go interfaces for the network](reference/interfaces-evaluator.md) -- Specification of the `State`, `Evaluator` and `Tensorizable` interfaces
- [MCTS performance](reference/benchmark-mcts-performances.md) -- The time and memory of 10,000 iterations, before and after optimization
