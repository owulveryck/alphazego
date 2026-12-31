# Chapter 15. A neural network, without a library

> **In progress.** This chapter is being written. Here is what it will contain.

**In this chapter, we will see how** to replace the notebook with a computation. A [neural network](../../reference/glossaire.md#neural-network) is a formula with many adjustable numbers, 2,442 for tic-tac-toe. Learning means correcting them a little with each example, in the direction that reduces the error: this direction is called the [gradient](../../reference/glossaire.md#gradient).

**At the end of the chapter, you will have** a network written in pure Go, readable in full, and a test that checks every gradient. This test matters as much as the network: a wrong gradient does not stop the program from running, it makes it learn badly in silence.

**Toward chapter 16.** The network computes correctly, but it knows nothing. Before letting it learn on its own, let's give it a teacher we already know: the notebook.

## In the meantime

The project documentation already covers this subject, in another form:

- [A network and its gradients](../../explanation/reseau-et-gradients.md)
- The package [`neural`](https://pkg.go.dev/github.com/owulveryck/alphazego/neural)
