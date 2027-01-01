package sharing

import "fmt"

// Une négociation à deux offres. Après son refus, B agit une seconde fois.
func ExampleDeal() {
	d := New(2)
	for _, next := range []func(Deal) Deal{
		func(d Deal) Deal { return d.Offer(900) },
		Deal.Refuse,
		func(d Deal) Deal { return d.Offer(400) },
		Deal.Accept,
	} {
		d = next(d)
		fmt.Printf("%s. Vient d'agir : %d, doit agir : %d\n", d, d.PreviousActor(), d.CurrentActor())
	}
	a, b := d.Gains()
	fmt.Println("gains :", a, b, "accord :", d.Agreed(), "issue :", d.Evaluate(), "suites :", len(d.PossibleMoves()))
	// Output:
	// A propose : 900 € pour A, 100 € pour B. Vient d'agir : 1, doit agir : 2
	// B doit proposer. Vient d'agir : 2, doit agir : 2
	// B propose : 600 € pour A, 400 € pour B. Vient d'agir : 2, doit agir : 1
	// A accepte : 600 € pour A, 400 € pour B. Vient d'agir : 1, doit agir : 2
	// gains : 600 400 accord : true issue : -1 suites : 0
}

// Sans accord, chacun se rabat sur son autre client.
func ExampleDeal_Gains() {
	d := New(1).Offer(1000)
	fmt.Println(d.ID(), "sur la table :", d.OnTable(), "suites :", len(d.PossibleMoves()))
	d = d.Refuse()
	fmt.Println(d)
	fmt.Println(d.Gains())
	// Output:
	// étape 1, 1000 € pour A, 0 offres, à 2 sur la table : 1000 suites : 2
	// B refuse, pas d'accord : 150 € chacun
	// 150 150
}

// Ce que l'on peut faire dépend du moment : onze offres, puis deux réponses, puis plus
// rien.
func ExampleDeal_PossibleMoves() {
	d := New(1)
	fmt.Println(d, ":", len(d.PossibleMoves()), "choix, de", d.PossibleMoves()[0], "à", d.PossibleMoves()[10])
	d = d.Offer(700)
	fmt.Println(d, ":", len(d.PossibleMoves()), "choix")
	d = d.Accept()
	fmt.Println(d, ":", len(d.PossibleMoves()), "choix")
	// Output:
	// A doit proposer : 11 choix, de A propose : 0 € pour A, 1000 € pour B à A propose : 1000 € pour A, 0 € pour B
	// A propose : 700 € pour A, 300 € pour B : 2 choix
	// B accepte : 700 € pour A, 300 € pour B : 0 choix
}
