package all_test

import (
	"testing"

	p "github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/all"
)

// Every version from 1.20.5 (766) on can be sent to another server.
func TestTransferEveryVersion(t *testing.T) {
	for _, v := range p.Versions() {
		if v < 766 {
			continue
		}
		codec, _ := p.NewCodec(v)
		out, err := codec.Encode(p.StatePlay, &p.Transfer{Host: "a.example", Port: 25565})
		if err != nil || len(out) != 1 {
			t.Fatal(v, len(out), err)
		}
		r := &p.Reader{B: out[0]}
		r.VarInt() // packet
		if host, port := r.String(255), r.VarInt(); host != "a.example" || port != 25565 || r.Err != nil {
			t.Fatal(v, host, port, r.Err)
		}
	}
}
