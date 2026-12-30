package edit

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/ogudf/guilan/mcdata"
)

func TestDecide(t *testing.T) {
	stone := mcdata.State("stone")
	at := pos{X: 1}
	rules := []rule{
		{ID: 1, World: "*", Scope: scopeType, Block: "*", Event: evBreak, Action: actDeny},
		{ID: 2, World: "w", Scope: scopeType, Block: "stone", Event: evBreak, Action: actAllow},
		{ID: 3, World: "w", Scope: scopeRegion, Min: at, Max: at, Event: evBreak, Action: actMessage},
		{ID: 4, World: "w", Scope: scopeType, Block: "*", Event: evBreak, Action: actSound},
		{ID: 5, World: "w", Scope: scopeRegion, Min: at, Max: at, Event: evBreak, Action: actSound},
	}
	v := decide(rules, "w", evBreak, at, stone)
	if !v.allow || v.deny || len(v.actions) != 2 || v.actions[0].ID != 3 {
		t.Fatalf("%+v", v)
	}
	if v := decide(rules, "other", evBreak, at, stone); !v.deny || v.actions != nil {
		t.Fatalf("%+v", v)
	}
	for want, name := range map[string]string{"portas": "oak_door", "la": "red_wool", "": "stone", "stone": "stone"} {
		if !typeMatches(want, name) {
			t.Error(want, name)
		}
	}
	if typeMatches("portas", "stone") || typeMatches("nope", "stone") {
		t.Error("matched")
	}
}

func TestRuleStore(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	path := filepath.Join(t.TempDir(), "regras.json")
	s := openRules(path, log)
	if s.has(evStep) || s.wantsClicks("w") {
		t.Fatal("rules from nowhere")
	}
	id, err := s.add(rule{World: "w", Event: evClick}, rule{World: "w", Event: evStep})
	if err != nil || id != 1 || !s.has(evStep) || !s.wantsClicks("w") || s.wantsClicks("v") {
		t.Fatal(id, err)
	}
	s.setSurvival("w", true)
	again := openRules(path, log)
	if len(again.list()) != 2 || !again.survival("w") {
		t.Fatal("not kept")
	}
	again.setSurvival("w", false)
	if n, err := again.remove(func(r rule) bool { return r.Event == evStep }); n != 1 || err != nil || again.has(evStep) {
		t.Fatal(n, err)
	}
	if n, _ := again.remove(func(rule) bool { return false }); n != 0 {
		t.Fatal(n)
	}
	if id, _ := again.add(make([]rule, maxRules)...); id != 0 {
		t.Fatal("over the limit")
	}
	os.WriteFile(path, []byte("{"), 0o644)
	if bad := openRules(path, log); len(bad.list()) != 0 {
		t.Fatal("read garbage")
	}
	if _, err := os.Stat(path + ".bad"); err != nil {
		t.Fatal("garbage not kept", err)
	}
}
