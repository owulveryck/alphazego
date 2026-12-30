# What is an ActorID?

## The intuition

An [`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID) is the number of a **decider**. For example, in tic-tac-toe, 1 for X and 2 for O. The word "player" is used by convention, but the idea is broader. Depending on the domain, it stands for very different things:

| Domain | ActorID stands for | Concrete example |
|---------|-----------------|-----------------|
| Board game | A player | Player X in tic-tac-toe |
| Negotiation | A party | The buyer, the seller |
| Medical diagnosis | A decider | The doctor, the patient |
| Planning | An actor | The planner |
| Verification | A role | The system, the attacker |

What all these cases have in common: at each step, **a decider acts**, then the problem moves on to the next step.

## ActorID in the code

In the framework, [`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID) is a distinct type based on `int`:

```go
type ActorID int
```

This choice is deliberate:

- **Distinct type**: prevents confusion with other `int`s in the code (the compiler refuses to mix them)
- **Negative values possible**: `Stalemate = -1` can never collide with a positive player identifier
- **No separate Result type**: [`Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate) returns an `ActorID` — the winner, or [`Undecided`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Undecided)/[`Stalemate`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Stalemate)

The predefined constants:

```go
const (
    Undecided   ActorID = 0   // game in progress / empty square
    Stalemate ActorID = -1  // draw
    Nature    ActorID = -2  // nobody decides: what follows is drawn at random
)
```

Positive numbers are free: each problem names its own, such as [`tictactoe.Cross`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/board/samples/tictactoe#Cross) (1) or [`haggling.Buyer`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Buyer) (1).

## How MCTS uses ActorIDs

The MCTS engine knows almost nothing about the players. It knows only two things:

1. **Who must act now?** → `CurrentActor() ActorID`
2. **Who acted to get here?** → `PreviousActor() ActorID`

That is all. MCTS does not know the number of players, does not know how they alternate, and does not know what their identifiers mean. It uses these two pieces of information for one single thing: **crediting wins to the right player** during backpropagation.

```
Node: CurrentActor = 2, PreviousActor = 1
        → Player 1 made the move leading here.
        → If Evaluate() returns Actor1,
          this node gets +1 win.
```

## The convention: Evaluate = the winner's ActorID

The framework uses a simple convention to link players and results:

> **When a player wins, [`Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate) returns their [`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID).**

This is what backpropagation checks:

```go
if result == n.state.PreviousActor() {
    n.wins += 1   // the player who moved here won
}
```

This convention works for any number of players. Whether the game has 1, 2 or 10 players, the comparison `result == playerID` remains valid. And since `Stalemate = -1`, there is never a collision with a player identifier.

## One player, two players, N players

### 2 players (reference case)

Tic-tac-toe is the classic case. Two players alternate: when one has played, it is the other's turn. The turn logic is trivial: `PreviousActor = 3 - CurrentActor` (since `3 - 1 = 2` and `3 - 2 = 1`).

In this case, the game is **zero-sum**: what one wins, the other loses. So a single value is enough for both: if X expects 0.6, O expects -0.6.

### 1 player

A problem with a single player (planning, optimization) can be modeled: the only player explores a tree of decisions. [`CurrentActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.CurrentActor) and [`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor) always return the same player. MCTS explores the tree as usual, and backpropagation always credits the same player.

### N players

For N > 2, each implementation of [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) defines its own turn logic through `PreviousActor()`. The pure MCTS path (rollouts + discrete backpropagation) works directly. So does the AlphaZero path: the evaluator gives a value to each player, for example `{A: 0.6, B: -0.3, C: -0.3}`.

## Why not a richer Player interface?

One could imagine a `Player` type with methods (name, color, strategy...). The choice of a simple named `int` is deliberate:

- **No coupling**: MCTS depends on no player structure
- **Performance**: the comparisons `result == playerID` are integer comparisons
- **Flexibility**: any problem can assign identifiers as it likes
- **Simplicity**: less code, less API surface, fewer bugs

The rich meaning (player name, color, strategy) lives in the implementation of [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State), not in the [`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID) type itself.

## `decision.ActorID` vs AI agent

The word "agent" has two meanings that overlap in AI research projects:

| | [`decision.ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID) | AI agent |
|---|---|---|
| **Nature** | An identifier (`int`) | An autonomous system |
| **Question** | "Whose turn is it?" | "Who decides?" |
| **Examples** | `Cross = 1`, `Circle = 2` | A human, an MCTS, an LLM (language model) |

An `ActorID` is a **role** in the problem. An AI agent is the **system** that fills this role. The framework makes no distinction: it sees roles that alternate, whatever goes on "in the head" of each role.

In tic-tac-toe, for example:

```
Game of tic-tac-toe
│
├── Role 1 (ActorID = 1) ← filled by: Human
│   └── decides alone (intuition, thinking)
│
└── Role 2 (ActorID = 2) ← filled by: MCTS agent
    │
    ├── Search mechanism: MCTS (explores the tree)
    │
    └── Evaluator (sub-agent)
        ├── Policy: "which paths are promising?"
        └── Value: "are we off to a good or a bad start?"
```

The human and the MCTS each fill one `ActorID`, but they are two very different agents. One thinks, the other computes. The framework treats them identically.

## The Evaluator as a sub-agent

Two words to know. The **policy** is an opinion on the moves: "92% for the center". The **value** is an opinion on the situation, from -1 (lost) to 1 (won). [All the words](../reference/glossaire.md).

The MCTS agent is an **orchestrator**: it "understands" nothing about the problem. It systematically explores a tree of possibilities by repeating selection, expansion, evaluation, backpropagation. The intelligence comes from the [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator), which is a specialized sub-agent.

AlphaZero's `Evaluator` is actually **two sub-agents merged** into a single neural network with two heads:

| Sub-agent | Question | Output | Role in MCTS |
|------------|----------|--------|-------------------|
| **Policy** | "Where should we look?" | Probability distribution over the moves | Guides exploration (priors in PUCT) |
| **Value** | "How are things looking?" | Score in [-1, 1] | Replaces the random rollout |

In AlphaZero, these two sub-agents share a network (for performance reasons: the deep layers are used by both). But conceptually, nothing prevents separating them:

- An **LLM** that suggests leads (policy) — "what are the most natural continuations?"
- **Another LLM** (or the same one with a different prompt) that evaluates situations (value) — "does this reasoning hold up?"
- A **human expert** who gives their intuition (value) — "this position looks strong to me"
- A **statistical model** that estimates probabilities (policy) — "historically, this move is played 40% of the time"

The `Evaluator` interface is the injection point: MCTS provides the search mechanism, the Evaluator provides the intelligence. Changing the Evaluator changes the intelligence without touching the search.

## MCTS as a reasoning engine

The framework is not specific to games. Pushing the abstraction further, it can drive a **tree-search reasoning system** — the idea behind modern reasoning models (Tree of Thoughts, LLM-guided search).

### The mapping

| Framework | Board game | LLM reasoning |
|-----------|---------------|---------------------|
| [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State) | Board position | Partial context (prompt + reasoning in progress) |
| [`CurrentActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.CurrentActor) | Active player | The generator (or alternating generator/critic) |
| [`PossibleMoves()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PossibleMoves) | Legal moves | Possible continuations (next reasoning steps, tool calls, blocks of text) |
| [`Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate) | Win/draw/in progress | Is the answer complete and satisfactory? |
| `Evaluator.policy` | Priors on the moves | "Which continuations are most likely to lead to a good answer?" |
| `Evaluator.value` | Estimate of the position | "Is this partial reasoning on the right track?" |

### How it works

A language model writes from left to right, one piece of a word (*token*) after another, without going back. Here, we explore a **tree of reasonings**:

1. **Generate several continuations** — the LLM produces K alternative completions (leaving some room for chance). This is `PossibleMoves()`.
2. **Evaluate each one** — a second call to the LLM (or a critic model) estimates the quality of the partial reasoning. This is `Evaluator.value`.
3. **Choose the most promising one** — MCTS uses PUCT to balance exploration and exploitation.
4. **Go deeper** — generation continues from the chosen branch.
5. **Keep the best path** — after N iterations, MCTS returns the most visited continuation.

### Generator vs critic: a two-agent game

The "two-player" aspect takes on an unexpected meaning here. Reasoning can be modeled as a game between:

- **Agent 1 — the generator**: proposes reasonings, tries to build a convincing answer
- **Agent 2 — the critic**: challenges the reasonings, looks for flaws and inconsistencies

MCTS balances the two perspectives. The generator explores widely (exploration); the critic forces solid leads to be examined further (exploitation). The result is a reasoning that has survived cross-examination.

The LLM itself can play every role:

| Role in the framework | How the LLM implements it |
|------------------------|----------------------------|
| `PossibleMoves()` | Generate K alternative completions (sampling) |
| `Evaluator.policy` | Log-probabilities of the tokens (which continuation is natural?) |
| `Evaluator.value` | Self-evaluation ("is this reasoning consistent?") |
| `Evaluate()` | Stopping criterion ("is the answer final and correct?") |

### What the framework brings

MCTS does not bring intelligence — it brings **rigor in exploration**. An LLM alone generates a linear reasoning. An LLM guided by MCTS explores a tree of reasonings, backtracks when a branch is bad, and converges toward the most robust path. It is the difference between "thinking out loud" and "thinking methodically".

## Summary

```
ActorID                A role (distinct int identifier)
Undecided (0)          Game in progress / empty square
Stalemate (-1)         Draw (never collides with a player)
Nature (-2)            Nobody decides: what follows is drawn at random
CurrentActor()         Which role must act?
PreviousActor()        Which role acted to get here?
Evaluate() == ActorID  This role won
Evaluator              Sub-agent that provides policy + value
MCTS                   Orchestrator that provides the search mechanism
```

[`ActorID`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ActorID) is the simplest brick of the framework: an identifier that MCTS handles without trying to understand what it represents. The intelligence is in the [`Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#Evaluator). The search is in MCTS. The domain is in the implementation of [`State`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State). Whether the problem is a board game, a negotiation, or LLM reasoning, the mechanism is the same.
