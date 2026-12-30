# Prepare a purchase

You want to buy an item and negotiate its price. This guide shows how to ask the program for advice, and how far to trust it.

You need Go 1.26 or later, and a copy of the repository:

```bash
git clone https://github.com/owulveryck/alphazego && cd alphazego
```

## Ask for advice during the discussion

Give the listed price, and the most you would pay:

```bash
go run ./decision/samples/haggling/cmd -price 1000 -budget 900
```

The program recommends an offer. Type the seller's answer, a price, `oui` (yes) or `non` (no), and it recomputes the next one. The program speaks French; its output is translated here:

```
→ Offer €450.
  Their answer (a price, "oui" or "non"): 850
→ Offer €500.
  Their answer (a price, "oui" or "non"): 750
→ Offer €550.
  Their answer (a price, "oui" or "non"): oui
  Deal done.
```

To practice without a seller, add `-demo`: a simulated seller answers, then reveals their secret price.

## Take into account what you know about the seller

If you know their past negotiations, write them in a file, one per line: the listed price, then the offers and the answers, alternating.

```
# listed, offer, answer, offer, answer... (oui = yes, non = no)
1000 600 900 700 oui
800 400 700 500 non
1200 900 oui
500 250 non
650 400 600 480 oui
```

```bash
go run ./decision/samples/haggling/cmd -price 1000 -past seller.txt
```

The program first shows what it deduces from them, with a margin of error:

```
Habits guessed from 5 negotiations (in brackets, the likely interval at 80%):
  average minimum price                           70%  (63 to 77%)
  influence of the first offer                    26%  (5 to 50%)
  price drop at each answer                       53%  (37 to 71%)
  risk of breakdown at each refusal                9%  (3 to 14%)
  extra risk if the offer is offensive            59%  (19 to 92%)
  fuzziness of their answers                      30%  (24 to 34%)
```

- **Record the failures too.** With successful sales only, the program believes that the seller accepts everything.
- **Five negotiations give an idea, not a certainty**: the intervals are wide. It takes [about a hundred](../explanation/habitudes-vendeur.md) to know the seller well.

## Without the program: what real sales show

These rules come from 28 million negotiations on eBay:

1. **Start around 80% of the listed price**, or around 65% below $20. Between 60 and 80%, you save almost as much, but at 80% the offer is [accepted much more often](../explanation/vraies-negociations.md#which-first-offer-really-pays-the-most). At 40%, you lose out.
2. **Come back after a refusal**, with a higher offer. More than half of the buyers who are refused give up. Coming back seems to pay, but we don't know how much.
3. **Don't count on anchoring.** For identical items, a lower first offer did not bring down what the seller asked.

## How far to trust the program

- **Its seller is invented.** They follow a [formula](../explanation/vendeur-inconnu.md#the-sellers-formula-step-by-step), and discuss more than real eBay sellers. With `-past`, you change their settings, for example their patience, but not the formula itself.
- **A first offer at 45% comes from this formula**, which assumes that anchoring exists. On eBay, 60 to 80% worked better.
- **eBay is not all of life.** Offers there are written, and limited to three. A car or an apartment is negotiated differently.

A network has also learned to answer like real sellers. To use it, you must download the data and train it: see [Redoing the experiment](../explanation/vendeur-appris.md#redoing-the-experiment).

## Learn more

- [Learn from your negotiation history](apprendre-de-votre-historique.md): the same idea with your own data, for example supplier quotes
- [What real sellers do](../explanation/vraies-negociations.md)
- [A network that answers like a real seller](../explanation/vendeur-appris.md)
- [The "Hidden price" animation](../animation/README.md)
