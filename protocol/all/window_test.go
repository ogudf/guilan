package all_test

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/all"
)

func TestContainerPacketsEveryVersion(t *testing.T) {
	packets := []protocol.Packet{&protocol.WindowProperty{WindowID: 1, Property: 2, Value: 100}}
	for _, kind := range []int32{protocol.WindowGeneric9x3, protocol.WindowGeneric9x6, protocol.WindowGeneric3x3,
		protocol.WindowBlastFurnace, protocol.WindowFurnace, protocol.WindowHopper, protocol.WindowSmoker} {
		packets = append(packets, &protocol.OpenWindow{WindowID: 1, Type: kind, Title: protocol.T("x")})
	}
	for n := int32(107); n <= 779; n++ {
		codec, ok := protocol.NewCodec(n)
		if !ok {
			continue
		}
		for _, pk := range packets {
			if out, err := codec.Encode(protocol.StatePlay, pk); err != nil || len(out) != 1 {
				t.Fatal(n, pk, len(out), err)
			}
		}
	}
}
