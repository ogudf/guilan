package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestMojangDefaults(t *testing.T) {
	m := NewMojang(MojangConfig{})
	if len(m.cfg.ProfileURLs) != 2 || m.cfg.SessionURL == "" || m.cfg.HTTP.Timeout != fetchTimeout {
		t.Fatalf("%+v", m.cfg)
	}
}

func TestMojangCache(t *testing.T) {
	f, m := newFake(t)
	now := time.Now()
	m.now = func() time.Time { return now }
	ctx := context.Background()
	for range 2 {
		if e, err := m.lookup(ctx, "Premium"); err != nil || !e.Found {
			t.Fatal(e, err)
		}
		if e, err := m.lookup(ctx, "nobody"); err != nil || e.Found {
			t.Fatal(e, err)
		}
	}
	if n := f.lookups.Load(); n != 2 {
		t.Fatal("not cached:", n)
	}
	if p, err := m.Textures(ctx, "premium"); err != nil || len(p) != 1 || p[0].Name != "textures" {
		t.Fatal(p, err)
	}
	// In an outage an original name stays original; an old "not premium" is not
	// trusted.
	f.down.Store(true)
	now = now.Add(2 * positiveTTL)
	if e, err := m.lookup(ctx, "premium"); err != nil || !e.Found {
		t.Fatal(e, err)
	}
	if p, err := m.Textures(ctx, "premium"); err != nil || len(p) != 1 {
		t.Fatal("stale skin not served", p, err)
	}
	if _, err := m.lookup(ctx, "nobody"); err == nil {
		t.Fatal("stale negative answer trusted")
	}
}

func TestMojangRateLimit(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer s.Close()
	m := NewMojang(MojangConfig{ProfileURLs: []string{s.URL + "/"}, SessionURL: s.URL})
	now := time.Now()
	m.now = func() time.Time { return now }
	if _, err := m.lookup(context.Background(), "a"); !errors.Is(err, errRateLimited) {
		t.Fatal(err)
	}
	if m.take() {
		t.Fatal("asked while blocked")
	}
	now = now.Add(2 * time.Minute)
	if !m.take() {
		t.Fatal("still blocked")
	}
	m.tokens = 0
	m.refill = now
	if m.take() {
		t.Fatal("no tokens left")
	}
	now = now.Add(bucketRefill)
	if !m.take() {
		t.Fatal("not refilled")
	}
}

func TestMojangHasJoined(t *testing.T) {
	f, m := newFake(t)
	ctx := context.Background()
	if p, ok, err := m.hasJoined(ctx, "Premium", "good"); !ok || err != nil || p.ID != fakeID {
		t.Fatal(p, ok, err)
	}
	if _, ok, err := m.hasJoined(ctx, "Premium", "bad"); ok || err != nil {
		t.Fatal(ok, err)
	}
	f.down.Store(true)
	if _, _, err := m.hasJoined(ctx, "Premium", "good"); err == nil {
		t.Fatal("outage not reported")
	}
}

func TestSessionProps(t *testing.T) {
	var p sessionProfile
	p.Properties = append(p.Properties, struct {
		Name      string `json:"name"`
		Value     string `json:"value"`
		Signature string `json:"signature"`
	}{Name: "other"})
	if p.props() != nil {
		t.Fatal("only textures are kept")
	}
}

func TestCacheBound(t *testing.T) {
	var c cache[int]
	for i := range cacheLimit + 10 {
		c.put(strconv.Itoa(i), i, time.Time{})
	}
	if len(c.m) != cacheLimit {
		t.Fatal(len(c.m))
	}
	k := strconv.Itoa(cacheLimit + 9)
	if v, _, ok := c.get(k); !ok || v != cacheLimit+9 {
		t.Fatal(v, ok)
	}
	c.delete(k)
	if _, _, ok := c.get(k); ok {
		t.Fatal("not deleted")
	}
}
