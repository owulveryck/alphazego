# Neural network architecture

> The project's [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural) package has no convolution: one hidden layer for tic-tac-toe, two for negotiation. See [A network and its gradients](../explanation/reseau-et-gradients.md). This page describes the original architecture.

Technical reference of the architecture used in AlphaGo Zero / AlphaZero.

| Word | In a few words |
|---|---|
| `C x H x W` | The shape of the input: C stacked grids, with H rows and W columns. For example, 3 x 3 x 3 for tic-tac-toe |
| Conv 3x3, 256 filters | 256 [convolutions](glossaire.md#convolution), each looking for a different pattern in squares 3 cells wide |
| BatchNorm | Brings the numbers back to a common scale between two layers, for more stable learning |
| ReLU, tanh, Softmax | Small computations applied to the results: see [ReLU and tanh](glossaire.md#relu-and-tanh), [Softmax](glossaire.md#softmax) |
| Residual block, *skip connection* | A stage that adds a correction to what it received, instead of recomputing everything |
| Linear | A layer where each output depends on all the inputs |
| Policy, Value | Which move to play, and who will win: see [Policy](glossaire.md#policy), [Value](glossaire.md#value) |

## Overview

```
Input [C x H x W]
       │
       v
  Conv 3x3, 256 filters
  BatchNorm
  ReLU
       │
       v
  ┌─────────────────┐
  │ Residual block x19│  (or x39 for the large version)
  │                  │
  │  Conv 3x3, 256   │
  │  BatchNorm        │
  │  ReLU             │
  │  Conv 3x3, 256   │
  │  BatchNorm        │
  │  + skip connection│
  │  ReLU             │
  └────────┬─────────┘
           │
     ┌─────┴──────┐
     │             │
     v             v
  Policy Head   Value Head
```

## Input tensor

### AlphaGo Zero (19x19 Go)

Dimensions: `[17][19][19]`

| Planes | Description | Number |
|---|---|---|
| `X_t, X_{t-1}, ..., X_{t-7}` | Current player's stones over the last 8 time steps | 8 |
| `Y_t, Y_{t-1}, ..., Y_{t-7}` | Opponent's stones over the last 8 time steps | 8 |
| `C` | Current player's color (constant plane: 1 if black, 0 if white) | 1 |

Each plane is a 19x19 binary matrix.

The history (8 time steps) lets the network detect **repetitions** and **ko** situations without encoding the rules explicitly.

### Tic-tac-toe (3x3) -- a minimal proposal

Dimensions: `[3][3][3]`

| Plane | Description |
|---|---|
| Plane 0 | Current player's positions (1 if occupied, 0 otherwise) |
| Plane 1 | Opponent's positions |
| Plane 2 | Current player (constant plane: 1.0 or 0.0) |

No history is needed for tic-tac-toe (no repetition is possible).

## Convolutional trunk (shared trunk)

### Initial layer

```
Conv2D(in=C, out=256, kernel=3x3, padding=1)
BatchNorm2D(256)
ReLU
```

The padding of 1 preserves the spatial dimensions: `[256][H][W]`.

### Residual blocks

Each residual block (He et al., 2016):

```
Input x ──────────────────────┐
    │                         │ (skip connection)
    v                         │
  Conv2D(256, 256, 3x3, pad=1)│
  BatchNorm2D(256)             │
  ReLU                        │
    │                         │
    v                         │
  Conv2D(256, 256, 3x3, pad=1)│
  BatchNorm2D(256)             │
    │                         │
    v                         │
  + ◄─────────────────────────┘
    │
    v
  ReLU
    │
    v
  Output
```

Number of blocks:
- AlphaGo Zero (standard version): **19 blocks**, 256 filters
- AlphaGo Zero (large version): **39 blocks**, 256 filters
- AlphaZero: **20 blocks**, 256 filters

To learn, the error must travel back through all the layers, and it weakens at each one: after 40, almost nothing is left. This is the **vanishing gradient**. The shortcut (*skip connection*) lets it through directly.

## Policy head

```
Trunk output [256][H][W]
       │
       v
  Conv2D(256, 2, 1x1)         ← reduction to 2 channels
  BatchNorm2D(2)
  ReLU
       │
       v
  Flatten → [2 × H × W]
       │
       v
  Linear(2 × H × W, action_size)   ← action_size = H×W+1 (Go) or H×W (tic-tac-toe)
       │
       v
  Softmax
       │
       v
  p ∈ R^action_size            ← probability distribution
```

For Go: `action_size = 362` (361 intersections + 1 pass)
For tic-tac-toe: `action_size = 9`

Illegal moves are **masked** before the softmax: their logit is set to -∞, and the remaining probabilities are renormalized.

## Value head

```
Trunk output [256][H][W]
       │
       v
  Conv2D(256, 1, 1x1)         ← reduction to 1 channel
  BatchNorm2D(1)
  ReLU
       │
       v
  Flatten → [H × W]
       │
       v
  Linear(H × W, 256)
  ReLU
       │
       v
  Linear(256, 1)
       │
       v
  tanh
       │
       v
  v ∈ [-1, 1]                 ← estimate of victory
```

The `tanh` keeps the output between -1 and +1:
- `v = +1`: certain win for the current player
- `v = 0`: even position
- `v = -1`: certain loss

## Training hyperparameters (AlphaGo Zero)

| Parameter | Value |
|---|---|
| Optimizer: how the weights are corrected | SGD with momentum 0.9: small steps, with a bit of momentum |
| Learning rate: the length of the steps | 0.01 (divided by 10 at 400k and 600k steps) |
| Batch size: the examples learned together | 2048 |
| L2 regularization: the penalty on large weights | c = 10⁻⁴ |
| MCTS iterations per move | 1600 |
| [Dirichlet noise](glossaire.md#dirichlet-noise) (α) | 0.03 |
| Weight of the noise (ε) | 0.25 |
| [Temperature](glossaire.md#temperature) (τ) | 1.0 for the first 30 moves, then → 0 |
| Self-play games | 4.9 million |
| Training time | 3 days |

## Sizing for tic-tac-toe

For a minimal network suited to tic-tac-toe:

| Parameter | AlphaGo Zero | Tic-tac-toe (suggestion) |
|---|---|---|
| Board size | 19x19 | 3x3 |
| Input planes | 17 | 3 |
| Convolutional filters | 256 | 32 |
| Residual blocks | 19-39 | 2-4 |
| Action size | 362 | 9 |
| MCTS iterations | 1600 | 100-400 |

A network this small can be trained in **a few minutes** on a CPU, which is ideal for experimenting.

## References

- He et al., "Deep Residual Learning for Image Recognition", CVPR 2016 -- ResNet architecture
- Ioffe & Szegedy, "Batch Normalization: Accelerating Deep Network Training", ICML 2015 -- BatchNorm
- Silver et al., "Mastering the game of Go without human knowledge", Nature 550, 2017 -- AlphaGo Zero architecture (Figure 2, Methods)
- Silver et al., "A general reinforcement learning algorithm that masters chess, shogi, and Go through self-play", Science 362, 2018 -- AlphaZero parameters
