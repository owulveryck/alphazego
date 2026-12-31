# Chapter 23. A network that answers like them

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** the same network changes jobs. Playing against itself teaches nothing about a seller: it needs examples whose answer is known. This is [supervised learning](../../reference/glossaire.md#supervised-learning), here on 33 million answers. The output that said which move to play now says what the seller will answer.

**At the end of the chapter, you will have** a learned seller, which predicts better than the formula and than a table of averages, on sellers never seen before. It is also honest: when it announces a 25% chance, it is 24% in reality.

**Toward chapter 24.** All that remains is to run the search against it. First surprise: for two offers, it recommends starting at 5% of the price.

## In the meantime

The project documentation already covers this subject, in another form:

- [A network that answers like a real seller](../../explanation/vendeur-appris.md)
- The package [`realseller`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller)
