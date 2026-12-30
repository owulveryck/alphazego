# Negotiating with MCTS

Two people have to split a sum. Each wants the bigger share, but if they do not agree, both lose. That is the difference with tic-tac-toe, where one wins what the other loses.

The [`decision/samples/negotiation`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation) package describes this problem. Its exact solution is known: so we can measure whether the program negotiates well. The technical words are explained along the way, and gathered in [The words of the project](../reference/glossaire.md#negotiation).

> **What this model optimizes**: the share each side gets of a known sum, when both play their best.
>
> **What you should not ask of it**: how a real seller speaks, or how to negotiate a contract with several clauses, for example a price, a deadline and a warranty. Economists call this splitting of a sum *bargaining*.

## The model

Two parties, A and B, have something to split: for example €1,000, in slices of €100. This is the **alternating offers** model: each side makes an offer in turn.

1. A offers a split: "8 slices for me, 2 for you". It is written 8/2.
2. B accepts, and it is over. Or they refuse, and make their own offer: "rather 5/5".
3. When no offer is left, there is no agreement. Each side falls back on its **BATNA**, what it will do if the negotiation fails. For example, B has another client, who would bring them €150.

Four settings describe the situation:

| Parameter | Meaning | For example |
|---|---|---|
| [`Units`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Params.Units) | Into how many parts the value is divided | 10: for €1,000, the negotiation moves in steps of €100 |
| [`MaxRounds`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Params.MaxRounds) | Maximum number of offers | 3: A offers, then B, then A one last time |
| [`Discount`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Params.Discount) | Patience: what an agreement is still worth after each refusal | 0.9: 8 parts are worth 8 right away, 7.2 after one refusal, 6.5 after two |
| [`BATNA`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Params.BATNA) | The payoff without an agreement, which does not shrink over time | 0.15: the other client brings 1.5 parts. Accepting only 1 would be a mistake |

This model comes from economics: [Ståhl in 1972, then Rubinstein in 1982](#references).

## The exact equilibrium

What would two perfect negotiators do? The answer is called an **equilibrium**: a way of playing where nobody gains by changing alone.

But an equilibrium can rest on a bluff. For example, B warns: "below €500, I refuse". If A believes them, A offers €500 each, and the deal is done.

Should A believe it? Imagine reaching the very last offer, with A leaving €200 to B. After two refusals, these €200 are only worth €162. What will B do?

| B's choice | What they get |
|---|---|
| Accept | €162 |
| Refuse, as announced | €150, with their other client |

B will accept: keeping their word would cost them €12. Their announcement was a bluff. A can do this calculation, so A does not believe it.

An equilibrium **without bluff** is called a **subgame perfect equilibrium**. A subgame is what remains of the negotiation from a given step: for example, the last offer and its answer. "Perfect" means that at each step, each side does what pays them the most at that moment, whatever they announced before.

This equilibrium can be computed exactly, because everyone sees everything and the sides take turns. We start from the end: what would happen at the last offer? Knowing that, at the one before? And so on back to the first. This is **backward induction**. Here is the calculation for €1,000 and three offers. Each side has a patience of 0.9 and another client at €150:

| Offer | Who offers | What would the other get by refusing? | Split A/B |
|---|---|---|---|
| 3, the last | A | B would have €150, with their other client. So they accept €200, which are still worth 162. But not €100, which are now worth only 81 | 800/200 |
| 2 | B | A would have €800 at offer 3, which would now be worth only 648. So they accept €800 now, which are worth 720. But not €700, which are worth only 630 | 800/200 |
| 1 | A | B would have €200 at offer 2, which would now be worth only 180. So they accept €200 right away | **800/200** |

So the agreement is immediate: €800 for A, €200 for B. A has the advantage because A would make the last offer. The [`Equilibrium()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation.Equilibrium) function does this calculation.

### And what if they could negotiate forever?

Nobody has the last offer any more, and only patience counts. The share of the side that starts is given by **[Rubinstein's formula](../reference/formules.md#rubinsteins-split)**, where `δ` is each side's patience:

```
A's share = (1 - δB) / (1 - δA × δB)
```

| A's patience | B's patience | A's share |
|---|---|---|
| 0.9 | 0.9 | 53% |
| 0.9 | 0.6: B is in a hurry | 87% |
| 0.6: A is in a hurry | 0.9 | 22% |

**The one who can wait gets more.** The tests check that `Equilibrium()` matches this formula with 300 possible offers. [Where it comes from](../reference/formules.md#rubinsteins-split).

## Connecting negotiation to the engine

In tic-tac-toe, the end names a winner. Here, it gives each side a payoff: for example, €800 for A and €200 for B. So there is no winner to name, and [`Evaluate()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.Evaluate) answers [`Stalemate`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#Stalemate), "a draw".

Is that enough to choose a good offer? It all depends on how the engine scores the endings:

- **[`NewMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewMCTS)** only knows the answer of `Evaluate()`: 1 for a win, 0.5 for a draw, 0 for a loss.
- **[`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS)** can ask an evaluator for the score. Here, it is [`negotiation.Evaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Evaluator), which gives the real payoffs through the [`TerminalEvaluator`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#TerminalEvaluator) interface.

Here is the score A receives, for the same endings:

| How the negotiation ends | With `NewMCTS` | With `NewAlphaMCTS` |
|---|---|---|
| A gets €800 | 0.5 | 0.8 |
| A gets €200 | 0.5 | 0.2 |
| No agreement, A falls back on their other client | 0.5 | 0.15 |

Inside the engine, the scores of `NewAlphaMCTS` go from -1 to 1: 0.8 becomes 0.6 there, and 0.2 becomes -0.6. The order stays the same.

For `NewMCTS`, getting €800 or €200 is the same thing: a draw. No offer looks better to it than another, and it can learn nothing from its trials.

This shows when A is left with a single offer, with 10,000 trials to choose among 11 splits, from 0/10 to 10/0. `NewMCTS` tries each split 909 or 910 times: it has no preference. `NewAlphaMCTS` spends 9,759 of them on the 7/3 split. **So to negotiate, you need `NewAlphaMCTS`.**

After a refusal, the same party acts twice in a row: it refuses, then makes an offer. The engine accepts this, because at each step it asks who has just acted, with [`PreviousActor()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#State.PreviousActor).

## What MCTS finds

[MCTS](mcts.md) does not know the equilibrium. It tries sequences of offers and answers, and keeps the ones that pay. An **iteration** is one of these trials.

Here is its first offer for A, with the settings above. Its curiosity setting, [`cpuct`](../reference/glossaire.md#cpuct), is 1.5: it balances the trials between the offers that already work and those we know little about.

| Possible offers | Equilibrium | 10,000 iterations | 100,000 | 1,000,000 | 10,000,000 |
|---|---|---|---|---|---|
| 1 | 8/2 | 7/3 | 7/3 | 8/2 | 8/2 |
| 2 | 2/8 | 4/6 | 4/6 | 3/7 | 3/7 |
| 3 | 8/2 | 5/5 | 5/5 | 6/4 | 6/4 |
| 5 | 7/3 | 6/4 | 5/5 | 5/5 | 5/5 |

MCTS gets closer to the equilibrium, but very slowly. Its splits close to 50/50 do not reflect a sense of fairness: they are an exploration flaw.

An ambitious offer, such as 8/2, only pays if B accepts it. But at first, the search tries all of B's answers, including refusal. The average of this offer drops, and the search turns away from it before understanding that B would accept. ([PUCT](../reference/glossaire.md#puct), the formula that chooses the next trial, relies on these averages.) The effect adds up with each offer.

## Why a network would help

A network can give the search two kinds of hints:

- **values**: what a situation is worth. For example, "here, A can hope for 0.65";
- **priors**: which offers to try first. For example, "start with 8/2".

Which would help the most? To find out, we cheat: we give the search the right hints, taken from the equilibrium. A's first offer, with 10,000 iterations:

| Possible offers | Equilibrium | No hint | Exact values | Priors only | Values and priors |
|---|---|---|---|---|---|
| 1 | 8/2 | 7/3 | 7/3 | 8/2 | 8/2 |
| 2 | 2/8 | 4/6 | 4/6 | 3/7 | 3/7 |
| 3 | 8/2 | 5/5 | 5/5 | 7/3 | 7/3 |
| 5 | 7/3 | 6/4 | 6/4 | 6/4 | 7/3 |

Here the priors give a 50% chance to the best move. They help more than the values: the difficulty is mostly knowing **what to try**. In AlphaZero, that is the role of the policy, the network's instinct: see [From MCTS to AlphaZero](de-mcts-a-alphazero.md).

These priors can be learned without knowing the solution, by playing against oneself: with a table that remembers each situation of a single negotiation (see [Self-play](auto-jeu.md)), or with one network for all of them.

## A network that learns to negotiate

A table learns one specific negotiation. If B's patience changes, it no longer knows anything. So the [`exp/bargaining`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/bargaining) package trains a network on a **family** of negotiations: for each game, the number of offers (1 to 4), the patience (0.5 to 1) and the BATNA (0 to 0.4) of each side are drawn at random. For example: two offers, A in a hurry (0.6), B patient (0.95) with a good fallback option (0.3).

[`Features()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation.Features) describes the situation in 16 numbers, from the point of view of the side to move: must it answer or make an offer, how many offers are left, and for each party its patience, what an agreement is worth now or on the next turn, its BATNA, and what the pending offer brings it. The network has 13 outputs for the moves (keep 0 to 10 units, accept, refuse) and two values, one per party.

The exact equilibrium is only used to grade the network, never to train it. First offer in 300 negotiations **never seen before**, with 200 search iterations and three [seeds](../reference/glossaire.md#seed), that is, three independent training runs:

| | Offers identical to the equilibrium | Average loss |
|---|---|---|
| MCTS without a network | 46% | 7.5 points |
| One [layer](../reference/glossaire.md#hidden-layer) of 64 neurons, after 10,000 games, alone | 54 to 60% | 4.9 to 5.9 points |
| One layer of 64 + MCTS | 72 to 74% | 2.8 to 3.2 points |
| Two layers of 64, after 10,000 games, alone | 59 to 65% | 4.3 to 4.5 points |
| **Two layers of 64 + MCTS** | **75 to 76%** | **2.3 to 2.6 points** |

The loss is what A misses out on because of a bad offer. One point is 1% of the value to be split: for €1,000, €10. With two layers and MCTS, one offer in four is wrong, and costs 10 points on average, that is one part.

- **The network generalizes**: it copes with negotiations it has never seen, without ever having been given a solution.
- **The search remains useful.** It corrects some of the network's mistakes, as in tic-tac-toe.
- **It levels off around 5,000 to 7,500 games.** The same two-layer network, trained on the exact solutions of 1,500 negotiations, reaches about 87% with MCTS. So it has the capacity to do better: the limit is the examples produced by self-play.

### Which settings matter

Trials with two layers and two seeds, on 200 or 300 test negotiations:

- **Judging a situation by its best move ([`BestMoveBackup`](https://pkg.go.dev/github.com/owulveryck/alphazego/selfplay#Config.BestMoveBackup))**, and not by the average of the trials. For example, if three offers bring 0.2, 0.3 and 0.8, the situation is worth 0.8, since the third will be chosen. This is decisive: with the average, MCTS + network stays at 45 to 48% after 3,000 games, against 68 to 70%.
- **Varied starting positions.** With up to 4 random offers and answers before each game, the result goes from 72% to 76 to 79%. Without them, the network rarely sees what follows a refusal, even though that is what determines the right offer.
- **No clear gain**: a first layer of 128 neurons, or a decreasing [gradient step](../reference/glossaire.md#gradient), that is, smaller and smaller corrections.

## Limits

- **No private information.** Each party knows the other's BATNA and patience. For a secret on one side only, facing someone who has habits, see [Buying from a seller whose secret you don't know](vendeur-inconnu.md). Bluffing, as in poker, requires another algorithm. The best known, CFR (*Counterfactual Regret Minimization*), lists what each side does not know, and gradually corrects the choices one regrets afterwards.
- **A single issue.** A single value is split: what one party gains, the other loses, except in case of delay or failure. A negotiation with several issues (price, deadline, warranty) would allow trades that create value.
- **Parties without emotions.** The model ignores fairness. In real life, many people refuse an offer of 20%, even if it means getting nothing: this is what the [ultimatum game](https://en.wikipedia.org/wiki/Ultimatum_game) shows.

## Try it

```bash
go run ./decision/samples/negotiation/cmd                      # MCTS against MCTS
go run ./decision/samples/negotiation/cmd -discount-b 0.6      # B is in a hurry
go run ./decision/samples/negotiation/cmd -rounds 1 -iterations 1000000
go run ./decision/samples/negotiation/cmd -iterations 1000 -train 3000   # after self-play
go run ./exp/bargaining/cmd                                    # a network learns to negotiate (about 1 min)
```

## References

- Ingolf Ståhl, *Bargaining Theory*, Stockholm School of Economics, 1972: alternating offers, with a limited number of offers
- Ariel Rubinstein, ["Perfect Equilibrium in a Bargaining Model"](https://doi.org/10.2307/1912531), *Econometrica* 50, 1982: the same thing, without a limit
- [Rubinstein bargaining model](https://en.wikipedia.org/wiki/Rubinstein_bargaining_model), on Wikipedia: a shorter introduction
- Zinkevich et al., "Regret Minimization in Games with Incomplete Information", NIPS 2007: the CFR algorithm
