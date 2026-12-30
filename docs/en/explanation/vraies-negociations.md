# What real sellers do

So far, the program trained against an invented seller ([Buying from a seller whose secret you don't know](vendeur-inconnu.md)). The [`exp/ebay`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/ebay) package measures how real sellers react, in 28 million eBay negotiations, from 2012 and 2013. These are "Best Offer" listings: the price is displayed, but the buyer can offer another one, which the seller accepts, refuses, or discusses.

> **What is measured**: what eBay sellers answer, and what buyers save.
>
> **What you should not conclude from it**: a rule for a house or a salary, or for a negotiation where the deadline or the warranty is also discussed.

## Redoing the measurements

The data is not in this repository. It must be downloaded in a browser, from [the NBER page](https://www.nber.org/research/data/best-offer-sequential-bargaining): `anon_bo_threads.csv.gz` (1.4 GB) and `anon_bo_lists.csv.gz` (4.5 GB), without decompressing them. Then:

```bash
go run ./exp/ebay/cmd -data ~/ebay
go run ./exp/ebay/cmd -data ~/ebay -min 100 -max 500   # items listed from $100 to $500
```

It takes about three minutes and 8 GB of memory.

## The reaction to a first offer

Prices and offers are given as a share of the listed price. "Sale" also counts agreements reached after several offers. "Saving" is an average where a negotiation without a sale counts as 0. For example, on the 60% line, for an item listed at $100: the seller accepts $60 in 27% of cases, and on average, failures included, the buyer saves $14.40.

| First offer | Accepts | Discusses | Refuses | No answer | Sale | Saving |
|---|---|---|---|---|---|---|
| 30% | 6% | 31% | 52% | 10% | 13% | 7.8% |
| 40% | 11% | 35% | 44% | 9% | 22% | 11.0% |
| 50% | 20% | 36% | 35% | 8% | 35% | **14.4%** |
| 60% | 27% | 34% | 32% | 7% | 42% | **14.4%** |
| 65% | 33% | 31% | 29% | 6% | 49% | **14.7%** |
| 70% | 36% | 29% | 28% | 6% | 52% | 13.5% |
| 80% | 50% | 22% | 23% | 5% | 63% | 11.4% |
| 90% | 58% | 16% | 20% | 4% | 67% | 6.6% |

- **In this table, offers of 50 to 65% seem to pay the most.** This is partly an illusion: see the next section.
- **Round numbers matter.** A 50% offer is accepted slightly more often than a 55% one.

## Which first offer really pays the most?

The table compares different items. For example, an item worth $60 is listed at $100. It attracts low offers, and its seller gladly accepts them. It looks as if the low offer worked well, when in fact the price was inflated. This is the difference between [correlation and cause](../reference/glossaire.md#correlation-and-cause).

So we need to compare buyers facing the **same thing**. But two traps await:

- **The same item.** It leaves the sale as soon as an offer is accepted. So all its buyers except the last one necessarily failed.
- **The same item, put back on sale.** If it reappears with the same title and the same price, it is often because the first listing failed.

So we compare **identical copies**: same seller, same title, same condition, same price, and on sale at the same time. For each one, we keep only the first buyer. Here is the gap with a first offer of 65%, in [points](../reference/glossaire.md#point) of the listed price, with its [margin of error](../reference/glossaire.md#margin-of-error):

| First offer | Accepted at once | Final saving | Products compared |
|---|---|---|---|
| 40% | -32 ± 2 | -5.2 ± 1.2 | 728 |
| 50% | -24 ± 2 | -1.9 ± 1.2 | 1,620 |
| 60% | -11 ± 1 | -0.6 ± 0.5 | 1,086 |
| 65% | 0 | 0 | |
| 70% | +12 ± 2 | +1.2 ± 0.5 | 1,133 |
| 75% | +22 ± 1 | +0.6 ± 0.4 | 1,774 |
| **80%** | **+33 ± 2** | **+1.0 ± 0.3** | 1,444 |
| 85% | +42 ± 3 | -0.7 ± 0.7 | 1,341 |
| 90% | +59 ± 2 | -1.6 ± 0.8 | 602 |

- **From 60 to 80%, the saving is almost the same.** Compared directly, 60 and 80% differ by only 0.2 ± 0.6 points. But at 80%, the offer is accepted much more often.
- **Offering very little is costly**: at 40%, you lose 5 points.
- **It depends on the price.** From $20 to $100, offering 80% brings 2.1 ± 0.6 points more than 65%, and 2.7 ± 0.9 from $100 to $500. Below $20, it is the opposite: 2.0 ± 0.8 points less.

The first table had 80% losing by 3 points. [A study on the same data](https://www.pnas.org/doi/10.1073/pnas.2218582120), which also compares identical products, recommends 80% on average, and from 33 to 95% depending on the product.

Two caveats. These products are sold in several copies, often by professionals: a one-of-a-kind item may be negotiated differently. And the offer is not drawn at random: people who offer 80% may have a different profile, which the seller can see.

## Can this measurement be trusted?

On eBay, nobody knows the right answer. So we check the method in an invented world, where we know it. The [`exp/ebay/traps`](https://github.com/owulveryck/alphazego/tree/main/exp/ebay/traps) package makes up negotiations with all these traps. Then it replays the same world while forcing all buyers to make the same offer, which is impossible on eBay: that is the truth.

What an offer brings, compared with 65%, for a buyer who makes only one and accepts the counter-offer:

| Comparison | 50% offer | 80% offer |
|---|---|---|
| All buyers | +9.0 ± 0.3 | -8.1 ± 0.2 |
| Same item | +0.2 ± 0.9 | -0.6 ± 0.4 |
| **Identical copies** | **+4.7 ± 0.8** | **-4.3 ± 0.5** |
| **The truth, on these products** | **+3.3** | **-4.5** |

These numbers say nothing about eBay: only the distance to the truth counts.

The first two methods get caught, each in its own direction. A test checks this at every change of the code. To try it, without downloading anything:

```bash
go run ./exp/ebay/cmd -invented
```

## Does anchoring exist?

Anchoring is the effect of the first number spoken. It says that a low first offer brings down the price the seller has in mind. For example, after an offer of €400, a seller who was thinking of €800 would settle for 700. So we look at their first counter-offer, when the buyer offers 10 points less, for example 50% of the price instead of 60%:

| Comparison | The seller asks |
|---|---|
| Between all items | 3.65 points less |
| Between buyers of the **same item** | 0.04 points less |

The first line seems to confirm anchoring, but it mixes different items. An overpriced item attracts low offers, and its seller is ready to come down. The second compares buyers facing the same seller, the same item and the same listed price, over 1.1 million items: **the effect disappears**.

This holds for written offers on eBay, and for the first counter-offer. Anchoring may exist face to face, or affect the rest of the discussion.

## Is the invented seller realistic?

No. Here is what real sellers answer, and what [our formula](vendeur-inconnu.md#the-sellers-formula-step-by-step) answers, right after a first offer of 60%:

| | Accepts | Discusses | Refuses or does not answer |
|---|---|---|---|
| Invented seller | 0% | 85% | 15% |
| Real sellers | 27% | 34% | 38% |

- **They discuss far too much.** Real sellers decide more often, one way or the other.
- **They are too sensitive to anchoring**: 0.3 in the model, almost 0 in the data.
- **They leave for good.** On eBay, a buyer who was refused can make another offer.

The method remains valid: the search finds the best strategy *against the seller it is given*. That seller is what needs replacing: [a network learns to answer like the real ones](vendeur-appris.md).

## Limits

- The saving is counted relative to the listed price, and a missed sale is worth 0. A buyer who really wants the item should offer more.
- The buyer may have bought elsewhere, or paid the listed price after a failure. These cases count as failures. So a failure is not a dead end, as in the [two-party negotiation](negociation.md): the buyer mostly loses the time it takes to find another seller.
- These are items sold on eBay more than ten years ago, not houses or salaries.
