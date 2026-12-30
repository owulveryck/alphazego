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
	Category int32   // grande catégorie (meta_categ_id)
}

// Listings contient les annonces, par numéro d'objet.
type Listings []Listing

// Of retourne l'annonce d'un objet. ok est faux si son prix affiché est inconnu.
func (l Listings) Of(item uint32) (listing Listing, ok bool) {
	if int(item) >= len(l) || l[item].Price <= 0 {
		return Listing{}, false
	}
	return l[item], true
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

// ReadListings lit le fichier des annonces.
func ReadListings(r io.Reader) (Listings, error) {
	t, err := newTable(r, "anon_item_id", "start_price_usd", "decline_price", "meta_categ_id")
	if err != nil {
		return nil, err
	}
	var listings Listings
	for t.next() {
		item := t.integer(0, maxItem)
		l := Listing{Price: t.number(1), Floor: t.number(2), Category: int32(t.integer(3, 1<<31-1))}
		if t.err != nil {
			break
		}
		if item >= len(listings) {
			listings = append(listings, make(Listings, item+1-len(listings))...)
		}
		listings[item] = l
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
}

func newTable(r io.Reader, names ...string) (*table, error) {
	t := &table{scan: bufio.NewScanner(r), names: names, line: 1}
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
