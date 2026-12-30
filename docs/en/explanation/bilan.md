# Summary: what has been shown

Can a machine learn to negotiate? This page sums up the project's answer, what is proven, what is not, and how the program learns.

## In short

**A machine can learn to negotiate, and cope with negotiations it has never seen.** This was shown in a simplified model. Facing real sellers, it predicts their answers well, but nothing yet shows that its advice beats a simple rule.

So this is a [proof of concept](https://en.wikipedia.org/wiki/Proof_of_concept): the method works, the tool remains to be tested. Nobody has bought anything by following its advice yet.

## Who does what

| | Its role | For example |
|---|---|---|
| **The [neural network](../reference/glossaire.md#neural-network)** | It learns, and gives an immediate opinion | "This offer has a 25% chance of being accepted" |
| **The search, [MCTS](mcts.md)** | It decides, by imagining what could follow | "If they refuse 50%, I will offer 65%: so let's start with 50" |

**MCTS does not learn.** It thinks at each decision, then forgets. The network is what keeps what was learned, in its [weights](../reference/glossaire.md#weights). It is small: one or two hidden layers, that is 2,442 numbers for tic-tac-toe.

## How it learns

There are two ways, depending on what is known about the other side.

### Against itself: reinforcement learning

For tic-tac-toe and the [two-party negotiation](negociation.md), nobody shows it a good game. It plays both roles, and the search finds better moves than the network's opinion. The network then learns to imitate the search, and to predict the result. This is [self-play](auto-jeu.md).

Learning this way, by trying things and seeing what they bring, is called **[reinforcement learning](https://en.wikipedia.org/wiki/Reinforcement_learning)**.

### From examples: supervised learning

A real seller is not a copy of the program: playing against itself teaches nothing about them. So the network learns from 33 million real answers by [eBay sellers](vendeur-appris.md). For each past offer, the right answer is known: it is the one the seller gave.

Learning from examples whose answer is known is called **[supervised learning](https://en.wikipedia.org/wiki/Supervised_learning)**. Then, to choose an offer, the search imagines the answers of this learned seller.

### And semi-supervised learning?

It is not used here. **[Semi-supervised learning](https://en.wikipedia.org/wiki/Weak_supervision)** mixes a few examples whose answer is known with many others whose answer is not. For example, 100 emails sorted by hand and 10,000 unsorted ones.

It is easy to get confused, because self-play looks like supervised learning: the network corrects its mistakes on examples, in the same way. The difference is where the answers come from. Nobody provided them: **the program makes them itself**, by searching and playing.

### To sum up

| Problem | What the network learns | Where the examples come from | Type |
|---|---|---|---|
| Tic-tac-toe | The good moves, and who will win | Its own games | Reinforcement |
| [Two-party negotiation](negociation.md#a-network-that-learns-to-negotiate) | The good offers, and what each side will get | Its own games | Reinforcement |
| [eBay sellers](vendeur-appris.md) | How a seller answers | 33 million real answers | Supervised |
| [Your history](../how-to/apprendre-de-votre-historique.md) | How your suppliers answer | Your past negotiations | Supervised |
| [A seller's habits](habitudes-vendeur.md) | Nothing: there is no network | Their past negotiations | Deduction, with [Bayes' rule](../reference/glossaire.md#bayes-rule) |

## What has been shown

| Question | Answer | Measurement |
|---|---|---|
| Does the same engine work for tic-tac-toe and for negotiation? | Yes | Only the description of the problem changes |
| Does the network [generalize](../reference/glossaire.md#generalizing) in tic-tac-toe? | Yes | [92 to 95% perfect moves](imitation.md) in hidden positions, against 40 to 42% at random. Here, the network imitates a table that learned by self-play |
| And in negotiation? | Yes, in the model | [75 to 76% perfect first offers](negociation.md#a-network-that-learns-to-negotiate) in 300 negotiations never seen before, against 46% without a network |
| Does it predict the answers of real sellers? | Yes | When it announces [a 25% chance](vendeur-appris.md#does-it-do-better-than-the-sellers-formula), the real figure is 24%, on sellers it has never seen |
| Which first offer pays the most on eBay? | From 60 to 80%, almost the same | At 80%, the saving is [1.0 ± 0.3 points higher](vraies-negociations.md#which-first-offer-really-pays-the-most) than at 65%, and the offer is accepted much more often |

## What has not

- **Negotiating better than a simple rule, for real.** On eBay, its advice for the first offer brought [1.0 ± 1.6 points less](vendeur-appris.md#and-in-real-life) than "always 65%". A variant brought 6.1 ± 4.1 points more. With about 150 products compared, no conclusion can be drawn.
- **Making someone money.** That requires a real trial, with a [random draw](../how-to/apprendre-de-votre-historique.md#9-check-before-relying-on-it) between the program and a usual rule.
- **Negotiating anything other than a price.** The deadline, the warranty or trust are not in the model.
- **Bluffing.** In the two-party negotiation, each side knows the other's patience and fallback option. Secrets and bluffing require [other methods](negociation.md#limits).

## What was corrected

This project first wrote that 50 to 65% was the best first offer on eBay. That was an illusion: low offers are more often aimed at overpriced items. A [test bench](vraies-negociations.md#can-this-measurement-be-trusted), where the truth is known, revealed the mistake.

## A fair way to put it

> A small neural network learns, and an MCTS search decides. By playing against itself, the program learns to negotiate in a simplified model, and generalizes to negotiations it has never seen. By learning from real answers, it predicts eBay sellers well. It remains to be shown that it really helps a buyer.
