# Chapter 24. Searching in a learned world

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** a good search exploits the flaws of a good network. Almost nobody offered 5% then 65%: the network was making up what comes next, and the search, which tries everything, found the place where it was most wrong. The defense fits in one rule, [`Known`](https://pkg.go.dev/github.com/owulveryck/alphazego/exp/realseller#Model.Known): only allow offers whose continuation was seen at least 1,000 times.

**At the end of the chapter, you will have** the complete negotiation: a learned seller, a search that plans ahead, and reasonable advice. For a second-hand item listed at $1,000, with three offers allowed, it is 25, then 55, then 75% of the price.

**Toward chapter 25.** This advice is good facing the network. Is it good facing people?

## In the meantime

The project documentation already covers this subject, in another form:

- [The trap: a search that exploits the network](../../explanation/vendeur-appris.md#the-trap-a-buyer-who-exploits-the-networks-errors)
