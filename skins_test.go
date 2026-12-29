package guilan

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/ogudf/guilan/auth"
)

func TestNickSkins(t *testing.T) {
	mojang := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/name/Steve":
			w.Write([]byte(`{"id":"0123456789abcdef0123456789abcdef","name":"Steve"}`))
		case "/session/minecraft/profile/0123456789abcdef0123456789abcdef":
			w.Write([]byte(`{"id":"0123456789abcdef0123456789abcdef","name":"Steve","properties":[{"name":"textures","value":"v","signature":"s"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mojang.Close()
	n := newNickSkins(auth.MojangConfig{ProfileURLs: []string{mojang.URL + "/name/"}, SessionURL: mojang.URL}, slog.Default())
	p, err := n.OfflineProfile(context.Background(), "Steve", netip.Addr{})
	if err != nil || len(p.Properties) != 1 || p.Properties[0].Value != "v" {
		t.Fatal(p, err)
	}
}
