# Chapter 19. The program learns to negotiate

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** to train a network by self-play, not on one negotiation, but on a whole family: the patience, the fallback option and the number of offers change with each game. Two things change compared with tic-tac-toe. The network predicts a gain for each person, and the search judges a situation by its best move rather than by the average of its trials.

**At the end of the chapter, you will have** a program that negotiates without ever having seen a solution. In 300 new negotiations, its first offer is perfect 75 to 76 times out of 100, against 46 without a network.

**Toward chapter 20.** Here, each side knows the other's patience and fallback option. The seller of the bike will not tell you their minimum price. And they are not perfect: they have habits, and they can take offense.

## In the meantime

The project documentation already covers this subject, in another form:

- [A network that learns to negotiate](../../explanation/negociation.md#a-network-that-learns-to-negotiate)
- [One value per actor](../../explanation/reseau-et-gradients.md#one-value-per-actor)
