# Chapter 17. Without a teacher

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** to bring together the search, the network and self-play. The mixture does not take on its own. A network forgets what it has not seen again, so it needs a [memory](../../reference/glossaire.md#memory) of recent games. And it only discovers what it plays, so the starting positions have to vary.

**At the end of the chapter, you will have** a complete AlphaZero for tic-tac-toe. At first, it loses 740 games out of 1,000 against a player who plays at random. About ten seconds later, it no longer loses any, and nobody has shown it a single good move.

**Toward chapter 18.** Tic-tac-toe has done its job. But it is [zero-sum](../../reference/glossaire.md#zero-sum): what one side wins, the other loses. In a negotiation, both can win, and both can lose everything. Let's go back to the €1,000 of chapter 11.

## In the meantime

The project documentation already covers this subject, in another form:

- [A network learns tic-tac-toe on its own](../../tutorials/apprendre-seul.md)
- [Self-play](../../explanation/auto-jeu.md#varying-the-starting-positions)
