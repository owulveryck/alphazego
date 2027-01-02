# The words of the project

Each technical word of this documentation, in a few lines, with an example. The links lead to fuller explanations. "In the code" leads to the Go documentation of what corresponds to it.

## Describing a decision

### Situation

Everything you need to know to continue, at a given moment. It is also called a **state**. **For example**, when buying a bike: the listed price, your offer and the seller's reply, but not the colour of the bike. [Chapter 1 of the book](../livre/chapitre1/index.html#questions). In the code: [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State).

### Actor

The one who has to act in a situation. **For example**, you, then the seller. The same actor can act twice in a row: the seller refuses, then offers another price. Chance can be an actor too, like a die. [Chapter 9 of the book](../livre/chapitre9/index.html). In the code: [`decision.ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID).

### Decision tree

The drawing of everything that can happen: one branch per choice, then one branch per reply, down to the endings. **For example**, buying a bike with three possible prices gives [a tree with eleven endings](../livre/chapitre1/index.html#arbre). Not to be confused with the machine learning method of the same name. [Wikipedia](https://en.wikipedia.org/wiki/Decision_tree).

### Algorithm

A series of steps to follow to reach a result. **For example**, a cooking recipe, or the way you add two numbers on paper. [Wikipedia](https://en.wikipedia.org/wiki/Algorithm).

### Data structure

A way to gather under one name pieces of information that belong together. In the Go language, it is a `struct`. **For example**, `Situation` gathers where we are, who has to act, their choices and the gain. [Chapter 1 of the book](../livre/chapitre1/index.html#code), [Wikipedia](https://en.wikipedia.org/wiki/Data_structure).

### Array and slice

Two ways to store values one after the other, in the Go language. Copying an array copies the values. Copying a *slice* only copies their address: both copies point to the same values. **For example**, `[9]Player` is an array of nine squares, and `[]Player` a slice. [Chapter 5 of the book](../livre/chapitre5/index.html#feuille), [the Go blog](https://go.dev/blog/slices-intro).

### Level of abstraction

The choice of which details to show, and which to hide. **For example**, to explore a game, MCTS asks "which moves are allowed?", without knowing that the board has nine squares. The same question can then be used for another problem. [Chapter 5 of the book](../livre/chapitre5/index.html#questions).

### Interface

In the Go language, a list of questions, without the answers. Each type that can answer all of them *implements* it. **For example**, `State` asks "who has to act?" and "what can they do?": tic-tac-toe answers in its own way, and a negotiation in its own. The engine asks them without knowing whom. [Chapter 8 of the book](../livre/chapitre8/index.html#questions), [A Tour of Go](https://go.dev/tour/methods/9).

### Package

In the Go language, a folder of code that carries a single concept, in full. It only *exports*, that is, only shows to the others, what is needed to use it. **For example**, the `mcts` package of the book exports `Search`, which searches, and hides the four actions of the search. [Chapter 8 of the book](../livre/chapitre8/index.html#packages).

## The search

### MCTS

*Monte Carlo Tree Search*. The program explores sequences of possible moves, and comes back more often to the ones that succeed. **For example**, in tic-tac-toe, 800 trials are enough to find that the center is the only good answer to a corner, if a trained network guides it. [The project's page](../explanation/mcts.md), [Wikipedia](https://en.wikipedia.org/wiki/Monte_Carlo_tree_search). In the code: [`mcts.NewMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewMCTS) and [`mcts.NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS).

### Iteration

One trial of the search: go down the tree to a new situation, evaluate it, and record the result. **For example**, "200 iterations" means that the program imagined 200 continuations before playing a move. In the code: [`mcts.MCTS.RunMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#MCTS.RunMCTS).

### Node, root, child

The search tree is made of situations. The **root** is the current situation. Each move leads to a **child**, which has children of its own. **For example**, after one move in tic-tac-toe, the root has 8 children, one per free square.

### Rollout

A game finished at random, to get an idea of a situation. **For example**, if 70 random games out of 100 are won from a position, it is probably good. AlphaZero does without: a network gives its opinion directly.

### Evaluator

The one the search asks what a situation is worth, instead of finishing the game at random. **For example**, in front of a half-solved puzzle, it says "you're getting warmer". It can be a calculation written by hand, or a neural network. In the code: [`mcts.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator).

### Heuristic

A simple opinion, written by hand, that gives a good idea without being a certainty. **For example**, with the sliding puzzle, counting the numbers already in their place. A reasonable heuristic can still mislead the search, if it is always wrong in the same direction. [Chapter 12 of the book](../livre/chapitre12/index.html) shows it, and [Wikipedia](https://en.wikipedia.org/wiki/Heuristic) gives other examples.

### Sparse reward

When almost no trial reaches a result we can learn from. **For example**, a puzzle 16 moves away from the solution: about one random trial in 8,000 solves it. The search then moves in the dark. [Chapter 10 of the book](../livre/chapitre10/index.html).

### Exploration and exploitation

Exploring means trying what we know little about. Exploiting means insisting on what works. **For example**: a new restaurant, or your favorite? The whole search consists in balancing the two. [The multi-armed bandit problem](https://en.wikipedia.org/wiki/Multi-armed_bandit).

### UCB1

The formula that chooses the next move to try when nothing is known: the average obtained, plus a bonus for the moves tried little. [The formula and a worked example](formules.md#ucb1-upper-confidence-bound-1). In the code: [`mcts.NewMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewMCTS).

### PUCT

AlphaZero's formula. Like UCB1, but the bonus is larger for the moves the network recommends. [The formula and a worked example](formules.md#puct-polynomial-upper-confidence-trees). In the code: [`mcts.NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS).

### cpuct

The **curiosity** setting in PUCT. When it is small, the search insists on what has already worked well. When it is large, it tries more of the moves explored little. The usual value is 1.5.

**For example**, after 100 trials, move A has an average of 0.2 over 50 trials, and the network gave it 30%. Move B has never been tried, and the network gave it 2%:

| cpuct | Score of A | Score of B | Next trial |
|---|---|---|---|
| 0.5 | 0.23 | 0.10 | A, again |
| 1.5 | 0.29 | 0.30 | B, to see |

[The complete formula](formules.md#puct-polynomial-upper-confidence-trees). In the code: [`mcts.NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS) and [`selfplay.Config.Cpuct`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.Cpuct).

### Minimax

The perfect way to play a game where one side wins what the other loses: choose the move that guarantees the best result, even if the opponent gives their best answer. We start from the endings and work back: the largest score when it is your turn, the smallest when it is the other side's. **For example**, in tic-tac-toe, two perfect players always draw. [Chapter 2 of the book](../livre/chapitre2/index.html#remonter), [Wikipedia](https://en.wikipedia.org/wiki/Minimax).

### Perfect move

A move after which you can still obtain as good a result as before, even against an opponent who never makes a mistake. There can be several. **For example**, in tic-tac-toe, all nine squares of the empty board are perfect moves: the draw remains guaranteed. [Chapter 2 of the book](../livre/chapitre2/index.html#parfait).

### Position

A board that can be met in a game. Counting the positions gives an idea of the work needed to compute everything. **For example**, tic-tac-toe has 5,478 of them, and Go about 10^170, a 1 followed by 170 zeros. [Chapter 2 of the book](../livre/chapitre2/index.html#compter).

### Recursive function

A function that calls itself. **For example**, to give a score to a situation, minimax asks for the score of the situations that follow, which ask the same question of theirs, down to the endings. [Chapter 2 of the book](../livre/chapitre2/index.html#code), [Wikipedia](https://en.wikipedia.org/wiki/Recursion_(computer_science)).

### Game space

All the situations that can be met in a game, and the paths that lead from one to another. **For example**, the game space of tic-tac-toe starts from the empty board, and contains 5,478 boards. MCTS explores part of it. [Chapter 6 of the book](../livre/chapitre6/index.html#carnet).

### Game engine

A program that plays a whole game: at each turn, it looks for the best move, then plays it. **For example**, the engine of chapter 6 connects MCTS to the rules of tic-tac-toe. [Chapter 6 of the book](../livre/chapitre6/index.html#gestes), [Wikipedia](https://en.wikipedia.org/wiki/Chess_engine) for chess.

### Referee

A program that knows every perfect move of a game, and uses them to grade an engine. It takes a game small enough to be computed in full. **For example**, in tic-tac-toe, the referee gives 99.7 out of 100 to the engine of the book with 1,000 trials per move, and 40 to a player who answers at random. [Chapter 7 of the book](../livre/chapitre7/index.html#arbitre).

### Transposition

The same board, reached by another path. **For example**, in tic-tac-toe, "cross in 1, circle in 5, cross in 9" and "cross in 9, circle in 5, cross in 1" lead to the same board. Sharing one line between two paths takes care: the result may go back up the wrong one. [Chapter 7 of the book](../livre/chapitre7/index.html#erreur2), [Wikipedia](https://en.wikipedia.org/wiki/Transposition_table).

### Perft

A test of the rules of a game, which comes from chess programs: we count every possible sequence of moves, and compare with the expected number. **For example**, in tic-tac-toe, there are 9 first moves, 72 sequences of two moves, and 549,945 sequences in all. [Chapter 5 of the book](../livre/chapitre5/index.html#compter), [Chess Programming Wiki](https://www.chessprogramming.org/Perft).

## The neural network

### Neural network

A big formula, made of thousands of small additions and multiplications, whose numbers are adjusted so that it gives the right answers. **For example**, the tic-tac-toe one receives 27 numbers describing the board, and gives a chance to each of the 9 squares. [Chapter 15 of the book](../livre/chapitre15/index.html), which builds one step by step, [the project's own](../explanation/reseau-et-gradients.md), [Wikipedia](https://en.wikipedia.org/wiki/Neural_network_(machine_learning)). In the code: [`neural.Network`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network).

### Policy

The network's opinion on the moves: a chance for each one, 100% in total. **For example**: 92% for the center, 2% for a corner. The book calls it [the instinct](../livre/chapitre13/index.html). In the code: [`mcts.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator).

### Value

The network's opinion on the situation: a number between -1 (certain loss) and 1 (certain win). **For example**, 0 at the start of a tic-tac-toe game, since two good players draw. In the code: [`mcts.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator).

### Prior

The chance the policy gives a move **before** any search. It is a starting point, which the search confirms or corrects. **For example**, a move with a prior of 2% can finish first if it gives good results.

### Hidden layer

A stage of computation between the input and the answer. The first layer spots simple patterns, the next one combines them. **For example**, "two Xs in a row", then "two Xs in a row and the third square is free". In the code: [`neural.New`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#New).

### Weights

The adjustable numbers of the network. Learning means adjusting them. **For example**, the tic-tac-toe network has 2,442. In the code: [`neural.Network.Size`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network.Size).

### Softmax

A computation that turns any scores into chances, adding up to 100%. The scores are called **logits**. **For example**, 2, 1 and 0 become 67%, 24% and 9%. [Wikipedia](https://en.wikipedia.org/wiki/Softmax_function).

### ReLU and tanh

Two very simple computations applied to the results of the neurons. **ReLU** replaces negative numbers with 0. **tanh** brings everything between -1 and 1. **For example**, for -3, ReLU gives 0 and tanh gives -0.995.

### Tensor

An array of numbers, with one, two, three dimensions or more. This is how a situation is described to a network. **For example**, a tic-tac-toe position is a tensor of 3 planes of 3 × 3 squares: my pieces, the other side's, and who must play. In the code: [`board.Tensorizable`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable).

### Convolution

A small computation repeated everywhere on a grid, to spot the same pattern wherever it is. **For example**, a filter of 3 × 3 cells that recognizes a corner, at the top as well as at the bottom of an image. AlphaGo uses it, but not this project's network. [Wikipedia](https://en.wikipedia.org/wiki/Convolutional_neural_network).

## Learning

### Supervised learning

Learning from examples whose right answer is known. **For example**, 33 million offers made on eBay, with what each seller answered. [In the project](../explanation/bilan.md#how-it-learns), [Wikipedia](https://en.wikipedia.org/wiki/Supervised_learning).

### Reinforcement learning

Learning by trying, and seeing what it brings. Nobody gives the right answer. **For example**, self-play: the program plays against itself and keeps what succeeds. [In the project](../explanation/bilan.md#how-it-learns), [Wikipedia](https://en.wikipedia.org/wiki/Reinforcement_learning).

### Semi-supervised learning

Learning from a few examples whose answer is known, and from many others whose answer is not. **For example**, 100 emails sorted by hand and 10,000 unsorted ones. This project does not use it. [Wikipedia](https://en.wikipedia.org/wiki/Weak_supervision).

### Self-play

The program plays against itself, and uses its games as examples. **For example**, 8,000 games for tic-tac-toe, without ever seeing a human play. [Chapter 14 of the book](../livre/chapitre14/index.html), [the project's page](../explanation/auto-jeu.md). In the code: [`selfplay.Trainer`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer).

### Loss

The network's error score on an example: 0 would be perfect. **For example**, if it announced an almost certain win and the game is lost, the loss is large. [The formula](formules.md#training-loss-function). In the code: [`neural.Network.Loss`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network.Loss).

### Gradient

For each weight, the direction in which the loss increases. You just have to go the other way, in small steps, like walking down a hill in the fog by feeling the slope under your feet. [Chapter 15 of the book](../livre/chapitre15/index.html), [Wikipedia](https://en.wikipedia.org/wiki/Gradient_descent). In the code: [`neural.Network.Train`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network.Train).

### Backpropagation

The word has two meanings:

- **In a network**, the computation of the gradients, from the answer back to the input. [Step by step](../explanation/reseau-et-gradients.md#backpropagation).
- **In MCTS**, passing a result back up along the moves that led to it. **For example**, a win improves the average of each of the moves played to obtain it.

### Batch

A small group of examples learned together. **For example**, 32 situations drawn at random from the recent games. In the code: [`selfplay.MemoryConfig.Batch`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#MemoryConfig.Batch).

### Memory

The last situations met, from which the network picks some to revise. Also called a *replay buffer*. **For example**, the last 5,000 in tic-tac-toe. Without it, the network forgets the old games while learning the last one. [Chapter 17 of the book](../livre/chapitre17/index.html#memoire). In the code: [`selfplay.Memory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Memory).

### Generalizing

Answering well in a situation never seen before, because it looks like others. The opposite is learning by heart. **For example**, the network finds more than 9 perfect moves out of 10 in positions that were hidden from it. [Chapter 16 of the book](../livre/chapitre16/index.html), [the measurement](../explanation/imitation.md). In the code: [`imitation.Split`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/imitation#Split).

### Overfitting

The flaw of a network that has memorized its examples instead of understanding the reason behind them. It answers very well on what it has studied, and badly on the rest. **For example**, an early AlphaGo network was wrong by twice as much on new positions as on those it knew. [Chapter 16 of the book](../livre/chapitre16/index.html#alphago), [Wikipedia](https://en.wikipedia.org/wiki/Overfitting).

### Catastrophic forgetting

What happens to a network when it learns one lesson after the other, without ever going back: each lesson erases part of the previous ones. **For example**, in tic-tac-toe, it finds 50 perfect moves out of 100 with lessons given one after the other, and 97 with the same lessons shuffled. [Chapter 16 of the book](../livre/chapitre16/index.html#lecons), [Wikipedia](https://en.wikipedia.org/wiki/Catastrophic_interference).

### Dirichlet noise

A bit of chance added to the priors during training, so that the program also tries the moves the network rules out. **For example**, a move at 2% can receive 40% of the noise: with a noise share of one quarter, it goes up to 11.5%. [The formula](formules.md#adding-dirichlet-noise-at-the-root). In the code: [`selfplay.Config.NoiseWeight`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.NoiseWeight) and [`selfplay.Config.NoiseAlpha`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.NoiseAlpha).

### Temperature

The setting for chance when a move is played. **For example**, if two moves received 80 and 20 trials: at temperature 1, the first is played 8 times out of 10; at a temperature close to zero, always. [The formula](formules.md#training-loss-function).

### Regularization

A small penalty on large weights. It prevents the network from clinging to a few examples. [Wikipedia](https://en.wikipedia.org/wiki/Regularization_(mathematics)). In the code: [`neural.Network.Train`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network.Train).

### Seed

The starting number of a random generator. With the same seed, you get the same random draws. **For example**, "three seeds" means that the experiment was repeated three times, to check that the result is not due to luck.

## Negotiation

### Negotiation and counter-offer

A conversation in which each side makes an offer in turn, until they agree or one of them leaves. Replying with another price is making a **counter-offer**. **For example**, you offer €700, the seller counter-offers €850, and it is your turn again. [Chapter 1 of the book](../livre/chapitre1/index.html).

### Alternating offers

Each side makes an offer in turn. **For example**: "8 for me, 2 for you. — No, rather 5 and 5. — Agreed." [The project's model](../explanation/negociation.md#the-model). In the code: [`negotiation.Negotiation`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation).

### Complete information

When each one knows everything about the other: what they can do, and what they earn from it. We can then compute their answer. **For example**, if you know that they have €150 elsewhere, you know that they will refuse €100. If they hide this sum, the information is incomplete, and you have to guess. [Chapter 11 of the book](../livre/chapitre11/index.html), and [Wikipedia](https://en.wikipedia.org/wiki/Complete_information).

### BATNA

*Best Alternative To a Negotiated Agreement*: what you will do if the negotiation fails. It is your fallback option. **For example**, you are selling a car, and a garage already offers you €4,000 for it: refuse any lower offer. The better your BATNA, the more demanding you can be. [Wikipedia](https://en.wikipedia.org/wiki/Best_alternative_to_a_negotiated_agreement). In the code: [`negotiation.Params.BATNA`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Params.BATNA).

### Discounting

What waiting makes you lose. An agreement is worth less tomorrow than today. **For example**, with a factor of 0.9, €100 on the next turn are worth only €90 today. The closer the factor is to 1, the more patient you are. [Wikipedia](https://en.wikipedia.org/wiki/Discounting). In the code: [`negotiation.Params.Discount`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Params.Discount).

### Nash equilibrium

A situation where nobody gains by changing their way of playing alone. **For example**, driving on the right when everyone drives on the right. [Wikipedia](https://en.wikipedia.org/wiki/Nash_equilibrium).

### Subgame perfect equilibrium

An equilibrium **without bluff**: at each step, each side does what pays them the most at that moment, whatever they announced before. **For example**, a seller warns: "never below €50". When evening comes, someone offers them €40, and nobody else wants the item. They will accept, and a buyer who has understood this does not believe the threat. [The calculation, step by step](../explanation/negociation.md#the-exact-equilibrium), [Wikipedia](https://en.wikipedia.org/wiki/Subgame_perfect_equilibrium). In the code: [`negotiation.Negotiation.Equilibrium`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation.Equilibrium).

### Backward induction

Solving a problem starting from the end. **For example**: what would the other side do at the last offer? Knowing that, what should be done at the one before? And so on back to the first. [Wikipedia](https://en.wikipedia.org/wiki/Backward_induction). In the code: [`negotiation.Negotiation.Equilibrium`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation.Equilibrium).

### Rubinstein's formula

The split found by two perfect negotiators when nothing limits the number of offers: the most patient one gets the most. **For example**, with equal patience (0.9), the one who starts gets 53%. If the other is in a hurry (0.6), they get 87%. [The formula](formules.md#rubinsteins-split).

### Seller's formula

The invented rule that makes the simulated seller answer: which price they ask, and the risk that they leave. It has seven settings, their **habits**. **For example**, with an item listed at €1,000 and a secret minimum of €800, they answer €900 to an offer of €400, with a 30% risk of leaving. [The formula](formules.md#sellers-formula), [step by step](../explanation/vendeur-inconnu.md#the-sellers-formula-step-by-step). In the code: [`haggling.Habits`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits).

### Zero-sum

What one wins, the other loses. **For example**, tic-tac-toe. A negotiation is not zero-sum: a failure can make both lose. [Chapter 17 of the book](../livre/chapitre17/index.html#suite), [Wikipedia](https://en.wikipedia.org/wiki/Zero-sum_game).

### Perfect information

Everyone sees everything. **For example**, chess. In poker, or facing a seller who hides their minimum price, the information is not perfect.

### Anchoring

The effect of the first number spoken on what follows. **For example**, a first offer of €400 would push the seller to lower the price they have in mind. The effect is well known in psychology, but [does not appear for identical items in the eBay data](../explanation/vraies-negociations.md#does-anchoring-exist). [Wikipedia](https://en.wikipedia.org/wiki/Anchoring_effect). In the code: [`haggling.Habits.Anchoring`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Anchoring).

### Minimum price

The price below which the seller prefers not to sell. They keep it secret. **For example**, a bike listed at €1,000, which its owner would let go for €700. It is also called the reservation price. In the code: [`haggling.Habits.Floor`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Floor).

## Measurements

### Bayes' rule

Correcting what you believe with each new clue. **For example**, a seller who quickly goes down to €850 probably does not have a minimum of €950: this possibility becomes less likely, and the others more so. [Wikipedia](https://en.wikipedia.org/wiki/Bayes%27_theorem). In the code: [`haggling.Profile.Learn`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Profile.Learn).

### Survivorship bias

The mistake of looking only at those who succeeded. **For example**, if only closed sales are recorded, the seller seems never to say no. [Wikipedia](https://en.wikipedia.org/wiki/Survivorship_bias). In the code: [`sellers.DealsOnly`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/sellers#DealsOnly).

### Correlation and cause

Two things can go together without one causing the other. **For example**, low offers go with sellers who lower their price, but perhaps because these items were overpriced. To know the cause, we compare [identical copies](../explanation/vraies-negociations.md#which-first-offer-really-pays-the-most), or draw at random.

### Test bench

An invented world, where the truth is known, to check a method before trusting it. **For example**, all buyers are forced to offer 50% there, and we see whether the measurement finds this result. [In the project](../explanation/vraies-negociations.md#can-this-measurement-be-trusted).

### Surprise

The score of a program that predicts chances. It is small if what happens was considered likely. **For example**, 0.69 for an event given a 50% chance, 2.3 at 10%, and 0 for a mind reader. Also called *log loss*. In the code: [`realseller.Surprise`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller#Surprise).

### Point

The gap between two percentages. **For example**, going from 40% to 42% is 2 points.

### Margin of error

The gap that chance alone can explain. It is written after "±", and the truth is rarely more than twice the margin away. **For example**, -1.0 ± 1.6 points: the truth is probably between -4.2 and +2.2, so we don't know whether it is a gain or a loss. In the code: [`realseller.Measure.Margin`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller#Measure.Margin).
