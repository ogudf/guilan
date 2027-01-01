package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewerReleases(t *testing.T) {
	tags := []string{"v0.0.7", "v0.0.10", "v0.0.9", "v0.0.11-1", "v2.1.0", "v1.0.0", "lixo"}
	for current, want := range map[string][2]string{
		"v0.0.7":                              {"v0.0.10", "v2.1.0"},
		"v0.0.10":                             {"", "v2.1.0"},
		"v0.0.10+dirty":                       {"", "v2.1.0"},
		"v0.0.10-0.20261231000000-abcdef0123": {"v0.0.10", "v2.1.0"},
		"v1.0.0":                              {"", "v2.1.0"},
		"v2.0.0":                              {"v2.1.0", ""},
		"v3.0.0":                              {"", ""},
		"":                                    {"", ""},
	} {
		if minor, major := newerReleases(current, tags); [2]string{minor, major} != want {
			t.Errorf("newerReleases(%q) = %q, %q, want %q", current, minor, major, want)
		}
	}
}

func TestReleaseCache(t *testing.T) {
	var hits atomic.Int32
	var down atomic.Bool
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		if down.Load() {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Write([]byte(`[{"tag_name":"v0.0.9","draft":true},{"tag_name":"v0.0.8","prerelease":true},{"tag_name":"v0.0.7"}]`))
	}))
	defer gh.Close()

	r := &releaseCache{url: gh.URL}
	for range 2 {
		tags, err := r.get(context.Background())
		if err != nil || !slices.Equal(tags, []string{"v0.0.7"}) {
			t.Fatal(tags, err)
		}
	}
	if hits.Load() != 1 {
		t.Fatal("not cached:", hits.Load())
	}
	// An expired cache survives a failure, which is cached too.
	down.Store(true)
	r.at = time.Now().Add(-releasesTTL)
	if tags, err := r.get(context.Background()); err == nil || len(tags) != 1 {
		t.Fatal(tags, err)
	}
	if _, err := r.get(context.Background()); err != nil || hits.Load() != 2 {
		t.Fatal(err, hits.Load())
	}
}
