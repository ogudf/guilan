package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ogudf/guilan/protocol"
)

const (
	modulePath  = "github.com/ogudf/guilan"
	releasesURL = "https://api.github.com/repos/ogudf/guilan/releases?per_page=100"
	releasesTTL = 10 * time.Minute
)

// engineVersion is the version of Guilan in this binary, "" if the build did
// not record one.
var engineVersion = sync.OnceValue(func() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	m := &info.Main
	for _, d := range info.Deps {
		if d.Path == modulePath {
			m = d
		}
	}
	if m.Path != modulePath || m.Replace != nil || !strings.HasPrefix(m.Version, "v") {
		return ""
	}
	return m.Version
})

type semver struct {
	n   [3]int
	pre bool
}

func parseSemver(v string) (s semver, ok bool) {
	v, ok = strings.CutPrefix(v, "v")
	if !ok {
		return s, false
	}
	v, _, _ = strings.Cut(v, "+")
	v, _, s.pre = strings.Cut(v, "-")
	parts := strings.Split(v, ".")
	if len(parts) != len(s.n) {
		return s, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return s, false
		}
		s.n[i] = n
	}
	return s, true
}

// after reports whether the release s is newer than v.
func (s semver) after(v semver) bool {
	for i := range s.n {
		if s.n[i] != v.n[i] {
			return s.n[i] > v.n[i]
		}
	}
	return v.pre && !s.pre
}

// newerReleases are the highest of tags newer than current: minor within its
// major version and major above it, "" if none. Tags with a suffix are not
// releases.
func newerReleases(current string, tags []string) (minor, major string) {
	cur, ok := parseSemver(current)
	if !ok {
		return "", ""
	}
	best, top := cur, cur
	for _, tag := range tags {
		v, ok := parseSemver(tag)
		switch {
		case !ok || v.pre:
		case v.n[0] == cur.n[0]:
			if v.after(best) {
				best, minor = v, tag
			}
		case v.n[0] > cur.n[0] && v.after(top):
			top, major = v, tag
		}
	}
	return minor, major
}

// releaseCache keeps the published release tags for releasesTTL, failures
// included, so that /version cannot be used to flood GitHub.
type releaseCache struct {
	mu   sync.Mutex
	url  string // "" = releasesURL
	at   time.Time
	tags []string
}

func (r *releaseCache) get(ctx context.Context) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.at.IsZero() && time.Since(r.at) < releasesTTL {
		return r.tags, nil
	}
	tags, err := r.fetch(ctx)
	r.at = time.Now()
	if err == nil {
		r.tags = tags
	}
	return r.tags, err
}

func (r *releaseCache) fetch(ctx context.Context) ([]string, error) {
	url := r.url
	if url == "" {
		url = releasesURL
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "guilan")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("releases: %s", res.Status)
	}
	var releases []struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if err := json.NewDecoder(res.Body).Decode(&releases); err != nil {
		return nil, err
	}
	var tags []string
	for _, rel := range releases {
		if !rel.Draft && !rel.Prerelease {
			tags = append(tags, rel.Tag)
		}
	}
	return tags, nil
}

// replyVersion answers /version at once with the running version and later
// with the newer releases GitHub has, if any.
func replyVersion(c *CommandContext, current string) {
	if current == "" {
		c.Reply(protocol.C("white", "Este servidor roda Guilan (versão desconhecida)."))
		return
	}
	c.Reply(protocol.C("white", "Este servidor roda Guilan "+current+"."))
	s, p := c.Server, c.Player
	s.Async(func(ctx context.Context) {
		tags, err := s.releases.get(ctx)
		if err != nil {
			s.log.Debug("release check failed", "err", err)
		}
		minor, major := newerReleases(current, tags)
		if minor == "" && major == "" {
			return
		}
		notice := func() {
			if minor != "" {
				c.Reply(protocol.C("yellow", "Nova versão disponível: "+minor))
			}
			if major != "" {
				c.Reply(protocol.C("gold", "Nova versão principal disponível: "+major+" (pode exigir mudanças no código)"))
			}
			c.Reply(protocol.C("gray", "github.com/ogudf/guilan/releases"))
		}
		if p != nil {
			p.Do(notice)
		} else {
			s.Post(notice)
		}
	})
}
