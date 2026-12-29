package protocol

import "testing"

func TestLinkify(t *testing.T) {
	got := Linkify(C("gray", "entre em discord.gg/nuhNnpErne! ou http://a.com/x?y=1.")).JSON()
	want := `{"text":"","color":"gray","extra":[{"text":"entre em "},` +
		`{"text":"discord.gg/nuhNnpErne","underlined":true,"clickEvent":{"action":"open_url","value":"https://discord.gg/nuhNnpErne"}},` +
		`{"text":"! ou "},` +
		`{"text":"http://a.com/x?y=1","underlined":true,"clickEvent":{"action":"open_url","value":"http://a.com/x?y=1"}},` +
		`{"text":"."}]}`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	for _, s := range []string{"oi.tudo bem", "versão 1.21.4", "fim.", "a.comida"} {
		if HasLink(s) {
			t.Errorf("%q não é link", s)
		}
	}
}
