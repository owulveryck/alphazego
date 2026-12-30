# Self-play: how AlphaZero learns

Nobody shows AlphaZero a good game. It knows the rules, plays against itself, and learns from its games: this is **self-play**.

[From MCTS to AlphaZero](de-mcts-a-alphazero.md) shows how an evaluator guides the search. It gives two opinions: the **policy**, which moves to try first (for example, 92% for the center), and the **value**, who will probably win (from -1 to 1). It remains to be seen where these opinions come from. The [`selfplay`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay) package answers with AlphaZero's learning loop, in a form small enough to be observed.

For the practical side, see [the tutorial](../tutorials/apprendre-seul.md) and [the guide](../how-to/entrainer-un-reseau.md). The technical words are in [The words of the project](../reference/glossaire.md).

## The virtuous circle

MCTS plays better than the policy guiding it, since it checks its intuitions by looking further ahead. If the policy learns to imitate MCTS, it improves. MCTS, now better guided, improves in turn.

```
   table (policy, values) ──guides──> MCTS search
            ^                               │
            └──────── examples <── game played
```

For each state of a game, we keep:

- **the distribution of visits**, the target of the policy: which moves deserved attention;
- **the payoffs at the end of the game**, the target of the values: what the state brought to each actor.

For example, out of 200 trials, the center received 150, and O ended up winning. The example tells the network: "in this position, give 75% to the center, and announce a win for O".

## How it maps to AlphaZero

The project offers two ways of keeping what is learned. A neural **network**, like AlphaZero. And a **table**, a simple notebook with one page per situation, which is easier to understand.

| In AlphaZero | In a few words | In [`selfplay`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay) |
|---|---|---|
| Neural network | Gives its opinion on any situation | [`Net`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net), or [`Table`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Table) with one page per situation |
| [Gradient descent](../reference/glossaire.md#gradient) | Correcting the network in small steps | [`Net.Learn`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net.Learn). For the table, a simple average |
| Policy target | What the policy must imitate: each move's share of the trials | [`mcts.Search(...).Policy()`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#SearchResult.Policy) |
| [Replay buffer](../reference/glossaire.md#memory) | The memory of recent games, for revision | [`Memory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Memory) |
| [Dirichlet noise](../reference/glossaire.md#dirichlet-noise) | A bit of chance, to also try the moves the network rules out | [`NoiseWeight`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.NoiseWeight), [`NoiseAlpha`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.NoiseAlpha) |
| [Temperature](../reference/glossaire.md#temperature) | The share of chance when a move is played | Fixed: a move explored 80 times out of 100 is played 8 times out of 10 |
| A single value, [zero-sum](../reference/glossaire.md#zero-sum) | What one wins, the other loses | One value per actor, for negotiations |

The essential difference is **generalization**. A network recognizes a position close to those it has seen. The table knows nothing about a state it has never met. It is enough when there are few states.

## Table or network: the `Learner` interface

[`Trainer`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer) only knows this interface:

```go
type Learner interface {
    mcts.Evaluator                // guide the search
    Learn(game []Example) error   // learn from a finished game
}
```

[`Table`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Table) and [`Net`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net) implement it. So one can be replaced by the other without changing the loop:

```go
network, err := neural.New(27, []int{64}, 9, 1, rng)
// handle err
trainer, err := selfplay.NewTrainer(selfplay.NewNet(network), selfplay.DefaultConfig(), rng)
```

### The network needs a memory

Learning one state in the table does not change the others. In a network, all states share the same weights: learning one game can make it forget others. So [`selfplay.NewMemory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewMemory) keeps the last 5,000 examples. After each game, the network learns 8 batches of 32 examples picked at random.

```go
memory, err := selfplay.NewMemory(selfplay.NewNet(network), selfplay.DefaultMemoryConfig(), rng)
// handle err
trainer, err := selfplay.NewTrainer(memory, selfplay.DefaultConfig(), rng)
```

Measurements on tic-tac-toe after 2,000 games, without search, on all positions where a mistake is possible, with 64 neurons. Each measurement is repeated with three [seeds](../reference/glossaire.md#seed), that is, three different sets of random draws: hence the ranges. A **step** is one correction of the network. The last column replaces the result of each game with the perfect result, to measure the effect of noise:

| Learning after each game | Perfect moves | With exact results |
|---|---|---|
| 1 step, on this game | 64 to 65% | 63 to 66% |
| 8 steps, on this game | 71 to 78% | not measured |
| **8 steps, on the memory** | **83 to 87%** | 80 to 85% |

- **Repetition helps, variety helps even more.** With the same number of steps, the memory gains 8 to 14 points depending on the seed.
- **Noise in the results matters little for the choice of moves.** Perfect results do not improve it. They slightly reduce the value error: 0.49 to 0.54, against 0.55 to 0.57.

### How far does self-play go?

The **value error** is the average gap between the announced result and the perfect result. For example, announcing 0.6 for a won position (1) is an error of 0.4.

| Games | Network alone | MCTS + network, 30 iterations | Value error |
|---|---|---|---|
| 0 | 32 to 43% | | 0.55 to 0.99 |
| 1,000 | 75 to 80% | | 0.57 to 0.65 |
| 3,000 | 86 to 88% | | 0.48 to 0.55 |
| 8,000 | **90 to 91%** | **98 to 99%** | 0.45 to 0.48 |

For comparison, MCTS without a network finds 92% of the perfect moves with 30 iterations.

Starting from nothing, without a teacher, the network approaches the level reached [by imitating the table](imitation.md). The value improves too, but remains the weak point: always answering "draw" would give 0.77. The next section explains why, and fixes this flaw.

### Varying the starting positions

In the measurements above, all games start from the empty board. As it improves, the network almost always replays the same ones: in 3,000 games, it sees only a third of the possible positions. Its value error is 0.14 on the positions it meets, weighted by how often they occur, but 0.57 on those it has seen fewer than three times.

[`TrainFrom`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer.TrainFrom) asks for a starting state for each game. [`RandomOpenings`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#RandomOpenings) provides them by first playing a few random moves:

```go
openings := selfplay.RandomOpenings(tictactoe.NewTicTacToe(), 7) // from 0 to 7 moves
err = trainer.TrainFrom(openings, 8000)
```

Same settings and same seeds as the previous table:

| Games | Network alone | MCTS + network, 30 iterations | Value error |
|---|---|---|---|
| 1,000 | 92 to 94% | 98 to 99% | 0.42 to 0.45 |
| 3,000 | 96 to 97% | more than 99% | 0.29 to 0.34 |
| 8,000 | **98.5 to 98.6%** | **more than 99%** | **0.22 to 0.25** |

- **1,000 games with varied starts do at least as well as 8,000 games from the empty board**, even though they are shorter.
- **The network has not grown.** What it was missing was positions, not neurons.
- **The number of moves depends on the problem.** Seven moves cover all of tic-tac-toe. In a large game, openings this long would mostly give uninteresting positions.

`TrainFrom` accepts any function that provides a state: the parameters of a problem can also be drawn at random, as [the network that learns to negotiate](negociation.md#a-network-that-learns-to-negotiate) does.

To follow the learning:

```bash
go run ./exp/imitation/cmd/autojeu               # 3,000 games, varied starts
go run ./exp/imitation/cmd/autojeu -openings 0   # always from the empty board
go run ./exp/imitation/cmd/autojeu -openings 0 -no-memory
```

## Results on negotiation

[Negotiation](negociation.md) has an exact solution, so what is learned can be measured. A's first offer, always with 1,000 search iterations:

The splits read "A's share / B's share". The **equilibrium** is the solution of two perfect negotiators.

| Possible offers | Before | After 10,000 games | Equilibrium |
|---|---|---|---|
| 1 | 7/3 | 8/2 | 8/2 |
| 2 | 5/5 | 3/7 | 2/8 |
| 3 | 5/5 | 7/3 | 8/2 |
| 5 | 5/5 | 6/4 | 7/3 |

The result is the same for the three seeds tested, with the default configuration. With three offers, 10 million iterations without learning did not get past 6/4.

The loop is generic: on tic-tac-toe, after 1,500 games, the policy alone, **without any search**, draws against itself.

## Why one unit is missing

Beyond one offer, learning stops one unit short of the equilibrium. Playing 30,000 games changes nothing.

Take two offers. If A keeps 3 units, B should refuse: accepting brings them 0.70, refusing 0.72. The gap is tiny, and B wrongly accepts. So A has no reason to offer more.

The cause is in the **search**. MCTS gives a state the average of all the trials going through it, including the bad moves explored further down. A refusal opens up more to explore, so its value is pulled down. An acceptance ends the game, so its value is exact. Even with an evaluator that knows the equilibrium and 100,000 iterations, the refusal receives only about 1% of the visits.

### What was tried

These variants were measured on 8 negotiations and 3 seeds, that is 24 training runs. An offer is right if it is the equilibrium one.

| Variant | Right offers |
|---|---|
| Current loop | 6/24 |
| Less chance: always the best move, after 2 or 4 moves | 7/24 or 6/24 |
| Less and less chance as training goes on | 6/24 |
| Switching to the best move at a random moment | 8/24 |
| Same, learning the values only after the switch | 9/24 |
| A less curious search: [`cpuct`](../reference/glossaire.md#cpuct) at 0.7 instead of 1.5 | 11/24 |
| **Value of a state = value of its best move** | **18/24** |

So reducing chance, as AlphaZero's temperature does, does not solve this problem. Replacing the average with the best move is much more effective.

### The `WithBestMoveBackup` option

This last variant is built into the engine, disabled by default:

```go
cfg := selfplay.DefaultConfig()
cfg.BestMoveBackup = true // during self-play
// ... training ...
m := mcts.NewAlphaMCTS(table, 1.5, mcts.WithBestMoveBackup()) // then when playing
```

It has three limits:

- **It needs learning.** With an empty table, it falls back to 6/24, and its wrong offers are further from the equilibrium than those of the average.
- **It does not solve everything.** The 6 offers still wrong are in the cases with three and five possible offers.
- **It is sensitive to noise.** Keeping the maximum favors overly optimistic evaluations. With a poorly trained network or an LLM judge, the average is more robust.

## Try it

```bash
go run ./decision/samples/negotiation/cmd -iterations 1000               # without learning
go run ./decision/samples/negotiation/cmd -iterations 1000 -train 3000   # after self-play
go run ./decision/samples/negotiation/cmd -rounds 2 -iterations 1000 -train 3000 -best   # with WithBestMoveBackup
```

For another problem:

```go
table := selfplay.NewTable(selfplay.Uniform{})
trainer, err := selfplay.NewTrainer(table, selfplay.DefaultConfig(), rand.New(rand.NewSource(1)))
// handle err
err = trainer.Train(state, 1500)
best := mcts.NewAlphaMCTS(table, 1.5).RunMCTS(state, 200)
```

If the payoffs do not come down to a winner, [`NewTable`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewTable) must be given an evaluator that implements [`TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator), such as [`negotiation.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Evaluator).
