# Chapter 11. Splitting €1,000

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** to describe a first negotiation: A proposes a split, B accepts, or refuses and proposes in turn. Without an agreement, each falls back on their other option, their [BATNA](../../reference/glossaire.md#batna). For example, another customer who would bring in €150. The abstraction holds, even when the same person refuses then proposes.

**At the end of the chapter, you will have** a well-described problem and a clear failure. The engine has 10,000 trials to choose between eleven splits, and it tries each one 909 or 910 times: it has no preference. For it, earning €800 or €200 is always "a draw".

**Toward chapter 12.** With the puzzle, random trials find nothing. Here, they do, but the engine cannot read the result. Both failures have the same cure: someone has to say what a situation is worth.

## In the meantime

The project documentation already covers this subject, in another form:

- [Negotiating with MCTS](../../explanation/negociation.md#connecting-negotiation-to-the-engine)
- The package [`negotiation`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation)
