# Chapter 18. Two perfect negotiators

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** to compute what two people who never make a mistake would do. We start from the last offer and work back. This computation exposes bluffs: a threat that nobody would gain from carrying out does not count. Economists call this a [subgame perfect equilibrium](../../reference/glossaire.md#subgame-perfect-equilibrium).

**At the end of the chapter, you will have** a new referee, [`Equilibrium()`](https://pkg.go.dev/github.com/owulveryck/alphazego/decision/samples/negotiation#Negotiation.Equilibrium), which grades negotiators as the full computation graded tic-tac-toe players. And you will know that whoever can wait gets more.

**Toward chapter 19.** The referee is strict. With three possible offers, the solution is 8/2. The search without a network proposes 6/4, even after 10 million trials. By cheating, that is, by whispering to it which offers to try, it reaches 7/3 in 10,000 trials. So what it lacks is instinct, and we now know how to make one.

## In the meantime

The project documentation already covers this subject, in another form:

- [Negotiating with MCTS](../../explanation/negociation.md#the-exact-equilibrium)
- [Rubinstein's split](../../reference/formules.md#rubinsteins-split)
