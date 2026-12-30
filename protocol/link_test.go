package protocol

import (
	"testing"
)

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

func TestLinkifyEscapes(t *testing.T) {
	got := Linkify(T("https://a.com/x|{y}%zz%20#a#b")).Extra[0].Click.Value
	if want := "https://a.com/x%7C%7By%7D%25zz%20#a%23b"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if e := Linkify(T("http://)")).Extra; len(e) > 0 && e[0].Click != nil {
		t.Errorf("link without host: %+v", e[0])
	}
}
