# Train on your problem by self-play

This guide shows how to have the program learn a problem you have already described with [`decision.State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State). If you have not done so, start with [Implement a new game](implementer-un-jeu.md). To see the method on an example, follow [the tutorial](../tutorials/apprendre-seul.md).

## 1. Choose between a table and a network

| | Table ([`selfplay.Table`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Table)) | Network ([`selfplay.Net`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net)) |
|---|---|---|
| Suited to | A few thousand situations | Any problem, even one too large to see everything |
| Situation never seen | Knows nothing | Makes an estimate |
| What you need to write | Nothing more than [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) | [`board.Tensorizable`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable) and [`board.ActionRecorder`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder) |
| To start with | **Yes**: if the table does not learn, the problem is badly described | Next |

## 2. With a table

```go
rng := rand.New(rand.NewSource(1))
table := selfplay.NewTable(selfplay.Uniform{})
trainer, err := selfplay.NewTrainer(table, selfplay.DefaultConfig(), rng)
if err != nil {
	log.Fatal(err)
}
if err := trainer.Train(start, 1500); err != nil { // 1,500 games from start
	log.Fatal(err)
}
best := mcts.NewAlphaMCTS(table, 1.5).RunMCTS(start, 200)
```

[`Uniform`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Uniform) is the starting evaluator: it knows nothing. If your payoffs do not come down to "won or lost", give it instead an evaluator that scores the end (step 4).

## 3. With a network

First describe the situation with numbers: see [Plug in a neural network](integrer-reseau-neurones.md). Then:

```go
network, err := neural.New(len(start.Features()), []int{64}, start.ActionSize(), 1, rng)
if err != nil {
	log.Fatal(err)
}
net := selfplay.NewNet(network)
learner, err := selfplay.NewMemory(net, selfplay.DefaultMemoryConfig(), rng)
if err != nil {
	log.Fatal(err)
}
trainer, err := selfplay.NewTrainer(learner, selfplay.DefaultConfig(), rng)
if err != nil {
	log.Fatal(err)
}
if err := trainer.TrainFrom(selfplay.RandomOpenings(start, 7), 3000); err != nil {
	log.Fatal(err)
}
```

Two choices matter a lot:

- **Train the [`Memory`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Memory), not the [`Net`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net) directly.** Without a memory, the network learns only from the last game and forgets the others.
- **Vary the starting positions with [`TrainFrom`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer.TrainFrom).** In tic-tac-toe, 1,000 games with varied starts do at least as well as 8,000 games from the empty board ([measurement](../explanation/auto-jeu.md#varying-the-starting-positions)).

[`RandomOpenings`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#RandomOpenings) plays 0 to 7 random moves before each game. You can also write your own function, for example to draw the settings of the problem at random:

```go
next := func(rng *rand.Rand) decision.State {
	return newProblem(rng.Float64()) // a different problem for each game
}
err = trainer.TrainFrom(next, 3000)
```

## 4. Give the payoffs

By default, the winner receives 1, the others -1, and everyone 0 in case of a draw. For a negotiation or a purchase, write a [`mcts.TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator), as in [this tutorial](../tutorials/quel-prix-proposer.md#step-4-what-an-agreement-is-worth). The payoffs must stay between -1 and 1. Then give it:

- to the table: [`selfplay.NewTable(gains)`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewTable)
- to the network: `net.Terminal = gains`

If one side's gain is not the other's loss, you need one value per actor:

```go
network, err := neural.New(inputs, []int{64, 64}, actions, 2, rng) // 2 values
net, err := selfplay.NewActorNet(network, PartyA, PartyB)
```

## 5. Follow the progress

Measure every few hundred games, **against a reference that does not change**:

- the exact solution, if it can be computed, as in tic-tac-toe;
- otherwise, a fixed opponent: a random player, then MCTS without a network.

Two measurements are misleading. The network against itself stays even, even if it improves. And the [loss](../reference/glossaire.md#loss) computed by [`Network.Loss`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network.Loss) says whether it imitates the search well, not whether it plays well.

Always measure the network **alone**, then **with the search**. If only the search plays well, the network has learned almost nothing.

## 6. Tune

The default settings suit small problems. Change them one at a time:

| Setting | Default | When to change it |
|---|---|---|
| [`Config.Iterations`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.Iterations), the trials before each move | 200 | Higher if the search plays badly: it is the teacher |
| [`Config.Cpuct`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.Cpuct), the [curiosity](../reference/glossaire.md#cpuct) of the search | 1.5 | Lower if the payoffs are small or close to one another |
| [`Config.NoiseWeight`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.NoiseWeight), the share of [added chance](../reference/glossaire.md#dirichlet-noise) | 0.25 | Higher if the program always replays the same thing |
| [`Config.BestMoveBackup`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.BestMoveBackup), judging a situation by its best move | no | Yes if the payoffs are exact and several good choices follow one another ([why](../explanation/auto-jeu.md#the-withbestmovebackup-option)) |
| [`MemoryConfig.Capacity`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#MemoryConfig.Capacity), the situations kept for revision | 5,000 | Higher if the problem has many situations |
| [`MemoryConfig.Steps`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#MemoryConfig.Steps), the corrections of the network after each game | 8 | Higher to learn more from each game, at the cost of time |
| [`Net.Rate`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net.Rate), the length of each correction | 0.1 | Lower if the results go up and down without settling |

## If it does not learn

| What you see | Likely cause | What to do |
|---|---|---|
| [`Train`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer.Train) returns a payoff error | A single value, but payoffs that are not opposite | [`NewActorNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewActorNet), one value per actor |
| The program stops with a message about the inputs | The state, or what follows it, does not have what the network expects | Check [`Features`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable.Features), [`ActionSize`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#Tensorizable.ActionSize) and [`LastAction`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board#ActionRecorder.LastAction) |
| The table learns, not the network | The numbers of `Features` are not enough to choose | Add what a human would look at |
| Good at the start of the game, bad elsewhere | All the games look alike | [`TrainFrom`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Trainer.TrainFrom) with varied starts |
| Neither one learns | The wrong winner is named, or a bad [`PreviousActor`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor) | Test [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) alone, then with [`mcts.NewMCTS()`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewMCTS) |

## Next

[Save the network](enregistrer-un-reseau.md), so that you don't have to train it again.
