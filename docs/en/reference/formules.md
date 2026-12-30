# Mathematical formulas

The formulas used in the project. Each one is first put into words, then followed by an example. The other terms are in [The words of the project](glossaire.md).

## UCB1 (Upper Confidence Bound 1)

**Origin**: Auer, Cesa-Bianchi & Fischer, "Finite-time Analysis of the Multiarmed Bandit Problem", Machine Learning 47, 2002.

### Context: the multi-armed bandit problem

A player faces K slot machines (bandits). On each turn, they choose a machine and observe a reward. The goal: maximize the total reward. The dilemma: exploit the machine that has paid the best so far, or explore the others?

### Formula

In words: the average obtained, plus a bonus for what has been tried little.

```
UCB1(i) = X̄ᵢ + C × √(ln(N) / nᵢ)
```

| Symbol | Meaning |
|---|---|
| `X̄ᵢ` | Average reward of arm `i` (exploitation) |
| `N` | Total number of draws (all machines together) |
| `nᵢ` | Number of draws of arm `i` |
| `C` | Exploration constant (theoretically `√2`) |
| `ln` | Natural logarithm |

### For example

After 100 trials, move A has an average of 0.6 over 60 trials, and move B an average of 0.4 over 10 trials:

```
A: 0.6 + √2 × √(ln(100) / 60) = 0.6 + 0.39 = 0.99
B: 0.4 + √2 × √(ln(100) / 10) = 0.4 + 0.96 = 1.36
```

The next trial goes to B. It is not as good for now, but we know too little about it to rule it out.

### Properties

- **Little regret**: regret is what was lost by not always choosing the best machine. With UCB1, it grows more and more slowly, like a logarithm. No method can do much better (Lai and Robbins bound).
- **Guaranteed exploration**: the term `√(ln(N) / nᵢ)` tends to infinity for an ignored arm, so each arm is tried infinitely often.
- **Convergence**: `X̄ᵢ` converges to the true average by the law of large numbers.

### Application to trees (UCT)

**Origin**: Kocsis & Szepesvari, "Bandit based Monte-Carlo Planning", ECML 2006.

UCT (Upper Confidence bounds applied to Trees) applies UCB1 at each node of the MCTS tree. The formula becomes:

```
UCT(s, a) = Q(s, a) + C × √(ln(N(s)) / N(s, a))
```

| Symbol | Meaning |
|---|---|
| `Q(s, a)` | Average value of action `a` in state `s`: `wins / visits` |
| `N(s)` | Number of visits of the parent node (state `s`) |
| `N(s, a)` | Number of visits of the child node (state after action `a`) |

**Implementation** (`mcts/ucb1.go`):

```go
avgReward := n.wins / float64(n.visits)                    // Q(s, a)
C := math.Sqrt(2)                                          // exploration constant
ucbValue := avgReward + C*math.Sqrt(
    math.Log(float64(n.parent.visits)) / float64(n.visits)) // full UCT
```

**Special case**: if `N(s, a) = 0`, UCB1 = +∞, which forces each action to be explored at least once.

---

## PUCT (Polynomial Upper Confidence Trees)

**Origin**: Rosin, "Multi-armed bandits with episode context", Annals of Mathematics and AI 61, 2011.
**Application to AlphaGo**: Silver et al., Nature 550, 2017.

### Formula

In words: the average obtained, plus a bonus. The bonus is large for a move the network recommends, and shrinks with each trial.

```
PUCT(s, a) = Q(s, a) + C_puct × P(s, a) × √N(s) / (1 + N(s, a))
```

| Symbol | Meaning |
|---|---|
| `Q(s, a)` | Average value of action `a` in state `s` |
| `P(s, a)` | Prior probability of action `a` according to the policy network |
| `N(s)` | Number of visits of the parent node |
| `N(s, a)` | Number of visits of the child node |
| `C_puct` | The curiosity setting, `cpuct` in the code. AlphaGo Zero uses about 1.5 to 2.5 |

### For example

After 100 trials, move A has an average of 0.2 over 50 trials, and a prior of 30%. Move B has never been tried, and its prior is 2%. With `C_puct` = 1.5:

```
A : 0,2 + 1,5 × 0,30 × √100 / (1 + 50) = 0,2 + 0,09 = 0,29
B : 0   + 1,5 × 0,02 × √100 / (1 + 0)  = 0   + 0,30 = 0,30
```

The next trial goes to B, narrowly. With `C_puct` = 0.5, it would be 0.23 against 0.10: the search would insist on A. **The larger `C_puct` is, the more curious the search.**

### Differences with UCT

| Aspect | UCT | PUCT |
|---|---|---|
| Prior | None (uniform exploration) | `P(s, a)` from the policy network |
| Exploration term | `√(ln N(s) / N(s, a))` | `√N(s) / (1 + N(s, a))` |
| Unvisited node | Score = +∞ | Score = `C_puct × P(s, a) × √N(s)` |
| Growth of exploration | Logarithmic | Polynomial (faster) |
| Source of knowledge | Pure statistics | Learning + statistics |

### Behavior of the prior

The prior `P(s, a)` dominates when `N(s, a)` is small:

```
N(s, a) = 0  →  PUCT = Q + C × P(s,a) × √N(s)           (full prior)
N(s, a) → ∞  →  PUCT ≈ Q + C × P(s,a) × √N(s) / N(s,a)  (diluted prior)
```

With enough visits, the term `Q(s, a)` dominates and the prior no longer has any influence. This means that even if the network is wrong about a move, MCTS will end up correcting the error thanks to the simulations.

### Adaptive C_puct (AlphaZero)

In the final version of AlphaZero, curiosity increases a little with the number of visits. This project keeps a fixed value.

```
C_puct(s) = log((1 + N(s) + C_base) / C_base) + C_init
```

with `C_base = 19652` and `C_init = 1.25`. For example, `C_puct` is 1.25 at first, and 1.66 after 10,000 visits.

### Q value: average or best move

By default, `Q(s, a)` is the average of the values of all the trials that went through `a`, as in AlphaZero. With the [`mcts.WithBestMoveBackup()`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#WithBestMoveBackup) option, the value of a state is that of its best visited child, for the actor `i` who chooses there:

```
V(s) = V(s·a*)   with   a* = argmax_a V_i(s·a),  N(s, a) > 0
```

`V` contains one value per actor: they all take over the one of child `a*`. For the trade-offs between the two, see [Self-play](../explanation/auto-jeu.md).

---

## Adding Dirichlet noise at the root

**Goal**: guarantee exploration even when the policy network is very confident.

In words: a bit of chance is added to the priors, so that the program sometimes tries a move the network rules out. This is only done at the root of the tree, and only during training:

```
P(s, a) = (1 - ε) × p_a + ε × η_a
```

| Symbol | Meaning |
|---|---|
| `p_a` | Raw prior from the policy network |
| `η_a` | Noise drawn from Dir(α) (Dirichlet distribution) |
| `ε` | Weight of the noise (AlphaGo Zero: ε = 0.25) |
| `α` | Dirichlet parameter (Go: α = 0.03, chess: α = 0.3) |

**For example**, a move has a prior of 2%, and receives 40% of the noise. With `ε = 0.25`, it goes up to `0.75 × 2 + 0.25 × 40`, that is 11.5%: it now has a real chance of being tried.

The smaller `α` is, the more the noise is concentrated on a few moves. It is chosen according to the number of permitted moves: `α ≈ 10 / average_number_of_moves`.

---

## Training loss function

The *loss* is the network's error score: 0 would be perfect. Training tries to reduce it:

```
L = (z - v)² - π^T × log(p) + c × ||θ||²
```

| Term | Meaning |
|---|---|
| `(z - v)²` | The error on the result: `z` is what happened (1, 0 or -1), `v` what the network announced |
| `-π^T × log(p)` | The error on the moves: `π` is each move's share of the trials in the search, `p` the chance the network gave it ([cross-entropy](https://en.wikipedia.org/wiki/Cross-entropy)) |
| `c × \|\|θ\|\|²` | A small penalty on large weights `θ` (c = 10⁻⁴ in AlphaGo Zero) |

**For example**, the network announced 0.2, and the game is won: `(1 - 0.2)²`, that is 0.64. It gave 50% to the move the search always chose: `-log(0.5)`, that is 0.69. Its loss is 1.33, not counting the penalty.

The MCTS policy `π` is computed from the visit counts:

```
π(a) = N(s, a)^(1/τ) / Σ_b N(s, b)^(1/τ)
```

where `τ` is a **temperature** parameter:
- `τ = 1`: proportional to the visits (exploration, used at the start of the game)
- `τ → 0`: selects the most visited move (exploitation, used at the end of the game)

**For example**, two moves received 80 and 20 visits. With `τ = 1`, they are played 80% and 20% of the time. With `τ = 0.5`, 94% and 6%. With `τ` close to 0, the first one is always played.

---

## Rubinstein's split

**Origin**: Rubinstein, ["Perfect Equilibrium in a Bargaining Model"](https://doi.org/10.2307/1912531), Econometrica 50, 1982.

In words: two people split a sum by making offers in turn, without a limit. Each refusal makes everyone lose value. Which split should be offered so that it is accepted right away?

```
share of the one who starts = (1 - δB) / (1 - δA × δB)
```

`δA` and `δB` are each side's patience, between 0 and 1: with 0.9, what you get on the next turn is only worth 90%.

**Why.** A wants to leave B just enough for them to accept. Let `x` be A's share when A makes the offer, and `y` B's share when B makes it. B accepts if they receive as much as by waiting for their turn, and likewise for A:

```
1 - x = δB × y        1 - y = δA × x
```

Replacing `y` in the first equation gives the formula.

**For example**, with equal patience (0.9 and 0.9), A gets `0.1 / 0.19`, that is 53%: starting gives a small advantage. If B is in a hurry (0.6), A gets `0.4 / 0.46`, that is 87%.

The formula assumes that nobody has an attractive fallback option. With a limited number of offers, the result changes: see [Negotiating with MCTS](../explanation/negociation.md#the-exact-equilibrium).

---

## Seller's formula

**Origin**: invented for this project, from common sense. It is not a known law, and [real sellers do not follow it](../explanation/vraies-negociations.md#is-the-invented-seller-realistic).

In words: the [simulated seller](../explanation/vendeur-inconnu.md#the-simulated-seller) has a secret minimum price. At each offer, three calculations give their answer: how far they are willing to go down, which price they ask, and the risk that they leave.

```
revised minimum   = minimum - anchoring × (minimum - first offer)
price asked       = current price - concession × (current price - revised minimum)
risk of breakdown = impatience + offense × (minimum - offer) / minimum
```

They accept if the offer reaches the price they were about to ask. An offer above their minimum has no anchoring effect and does not offend them. At the last offer, they go straight to their revised minimum.

**For example**, the item is listed at €1,000, the seller's secret minimum is €800, and the first offer is €400:

| Calculation | With the default settings | Result |
|---|---|---|
| Revised minimum | 800 - 0.3 × (800 - 400) | €680 |
| Price asked | 1,000 - 0.4 × (1,000 - 680) = €872, rounded up to the next €50 step | €900 |
| Risk of breakdown | 5% + 0.5 × (800 - 400) / 800 | 30% |

It has seven settings, gathered in [`Habits`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits): the two limits of the minimum price, anchoring, concession, impatience, offense, and the noise in their answers. [Each step is explained here](../explanation/vendeur-inconnu.md#the-sellers-formula-step-by-step).

## References

- Auer, Cesa-Bianchi & Fischer, "Finite-time Analysis of the Multiarmed Bandit Problem", Machine Learning 47, 2002 -- UCB1
- Kocsis & Szepesvari, "Bandit based Monte-Carlo Planning", ECML 2006 -- UCT
- Rosin, "Multi-armed bandits with episode context", Annals of Mathematics and AI 61, 2011 -- PUCT
- Silver et al., "Mastering the game of Go without human knowledge", Nature 550, 2017 -- PUCT applied, with Dirichlet noise and the loss function
- Silver et al., "A general reinforcement learning algorithm that masters chess, shogi, and Go through self-play", Science 362, 2018 -- Adaptive C_puct
