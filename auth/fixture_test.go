package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const fakeID = "0123456789abcdef0123456789abcdef"

type fake struct {
	*httptest.Server
	down    atomic.Bool
	lookups atomic.Int32
	extra   atomic.Value // another premium name
}

// newFake knows one premium account, "Premium", whose session hash is "good".
func newFake(t *testing.T) (*fake, *Mojang) {
	f := &fake{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.down.Load() {
			w.WriteHeader(500)
			return
		}
		profile := `{"id":"` + fakeID + `","name":"Premium","properties":[{"name":"textures","value":"dmFsdWU=","signature":"c2ln"}]}`
		switch {
		case strings.HasPrefix(r.URL.Path, "/name/"):
			f.lookups.Add(1)
			if extra, _ := f.extra.Load().(string); extra != "" && strings.EqualFold(r.URL.Path, "/name/"+extra) {
				w.Write([]byte(strings.Replace(profile, `"Premium"`, `"`+extra+`"`, 1)))
			} else if strings.EqualFold(r.URL.Path, "/name/premium") {
				w.Write([]byte(profile))
			} else {
				w.WriteHeader(404)
			}
		case r.URL.Path == "/session/minecraft/hasJoined":
			if r.URL.Query().Get("serverId") == "good" {
				w.Write([]byte(profile))
			} else {
				w.WriteHeader(204)
			}
		case r.URL.Path == "/session/minecraft/profile/"+fakeID:
			w.Write([]byte(profile))
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(f.Close)
	return f, NewMojang(MojangConfig{ProfileURLs: []string{f.URL + "/name/"}, SessionURL: f.URL})
}
