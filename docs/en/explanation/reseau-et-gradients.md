# A network and its gradients

The [self-play table](auto-jeu.md) knows nothing about a position it has never met. A neural network replaces this memory with a computation: two neighboring positions give neighboring answers. The [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural) package offers one, small enough to be read in full.

A network is a big formula with many adjustable numbers, the **weights**: 2,442 for tic-tac-toe. At first they are drawn at random, and the answers are worthless. **Learning means adjusting these numbers**, a little with each example, so that the answers improve.

## The architecture

```
27 inputs ──> hidden layer (ReLU) ──┬──> policy: 9 logits, softmax
                                    └──> value:  1 number, tanh
```

- **Inputs**: the 27 numbers of [`TicTacToe.Features()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/tictactoe#TicTacToe.Features).
- **Hidden layer**: each neuron computes a weighted sum of the inputs, then `ReLU` replaces negative results with 0.
- **Policy**, which move to play: `softmax` turns the scores, called *logits*, into probabilities. For example, the scores 2, 1 and 0 become 67%, 24% and 9%. Illegal moves are excluded before this computation.
- **Value**, who will win: `tanh` brings the result between -1 and 1, from the point of view of the side to move. In tic-tac-toe, one number is enough: what one wins, the other loses.

These two outputs are called the **heads** of the network. They share the hidden layer. Spotting a threat helps both to choose a move and to predict the result.

## One or several layers

[`neural.New`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#New) receives the size of each hidden layer:

```go
neural.New(27, []int{64}, 9, 1, rng)      // one layer: tic-tac-toe
neural.New(16, []int{64, 64}, 13, 2, rng) // two layers: negotiation
```

The first layer spots simple patterns, the next one combines them. In tic-tac-toe, a single one is enough: with the exact solution as a model, a second one barely improves the answers on hidden positions. In negotiation, the right offer depends on patience, on the fallback option and on the number of offers left **all at once**, and the second layer helps: a lot with the exact solution as a model, a little by self-play. See [A network that learns to negotiate](negociation.md#a-network-that-learns-to-negotiate).

## Learning: going down the slope

The **loss** is the network's error score on an example: 0 would be perfect. It adds up the error on the result, the error on the choice of move, and a small penalty on large weights ([each term, with an example](../reference/formules.md#training-loss-function)):

```
(z - v)²  -  Σ π·log(p)  +  c·‖θ‖²
```

The **gradient** says, for each weight, in which direction the loss increases. A learning step moves all the weights in the opposite direction. It is like walking down a hill in the fog: you cannot see the valley, but you feel the slope under your feet, and take a small step down. This is what [`Network.Train`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network.Train) does.

## Backpropagation

When the network is wrong, which weights are responsible? **Backpropagation** answers by going back from the outputs to the inputs: each layer passes its share of the error to the one before it. For example, if the network gave 80% to a move that deserved 30, the error is 50 points, and each neuron receives a share of it according to its weight in the decision (`backward` in `neural/train.go`):

| Step | Derivative of the loss | How to read it |
|---|---|---|
| Policy logits | `p - π` | Too confident: lower it. Not enough: raise it. |
| Input of `tanh` | `2(v - z)(1 - v²)` | The error, dampened when `v` gets close to ±1 |
| Neuron of the last hidden layer | sum of the errors of both heads, weighted | Its share of the responsibility |
| Neuron of an earlier layer | sum of the errors of the next layer, weighted | Same, one layer below |
| Input of `ReLU` | the same if the neuron is active, otherwise 0 | A neuron that is off does not learn |

## One value per actor

In tic-tac-toe, what one wins, the other loses: it is a **zero-sum** game. Many problems are not. In a negotiation, a failure can cost both parties, and an agreement can benefit both. A single value cannot express that.

So the network can predict several values, and [`selfplay.NewActorNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewActorNet) assigns them to the actors:

```go
network, err := neural.New(inputs, []int{64}, actions, 2, rng) // 2 values
// handle err
net, err := selfplay.NewActorNet(network, 1, 2)         // actors, in playing order
```

- **The current actor always comes first.** The network sees each situation from the point of view of the side to move, and does not have to learn it twice.
- **The list of actors is explicit.** After a refusal, the same party makes a counter-offer: it plays twice in a row, and "the previous actor" is not the opponent.
- **The loss averages the value errors.** The policy thus keeps the same weight whatever the number of actors.

When the game does not name a winner, [`Net.Terminal`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Net.Terminal) gives the payoffs at the end of the game, for example [`negotiation.Evaluator{}`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Evaluator).

A network with one value ([`NewNet`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#NewNet)) refuses to learn if the payoffs are not opposite or if an actor plays twice in a row. Without this check, it would learn wrong payoffs with nothing to signal it.

The tests check learning on a small game where a company decides whether or not to enter a market. By self-play, the network finds the equilibrium (enter, then share the market) and predicts a positive payoff for both actors.

## Checking the gradients

A mistake here is sneaky: the program runs, the loss often goes down, but the network learns badly. One then suspects the MCTS, the settings or the data.

So we go back to the definition of a derivative. We move a single parameter by a small amount `h` and look at the loss:

```
derivative ≈ (L(θ + h) - L(θ - h)) / 2h
```

This is too slow for learning, because it takes two evaluations per parameter. But it is independent of backpropagation, so it is a good check. `TestGradient` compares **every** parameter this way, to within 10⁻⁷, including on real tic-tac-toe positions.

The check was itself checked: eight classic mistakes introduced on purpose (flipped sign, forgotten factor of 2, missing derivative of `tanh` or `ReLU`, ignored head, etc.) were all detected.

## Saving a network

Training can take hours. So [`Network`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural#Network) can be saved with `encoding/json`:

```go
data, err := json.Marshal(network)      // save
err = json.Unmarshal(data, &network)    // load back
```

- **The network loaded back is identical**, down to the last digit. It can be used right away, or continue learning: learning has no memory other than the weights.
- **The weights are not enough.** They do not say what each input means. So the network is saved in a larger structure, with the names of the inputs, the settings and the random seed.
- **A damaged file is refused**: missing weights, inconsistent dimensions, or a different version. Likewise, a network whose weights have diverged cannot be saved.

## What remains to be done

The network can imitate the table and generalizes to positions it has never seen: see [From memorizing to generalizing](imitation.md). It also learns on its own, by [self-play](auto-jeu.md).
