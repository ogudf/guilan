package mcnet

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"runtime"
	"testing"

	"github.com/ogudf/guilan/protocol"
)

// A frame claiming far more than it holds must not cost what it claims.
func TestInflateClaim(t *testing.T) {
	var b bytes.Buffer
	b.Write(protocol.AppendVarInt(nil, maxInflated))
	z := zlib.NewWriter(&b)
	z.Write([]byte("short"))
	z.Close()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for range 100 {
		if _, err := inflate(b.Bytes(), 256); err == nil {
			t.Fatal("accepted")
		}
	}
	runtime.ReadMemStats(&after)
	if n := after.TotalAlloc - before.TotalAlloc; n > 20<<20 {
		t.Fatal("allocated", n)
	}
	// An honest large frame still round trips.
	data := bytes.Repeat([]byte("abc"), 10000)
	var f bytes.Buffer
	if err := WriteFrame(&f, data, 256); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFrame(bufio.NewReader(&f), 256, maxPlaySize)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatal(err)
	}
}
