package protocol

import (
	"bytes"
	"strings"
	"testing"
)

func TestNBTStringModifiedUTF8(t *testing.T) {
	var w Writer
	w.nbtString("a\x00é😀")
	want := []byte{0, 11, 'a', 0xc0, 0x80, 0xc3, 0xa9, 0xed, 0xa0, 0xbd, 0xed, 0xb8, 0x80}
	want[1] = byte(len(want) - 2)
	if !bytes.Equal(w.B, want) {
		t.Fatalf("got % x, want % x", w.B, want)
	}
	r := Reader{B: w.B}
	if got := r.nbtString(); got != "a\x00é😀" {
		t.Fatalf("read back %q", got)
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

// A string too long for NBT is cut, not written with a wrapped length.
func TestNBTLongString(t *testing.T) {
	for _, s := range []string{strings.Repeat("a", 70000), strings.Repeat("\xff", 30000)} {
		w := &Writer{}
		w.NBT(Compound{"k": s})
		r := &Reader{B: w.B}
		r.NBT()
		if r.Err != nil || len(r.B) != 0 {
			t.Error(len(w.B), r.Err, len(r.B))
		}
	}
}
