# A network that answers like a real seller

[The eBay measurement](vraies-negociations.md) showed that the invented seller is not realistic. The [`exp/realseller`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller) package replaces them with a neural network, which learns to answer like the real ones. The buyer then looks for their best strategy against it.

An [animation](../animation/README.md) tells the whole story with the purchase of a bike.

In short:

- **The network predicts better** than the [invented seller's formula](vendeur-inconnu.md#the-sellers-formula-step-by-step) and than a table of averages, on sellers it has never seen. When it announces a 25% chance of acceptance, the real figure is 24%.
- **We don't know whether its advice for the first offer beats a simple rule** such as "always 65%": too few cases allow a comparison.
- **Coming back after a refusal seems to pay the most.** More than half of real buyers give up at the first refusal. But our measurements with several offers are too optimistic.

> **What this model optimizes**: the average predicted saving on the listed price, facing an imitated seller.
>
> **What you should not ask of it**: a promise of gain. It predicts the answers well, but predicting well does not prove that its advice is good.

## What the network sees, and what it predicts

Each offer in the data gives an example: the situation, and the seller's answer.

- **It sees** the offer and the previous ones, the previous answer, the listed price, the usual price of the same product if known, the category, the condition, the seller's rating and how long the item has been on sale. It does not see the automatic refusal threshold: a buyer does not know it either.
- **It predicts** the probability of each answer: accept, refuse, not answer, sell to someone else, or ask for another price, in steps of 5%.
- **It also predicts** what real buyers saved on average in the end.

It is the same two-output network as for tic-tac-toe. The policy, which said which move to play, says here how the seller will answer. The value says what the situation is worth. For example, for an offer of $60 on an item listed at $100, real sellers accept in 27% of cases, ask for another price in 34%, refuse in 32% and do not answer in 7%. The network gives this kind of answer, but adapted to each situation.

The category, the offer level and the price asked are given with one input per possible value. Without this, the network did worse than a simple table after a counter-offer: it did not see that a seller who asked for 85% often asks for 85% again.

## Does it do better than the seller's formula?

One seller in ten is set aside and never learned from. The test covers their 3.6 million answers. **Surprise** measures the error: it is 0 for a mind reader, and drops when the real answer was considered likely. For example, it is 0.69 if the real answer was given a 50% chance, and 2.3 at 10% ([definition](../reference/glossaire.md#surprise)).

The "table of averages" is the simplest method: sort the cases by offer level, and count. The "fitted formula" is the [invented seller's formula](vendeur-inconnu.md#the-sellers-formula-step-by-step), with the seven settings that best match the data.

| Who predicts | All answers | Simplified answers to the first offer |
|---|---|---|
| Invented seller | | 3.607 |
| Formula fitted to the data | | 1.628 |
| Table of averages | 1.628 | 1.550 |
| **Network** | **1.526** | **1.443** |

The formula knows only one way of not selling, and nothing about what follows a refusal. So the second column compares it with the others on what it can predict.

On average, the real answer is considered 11% more likely by the network than by the table, and 20% more likely than by the fitted formula. As for the formula's seven settings, they no longer mean anything once fitted: the minimum price becomes the listed price, and almost everything ends up in the noise. **Its shape is what is wrong, not its settings.**

The network is also honest: when it announces a 25% chance, it happens about one time in four. We say it is *calibrated*. On sellers it has never seen:

| Announced chance of acceptance | 4% | 15% | 25% | 35% | 45% | 55% | 65% | 75% |
|---|---|---|---|---|---|---|---|---|
| Offers actually accepted | 4% | 14% | 24% | 34% | 44% | 54% | 64% | 73% |

More data helps, but less and less:

| Answers learned | Surprise |
|---|---|
| 1 million | 1.568 |
| 11 million | 1.537 |
| 33 million, network twice as large | 1.526 |

It takes few to beat a table. With the same 1,000 answers, a small network gets 1.75 and the table 1.89. With 100,000, 1.58 against 1.65. Yet predicting well is not enough to advise well: see [Learn from your negotiation history](../how-to/apprendre-de-votre-historique.md), which applies this method to other data.

## The trap: a buyer who exploits the network's errors

With a single offer, the first recommendations were reasonable. With two, the program recommended opening at **5%**, then going up to 65%.

This was not a discovery. After a refusal at 5%, the network believed that an offer at 65% worked very well. Almost no buyer had done this, and those who had were accepted only 20 times out of 100. The network was making things up, and the search, which tries everything, found the place where it was most wrong in the buyer's favor.

This is a general danger: **looking for the best strategy in a learned world also means looking for its flaws.** In chess or tic-tac-toe, the rules are exact and the problem does not exist.

The defense is a single rule, [`Model.Known`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller#Model.Known): the buyer can only make offers for which at least 1,000 examples show what follows.

## What the program recommends

For a used electronic item. Its usual price is unknown, unless the table gives it. The gain is the average predicted saving, a missed purchase counting as 0.

| Item | A single offer | Three offers, after refusals |
|---|---|---|
| $15 | 50% (gain 21%) | 25, then 55, then 75% (gain 33%) |
| $100 | 65% (15%) | 25, then 55, then 75% (27%) |
| $100, and it sells for $100 elsewhere | 80% (8%) | 40, then 75, then 85% (16%) |
| $200, and it sells for $100 elsewhere | 75% (10%) | 25, then 55, then 80% (21%) |
| $1,000 | 80% (8%) | 25, then 55, then 75% (21%) |

- **The usual price matters a lot.** When a product often sells at the listed price, there is half as much to gain.
- **The first offer depends on the number of tries.** With only one, you must aim right. With three, starting low costs almost nothing, because the seller does not leave.
- First offers from 25 to 40% are equivalent to within a point or two: MCTS, with 20,000 trials, in fact often chooses 40%.

## And in real life?

Advice can be good against the network and bad against people. Two checks do without the network.

**The first offer.** Among the real buyers of the sellers never learned from, some happened to make the offer the network would have recommended. Did they save more than those who offered 65%? We compare [identical copies](vraies-negociations.md#which-first-offer-really-pays-the-most) of the same product, the only method that stands up to our test bench:

| Network's advice | Saving, compared with 65% | Products compared |
|---|---|---|
| From the answers it predicts, with a single offer | -1.0 ± 1.6 points | 146 |
| From its value | +6.1 ± 4.1 points | 150 |

**No conclusion can be drawn.** The true gap can be up to twice the margin away from the measured number: both results are compatible with zero.

A first version of this page compared all buyers, correcting only for the listed price and the usual price. It gave a 13.4% saving to "always 65%", 11.3% to "always 80%", and 13.2 to 13.9% to the network. This method gets it wrong on the test bench. For identical items, 80% does at least as well as 65%.

**The follow-up.** What a plan fixed in advance brings can be computed from the observed answers alone, without a network. The buyer accepts the first counter-offer.

| Plan | Average saving, too optimistic | Cases observed |
|---|---|---|
| 50% | 17.5% | 2,601,539 |
| 60% | 16.4% | 2,239,410 |
| 50%, then 65% | 21.0% | 106,676 |
| 60%, then 75% | 19.6% | 57,949 |
| 35%, then 65% (the best with two offers) | 23.4% | 5,502 |
| 40%, then 60%, then 80% (the best with three) | 25.0% | 1,892 |

These numbers are higher than those of the previous table, because here the buyer always accepts the counter-offer. Real buyers refuse many of them, and then leave with nothing. Some are right to: the item may not be worth that price to them.

**These numbers are too high.** In the invented world, the same method announces a 38% saving for "50, then 65%", while the truth is 28%. Low offers often target overpriced items, where they succeed better. The order stays the same in that world: coming back pays more than stopping. But on eBay, we don't know the size of the gain.

And yet only 43% of real buyers who are refused make another offer. Among them, one in four ends up buying for less.

## Limits

- **Correlation is not cause**: two things can go together without one causing the other. Buyers who come back after a refusal may have received a message from the seller, which the data does not contain. On the same item, and for the same price, a second offer is accepted 2 to 3 times more often than a first one. So the gains predicted with several offers are probably too optimistic.
- **The network does not know the item.** No photo, no description, no defects: a buyer knows more than it does.
- **These are written offers on eBay, in 2012 and 2013**, without conversation. Nothing says that this holds for a house or a salary.

## Redoing the experiment

You need the two files described in [What real sellers do](vraies-negociations.md).

```bash
go run ./exp/realseller/cmd/train -data ~/ebay -out ~/ebay/vendeur.json   # about 23 minutes on 7 cores
go run ./exp/realseller/cmd/check -data ~/ebay -model ~/ebay/vendeur.json  # 5 minutes: the "real life" tables
go run ./exp/realseller/cmd/advise -model ~/ebay/vendeur.json -price 100 -usual 90
```

The network is saved after each pass over the data. The file contains the weights, the meaning of each input and each answer, the settings, the seed and the scores. If it no longer matches the program, it is refused: weights applied to the wrong inputs would give wrong advice with nothing to show it.

The first two commands use up to 8 GB of memory. `advise` only needs the network file, not the data. Its `-budget` option says what the item is worth to you, even beyond the listed price.
