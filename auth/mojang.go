package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/ogudf/guilan/protocol"
)

// MojangConfig holds the endpoints; zero values mean the official ones.
type MojangConfig struct {
	ProfileURLs []string // name lookup bases, tried in order; the name is appended
	SessionURL  string   // base of /session/minecraft/...
	HTTP        *http.Client
}

const (
	positiveTTL  = time.Hour
	negativeTTL  = 5 * time.Minute
	texturesTTL  = 30 * time.Minute
	cacheLimit   = 20000
	bucketSize   = 100
	bucketRefill = time.Second
	fetchTimeout = 7 * time.Second
)

var errRateLimited = errors.New("mojang: rate limited")

// Mojang is a cached, rate limited client of the Mojang APIs. It is safe for
// concurrent use and must not be called from a game goroutine.
type Mojang struct {
	cfg    MojangConfig
	now    func() time.Time
	names  cache[nameEntry]
	skins  cache[[]protocol.Property]
	flight singleflight.Group

	mu      sync.Mutex
	tokens  float64
	refill  time.Time
	blocked time.Time // set by a 429
}

type nameEntry struct {
	ID, Name string
	Found    bool
}

// NewMojang builds a client.
func NewMojang(cfg MojangConfig) *Mojang {
	if len(cfg.ProfileURLs) == 0 {
		cfg.ProfileURLs = []string{
			"https://api.mojang.com/users/profiles/minecraft/",
			"https://api.minecraftservices.com/minecraft/profile/lookup/name/",
		}
	}
	if cfg.SessionURL == "" {
		cfg.SessionURL = "https://sessionserver.mojang.com"
	}
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: fetchTimeout}
	}
	return &Mojang{cfg: cfg, now: time.Now, tokens: bucketSize, refill: time.Now()}
}

// lookup tells whether name belongs to an original account. A known premium
// name keeps being reported as such during outages (the stricter answer); an
// expired "not premium" answer is never trusted.
func (m *Mojang) lookup(ctx context.Context, name string) (nameEntry, error) {
	key := strings.ToLower(name)
	cached, at, ok := m.names.get(key)
	if ok {
		ttl := negativeTTL
		if cached.Found {
			ttl = positiveTTL
		}
		if m.now().Sub(at) < ttl {
			return cached, nil
		}
	}
	v, err := m.do(ctx, "n:"+key, func(ctx context.Context) (any, error) {
		e, err := m.fetchName(ctx, name)
		if err == nil {
			m.names.put(key, e, m.now())
		}
		return e, err
	})
	if err != nil {
		if ok && cached.Found {
			return cached, nil
		}
		return nameEntry{}, err
	}
	return v.(nameEntry), nil
}

func (m *Mojang) fetchName(ctx context.Context, name string) (nameEntry, error) {
	var last error
	for _, base := range m.cfg.ProfileURLs {
		if !m.take() {
			return nameEntry{}, errRateLimited
		}
		var body struct{ ID, Name string }
		status, err := m.getJSON(ctx, base+url.PathEscape(name), &body)
		switch {
		case err != nil:
			last = err
		case status == http.StatusOK:
			if _, ok := protocol.ParseUUID(body.ID); !ok {
				last = errors.New("mojang: invalid profile")
				continue
			}
			return nameEntry{ID: body.ID, Name: body.Name, Found: true}, nil
		case status == http.StatusNotFound || status == http.StatusNoContent:
			return nameEntry{}, nil
		default:
			last = fmt.Errorf("mojang: status %d", status)
		}
	}
	return nameEntry{}, last
}

type sessionProfile struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Properties []struct {
		Name      string `json:"name"`
		Value     string `json:"value"`
		Signature string `json:"signature"`
	} `json:"properties"`
}

func (p sessionProfile) props() []protocol.Property {
	var out []protocol.Property
	for _, v := range p.Properties {
		if v.Name == "textures" && len(v.Value) < 32767 && len(v.Signature) < 32767 {
			out = append(out, protocol.Property{Name: v.Name, Value: v.Value, Signature: v.Signature})
		}
	}
	return out
}

// hasJoined asks the session server; ok is false if the player did not
// authenticate.
func (m *Mojang) hasJoined(ctx context.Context, name, serverHash string) (p sessionProfile, ok bool, err error) {
	q := url.Values{"username": {name}, "serverId": {serverHash}}
	status, err := m.getJSON(ctx, m.cfg.SessionURL+"/session/minecraft/hasJoined?"+q.Encode(), &p)
	switch {
	case err != nil:
		return p, false, err
	case status == http.StatusOK:
		return p, true, nil
	case status == http.StatusNoContent || status == http.StatusForbidden:
		return p, false, nil
	}
	return p, false, fmt.Errorf("mojang: status %d", status)
}

// Textures returns the signed skin of the original account called name, or nil
// if there is none. It blocks: keep it off the game goroutines.
func (m *Mojang) Textures(ctx context.Context, name string) ([]protocol.Property, error) {
	return m.textures(ctx, name, false)
}

// textures returns the signed skin of the original account called name, or nil
// if there is none. force skips a fresh cache entry.
func (m *Mojang) textures(ctx context.Context, name string, force bool) ([]protocol.Property, error) {
	e, err := m.lookup(ctx, name)
	if err != nil || !e.Found {
		return nil, err
	}
	cached, at, ok := m.skins.get(e.ID)
	if ok && !force && m.now().Sub(at) < texturesTTL {
		return cached, nil
	}
	v, err := m.do(ctx, "s:"+e.ID, func(ctx context.Context) (any, error) {
		if !m.take() {
			return nil, errRateLimited
		}
		var p sessionProfile
		status, err := m.getJSON(ctx, m.cfg.SessionURL+"/session/minecraft/profile/"+url.PathEscape(e.ID)+"?unsigned=false", &p)
		if err != nil {
			return nil, err
		}
		if status != http.StatusOK && status != http.StatusNoContent {
			return nil, fmt.Errorf("mojang: status %d", status)
		}
		props := p.props()
		m.skins.put(e.ID, props, m.now())
		return props, nil
	})
	if err != nil {
		if ok {
			return cached, nil
		}
		return nil, err
	}
	return v.([]protocol.Property), nil
}

// do merges concurrent identical requests.
func (m *Mojang) do(ctx context.Context, key string, f func(context.Context) (any, error)) (any, error) {
	ch := m.flight.DoChan(key, func() (v any, err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("mojang: panic: %v", r)
			}
		}()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*fetchTimeout)
		defer cancel()
		return f(ctx)
	})
	select {
	case r := <-ch:
		return r.Val, r.Err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (m *Mojang) take() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	if now.Before(m.blocked) {
		return false
	}
	m.tokens = min(bucketSize, m.tokens+float64(now.Sub(m.refill))/float64(bucketRefill))
	m.refill = now
	if m.tokens < 1 {
		return false
	}
	m.tokens--
	return true
}

func (m *Mojang) getJSON(ctx context.Context, u string, v any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, err
	}
	res, err := m.cfg.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusTooManyRequests {
		wait := 30 * time.Second
		if s, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && s > 0 {
			wait = min(time.Duration(s)*time.Second, 10*time.Minute)
		}
		m.mu.Lock()
		m.blocked = m.now().Add(wait)
		m.mu.Unlock()
		return res.StatusCode, errRateLimited
	}
	if res.StatusCode == http.StatusOK {
		if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(v); err != nil {
			return res.StatusCode, fmt.Errorf("mojang: %w", err)
		}
	}
	return res.StatusCode, nil
}

func (c *cache[V]) delete(k string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.m, k)
}

// cache is a small bounded map.
type cache[V any] struct {
	mu sync.Mutex
	m  map[string]cacheItem[V]
}

type cacheItem[V any] struct {
	v  V
	at time.Time
}

func (c *cache[V]) get(k string) (V, time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	it, ok := c.m[k]
	return it.v, it.at, ok
}

func (c *cache[V]) put(k string, v V, at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[string]cacheItem[V]{}
	}
	if _, ok := c.m[k]; !ok && len(c.m) >= cacheLimit {
		for old := range c.m { // evict an arbitrary entry
			delete(c.m, old)
			break
		}
	}
	c.m[k] = cacheItem[V]{v, at}
}
