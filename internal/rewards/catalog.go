package rewards

import (
	_ "embed"
	"encoding/csv"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// catalogCSV is written by ER_research/multiplayer/tools/reward_catalog.py.
//
//go:embed catalog.csv
var catalogCSV string

// Entry is one item a reward slot may give: a goods, or an arrow or bolt of
// the weapon table.
type Entry struct {
	ID     int32
	Weapon bool
	Name   string
	Group  string // the picker's chip
	MaxNum int    // the most one can hold
}

// Key is the entry's item.
func (e Entry) Key() Key { return Key{e.ID, e.Weapon} }

var (
	catalogOnce  sync.Once
	catalog      []Entry
	catalogByKey map[Key]Entry
	catalogErr   error
)

func loadCatalog() {
	records, err := csv.NewReader(strings.NewReader(catalogCSV)).ReadAll()
	if err != nil {
		catalogErr = err
		return
	}
	if len(records) < 2 {
		catalogErr = fmt.Errorf("the catalog holds no items")
		return
	}
	catalogByKey = map[Key]Entry{}
	for _, r := range records[1:] {
		if len(r) != 5 {
			catalogErr = fmt.Errorf("catalog row %q is malformed", r)
			return
		}
		id, err1 := strconv.ParseInt(r[0], 10, 32)
		maxNum, err2 := strconv.Atoi(r[3])
		category, err3 := strconv.Atoi(r[4])
		if err1 != nil || err2 != nil || err3 != nil || (category != goodsCategory && category != weaponCategory) {
			catalogErr = fmt.Errorf("catalog row %q is malformed", r)
			return
		}
		e := Entry{ID: int32(id), Weapon: category == weaponCategory, Name: r[1], Group: r[2], MaxNum: maxNum}
		catalog = append(catalog, e)
		catalogByKey[e.Key()] = e
	}
}

// mustLoadCatalog loads the embedded catalog once; a malformed one is a build error.
func mustLoadCatalog() {
	catalogOnce.Do(loadCatalog)
	if catalogErr != nil {
		panic(catalogErr)
	}
}

// Catalog is every item a slot may give, by group and id (a copy).
func Catalog() []Entry {
	mustLoadCatalog()
	return slices.Clone(catalog)
}

// Lookup finds a catalog entry.
func Lookup(item Key) (Entry, bool) {
	mustLoadCatalog()
	e, ok := catalogByKey[item]
	return e, ok
}
