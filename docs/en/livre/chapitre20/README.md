# Chapter 20. The other side has a secret

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** to represent someone who is not an opponent. Their answers are drawn at random according to their habits, thanks to [`ChanceState`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision#ChanceState), and the search learns to take the average instead of hoping for the best answer. Their secret is guessed little by little: each answer rules out minimum prices that have become unlikely. This is [Bayes' rule](../../reference/glossaire.md#bayes-rule).

**At the end of the chapter, you will have** a first buying advisor: one offer, then another depending on the answer. Facing this invented seller, it reaches the best possible strategy, that is €165 saved on average on €1,000, against €145 by splitting the difference.

**Toward chapter 21.** The advisor knows the seller's habits. If it is wrong about them, it collapses: facing a touchy seller it believes to be easygoing, it saves €53 instead of €135. Can these habits be guessed?

## In the meantime

The project documentation already covers this subject, in another form:

- [Buying from a seller whose secret you don't know](../../explanation/vendeur-inconnu.md)
- [Model chance](../../how-to/modeliser-le-hasard.md)
