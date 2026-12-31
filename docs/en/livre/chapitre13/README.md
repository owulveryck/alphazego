# Chapter 13. Listening to instinct, then checking

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** the [PUCT](../../reference/glossaire.md#puct) formula gives more trials to the recommended moves, then fewer and fewer as they become known. This is AlphaZero's formula, and the chapter also tells the road that leads to it from AlphaGo, in 2016.

**At the end of the chapter, you will have** the engine's second mode, [`NewAlphaMCTS`](https://pkg.go.dev/github.com/owulveryck/alphazego/mcts#NewAlphaMCTS). On the split with a single offer, it spends 9,759 trials out of 10,000 on the 7/3 split: at last, it has a preference. It is not the right one yet, which is 8/2, but it is very close.

**Toward chapter 14.** A good opinion changes everything, but who writes it? We would need one expert per problem. Yet the search plays better than the opinion it receives, since it checks it. What if it became the teacher?

## In the meantime

The project documentation already covers this subject, in another form:

- [From MCTS to AlphaZero](../../explanation/de-mcts-a-alphazero.md)
- [AlphaGo and neural networks](../../explanation/alphago-et-reseaux-de-neurones.md)
