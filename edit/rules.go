package edit

import (
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/ogudf/guilan/mcdata"
)

// Events a rule reacts to.
const (
	evClick = "clicar"
	evBreak = "quebrar"
	evPlace = "colocar"
	evStep  = "pisar"
)

// Actions of a rule.
const (
	actAllow    = "permitir"
	actDeny     = "negar"
	actOpen     = "abrir"
	actTeleport = "teleportar"
	actMessage  = "mensagem"
	actSound    = "som"
	actBlock    = "bloco"
	actLaunch   = "lancar"
)

// Scopes of a rule.
const (
	scopeType   = "tipo"
	scopeBlock  = "bloco"
	scopeRegion = "regiao"
)

const allWorlds = "*"

const maxRules = 2000

type rule struct {
	ID     int    `json:"id"`
	World  string `json:"mundo"` // full world name, or "*"
	Scope  string `json:"alvo"`
	Block  string `json:"tipo,omitempty"` // for scopeType: name, "*" or a group
	Min    pos    `json:"min"`
	Max    pos    `json:"max"`
	Event  string `json:"evento"`
	Action string `json:"acao"`

	Text    string      `json:"texto,omitempty"` // mensagem, som or block spec
	Seconds int         `json:"segundos,omitempty"`
	At      *[3]float64 `json:"destino,omitempty"` // teleportar, abrir, bloco, lancar
	Dest    string      `json:"destino_mundo,omitempty"`
	By      string      `json:"por"`
}

// groups are the block families a type rule may name.
var groups = map[string]string{"portas": "_door", "alcapoes": "_trapdoor", "porteiras": "_fence_gate", "botoes": "_button",
	"placas": "_pressure_plate", "la": "_wool", "escadas": "_stairs"}

func typeMatches(want, name string) bool {
	if want == "" || want == "*" || want == name {
		return true
	}
	suffix := groups[want]
	return suffix != "" && strings.HasSuffix(name, suffix)
}

// specificity ranks overlapping rules.
func (r *rule) specificity() int {
	switch {
	case r.Scope == scopeBlock:
		return 3
	case r.Scope == scopeRegion:
		return 2
	case r.Block != "*":
		return 1
	}
	return 0
}

func (r *rule) applies(world, event string, at pos, state uint16) bool {
	if r.Event != event || r.World != allWorlds && r.World != world {
		return false
	}
	if r.Scope == scopeType {
		return typeMatches(r.Block, mcdata.BlockName(state))
	}
	return box{r.Min, r.Max}.contains(at)
}

// verdict is what the rules say about one event.
type verdict struct {
	deny, allow bool
	actions     []rule
}

// decide picks the most specific (then newest) permission and every action of
// the most specific level that has actions.
func decide(rules []rule, world, event string, at pos, state uint16) (v verdict) {
	var perm *rule
	level := -1
	for i := range rules {
		r := &rules[i]
		if !r.applies(world, event, at, state) {
			continue
		}
		if r.Action == actAllow || r.Action == actDeny {
			if perm == nil || r.specificity() > perm.specificity() || r.specificity() == perm.specificity() && r.ID > perm.ID {
				perm = r
			}
			continue
		}
		switch s := r.specificity(); {
		case s > level:
			level, v.actions = s, []rule{*r}
		case s == level:
			v.actions = append(v.actions, *r)
		}
	}
	if perm != nil {
		v.deny, v.allow = perm.Action == actDeny, perm.Action == actAllow
	}
	return v
}

type ruleFile struct {
	Next     int             `json:"proximo"`
	Rules    []rule          `json:"regras"`
	Survival map[string]bool `json:"sobrevivencia"` // world name
}

// ruleStore keeps the rules in memory and on disk. Safe for concurrent use.
type ruleStore struct {
	path string
	log  *slog.Logger

	mu     sync.RWMutex
	data   ruleFile
	events map[string]bool // events that have at least one rule
}

func openRules(path string, log *slog.Logger) *ruleStore {
	s := &ruleStore{path: path, log: log}
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, &s.data)
	}
	if err != nil && !isMissing(err) {
		log.Error("block rules unreadable, kept as .bad", "path", path, "err", err)
		os.Rename(path, path+".bad")
		s.data = ruleFile{}
	}
	if s.data.Survival == nil {
		s.data.Survival = map[string]bool{}
	}
	s.index()
	return s
}

// index must be called with mu held for writing (or before sharing).
func (s *ruleStore) index() {
	s.events = map[string]bool{}
	for _, r := range s.data.Rules {
		s.events[r.Event] = true
	}
}

// save must be called with mu held. Rules change rarely and the file is small.
func (s *ruleStore) save() error {
	return writeFile(s.path, func(w io.Writer) error {
		e := json.NewEncoder(w)
		e.SetIndent("", "  ")
		return e.Encode(s.data)
	})
}

// add stores rules and returns the ID of the first; 0 if there are too many.
func (s *ruleStore) add(list ...rule) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.data.Rules)+len(list) > maxRules {
		return 0, nil
	}
	first := s.data.Next + 1
	for _, r := range list {
		s.data.Next++
		r.ID = s.data.Next
		s.data.Rules = append(s.data.Rules, r)
	}
	s.index()
	return first, s.save()
}

// remove deletes the rules match accepts and returns how many.
func (s *ruleStore) remove(match func(rule) bool) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.data.Rules)
	s.data.Rules = slices.DeleteFunc(s.data.Rules, match)
	if n -= len(s.data.Rules); n == 0 {
		return 0, nil
	}
	s.index()
	return n, s.save()
}

func (s *ruleStore) list() []rule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.data.Rules)
}

func (s *ruleStore) has(event string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.events[event]
}

func (s *ruleStore) decide(world, event string, at pos, state uint16) verdict {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.events[event] {
		return verdict{}
	}
	return decide(s.data.Rules, world, event, at, state)
}

// wantsClicks reports rules that need the block clicks of the world.
func (s *ruleStore) wantsClicks(world string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.ContainsFunc(s.data.Rules, func(r rule) bool {
		return (r.Event == evClick || r.Event == evPlace) && (r.World == allWorlds || r.World == world)
	})
}

func (s *ruleStore) survival(world string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.Survival[world]
}

func (s *ruleStore) setSurvival(world string, on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if on {
		s.data.Survival[world] = true
	} else {
		delete(s.data.Survival, world)
	}
	if err := s.save(); err != nil {
		s.log.Error("saving block rules", "err", err)
	}
}
