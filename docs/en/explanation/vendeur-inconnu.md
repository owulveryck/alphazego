# Buying from a seller whose secret you don't know

"Listed price: €1,000. What should I offer?" The [`decision/samples/haggling`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling) package answers this question, then starts again after each answer from the seller.

```
→ Offer €450.
  The seller asks €850.
→ Offer €500.
  The seller asks €750.
→ Offer €550.
```

(The program speaks French; its answers are translated here.) The technical words are explained along the way, and gathered in [The words of the project](../reference/glossaire.md#negotiation).

The seller is **invented**. This step is meant to check the method, not to give real buying advice: see [Limits](#limits).

> **What this model optimizes**: the buyer's average saving, facing an invented seller whose formula is known.
>
> **What you should not ask of it**: the right price for a real purchase. [Real sellers](vraies-negociations.md) do not follow this formula.

## What changes compared with the negotiation

In [Negotiating with MCTS](negociation.md), both parties know everything and play perfectly. Here:

- the seller has a **secret**, the minimum price they would accept;
- they are not a perfect opponent, they have **habits**;
- they can take offense and end the discussion.

So the buyer is the only one who decides. The seller's answers are drawn at random, with known probabilities.

## The simulated seller

Prices are given as a share of the listed price. The examples are for an item listed at €1,000.

| Parameter | Effect | Default value | For example |
|---|---|---|---|
| [`Floor`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Floor) | The limits between which the secret minimum price lies. All values are equally likely | 60 to 95% | Their minimum can be €600, €800 or €950 |
| [`Anchoring`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Anchoring) | A low first offer lowers this minimum: this is **anchoring** | 0.3 | Minimum of €800, first offer of €400: they go down to €680 |
| [`Concession`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Concession) | Share of the way to their minimum that the seller covers with each answer | 0.4 | From €1,000 toward €680, they cover 40% of the way: €872 |
| [`Impatience`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Impatience) | Risk of breakdown at each refusal | 5% | One time in twenty, they get tired and leave |
| [`Offense`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Offense) | Extra risk if the offer is far below their minimum | 0.5 | €400 for a minimum of €800: 25% more risk |
| [`Noise`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Habits.Noise) | How fuzzy their answers are: their price varies a little around the rule | 0 | At 0.2, they sometimes answer €850 or €950 instead of €900 |

The buyer is allowed four offers.

### The seller's formula, step by step

The **seller's formula** is the rule that gives their answer to each offer: which price they ask, and the risk that they leave. It is invented: its shape comes from common sense, not from a study. [Here it is in three lines](../reference/formules.md#sellers-formula). And here it is step by step (`answer()` in `habits.go`), with a listed price of €1,000, a secret minimum of €800 and a first offer of €400:

1. **Anchoring.** The seller covers 30% of the way between their minimum and this offer: `800 - 0.3 × (800 - 400)`. Their minimum goes down to **€680**. Only the first offer has this effect, and only if it is below their minimum.
2. **Concession.** They lower their price by 40% of the way to this minimum: `1,000 - 0.4 × (1,000 - 680)`, that is €872, rounded up to the next step: **€900**. At the last offer, they go straight to their minimum.
3. **Noise.** With `Noise` at 0.2, the price they have in mind can deviate from €900: one step away is 5 times less likely, two steps 25 times less. At 0, they follow the rule exactly.
4. **Agreement?** They accept if the offer reaches the price they have in mind. Here, €400 is far from €900.
5. **Breakdown?** Otherwise, they may leave: 5% impatience, plus the offense, `0.5 × (800 - 400) / 800`, that is 25%. In total **30%**. If they stay, they ask for €900.

So a low offer brings the seller down, but increases the risk of losing them. That is the whole difficulty.

## Deducing the secret

At first, the buyer considers all minimums equally likely. Each answer rules some out: a seller who quickly goes down to 85% probably does not have a minimum of 95%. This is [Bayes' rule](../reference/glossaire.md#bayes-rule), applied in `answers()`: with each clue, we correct what we believe.

These probabilities also give those of the next answer. So the search never needs to know the secret.

## Chance in MCTS

So far, each state of the tree belonged to an actor looking for their best move. A state whose continuation is drawn at random ([`decision.ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState)) is handled differently:

- **Choice of the branch**: each answer is visited according to its probability, without looking for the best one.
- **Value**: it is the average of the answers, weighted by their probability, and not the best of them. For example, a one in four chance of saving €400 is worth €100, not 400.

Without this, MCTS would engage in wishful thinking: it would assume that the seller always gives the most favorable answer.

## What the program finds

Three strategies are compared with the best possible one: the program's (MCTS), the one of the negotiator Chris Voss, and the most common one, splitting the difference, that is, offering the midpoint between the two prices each time.

This problem is small enough to compute its best possible strategy ([`Solver`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Solver)), which makes it possible to grade the others. Average saving on €1,000, a missed sale counting as 0:

| Anchoring | Best possible | MCTS | Voss (65/85/95/100%) | Splitting the difference |
|---|---|---|---|---|
| none | €147 | €147 | €126 | €124 |
| 0.3 | €165 | €165 | €149 | €145 |
| 0.5 | €182 | €182 | €173 | €169 |

- **MCTS finds the best strategy** with 100,000 trials per recommendation, without a network or examples.
- **Voss's rule** (offer 65, 85, 95 then 100% of the *target* price, not of the listed price) is favored here: its target price, 75%, is the best one for this seller. The book adds empathy and open questions, which this model ignores.
- **Splitting the difference** comes last, even with the best starting point.

Over 60 situations drawn at random, with very different sellers and budgets, MCTS gets on average 97.1% of the possible gain with 3,000 trials, and 99.8% with 30,000 or 100,000. In the worst case, it gets 90%. Voss's rule gets 90% on average, and splitting the difference 84%, with the best setting each time.

### Recomputing after each answer

What is listening to the seller worth? We can look for the best series of four offers **fixed in advance**:

| Anchoring | Offers fixed in advance | Recomputed at each answer |
|---|---|---|
| none | €137 (60, 65, 70, 75%) | €147 |
| 0.3 | €154 (60, 65, 70, 75%) | €165 |
| 0.5 | €174 (55, 65, 70, 75%) | €182 |

Recomputing brings €8 to €11 more. That is why the program does not give a list of offers, but only one at a time.

### Should you start at 60%?

Average saving depending on the first offer, if the following ones are the best possible:

| Anchoring | 30% | 45% | 50% | 60% | 70% | 80% |
|---|---|---|---|---|---|---|
| none | €117 | €135 | €140 | **€147** | €130 | €98 |
| 0.3 | €149 | **€165** | €161 | €162 | €137 | €98 |
| 0.5 | €177 | **€182** | €179 | €175 | €148 | €105 |

The program **discovers anchoring** when it exists, and starts lower. It does not invent it when it does not exist.

The exact percentage matters little: with an anchoring of 0.3, any start between 45 and 60% gives the same result to within €4. In fact, with prices in steps of 2.5%, the best start moves to 55%. Facing this seller, and with a budget equal to the listed price, 60% is a good choice in all three cases. The costly mistake is to start too high.

### How much do you want this purchase?

With an anchoring of 0.3, the best strategy succeeds in only 54% of cases, against 61% for Voss and 66% when splitting the difference. It accepts losing sales, because with a budget equal to the listed price, a missed sale costs almost nothing.

[`Budget`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Params.Budget) is the highest price the buyer would pay. If it exceeds the listed price, the program takes fewer risks:

| Budget, for a listed price of €1,000 | First offer | Sales closed | Average price paid |
|---|---|---|---|
| €1,000 | 45% | 54% | €694 |
| €1,100 | 60% | 70% | €767 |
| €1,250 | 65% | 85% | €839 |
| €1,500 | 75% | 91% | €885 |
| €2,000 | 90% | 97% | €936 |

So the right first offer depends more on how much you want to buy than on anchoring. It is the most important setting of the command.

## What happens if we are wrong about the seller?

This is the important question, since a real seller will not follow these rules. [`Believing`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/haggling#Believing) plays the best strategy against an imagined seller, while facing another one:

| Actual seller | Strategy designed for | Saving | Best possible |
|---|---|---|---|
| anchoring 0.3 | no anchoring | €161 | €165 |
| no anchoring | anchoring 0.3 | €132 | €147 |
| very touchy | placid | **€53** | €135 |
| placid | very touchy | €184 | €256 |

Being wrong about anchoring costs 3 to 10%. Being wrong about **touchiness** costs 28 to 61%. So with real data, the first thing to measure is the risk of breakdown depending on the offer, before the anchoring effect.

## Limits

- **The seller is invented, and not realistic.** Compared with 28 million eBay negotiations, they discuss too much and believe too much in anchoring: see [What real sellers do](vraies-negociations.md). None of their parameters comes from real data, and the [seller's formula](#the-sellers-formula-step-by-step) itself is an assumption. If it describes real sellers badly, the advice will be bad without the program knowing it.
- **The habits are assumed to be known.** Only the minimum price is secret here. [Guessing a seller's habits](habitudes-vendeur.md) lifts this limit, from their past negotiations.
- **The steps cannot be very fine.** At 1%, there are 70 possible first offers. Even with a million trials, MCTS recommends starting at 69%, well above what it finds with wider steps. So the command refuses steps below 2.5%. A network suggesting the right offers to try could lift this limit: that is the role of the policy in [AlphaZero](de-mcts-a-alphazero.md).
- **A single issue**, the price. Voss also advises negotiating the rest: deadline, warranty, payment.

## Try it

```bash
go run ./decision/samples/haggling/cmd                       # gives advice, you type the answers
go run ./decision/samples/haggling/cmd -price 450 -budget 500   # you really want it: up to €500
go run ./decision/samples/haggling/cmd -demo -seed 3         # a simulated seller answers
go run ./decision/samples/haggling/cmd -compare -anchoring 0 # compares the strategies
```

The seller's prices are rounded up to the next step. If they give an answer that the model did not expect, the program says so and starts from the closest expected answer.
