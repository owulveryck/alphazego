# From memorizing to generalizing

The [self-play table](auto-jeu.md) remembers what it has seen, and nothing else. A [network](reseau-et-gradients.md) should do better: recognize, in a new position, patterns it has already met. The [`exp/imitation`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/imitation) experiment checks this, before handing self-play over to the network.

It is the difference between learning by heart and understanding. For example, a student who has memorized "7 × 8 = 56" cannot answer 7 × 9. One who has understood multiplication can. We say that they **generalize**.

## The experiment

1. A table learns tic-tac-toe in 5,000 self-play games.
2. About 20% of the positions are **hidden** from the network.
3. The network (64 neurons) learns to imitate the table on the other positions it knows.
4. Everyone is compared with **perfect moves**, since tic-tac-toe can be solved exactly.

Two precautions make the measurement fair:

- **Symmetries are hidden together.** A rotated or mirrored position is the same to a human. Showing one and hiding the other would amount to giving the answer away.
- **Only positions where a mistake is possible count.** In 1,329 positions out of 4,520, all moves are equally good.

## Results

The experiment is repeated with three [seeds](../reference/glossaire.md#seed) (`-seed 1`, `2` and `3`), that is, three different sets of random draws, hence the ranges. Thirty iterations are thirty sequences of moves tried by the search.


| Player | Perfect moves, positions shown | Perfect moves, hidden positions |
|---|---|---|
| Random | 38 to 39% | 40 to 42% |
| Table | 99.5 to 99.7% | 62 to 70% |
| Network, without search | 96 to 98% | **92 to 95%** |
| MCTS alone, 30 iterations | 89 to 90% | 92 to 93% |
| MCTS + network, 30 iterations | 99 to 100% | **more than 99%** |

- **The network generalizes.** It is almost as good on the hidden positions as on the others. The table beats random play only because self-play had shown it some of these positions.
- **Its memory is not as good.** On the positions shown, it does slightly worse than its teacher. That is normal: the table has one page per position, while the network must fit everything into 2,442 numbers.
- **Network and search complement each other.** The network suggests, MCTS verifies. This is the central idea of AlphaZero.

## The weak point: the value

The value is the result the network announces, from -1 (lost) to 1 (won). For example, announcing 0.6 for a won position is an error of 0.4.

The average value error on the hidden positions is 0.42 to 0.50. Always answering "draw" would give 0.73 to 0.83. So the network has learned something, but it predicts the result much less reliably than the right move.

The cause is the teacher, not the size of the network. If the same network learns the exact solution ([`imitation.Perfect`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/imitation#Perfect)), its error on the hidden positions drops to 0.20 to 0.23. The table saw too few games go through rare positions to evaluate them well.

Self-play has the same flaw when it always starts from the empty board: see [Varying the starting positions](auto-jeu.md#varying-the-starting-positions).

## Try it

```bash
go run ./exp/imitation/cmd                 # about 10 s
go run ./exp/imitation/cmd -neurons 16     # a network that is too small
go run ./exp/imitation/cmd -iterations 100
```

## Using a network in MCTS

[`selfplay.NewNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewNet) connects a network to the engine, for any state that can describe itself with numbers ([`board.Tensorizable`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable)):

```go
network, err := neural.New(27, []int{64}, 9, 1, rng) // 27 inputs, one layer of 64 neurons, 9 actions, 1 value
// handle err, then train with examples from selfplay.NewSample
best := mcts.NewAlphaMCTS(selfplay.NewNet(network), 1.5).RunMCTS(state, 100)
```

This network gives only one value, for the side to move, and the opponent gets the opposite. That suits tic-tac-toe, but not negotiation: see [One value per actor](reseau-et-gradients.md#one-value-per-actor).
