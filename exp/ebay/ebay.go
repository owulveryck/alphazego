// Package ebay lit de vraies négociations, celles de l'option « Best Offer » d'eBay
// en 2012 et 2013, et mesure comment les vendeurs réagissent à une offre.
//
// Les données viennent du NBER et ne sont pas dans ce dépôt :
// https://www.nber.org/research/data/best-offer-sequential-bargaining.
// anon_bo_threads.csv.gz contient les offres, anon_bo_lists.csv.gz les annonces.
//
// # Pièges des données
//
//   - anon_thread_id est réutilisé pour des objets différents : une négociation est
//     donc identifiée par l'objet et l'acheteur.
//   - Les offres ne sont ni groupées ni triées : [ReadOffers] s'en charge.
//   - Un refus ne met pas fin à la négociation : l'acheteur peut refaire une offre.
package ebay

import (
	"bufio"
	"bytes"
	"cmp"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"time"
)

// maxItem borne les numéros d'objet : ils servent d'indices de tableau. Ceux du
// NBER sont inférieurs à 100 millions.
const maxItem = 1 << 28

// Kind est la nature d'une offre.
type Kind uint8

// Natures d'une offre, avec les codes des données (offr_type_id).
const (
	First         Kind = iota // offre de l'acheteur, sans demande du vendeur en cours
	BuyerCounter              // réponse de l'acheteur à une demande du vendeur
	SellerCounter             // autre prix demandé par le vendeur
)

// Answer est la réponse de l'autre partie à une offre.
type Answer uint8

// Réponses à une offre, avec les codes des données (status_id).
const (
	Expired      Answer = 0 // pas de réponse en 48 heures
	Accepted     Answer = 1
	Declined     Answer = 2
	AutoDeclined Answer = 6 // refusée par eBay, sous le seuil fixé par le vendeur
	Countered    Answer = 7 // l'autre partie propose un autre prix
	SoldToOther  Answer = 8 // le vendeur a accepté l'offre de quelqu'un d'autre
	AutoAccepted Answer = 9 // acceptée par eBay, au-dessus du seuil fixé par le vendeur
)

// Offer est une offre, de l'acheteur ou du vendeur, et la réponse reçue.
type Offer struct {
	Item, Buyer uint32
	At          int32 // secondes depuis le 1er janvier 2012
	Price       float32
	Kind        Kind
	Answer      Answer
}

// Accepted indique si l'offre a conclu la vente.
func (o Offer) Accepted() bool { return o.Answer == Accepted || o.Answer == AutoAccepted }

// Listing est l'annonce d'un objet.
type Listing struct {
	Price    float32 // prix affiché, 0 si l'objet est inconnu
	Floor    float32 // seuil sous lequel eBay refuse à la place du vendeur, 0 s'il n'y en a pas
	Usual    float32 // prix moyen du même produit vendu à prix fixe, sans négociation, 0 si inconnu
	Seller   uint32
	Title    uint32 // texte de l'annonce : deux annonces au même titre portent le même numéro
	Feedback uint32 // note du vendeur à la mise en vente : ses évaluations positives moins les négatives, 0 au moins
	Category int32  // grande catégorie (meta_categ_id)
	Start    int32  // mise en vente, en jours depuis le 1er janvier 2012
	Used     bool   // objet d'occasion
}

// firstUsed est le plus petit code d'état (item_cndtn_id) d'un objet d'occasion. Les
// codes inférieurs sont les objets neufs ou remis à neuf.
const firstUsed = 2750

// Listings contient les annonces, par numéro d'objet. Elles sont rangées par pages :
// agrandir un seul tableau de cette taille prendrait trois fois sa mémoire.
type Listings [][]Listing

const pageSize = 1 << 16

// Of retourne l'annonce d'un objet. ok est faux si son prix affiché est inconnu.
func (l Listings) Of(item uint32) (listing Listing, ok bool) {
	page, i := int(item/pageSize), item%pageSize
	if page >= len(l) || l[page] == nil || l[page][i].Price <= 0 {
		return Listing{}, false
	}
	return l[page][i], true
}

// set enregistre l'annonce d'un objet.
func (l *Listings) set(item int, listing Listing) {
	page := item / pageSize
	for page >= len(*l) {
		*l = append(*l, nil)
	}
	if (*l)[page] == nil {
		(*l)[page] = make([]Listing, pageSize)
	}
	(*l)[page][item%pageSize] = listing
}

// Open ouvre un fichier compressé avec gzip. Il est décompressé à part, pendant que
// l'appelant analyse ce qui précède. Une archive incomplète ou abîmée donne une
// erreur de lecture.
func Open(path string) (io.ReadCloser, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	unzip, err := gzip.NewReader(bufio.NewReaderSize(file, 1<<20))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("ebay: %s : %w", path, err), file.Close())
	}
	r, w := io.Pipe()
	go func() {
		_, err := io.CopyBuffer(struct{ io.Writer }{w}, unzip, make([]byte, 1<<20))
		w.CloseWithError(errors.Join(err, file.Close()))
	}()
	return r, nil
}

// Read lit les deux fichiers du NBER dans le dossier dir, en même temps. Il faut deux à
// trois minutes et plusieurs gigaoctets de mémoire.
func Read(dir string) ([]Offer, Listings, error) {
	// Par défaut, Go laisse la mémoire perdue atteindre celle qui sert avant de faire le
	// ménage. Ici, ce serait plusieurs gigaoctets.
	defer debug.SetGCPercent(debug.SetGCPercent(20))
	var offers []Offer
	var offersErr error
	done := make(chan struct{})
	go func() {
		defer close(done)
		offers, offersErr = readFile(filepath.Join(dir, "anon_bo_threads.csv.gz"), ReadOffers)
	}()
	listings, err := readFile(filepath.Join(dir, "anon_bo_lists.csv.gz"), ReadListings)
	<-done
	if err := errors.Join(offersErr, err); err != nil {
		return nil, nil, err
	}
	return offers, listings, nil
}

// readFile ouvre un fichier compressé, le lit et le ferme.
func readFile[T any](path string, parse func(io.Reader) (T, error)) (T, error) {
	file, err := Open(path)
	if err != nil {
		var none T
		return none, err
	}
	result, err := parse(file)
	return result, errors.Join(err, file.Close())
}

// ReadListings lit le fichier des annonces.
func ReadListings(r io.Reader) (Listings, error) {
	t, err := newTable(r, "anon_item_id", "start_price_usd", "decline_price", "meta_categ_id",
		"anon_slr_id", "fdbk_score_start", "auct_start_dt", "item_cndtn_id", "ref_price3", "ref_price4", "anon_title_code")
	if err != nil {
		return nil, err
	}
	var listings Listings
	for t.next() {
		item := t.integer(0, maxItem)
		l := Listing{
			Price: t.number(1), Floor: t.number(2), Category: int32(t.integer(3, 1<<31-1)),
			Seller: uint32(t.integer(4, 1<<32-1)), Feedback: t.feedback(5), Start: t.day(6),
			Used: t.number(7) >= firstUsed, Usual: t.number(8), Title: uint32(t.integer(10, 1<<32-1)),
		}
		if l.Usual == 0 { // pas de vente sous le même titre : le même produit suffit
			l.Usual = t.number(9)
		}
		if t.err != nil {
			break
		}
		listings.set(item, l)
	}
	return listings, t.err
}

// ReadOffers lit le fichier des offres. Elles sont triées par objet, puis par
// acheteur, puis par date.
func ReadOffers(r io.Reader) ([]Offer, error) {
	t, err := newTable(r, "anon_item_id", "anon_byr_id", "src_cre_date", "offr_price", "offr_type_id", "status_id")
	if err != nil {
		return nil, err
	}
	var offers []Offer
	for t.next() {
		offers = append(offers, Offer{
			Item: uint32(t.integer(0, maxItem)), Buyer: uint32(t.integer(1, 1<<32-1)),
			At: t.date(2), Price: t.number(3),
			Kind: Kind(t.integer(4, int(SellerCounter))), Answer: Answer(t.integer(5, int(AutoAccepted))),
		})
	}
	if t.err != nil {
		return nil, t.err
	}
	return sorted(offers), nil
}

// sorted trie les offres. Les numéros d'objet sont petits : les ranger directement à
// leur place est bien plus rapide qu'un tri par comparaisons.
func sorted(offers []Offer) []Offer {
	var last uint32
	for _, o := range offers {
		last = max(last, o.Item)
	}
	next := make([]int, int(last)+2) // next[i+1] : nombre d'offres sur l'objet i
	for _, o := range offers {
		next[o.Item+1]++
	}
	for i := 1; i < len(next); i++ {
		next[i] += next[i-1] // next[i] : première place de l'objet i
	}
	result := make([]Offer, len(offers))
	for _, o := range offers {
		result[next[o.Item]] = o
		next[o.Item]++
	}
	start := 0
	for i := 1; i <= len(result); i++ {
		if i == len(result) || result[i].Item != result[start].Item {
			slices.SortStableFunc(result[start:i], func(a, b Offer) int {
				return cmp.Or(cmp.Compare(a.Buyer, b.Buyer), cmp.Compare(a.At, b.At), cmp.Compare(a.Kind, b.Kind))
			})
			start = i
		}
	}
	return result
}

// Negotiations parcourt les négociations : les offres d'un acheteur sur un objet,
// dans l'ordre. offers doit être trié, comme le fait [ReadOffers].
func Negotiations(offers []Offer) func(yield func([]Offer) bool) {
	return func(yield func([]Offer) bool) {
		start := 0
		for i := 1; i <= len(offers); i++ {
			if i == len(offers) || offers[i].Item != offers[start].Item || offers[i].Buyer != offers[start].Buyer {
				if !yield(offers[start:i]) {
					return
				}
				start = i
			}
		}
	}
}

// table lit certaines colonnes d'un fichier CSV sans guillemets.
type table struct {
	scan    *bufio.Scanner
	names   []string
	columns []int // position de chaque nom dans une ligne
	width   int   // nombre de colonnes du fichier
	fields  [][]byte
	line    int
	err     error
	days    map[string]int32 // jours déjà lus : il y en a peu, et les relire est lent
}

func newTable(r io.Reader, names ...string) (*table, error) {
	t := &table{scan: bufio.NewScanner(r), names: names, line: 1, days: map[string]int32{}}
	t.scan.Buffer(make([]byte, 1<<20), 1<<20)
	if !t.scan.Scan() {
		return nil, errors.Join(errors.New("ebay: fichier vide"), t.scan.Err())
	}
	header := bytes.Split(t.scan.Bytes(), []byte{','})
	t.width = len(header)
	for _, name := range names {
		i := slices.IndexFunc(header, func(h []byte) bool { return string(h) == name })
		if i < 0 {
			return nil, fmt.Errorf("ebay: colonne %s absente", name)
		}
		t.columns = append(t.columns, i)
	}
	return t, nil
}

// next passe à la ligne suivante. Il retourne faux à la fin ou après une erreur.
func (t *table) next() bool {
	if t.err != nil {
		return false
	}
	if !t.scan.Scan() {
		t.err = t.scan.Err()
		return false
	}
	t.line++
	t.fields = t.fields[:0]
	for rest, more := t.scan.Bytes(), true; more; {
		var field []byte
		field, rest, more = bytes.Cut(rest, []byte{','})
		t.fields = append(t.fields, field)
	}
	if len(t.fields) != t.width {
		t.err = fmt.Errorf("ebay: ligne %d : %d colonnes, %d attendues", t.line, len(t.fields), t.width)
		return false
	}
	return true
}

// fail retient la première erreur.
func (t *table) fail(i int) {
	if t.err == nil {
		t.err = fmt.Errorf("ebay: ligne %d : %s invalide (%q)", t.line, t.names[i], t.fields[t.columns[i]])
	}
}

// integer lit un entier entre 0 et limit.
func (t *table) integer(i, limit int) int {
	field := t.fields[t.columns[i]]
	n := 0
	for _, c := range field {
		if c < '0' || c > '9' || n > limit {
			t.fail(i)
			return 0
		}
		n = n*10 + int(c-'0')
	}
	if len(field) == 0 || n > limit {
		t.fail(i)
		return 0
	}
	return n
}

// number lit un prix. Une case vide vaut 0.
func (t *table) number(i int) float32 {
	field := t.fields[t.columns[i]]
	if len(field) == 0 {
		return 0
	}
	x, err := strconv.ParseFloat(string(field), 32)
	if err != nil || !(x >= 0) {
		t.fail(i)
	}
	return float32(x)
}

// feedback lit la note d'un vendeur. Quelques-unes sont négatives : elles comptent pour 0.
func (t *table) feedback(i int) uint32 {
	field := t.fields[t.columns[i]]
	if len(field) > 0 && field[0] == '-' {
		return 0
	}
	return uint32(t.number(i))
}

// origin est la date à partir de laquelle on compte les secondes.
var origin = time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC).Unix()

// date lit une date comme 03jul2012 18:03:24.
func (t *table) date(i int) int32 {
	at, err := time.Parse("02Jan2006 15:04:05", string(t.fields[t.columns[i]]))
	if err != nil {
		t.fail(i)
	}
	return int32(at.Unix() - origin)
}

// day lit un jour comme 03jul2012.
func (t *table) day(i int) int32 {
	field := t.fields[t.columns[i]]
	day, ok := t.days[string(field)]
	if !ok {
		at, err := time.Parse("02Jan2006", string(field))
		if err != nil {
			t.fail(i)
			return 0
		}
		day = int32((at.Unix() - origin) / (24 * 3600))
		t.days[string(field)] = day
	}
	return day
}
