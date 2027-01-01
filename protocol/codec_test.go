package protocol

import (
	"slices"
	"strings"
	"testing"
)

type fakeCodec struct{ Codec }

func TestRegistry(t *testing.T) {
	for _, p := range []int32{-1, -2} {
		if _, ok := codecs[p]; ok {
			t.Fatal("protocol taken", p)
		}
		defer delete(codecs, p)
	}
	Register(-1, func() Codec { return &fakeCodec{} })
	Register(-2, func() Codec { return &fakeCodec{} })
	a, ok := NewCodec(-1)
	b, _ := NewCodec(-1)
	if !ok || a == b {
		t.Fatal("each connection needs its own codec")
	}
	if _, ok := NewCodec(-3); ok {
		t.Fatal("unknown protocol accepted")
	}
	v := Versions()
	if !slices.IsSorted(v) || !slices.Contains(v, -2) {
		t.Fatal(v)
	}
	if err := ErrUnsupported(StatePlay, KeepAlive{}); !strings.Contains(err.Error(), "KeepAlive") {
		t.Fatal(err)
	}
}

func TestSnapshots(t *testing.T) {
	const number = -7
	RegisterSnapshot(number, func() Codec { return &fakeCodec{} })
	defer delete(snapshots, number)
	if _, ok := NewCodec(number); !ok {
		t.Fatal("snapshot not found by its handshake number")
	}
	if !slices.Contains(Snapshots(), number) || slices.Contains(Versions(), number) {
		t.Fatal(Snapshots(), Versions())
	}
}
