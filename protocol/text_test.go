package protocol

import "testing"

func TestTextJSON(t *testing.T) {
	for got, want := range map[string]string{
		T("a").JSON():                                          `{"text":"a"}`,
		(Text{Text: "a", NoItalic: true}).JSON():               `{"text":"a","italic":false}`,
		(Text{Text: "a", NoItalic: true, Italic: true}).JSON(): `{"text":"a","italic":true}`,
		T("a").WithClick("run_command", "/x").JSON():           `{"text":"a","clickEvent":{"action":"run_command","value":"/x"}}`,
		T("a").WithHover(T("b")).JSON():                        `{"text":"a","hoverEvent":{"action":"show_text","contents":{"text":"b"}}}`,
	} {
		if got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}

func TestInert(t *testing.T) {
	src := Join(T("a").WithClick("run_command", "/op"), T("b").WithHover(T("h")))
	got := src.Inert()
	for _, e := range got.Extra {
		if e.Click != nil || e.Hover != nil {
			t.Fatalf("still acts: %+v", e)
		}
	}
	got.Extra[0].Text = "z"
	if src.Extra[0].Text != "a" || src.Extra[0].Click == nil {
		t.Fatal("shares with the original")
	}
}

func TestParseMarkup(t *testing.T) {
	for in, want := range map[string]string{
		"[red:oi] tudo": "§coi§f tudo",
		"a [x:b] c":     "§fa [x:b] c",
		"[semcor] fim":  "§f[semcor] fim",
		"[RED:a":        "§f[RED:a",
		"[Gold:a]":      "§6a",
		"":              "",
	} {
		if got := ParseMarkup(in).Legacy(); got != want {
			t.Errorf("ParseMarkup(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLegacyAndPlain(t *testing.T) {
	x := Text{Text: "a", Color: "green", Bold: true, Italic: true, Underlined: true,
		Strikethrough: true, Obfuscated: true, Extra: []Text{T("b")}}
	// Children inherit the color.
	if got, want := x.Legacy(), "§a§k§l§m§n§oa§ab"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := T("a").Legacy(); got != "§ra" {
		t.Error(got)
	}
	if x.Plain() != "ab" || ColorCode("nope") != 'f' {
		t.Error(x.Plain())
	}
}
