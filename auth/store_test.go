package auth

import (
	"context"
	"testing"
)

func TestDatabaseDown(t *testing.T) {
	cfg := DefaultDB()
	cfg.Port = 1
	store := OpenStore(cfg, nil)
	defer store.Close()
	g := NewAccounts(store, NewMojang(MojangConfig{ProfileURLs: []string{"http://127.0.0.1:1/"}}), nil).Gate("someone")
	if r := g.Command(context.Background(), "/login segredo1"); r.Authenticated || r.Kick {
		t.Fatal(r)
	}
}
