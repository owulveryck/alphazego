# Outline of the book "Deciding: from player to negotiator"

**Working title**: *Deciding: from player to negotiator. Building a learning machine, brick by brick, with the principles of AlphaZero.*

This is a working outline, next to the [contents of the book](README.md). [The introduction](introduction/index.html) and seventeen chapters are written, as drafts: [chapter 1, "What is a decision?"](chapitre1/index.html), [chapter 2, "Computing everything, and why it is not enough"](chapitre2/index.html), [chapter 3, "Trying in order to know"](chapitre3/index.html), [chapter 4, "A growing tree"](chapitre4/index.html), [chapter 5, "Writing the rules of tic-tac-toe"](chapitre5/index.html), [chapter 6, "The program plays"](chapitre6/index.html), [chapter 7, "It plays, but does it play well?"](chapitre7/index.html), [chapter 8, "Five questions are enough"](chapitre8/index.html), [chapter 9, "Who decides?"](chapitre9/index.html), [chapter 10, "Alone with the puzzle"](chapitre10/index.html), [chapter 11, "Splitting €1,000"](chapitre11/index.html), [chapter 12, "Asking for an opinion"](chapitre12/index.html), [chapter 13, "Listening to instinct, then checking"](chapitre13/index.html), [chapter 14, "Playing against oneself"](chapitre14/index.html), [chapter 15, "A neural network, without a library"](chapitre15/index.html), [chapter 16, "Learning is not memorizing"](chapitre16/index.html), and [chapter 17, "Without a teacher"](chapitre17/index.html).

## The idea

A bike is listed at €1,000. What price should you offer? The book asks this question on the first page and answers it on the last. In between, the reader builds everything needed to answer it, starting from an empty folder.

One rule holds the story together: **no brick arrives before its absence has made the previous one fail**. So each chapter ends with a limit, measured when possible, and the next one deals with it.

**Who is it for?** Someone who can read Go. No knowledge of artificial intelligence or economics is needed: each technical word is explained the first time it appears, with an example.

| Part | The question | What is missing at the end |
|---|---|---|
| [I. Deciding](#part-i-deciding) | What is a decision? | Not everything can be computed |
| [II. MCTS](#part-ii-mcts) | How to choose without computing everything? | The algorithm only exists on paper |
| [III. The game](#part-iii-the-game) | Does it work? | The engine only knows tic-tac-toe |
| [IV. The abstraction](#part-iv-the-abstraction) | What does the search need to know? | Nothing proves that the abstraction holds |
| [V. First trials beyond tic-tac-toe](#part-v-first-trials-beyond-tic-tac-toe) | Does the same engine work elsewhere? | Chance is no longer enough to judge a situation |
| [VI. The evaluator](#part-vi-the-evaluator) | How to give the search an opinion? | This opinion has to be written by hand |
| [VII. Learning](#part-vii-learning) | Can the program find this opinion on its own? | In tic-tac-toe, what one side wins, the other loses |
| [VIII. Negotiating](#part-viii-negotiating) | Can it learn to negotiate? | The seller is invented |
| [IX. The real world](#part-ix-the-real-world) | And facing real sellers? | A trial with real buyers |

Under each chapter, the *Material* line says what already exists in the repository.

## Introduction: a bike at €1,000

[Read the draft of the introduction](introduction/index.html)

**In this introduction, we will see how** an ordinary question, "how much should I offer?", hides a hard problem. An offer that is too high costs money, an offer that is too low may drive the seller away, and the right answer depends on what they say next.

**At the end of the introduction, you will have** the map of the journey: a program that plays tic-tac-toe, then learns to play it on its own, then negotiates. You will also know what the book does not promise: nothing yet shows that its advice beats a simple rule.

**Toward chapter 1.** Before looking for the right offer, we need to know what we are looking for. The bike, a game of tic-tac-toe and a puzzle have something in common: in all three, someone has to decide, then live with what follows.

*Material: [the "Hidden price" animation](../animation/README.md), [the summary](../explanation/bilan.md).*

## Part I: Deciding

### Chapter 1. What is a decision?

[Read the draft of the chapter](chapitre1/index.html)

**In this chapter, we will see how** to describe a decision with five questions: where are we, who has to act, what can they do, is it over, and what was gained? We will ask them of tic-tac-toe, of the sliding puzzle, and of the purchase of the bike. What matters most is the sequence: a decision is judged by what it makes possible afterwards.

**At the end of the chapter, you will have** a grid filled in for these three problems, and a fourth for a problem of your own. You will know how to draw the **tree** of a decision: one branch per choice, then one branch per answer.

**Toward chapter 2.** Once the tree is drawn, it would be enough to look at every ending and work back to the best one. Let's try.

*Material: [a generic decision framework](../explanation/framework-generique.md). The program of the tree is in `livre/chapitre01`.*

### Chapter 2. Computing everything, and why it is not enough

[Read the draft of the chapter](chapitre2/index.html)

**In this chapter, we will see how** to find the best move by starting from the end, assuming the other side always plays its best. This is [minimax](../reference/glossaire.md#minimax). We will do it by hand on the end of a tic-tac-toe game, with three squares left.

**At the end of the chapter, you will have** the definition of a perfect move, which will be used to grade every program in the book. You will also have counted: tic-tac-toe can be computed in full, the game of Go never, with its roughly 10^170 positions.

**Toward chapter 3.** If we cannot look at every continuation, we have to pick a few. Which ones? It is the question you ask yourself in front of the restaurants of an unknown city.

*Material: [AlphaGo and neural networks](../explanation/alphago-et-reseaux-de-neurones.md) for the orders of magnitude. The minimax program is in `livre/chapitre02`.*

## Part II: MCTS

### Chapter 3. Trying in order to know

[Read the draft of the chapter](chapitre3/index.html)

**In this chapter, we will see how** to estimate the value of a choice with random trials, then how to share out these trials. Should you go back to the best restaurant you know, or try a new one? The [UCB1](../reference/glossaire.md#ucb1) formula settles it: to the average obtained, it adds a bonus for what we know little about. For example, after 100 trials, a choice with 40% success tried 10 times goes before a choice with 60% tried 60 times.

**At the end of the chapter, you will have** a small program that chooses between ten restaurants, and the UCB1 function in a few lines of Go, the one the engine will use.

**Toward chapter 4.** A restaurant is a single choice. In a game, each choice opens others. So this idea has to be applied at each level of a tree.

*Material: [UCB1 and its worked example](../reference/formules.md#ucb1-upper-confidence-bound-1). The restaurant program is in `livre/chapitre03`.*

### Chapter 4. A growing tree

[Read the draft of the chapter](chapitre4/index.html)

**In this chapter, we will see how** [MCTS](../reference/glossaire.md#mcts), Monte Carlo tree search, repeats four actions: go down to a promising branch, add a move to it, finish the game at random, then carry the result back up. We will run the first trials by hand, counters included.

**At the end of the chapter, you will have** run the algorithm on paper. You will know why it gets closer to the perfect move when given time, and why it can be stopped at any moment.

**Toward chapter 5.** On paper, everything works. To make a program out of it, we need rules to explore. Let's take the simplest ones possible.

*Material: [the MCTS algorithm](../explanation/mcts.md). The program, a small house where two players open doors, is in `livre/chapitre04`.*

## Part III: The game

### Chapter 5. Writing the rules of tic-tac-toe

[Read the draft of the chapter](chapitre5/index.html)

**In this chapter, we will see how** to translate rules into Go: the board, the allowed moves, and the end of the game. One detail matters more than the others: playing a move creates a new board, without touching the old one. Otherwise, the branches of the tree would get mixed up.

**At the end of the chapter, you will have** a tested tic-tac-toe that two people can play in a terminal.

**Toward chapter 6.** The rules can say what is allowed, not what is good. That is the job of the algorithm from chapter 4.

*Material: [tic-tac-toe step by step](../tutorials/morpion-pas-a-pas.md), to be simplified: here, the `State` interface does not exist yet. The program is in `livre/chapitre05`.*

### Chapter 6. The program plays

[Read the draft of the chapter](chapitre6/index.html)

**In this chapter, we will see how** to write the four actions of MCTS in Go, one function each. To keep things simple, the engine is written for tic-tac-toe, and for nothing else.

**At the end of the chapter, you will have** an opponent. It contains no tic-tac-toe strategy, and yet it blocks your lines.

**Toward chapter 7.** It seems to play well. But "seems" is not a measurement, and a wrong search often plays reasonable moves.

*Material: the [`mcts`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts) package, in a reduced version. The program is in `livre/chapitre06`.*

### Chapter 7. It plays, but does it play well?

[Read the draft of the chapter](chapitre7/index.html)

**In this chapter, we will see how** to check a search. We will start from two real mistakes in this project, fixed in March 2026. The first one gave the win to the wrong player: the one whose turn it is, instead of the one who has just played. The second one shared the same node between several paths, and the result went back up the wrong one. With the first one, the program compiled and ran without reporting anything. Yet the project stopped for two years, on a commit named "event worse".

**At the end of the chapter, you will have** a referee: the full computation of tic-tac-toe, which knows every perfect move. It grades the engine: 93% of perfect moves with only 30 trials, on the positions where a mistake is possible. And three rules to spot a mistake, even when there is no referee any more.

**Toward chapter 8.** The engine is right. But it is full of tic-tac-toe details, and the bike does not have nine squares. Do we have to rewrite everything?

*Material: commits [`cba5ed2`](https://github.com/owulveryck/alphazego/commit/cba5ed2) and [`3c55fa9`](https://github.com/owulveryck/alphazego/commit/3c55fa9), [the positions and the perfect moves](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/imitation). The code of the first mistake is in the history. The second is only known from the message of the second commit: it has been rebuilt. The program is in `livre/chapitre07`.*

## Part IV: The abstraction

### Chapter 8. Five questions are enough

[Read the draft of the chapter](chapitre8/index.html)

**In this chapter, we will see how** to read the engine again, looking for what it really asks of tic-tac-toe. The answer fits in four methods, the `State` interface: how to recognize this situation, who has to act, what can come next, and is it over, with which winner. ([That of the real project](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) has one more, who has just acted: it is the subject of chapter 9.) The grid from chapter 1 has become code.

**At the end of the chapter, you will have** two packages that know nothing of each other, the rules on one side and the search on the other. The tests of chapters 6 and 7 give the same results, to the last digit. And the same engine plays another game, a staircase to climb.

**Toward chapter 9.** One trace of tic-tac-toe resists. To know who had just played, the engine computed `3 - player`. This assumes two players, who take turns.

*Material: [a generic decision framework](../explanation/framework-generique.md), commit [`46f9ef2`](https://github.com/owulveryck/alphazego/commit/46f9ef2). The program is in `livre/chapitre08`.*

### Chapter 9. Who decides?

[Read the draft of the chapter](chapitre9/index.html)

**In this chapter, we will see how** to replace "the player" with "the actor", a simple number: the [`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID). It is up to the problem, not the engine, to say who [has just acted](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor). There can be one actor, two, or more, and the same one can act twice in a row. A tic-tac-toe where each player puts down two marks shows it: the old engine levels off at 65 good moves out of 100, the new one reaches 100.

**At the end of the chapter, you will have** an engine that knows neither how many they are, nor in which order they act. It only knows whom to credit with a win.

**Toward chapter 10.** An abstraction drawn from a single example is only a promise. To keep it, we need a problem that does not look like tic-tac-toe.

*Material: [what is an ActorID?](../explanation/agent.md), commit [`b308e53`](https://github.com/owulveryck/alphazego/commit/b308e53). The program is in `livre/chapitre09`.*

## Part V: First trials beyond tic-tac-toe

### Chapter 10. Alone with the puzzle

[Read the draft of the chapter](chapitre10/index.html)

**In this chapter, we will see how** to plug the sliding puzzle into the engine without changing a line of it. There is no opponent anymore: a single actor, and a limit on the number of moves so that random games come to an end.

**At the end of the chapter, you will have** a program that solves small puzzles, and a measurement of its limit. Here are the puzzles solved out of 30, in 50 moves at most and with 2,000 trials per move:

| Board | Shuffled with 15 slides | With 40 slides | With 100 slides |
|---|---|---|---|
| 3 × 2 | 30 | 30 | 29 |
| 3 × 3 | 30 | 23 | 10 |
| 5 × 5 | 27 | 6 | 0 |

What matters is the distance, the smallest number of moves to solve the puzzle. At 12 moves, the engine solves 27 out of 30, at 16 moves 9, and at 20 moves none. Ten times more trials let it go about four moves further.

**Toward chapter 11.** When the solution is far away, a random game almost never runs into it: the search moves in the dark. It is missing an evaluator, someone to say "you're getting warmer". Before giving it one, we have to know which question to ask, and for that, hand a negotiation over to the engine: two people who have to agree.

*Material: the [`taquin`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/taquin) package. The program is in `livre/chapitre10`.*

### Chapter 11. Splitting €1,000

[Read the draft of the chapter](chapitre11/index.html)

**In this chapter, we will see how** to describe a first negotiation: A proposes a split, B accepts, or refuses and proposes in turn. Without an agreement, each falls back on their other option, their [BATNA](../reference/glossaire.md#batna). For example, another customer who would bring in €150. The abstraction holds, even when the same person refuses then proposes.

**At the end of the chapter, you will have** a well-described problem and a clear failure. The engine has 10,000 trials to choose between eleven splits, and it tries each one 909 or 910 times: it has no preference. For it, earning €800 or €200 is always "a draw".

**Toward chapter 12.** With the puzzle, random trials find nothing. Here, they do, but the engine cannot read the result. Both failures have the same cure: someone has to say what a situation is worth. The question to ask them is not "who won?", but "how much is this situation worth, for each one?".

*Material: [negotiating with MCTS](../explanation/negociation.md#connecting-negotiation-to-the-engine), the [`negotiation`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation) package. The program is in `livre/chapitre11`.*

## Part VI: The evaluator

### Chapter 12. Asking for an opinion

[Read the draft of the chapter](chapitre12/index.html)

**In this chapter, we will see how** to replace the random game with an opinion. The [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator) interface asks for two: what each side can hope for in a situation (the [value](../reference/glossaire.md#value)), and which moves to try first (the [policy](../reference/glossaire.md#policy)). A neighboring interface, [`TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator), grades the endings: €800 is finally worth more than €200.

**At the end of the chapter, you will have** an engine that negotiates: with an evaluator that counts the money, it proposes €700, then €800 if we leave it a million trials. And a surprise with the sliding puzzle: two reasonable opinions, written by hand, do worse than chance, because they are always wrong in the same direction. An opinion that is wrong at random is enough.

**Toward chapter 13.** The search now receives two opinions, but UCB1 can only use the first: it still tries each move at least once, even the most absurd. Going down the tree requires another formula.

*Material: [implement an Evaluator](../how-to/implementer-evaluator.md). The program is in `livre/chapitre12`.*

### Chapter 13. Listening to instinct, then checking

[Read the draft of the chapter](chapitre13/index.html)

**In this chapter, we will see how** the [PUCT](../reference/glossaire.md#puct) formula gives more trials to the recommended moves, then fewer and fewer as they become known. This is AlphaZero's formula, and the chapter also tells the road that leads to it from AlphaGo, in 2016.

**At the end of the chapter, you will have** the whole structure of AlphaGo, the search, the evaluation and the instinct, and the engine's second mode, [`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS). On the split with a single offer, even without instinct, it spends 9,505 trials out of 10,000 on the €700 offer, against 7,546 in chapter 12. In tic-tac-toe, bad advice costs it a lot with 10 trials, and nothing any more with 100.

**Toward chapter 14.** A good opinion changes everything, but who writes it? We would need one expert per problem. Yet the search plays better than the opinion it receives, since it checks it. What if it became the teacher?

*Material: [from MCTS to AlphaZero](../explanation/de-mcts-a-alphazero.md), [AlphaGo and neural networks](../explanation/alphago-et-reseaux-de-neurones.md). The program is in `livre/chapitre13`.*

## Part VII: Learning

### Chapter 14. Playing against oneself

[Read the draft of the chapter](chapitre14/index.html)

**In this chapter, we will see how** the program draws its own lessons, instead of following an instinct written by hand. This is [self-play](../reference/glossaire.md#self-play). It plays both sides, writes down in an exercise book what the search preferred and who won, then uses it in the next game. The exercise book is a [`Table`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Table), with one page per situation.

**At the end of the chapter, you will have** AlphaZero's complete loop, without any neural network. After 1,500 games, the exercise book alone, without search, draws against itself in tic-tac-toe. Without a little chance mixed into the instinct, three exercise books out of eight get stuck in a mistake; with a quarter of chance, none does.

**Toward chapter 15.** Where it has a page, the exercise book finds 99 perfect moves out of 100. On the boards without a page, it stays at 43, hardly better than before playing. It has memorized, it has not understood.

*Material: [self-play](../explanation/auto-jeu.md), the [`selfplay`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay) package. The program is in `livre/chapitre14`.*

### Chapter 15. A neural network, without a library

[Read the draft of the chapter](chapitre15/index.html)

**In this chapter, we will see how** to replace the exercise book with a computation. We start with a single neuron, which learns the price of second-hand bikes. A [neural network](../reference/glossaire.md#neural-network) is a formula with many adjustable numbers, 2,442 for tic-tac-toe. Learning means correcting them a little with each lesson, in the direction that reduces the error: this direction is called the [gradient](../reference/glossaire.md#gradient).

**At the end of the chapter, you will have** a network written in pure Go, readable in full, and a test that checks every gradient. This test matters as much as the network: a wrong gradient does not stop the program from running, it makes it learn badly in silence. With a flipped sign, 340 numbers out of 2,442 are wrongly corrected, and yet the error goes down to zero.

**Toward chapter 16.** The network has memorized one page of the exercise book, and this lesson has changed its answers on all the other boards. Is it a danger, or a chance? Before letting it learn on its own, let's give it a teacher we already know: the whole exercise book.

*Material: [a network and its gradients](../explanation/reseau-et-gradients.md), the [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural) package. The program is in `livre/chapitre15`.*

### Chapter 16. Learning is not memorizing

[Read the draft of the chapter](chapitre16/index.html)

**In this chapter, we will see how** to check that a network [generalizes](../reference/glossaire.md#generalizing), that is, that it answers well to questions never asked before. The exercise book of chapter 14 becomes the teacher of the network. Then the pupil is questioned on boards that the exercise book has never seen in any direction, neither turned nor in a mirror.

**At the end of the chapter, you will have** a measured proof. On the 690 new boards, the network finds 96 perfect moves out of 100, where its teacher finds 42. With 30 search trials on top, it goes beyond 99.

**Toward chapter 17.** The student has overtaken the teacher on what the teacher did not know. It is time to remove the teacher.

*Material: [from memorizing to generalizing](../explanation/imitation.md). The program is in `livre/chapitre16`.*

### Chapter 17. Without a teacher

[Read the draft of the chapter](chapitre17/index.html)

**In this chapter, we will see how** to bring together the search, the network and self-play. The mixture does not take on its own. A network forgets what it has not seen again, so it needs a [memory](../reference/glossaire.md#memory) of recent games. And it only discovers what it plays, so the starting positions have to vary.

**At the end of the chapter, you will have** a complete AlphaZero for tic-tac-toe. At first, it loses 577 games out of 1,000 against a player who plays at random. After 3,000 games against itself, it loses only one, and nobody has shown it a single good move.

**Toward chapter 18.** Tic-tac-toe has done its job. But it is [zero-sum](../reference/glossaire.md#zero-sum): what one side wins, the other loses. In a negotiation, both can win, and both can lose everything. Let's go back to the €1,000 of chapter 11.

*Material: [a network learns tic-tac-toe on its own](../tutorials/apprendre-seul.md), [self-play](../explanation/auto-jeu.md#varying-the-starting-positions). The program is in `livre/chapitre17`.*

## Part VIII: Negotiating

### Chapter 18. Two perfect negotiators

**In this chapter, we will see how** to compute what two people who never make a mistake would do. We start from the last offer and work back. This computation exposes bluffs: a threat that nobody would gain from carrying out does not count. Economists call this a [subgame perfect equilibrium](../reference/glossaire.md#subgame-perfect-equilibrium).

**At the end of the chapter, you will have** a new referee, [`Equilibrium()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation.Equilibrium), which grades negotiators as the full computation graded tic-tac-toe players. And you will know that whoever can wait gets more.

**Toward chapter 19.** The referee is strict. With three possible offers, the solution is 8/2. The search without a network proposes 6/4, even after 10 million trials. By cheating, that is, by whispering to it which offers to try, it reaches 7/3 in 10,000 trials. So what it lacks is instinct, and we now know how to make one.

*Material: [negotiating with MCTS](../explanation/negociation.md#the-exact-equilibrium), [Rubinstein's split](../reference/formules.md#rubinsteins-split).*

### Chapter 19. The program learns to negotiate

**In this chapter, we will see how** to train a network by self-play, not on one negotiation, but on a whole family: the patience, the fallback option and the number of offers change with each game. Two things change compared with tic-tac-toe. The network predicts a gain for each person, and the search judges a situation by its best move rather than by the average of its trials.

**At the end of the chapter, you will have** a program that negotiates without ever having seen a solution. In 300 new negotiations, its first offer is perfect 75 to 76 times out of 100, against 46 without a network.

**Toward chapter 20.** Here, each side knows the other's patience and fallback option. The seller of the bike will not tell you their minimum price. And they are not perfect: they have habits, and they can take offense.

*Material: [a network that learns to negotiate](../explanation/negociation.md#a-network-that-learns-to-negotiate), [one value per actor](../explanation/reseau-et-gradients.md#one-value-per-actor).*

### Chapter 20. The other side has a secret

**In this chapter, we will see how** to represent someone who is not an opponent. Their answers are drawn at random according to their habits, thanks to [`ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState), and the search learns to take the average instead of hoping for the best answer. Their secret is guessed little by little: each answer rules out minimum prices that have become unlikely. This is [Bayes' rule](../reference/glossaire.md#bayes-rule).

**At the end of the chapter, you will have** a first buying advisor: one offer, then another depending on the answer. Facing this invented seller, it reaches the best possible strategy, that is €165 saved on average on €1,000, against €145 by splitting the difference.

**Toward chapter 21.** The advisor knows the seller's habits. If it is wrong about them, it collapses: facing a touchy seller it believes to be easygoing, it saves €53 instead of €135. Can these habits be guessed?

*Material: [buying from a seller whose secret you don't know](../explanation/vendeur-inconnu.md), [model chance](../how-to/modeliser-le-hasard.md).*

### Chapter 21. Guessing the habits

**In this chapter, we will see how** to learn from a very short past, without a network. We imagine a thousand different sellers, and keep those who would have answered like the real one.

**At the end of the chapter, you will have** an advisor that adapts to the person: with about a hundred past negotiations, it gets 97.5% of the possible gain. You will also have seen a trap. If only the completed sales are kept, the more data there is, the worse the advice: 65% of the gain after 300 sales. This is [survivorship bias](../reference/glossaire.md#survivorship-bias).

**Toward chapter 22.** Everything works, but all these sellers come out of the same formula, and we are the ones who wrote it. It is time to listen to the real ones.

*Material: [guessing a seller's habits](../explanation/habitudes-vendeur.md).*

## Part IX: The real world

### Chapter 22. What real sellers do

**In this chapter, we will see how** to question 28 million eBay negotiations without being fooled. A low offer seems to work well, but that is mostly because it targets items listed too high. So we have to compare buyers in front of identical copies. And to know whether the method is good, we first try it in an invented world where the answer is known.

**At the end of the chapter, you will have** a reliable measurement: between 60 and 80% of the listed price, the saving is almost the same, but 80% is accepted far more often. You will also have seen this project make a mistake, then correct it: it first recommended 50 to 65%.

**Toward chapter 23.** Our invented seller does not look like the real ones. Facing a first offer of 60%, they never accept right away, while the real ones accept 27 times out of 100. And the settings are not to blame: the formula itself is wrong. We need a seller who learns to answer.

*Material: [what real sellers do](../explanation/vraies-negociations.md), the [`ebay`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/ebay) package. The data is downloaded separately; `-invented` makes it possible to follow without it.*

### Chapter 23. A network that answers like them

**In this chapter, we will see how** the same network changes jobs. Playing against itself teaches nothing about a seller: it needs examples whose answer is known. This is [supervised learning](../reference/glossaire.md#supervised-learning), here on 33 million answers. The output that said which move to play now says what the seller will answer.

**At the end of the chapter, you will have** a learned seller, which predicts better than the formula and than a table of averages, on sellers never seen before. It is also honest: when it announces a 25% chance, it is 24% in reality.

**Toward chapter 24.** All that remains is to run the search against it. First surprise: for two offers, it recommends starting at 5% of the price.

*Material: [a network that answers like a real seller](../explanation/vendeur-appris.md), the [`realseller`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller) package.*

### Chapter 24. Searching in a learned world

**In this chapter, we will see how** a good search exploits the flaws of a good network. Almost nobody offered 5% then 65%: the network was making up what comes next, and the search, which tries everything, found the place where it was most wrong. The defense fits in one rule, [`Known`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller#Model.Known): only allow offers whose continuation was seen at least 1,000 times.

**At the end of the chapter, you will have** the complete negotiation: a learned seller, a search that plans ahead, and reasonable advice. For a second-hand item listed at $1,000, with three offers allowed, it is 25, then 55, then 75% of the price.

**Toward chapter 25.** This advice is good facing the network. Is it good facing people?

*Material: [the trap](../explanation/vendeur-appris.md#the-trap-a-buyer-who-exploits-the-networks-errors), and what the program recommends, on the same page.*

### Chapter 25. And in real life?

**In this chapter, we will see how** to judge advice without trusting the program that gives it. Some buyers happened to make the offer it would have recommended: did they gain more? Then we will apply the method to your own quotes and purchases, failures included.

**At the end of the chapter, you will have** an honest answer: we cannot conclude. The difference with the "always 65%" rule is -1.0 ± 1.6 points, over 146 products. You will also have what it takes to do better: the protocol of a real trial, where chance decides between the program and your usual rule.

**Toward the conclusion.** All that remains is to come back to the bike, with everything we have built.

*Material: [and in real life?](../explanation/vendeur-appris.md#and-in-real-life), [learn from your history](../how-to/apprendre-de-votre-historique.md).*

## Conclusion: back to the bike

[Read the draft of the conclusion](conclusion/index.html)

**In this conclusion, we will see how** to answer the question from the first page, and what each brick brings to the answer. The network learns, the search decides, and the problem stays separate from both.

**At the end of the book, you will have** a program whose every line you know, an answer for the bike, and a clear idea of what is proven and what is not.

**And then?** Three doors remain open: bluffing, where each side hides something; negotiations with several stakes, such as price, delivery time and warranty; and the trial with real buyers.

*Material: [the summary](../explanation/bilan.md).*

## Appendices

- **A. Making a language model reason.** The same engine, with one model proposing steps and another grading them. It is a fine example of an evaluator, but it is experimental, and its results are [to be measured again](../explanation/mcts-genai.md#first-results-observed). Putting it in the story would lose the thread of the negotiation.
- **B. Three times faster.** How the engine went from 62 to 20 milliseconds for 10,000 trials, based on [the measurements](../reference/benchmark-mcts-performances.md).
- **C. The words and the formulas.** [The glossary](../reference/glossaire.md) and [the formulas](../reference/formules.md), reused as they are.

## What remains to be created

Most of the material exists. What is missing:

| Chapter | To be created |
|---|---|
| 10 | The program that measures the success rate on the sliding puzzle |
| 12 | The puzzle's evaluator, and the measurement of what it changes |

## To be decided

1. **Does the code move forward with the book?** Proposal: one folder per chapter, which compiles and can be tested on its own. The current repository is the destination, not the road.
2. **Should the learned seller be provided?** Without its weights file, the reader has to download 6 GB of eBay data and train the network for about twenty minutes before chapter 24.
