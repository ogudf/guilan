package guilan_test

import (
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/auth"
	"github.com/ogudf/guilan/server"
)

// noDatabase is where nothing listens.
var noDatabase = auth.DBConfig{Host: "127.0.0.1", Port: 1, User: "u", Password: "p", Database: "d"}

func TestOpenDatabaseGivesUp(t *testing.T) {
	db, close, err := guilan.OpenDatabase(noDatabase, 50*time.Millisecond, nil)
	if err == nil || db != nil || close != nil {
		t.Fatal(db, err)
	}
}

func TestLinksTo(t *testing.T) {
	links := guilan.LinksTo(func(*server.Player) bool { return false }, "lobby", "pvp")
	if len(links) != 2 || links[1].Command != "pvp" || links[1].To != "pvp" || links[1].Help != "Vai para pvp" || links[1].Allow(nil) {
		t.Fatalf("%+v", links)
	}
	if guilan.LinksTo(nil) != nil {
		t.Fatal("links without names")
	}
}
