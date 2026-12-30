package ebay

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/owulveryck/alphazego/decision/samples/haggling"
)

const offersHeader = "anon_item_id,anon_thread_id,anon_byr_id,src_cre_date,offr_type_id,status_id,offr_price\n"

// threads mélange exprès les objets, les acheteurs et les dates.
const threads = offersHeader +
	"7,1,20,02jan2012 00:00:10,1,1,80\n" + // l'acheteur 20 finit par payer 80
	"3,1,10,01jan2012 00:00:05,0,6,20\n" + // même anon_thread_id, autre objet
	"7,1,20,01jan2012 00:01:00,0,7,60\n" +
	"7,2,21,01jan2012 00:00:00,0,8,59\n" +
	"7,1,20,01jan2012 12:00:00,2,7,90\n" +
	"3,1,10,01jan2012 00:00:09,0,9,30\n"

const (
	listsHeader = "start_price_usd,anon_item_id,decline_price,meta_categ_id,anon_slr_id,fdbk_score_start,auct_start_dt,item_cndtn_id,ref_price3,ref_price4,anon_title_code\n"
	lists       = listsHeader +
		"100,7,,1,5,-1,31dec2011,1000,,,9\n" +
		"40,3,25.5,11450,6,320,02jan2012,3000,38,35,9\n"
)

// listed décrit des annonces à 100 $, dont seul le numéro compte.
func listed(items ...string) string {
	data := listsHeader
	for _, item := range items {
		data += "100," + item + ",,1,5,0,01jan2012,1000,,,9\n"
	}
	return data
}

func offers(t *testing.T, data string) []Offer {
	t.Helper()
	o, err := ReadOffers(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func listings(t *testing.T, data string) Listings {
	t.Helper()
	l, err := ReadListings(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestReadOffers(t *testing.T) {
	day := int32(24 * 3600)
	want := []Offer{
		{Item: 3, Buyer: 10, At: 5, Price: 20, Kind: First, Answer: AutoDeclined},
		{Item: 3, Buyer: 10, At: 9, Price: 30, Kind: First, Answer: AutoAccepted},
		{Item: 7, Buyer: 20, At: 60, Price: 60, Kind: First, Answer: Countered},
		{Item: 7, Buyer: 20, At: day / 2, Price: 90, Kind: SellerCounter, Answer: Countered},
		{Item: 7, Buyer: 20, At: day + 10, Price: 80, Kind: BuyerCounter, Answer: Accepted},
		{Item: 7, Buyer: 21, At: 0, Price: 59, Kind: First, Answer: SoldToOther},
	}
	got := offers(t, threads)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("offres :\n%v\nattendu :\n%v", got, want)
	}
	var sizes []int
	for n := range Negotiations(got) {
		sizes = append(sizes, len(n))
	}
	if !reflect.DeepEqual(sizes, []int{2, 3, 1}) {
		t.Errorf("tailles des négociations : %v", sizes)
	}
	for range Negotiations(got) {
		break // un parcours peut s'arrêter en route
	}
}

func TestReadListings(t *testing.T) {
	l := listings(t, lists)
	want := Listing{Price: 40, Floor: 25.5, Usual: 38, Seller: 6, Title: 9, Feedback: 320, Category: 11450, Start: 1, Used: true}
	if got, ok := l.Of(3); !ok || got != want {
		t.Errorf("objet 3 : %+v, %v", got, ok)
	}
	// Note négative, mise en vente avant 2012, neuf, prix habituel inconnu.
	if got, ok := l.Of(7); !ok || got != (Listing{Price: 100, Seller: 5, Title: 9, Category: 1, Start: -1}) {
		t.Errorf("objet 7 : %+v, %v", got, ok)
	}
	far := strconv.Itoa(3*pageSize + 2)
	l = listings(t, listed("4", far)+"50,5,,1,5,0,01jan2012,2750,,12,9\n")
	if got, _ := l.Of(5); got.Usual != 12 || !got.Used {
		t.Errorf("à défaut du même titre, le même produit donne le prix habituel : %+v", got)
	}
	if got, ok := l.Of(3*pageSize + 2); !ok || got.Price != 100 {
		t.Errorf("objet %s : %+v, %v", far, got, ok)
	}
	for _, unknown := range []uint32{3, 8, pageSize + 4, 4 * pageSize} {
		if _, ok := l.Of(unknown); ok {
			t.Errorf("l'objet %d devrait être inconnu", unknown)
		}
	}
}

func TestReactions(t *testing.T) {
	reactions, skipped := Reactions(offers(t, threads), listings(t, lists), nil)
	if skipped != 0 || len(reactions) != 21 {
		t.Fatalf("%d écartées, %d tranches", skipped, len(reactions))
	}
	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-6 {
			t.Errorf("%s : %v, %v attendu", name, got, want)
		}
	}
	// À 60 % : une contre-offre qui finit à 80 %, et un objet vendu à un autre (59 %).
	r := reactions[12]
	near("offre", r.Offer, .6)
	near("nombre", float64(r.Count), 2)
	near("discute", r.Countered, .5)
	near("vendu à un autre", r.SoldToOther, .5)
	near("vente", r.Bought, .5)
	near("prix payé", r.Paid, .8)
	near("économie", r.Saving, .1)
	// À 50 % : un refus automatique, puis une nouvelle offre acceptée à 75 %.
	r = reactions[10]
	near("refuse", r.Declined, 1)
	near("refus automatique", r.AutoDeclined, 1)
	near("accepte", r.Accepted, 0)
	near("vente", r.Bought, 1)
	near("prix payé", r.Paid, .75)
	if reactions[0] != (Reaction{}) {
		t.Errorf("tranche vide : %+v", reactions[0])
	}

	clothes, skipped := Reactions(offers(t, threads), listings(t, lists), func(l Listing) bool { return l.Category == 11450 })
	if clothes[10].Count != 1 || clothes[12].Count != 0 || skipped != 0 {
		t.Errorf("filtre : %d à 50 %%, %d à 60 %%, %d écartées", clothes[10].Count, clothes[12].Count, skipped)
	}
}

func TestReactions_CountsOneSale(t *testing.T) {
	// Deux offres notées comme acceptées : la vente ne compte qu'une fois.
	data := offersHeader + "7,1,20,01jan2012 00:00:00,0,1,60\n7,1,20,01jan2012 00:00:01,0,1,70\n"
	reactions, _ := Reactions(offers(t, data), listings(t, lists), nil)
	if r := reactions[12]; r.Bought != 1 || math.Abs(r.Paid-.6) > 1e-6 {
		t.Errorf("vente %v, prix payé %v", r.Bought, r.Paid)
	}
}

func TestReactions_AnswersAndSkips(t *testing.T) {
	row := func(item, kind, answer, price string) string {
		return item + ",1,1,01jan2012 00:00:00," + kind + "," + answer + "," + price + "\n"
	}
	data := offersHeader + row("1", "0", "1", "50") + row("2", "0", "2", "50") + row("3", "0", "0", "50") + row("4", "0", "9", "50") +
		row("5", "0", "1", "101") + // au-dessus du prix affiché
		row("6", "0", "1", "0") + // offre nulle
		row("7", "2", "1", "50") + // début manquant
		row("9", "0", "1", "50") // annonce inconnue
	list := listed("1", "2", "3", "4", "5", "6", "7")
	reactions, skipped := Reactions(offers(t, data), listings(t, list), nil)
	r := reactions[10]
	if skipped != 4 || r.Count != 4 || r.Accepted != .5 || r.Declined != .25 || r.AutoDeclined != 0 || r.Expired != .25 || r.Bought != .5 {
		t.Errorf("%d écartées, %+v", skipped, r)
	}
}

func TestRead_Errors(t *testing.T) {
	good := "7,1,20,02jan2012 00:00:10,1,1,80\n"
	for name, data := range map[string]string{
		"vide":                "",
		"colonne absente":     strings.Replace(threads, "offr_price", "prix", 1),
		"ligne trop courte":   offersHeader + good + "7,1\n",
		"date":                offersHeader + strings.Replace(good, "jan", "xxx", 1),
		"prix":                offersHeader + strings.Replace(good, ",80", ",x", 1),
		"prix négatif":        offersHeader + strings.Replace(good, ",80", ",-1", 1),
		"prix non numérique":  offersHeader + strings.Replace(good, ",80", ",NaN", 1),
		"nature inconnue":     offersHeader + strings.Replace(good, ",1,1,80", ",3,1,80", 1),
		"réponse inconnue":    offersHeader + strings.Replace(good, ",1,1,80", ",1,10,80", 1),
		"objet vide":          offersHeader + good[1:],
		"objet non numérique": offersHeader + "x" + good[1:],
		"objet trop grand":    offersHeader + "99999999999999999999" + good,
	} {
		if _, err := ReadOffers(strings.NewReader(data)); err == nil {
			t.Errorf("offres, %s : erreur attendue", name)
		}
	}
	for name, data := range map[string]string{
		"vide": "", "catégorie vide": lists + "10,8,,,5,0,01jan2012,1000,,,9\n", "prix": lists + "x,8,,1,5,0,01jan2012,1000,,,9\n",
		"jour": lists + "10,8,,1,5,0,32jan2012,1000,,,9\n", "note": lists + "10,8,,1,5,x,01jan2012,1000,,,9\n",
	} {
		if _, err := ReadListings(strings.NewReader(data)); err == nil {
			t.Errorf("annonces, %s : erreur attendue", name)
		}
	}
}

// packed compresse un texte avec gzip.
func packed(t *testing.T, text string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := io.WriteString(w, text); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestRead(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), packed(t, text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("anon_bo_threads.csv.gz", threads)
	if _, _, err := Read(dir); err == nil {
		t.Error("annonces absentes : erreur attendue")
	}
	write("anon_bo_lists.csv.gz", lists)
	o, l, err := Read(dir)
	if err != nil || !reflect.DeepEqual(o, offers(t, threads)) || !reflect.DeepEqual(l, listings(t, lists)) {
		t.Errorf("%v, %v, %v", o, l, err)
	}
	write("anon_bo_threads.csv.gz", "vide")
	if o, l, err := Read(dir); err == nil || o != nil || l != nil {
		t.Errorf("offres illisibles : %v, %v, %v", o, l, err)
	}
}

func TestOpen(t *testing.T) {
	packed := packed(t, threads)
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	read := func(path string) ([]Offer, error) {
		file, err := Open(path)
		if err != nil {
			return nil, err
		}
		got, err := ReadOffers(file)
		return got, errors.Join(err, file.Close())
	}
	if got, err := read(write("bon.gz", packed)); err != nil || len(got) != 6 {
		t.Errorf("%d offres, erreur %v", len(got), err)
	}
	// Un téléchargement interrompu doit se voir.
	if _, err := read(write("coupé.gz", packed[:len(packed)-9])); err == nil {
		t.Error("archive coupée : erreur attendue")
	}
	if _, err := read(write("texte.gz", []byte(threads))); err == nil {
		t.Error("fichier non compressé : erreur attendue")
	}
	if _, err := read(filepath.Join(dir, "absent.gz")); err == nil {
		t.Error("fichier absent : erreur attendue")
	}
}

func TestAnchoring(t *testing.T) {
	counter := func(item, buyer, offer, ask string) string {
		return item + "," + buyer + "," + buyer + ",01jan2012 00:00:00,0,7," + offer + "\n" +
			item + "," + buyer + "," + buyer + ",01jan2012 01:00:00,2,2," + ask + "\n"
	}
	list := listed("1", "2", "3")
	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-6 {
			t.Errorf("%s : pente %v, %v attendue", name, got, want)
		}
	}
	// Chaque vendeur demande toujours le même prix. L'objet 1, trop cher, attire des
	// offres basses : comparer les objets entre eux fait croire à un ancrage.
	fixed := counter("1", "1", "30", "60") + counter("1", "2", "50", "60") + counter("2", "1", "70", "90") + counter("2", "2", "90", "90")
	ignored := counter("3", "1", "20", "10") + counter("3", "2", "20", "120") + counter("4", "1", "20", "30") + // prix incohérents, annonce inconnue
		"3,3,3,01jan2012 00:00:00,0,2,10\n3,3,3,01jan2012 01:00:00,2,2,95\n" // refus, malgré un autre prix ensuite
	alone := counter("3", "4", "80", "90") // un seul acheteur : rien à comparer sur cet objet
	a := Anchoring(offers(t, offersHeader+fixed+ignored), listings(t, list))
	near("prix fixe, même objet", a.SameItem, 0)
	near("prix fixe, tous les objets", a.Overall, .6)
	a = Anchoring(offers(t, offersHeader+fixed+alone), listings(t, list))
	near("un objet vu une fois", a.SameItem, 0)
	if a.Items != 2 {
		t.Errorf("%d objets, 2 attendus", a.Items)
	}
	// Ici, les deux vendeurs suivent vraiment l'offre : 0,3 de moins pour 1 de moins.
	real := counter("1", "1", "30", "60") + counter("1", "2", "50", "66") + counter("2", "1", "60", "80") + counter("2", "2", "80", "86")
	near("ancrage réel", Anchoring(offers(t, offersHeader+real), listings(t, list)).SameItem, .3)
	near("rien à comparer", Anchoring(nil, nil).Overall, 0)
}

func TestInvented(t *testing.T) {
	p := haggling.DefaultParams()
	reactions, err := Invented(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range reactions[6:20] { // l'acheteur de haggling n'offre jamais moins de 30 %
		if sum := r.Accepted + r.Countered + r.Declined; math.Abs(sum-1) > 1e-9 {
			t.Errorf("à %.2f, les parts font %v", r.Offer, sum)
		}
	}
	// À 60 %, l'offre est au plus bas des minimums : elle vexe un peu, et le vendeur
	// n'accepte jamais du premier coup.
	if r := reactions[12]; r.Accepted != 0 || r.Countered < .8 || r.Declined < p.Impatience {
		t.Errorf("à 60 %% : %+v", r)
	}
	if reactions[19].Accepted <= reactions[17].Accepted {
		t.Error("une offre plus haute devrait être plus souvent acceptée")
	}
	p.Steps = 0
	if _, err := Invented(p); err == nil {
		t.Error("paramètres invalides : erreur attendue")
	}
}
