# AlphaGo and neural networks

## The fundamental problem

In Go, a player has on average **250 possible moves** (this is the *branching factor*), and a game lasts more than **200 moves**. By comparison, tic-tac-toe has at most 9 possible moves, and 9 moves per game. The complete game tree contains about 10^170 positions -- more than the number of atoms in the observable universe.

[Pure MCTS](mcts.md) cannot handle this complexity. Its games played at random (*rollouts*) teach almost nothing, and its uniform exploration wastes time on absurd moves that a human player would rule out instantly.

AlphaGo's breakthrough: using [**neural networks**](../reference/glossaire.md#neural-network) to give MCTS an "intuition". A good player does not look at all 250 moves: they immediately see four or five interesting ones.

This page tells the story of AlphaGo. The technical words are explained in [The words of the project](../reference/glossaire.md).

## AlphaGo's two brains

AlphaGo uses two functions learned by a neural network:

```
                    Board state (tensor)
                         │
                   ┌─────┴─────┐
                   │  Shared    │
                   │  convolu-  │  Residual blocks (ResNet)
                   │  tional    │  3x3 convolutions
                   └─────┬─────┘
                    ┌────┴────┐
                    │         │
              ┌─────┴───┐ ┌──┴─────┐
              │ Policy   │ │ Value  │
              │ head     │ │ head   │
              │ (p)      │ │ (v)    │
              └─────┬───┘ └──┬─────┘
                    │         │
           Probability     Scalar
           distribution    v ∈ [-1, 1]
           over the moves
```

### Policy network (p) -- "Which moves are promising?"

The policy network takes a board state and produces a **probability distribution** over all legal moves. For Go: a vector of 362 values (361 intersections + pass).

A simplified example for tic-tac-toe:

```
Position:         Policy:
 X | O | .        p = [0, 0, 0.15,
 . | X | .             0.05, 0, 0.20,
 . | . | O             0.10, 0.05, 0]
                        ↑
                   probability of playing each square
```

This vector replaces uniform exploration in MCTS. Instead of trying all moves with the same priority, the algorithm first explores the moves with a high probability.

**Role in MCTS**: guides **selection** through the PUCT formula (see [From MCTS to AlphaZero](de-mcts-a-alphazero.md)).

### Value network (v) -- "Who will win?"

The value network takes a board state and produces a **scalar** between -1 and +1, estimating how likely the current player is to win.

- `v = +1`: the current player certainly wins
- `v = 0`: even position
- `v = -1`: the current player certainly loses

**Role in MCTS**: replaces the **random rollout**. Instead of playing moves at random until the end, we ask the network "who wins from this position?".

## Why convolution?

The Go board (or the tic-tac-toe one) is a **2D grid**, exactly like an image. A **convolution** is a small computation repeated everywhere on the grid, to spot the same pattern wherever it is. For example, in a photo, a filter that detects edges. It works well for two reasons:

### Spatial locality

Patterns in Go are local. An "eye" (a surrounded empty point), an "atari" (a group about to be captured) or a "ladder" (a chase) are drawings made of neighboring stones. A 3x3 convolution captures exactly these neighborhood relations.

```
3x3 filter detecting        Applied to the board:
an atari pattern:
                             . . . . .
  0  1  0                   . X O . .
  1 -1  0       ──►         . X ● . .  ← the filter "sees" the atari
  0  0  0                   . . . . .
```

### Translation invariance

A pattern that works in a corner of the board also works in the center. The convolution shares its weights over the whole grid, so the network learns the pattern **only once** and recognizes it everywhere.

### Detailed convolutional architecture

See [Neural network architecture](../reference/architecture-reseau.md) for the technical details (input tensors, residual blocks, dimensions).

## Representing the board as a tensor

A network only reads numbers. So the board is translated into several grids of 0s and 1s, one per question: "where are my stones?", "where are the other player's?". These stacked grids form a **tensor**, an array of numbers with three dimensions:

For AlphaGo Zero (19x19 Go):

| Plane | Content | Number |
|---|---|---|
| Current player's stones (t, t-1, ..., t-7) | Binary positions | 8 |
| Opponent's stones (t, t-1, ..., t-7) | Binary positions | 8 |
| Current player's color | Constant plane (0 or 1) | 1 |
| **Total** | | **17** |

So the input tensor has dimension `[17][19][19]`.

For tic-tac-toe, one could use:

| Plane | Content | Number |
|---|---|---|
| Current player's positions | Binary 3x3 | 1 |
| Opponent's positions | Binary 3x3 | 1 |
| Current player | Constant plane | 1 |
| **Total** | | **3** |

Input tensor: `[3][3][3]` -- enough for a minimal network.

## The evolution: AlphaGo, AlphaGo Zero, AlphaZero

### AlphaGo (2016) -- Silver et al., Nature

- **Two separate networks**: policy (13 CNN layers) and value (13 CNN layers)
- Policy pre-trained by **supervised learning**, that is, by imitating examples: 30 million positions taken from human games
- Refined by **reinforcement learning**, that is, by playing and keeping what wins
- Simulation = a **mix** of random rollout + value network: `v_final = λ * v_network + (1-λ) * v_rollout`
- Beat Lee Sedol 4-1

### AlphaGo Zero (2017) -- Silver et al., Nature

- **A single network with two heads** (policy + value share the trunk)
- **No human data**: trained only by playing against itself (*self-play*), starting from nothing
- **No rollout**: the value network alone replaces the simulation
- **ResNet** architecture: each stage of the network adds a correction to the previous one, which makes it possible to stack many
- Beat AlphaGo 100-0

### AlphaZero (2018) -- Silver et al., Science

- Same architecture as AlphaGo Zero
- **Generalized** to three games: Go, chess, shogi
- No game-specific knowledge except the rules
- Beat Stockfish (chess) and Elmo (shogi) starting from scratch

### MuZero (2020) -- Schrittwieser et al., Nature

- No longer even needs the **rules of the game**
- Learns an **internal model** of the environment (dynamics network)
- Three networks: representation, dynamics, prediction
- Also works on Atari games (not only board games)

```
AlphaGo          AlphaGo Zero       AlphaZero          MuZero
(2016)           (2017)             (2018)             (2020)
    │                │                  │                  │
    │ Supervised +   │ Self-play        │ Generalized      │ Learns the
    │ rollouts       │ without rollout  │ to 3 games       │ rules too
    │ 2 networks     │ 1 network        │                  │ 3 networks
    │                │ ResNet           │                  │
    └──────► improved ──────► generalized ─────► abstracted ─►
```

## The training cycle

AlphaZero learns by **iterative self-play**:

```
  ┌─────────────────────────────────────────┐
  │                                         │
  v                                         │
Network (v0) ──►  Self-play with MCTS   ──►  Training data
                   (MCTS uses the             │
                    current network)          │
                                               v
                                         Train the network
                                         on the games played
                                               │
                                               v
                                         Network (v1) ──► ...
  │                                         │
  └─────────────────────────────────────────┘
```

For each self-play game:
1. MCTS (guided by the current network) chooses the moves
2. For each position we store: `(state, MCTS_policy, final_result)`
3. We train the network so that:
   - its **policy** imitates the moves chosen by the search
   - its **value** predicts the final result

The two errors are combined into a single score, the [loss](../reference/formules.md#training-loss-function).

The MCTS policy is **better** than the network's raw policy (because it searches), so the network learns to imitate an improved version of itself. It is a virtuous circle.

## References

- Silver et al., "Mastering the game of Go with deep neural networks and tree search", Nature 529, 2016 -- AlphaGo
- Silver et al., "Mastering the game of Go without human knowledge", Nature 550, 2017 -- AlphaGo Zero
- Silver et al., "A general reinforcement learning algorithm that masters chess, shogi, and Go through self-play", Science 362, 2018 -- AlphaZero
- Schrittwieser et al., "Mastering Atari, Go, Chess and Shogi by Planning with a Learned Model", Nature 588, 2020 -- MuZero
- He et al., "Deep Residual Learning for Image Recognition", CVPR 2016 -- ResNet
