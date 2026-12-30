package store_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/auth"
	"github.com/ogudf/guilan/store"
)

type zzGormRecord struct {
	Nick  string `gorm:"primaryKey;column:nick"`
	Coins int
}

// Uses the real local database, in a table of its own that it drops.
func TestGorm(t *testing.T) {
	db, close, err := guilan.OpenDatabase(auth.DefaultDB(), 10*time.Second, nil)
	if err != nil {
		t.Skip("PostgreSQL unavailable:", err)
	}
	defer close()
	defer db.Migrator().DropTable(&zzGormRecord{})
	b, err := store.Gorm[zzGormRecord](db, "nick")
	if err != nil {
		t.Fatal(err)
	}
	if _, found, err := b.Get("ana"); found || err != nil {
		t.Fatal(found, err)
	}
	for _, coins := range []int{3, 7} { // create, then update
		if err := b.Put("ana", zzGormRecord{"ana", coins}); err != nil {
			t.Fatal(err)
		}
	}
	if v, found, err := b.Get("ana"); !found || err != nil || v.Coins != 7 {
		t.Fatal(v, found, err)
	}
}
