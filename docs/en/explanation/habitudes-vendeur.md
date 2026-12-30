# Guessing a seller's habits

A seller has already negotiated several times, and we know how it went. Can we deduce their habits from that, and negotiate better with them? And how many negotiations do we need to know?

This page follows [Buying from a seller whose secret you don't know](vendeur-inconnu.md), which describes the simulated seller and the [formula that makes them answer](vendeur-inconnu.md#the-sellers-formula-step-by-step). There, their habits were known. Here, they must be guessed.

> **What this model optimizes**: the knowledge of a seller's habits, from their past negotiations.
>
> **What you should not ask of it**: to guess a seller who does not follow the formula. All those on this page are invented.

## Recording a past negotiation

One line is enough: the listed price, then each offer followed by the answer. (`oui` means yes, `non` means no: the program speaks French.)

```
1000 500 880 650 800 720 oui
800 400 non
450 300 420 340 390
```

In the first one, the seller listed the item at €1,000. They answered 880 to an offer of 500, then 800 to 650, and accepted 720. In the second, they ended the discussion. In the third, the buyer is the one who stopped.

## Imagining sellers, keeping the ones who look alike

There is no neural network here: the habits come down to seven numbers, the settings of the [seller's formula](vendeur-inconnu.md#the-sellers-formula-step-by-step), and one seller leaves only a few dozen examples.

1. We **imagine** 1,000 very different sellers: patient, touchy, sensitive or not to anchoring.
2. For each past negotiation, we compute for each of them the probability that they would have answered this way. The minimum price of the item sold that day is unknown: we average over all the possible ones.
3. We **multiply** these probabilities. Sellers who explain the answers badly become implausible. This is [Bayes' rule](../reference/glossaire.md#bayes-rule), as for the minimum price. For example, if the seller gets angry at the first low offer, the very patient imaginary sellers lose almost all their chances.
4. When fewer than a quarter of the candidates remain plausible, we **imagine others** around them.

Step 4 is necessary. Without it, after 300 negotiations, 2 candidates out of 10,000 still looked like the real seller, and the advice was stuck at 97% of the possible gain.

To give advice, we keep 24 candidates, with their probability, instead of a single "average seller". When nothing is known about the seller yet, this brings 2.5 more points, because the search takes into account what it does not know. After 10 negotiations, the gap becomes too small to be sure of. During the discussion, each answer sharpens both their habits and their minimum price.

## How many negotiations are needed?

Measured on 100 virtual sellers with hidden habits. 100% is the gain obtained by knowing their habits perfectly, but not their minimum price. For example, if €160 could be saved by knowing them, 90% means that €144 are saved.

| Known negotiations | Share of the possible gain |
|---|---|
| 0, with the default habits | 83.9% |
| 0, hesitating between 24 sellers | 89.5% |
| 3 | 90.7% |
| 10 | 93.3% |
| 30 | 94.7% |
| 100 | 97.5% |
| 300 | 98.7% |

The margin of error, that is, the gap that chance alone can explain, is about 0.5 to 1 point up to 30 negotiations, and 0.2 to 0.3 points after that. **About ten negotiations already help, about a hundred are enough.**

Not all habits can be guessed as quickly. Here is the average error on each one, depending on the number of known negotiations. For example, 0.06 for the price drop means that we believe 46% when the truth is 40%:

| Habit | 0 | 10 | 100 | 300 |
|---|---|---|---|---|
| Price drop at each answer | 0.15 | 0.06 | 0.03 | 0.02 |
| Influence of the first offer | 0.14 | 0.11 | 0.06 | 0.03 |
| Extra risk if the offer is offensive | 0.25 | 0.22 | 0.11 | 0.08 |

The price drop shows at each counter-offer. A breakdown is rare, and can come from impatience or from offense: many examples are needed to tell them apart.

## Good data matters more than a lot of data

The same measurement, with other pasts:

| Known negotiations | Varied offers, failures recorded | First offers all at 75% or more | Closed sales only |
|---|---|---|---|
| 0 | 89.5% | 89.5% | 89.5% |
| 10 | 93.3% | 90.1% | 87.3% |
| 100 | 97.5% | 91.8% | 69.5% |
| 300 | 98.7% | 92.4% | **65.0%** |

- **Without low offers, there is little progress.** There is no way to know how the seller reacts to a 50% offer if nobody has tried it. The error on touchiness stays the same after 300 negotiations.
- **Without the failures, the more data there is, the worse the advice.** If we only see sales, the seller seems never to leave. The program becomes more and more sure of it, and recommends offers that are too low: after 100 known sales, it starts on average at 31% of the listed price instead of 48%, and closes only 35% of purchases instead of 66% (42 sellers). This is **survivorship bias**: looking only at those who succeeded. During the Second World War, people studied the bullet holes on planes back from missions, while the useful information was on the ones that had not returned.

So before looking for more data, check that it contains the failures.

## Knowing what you don't know

For each habit, the program gives an interval, meant to contain the true value 8 times out of 10. Its output, translated from French:

```
Habits guessed from 6 negotiations (in brackets, the likely interval at 80%):
  price drop at each answer                       32%  (25 to 41%)
  extra risk if the offer is offensive            67%  (30 to 95%)
```

Here, the price drop is fairly well known, the touchiness hardly at all. Over 200 virtual sellers, after 25 negotiations, the true value is in the interval 77 times out of 100 with 1,000 candidates: the program is a little too sure of itself. This rate gets closer to 80% with more candidates.

## Limits

- **Real sellers may not follow the [seller's formula](vendeur-inconnu.md#the-sellers-formula-step-by-step).** In this measurement, the virtual sellers all follow it. It is the most favorable case: with real sellers, the result will not be as good, and we don't know by how much.
- **The starting population is invented.** It is drawn in the same way as the sellers tested, which also favors the program. Real data, like eBay's, would give a realistic population.
- **Habits are assumed to be fixed.** A seller in a hurry, or selling a rare item, does not behave as usual.

A neural network could [replace this formula](vendeur-appris.md) and learn directly how sellers answer. It would need many more examples than a single seller leaves, and it will have to do better than this method to be useful.

## Try it

```bash
go run ./decision/samples/haggling/cmd -past seller.txt        # gives advice, from the seller's past
go run ./decision/samples/haggling/cmd -past seller.txt -demo  # a simulated seller of this kind answers
go run ./exp/sellers/cmd                                        # the measurement, on 40 sellers (less than a minute)
go run ./exp/sellers/cmd -sellers 100 -history 2                # with closed sales only
```
