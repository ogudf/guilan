package data_test

import (
	"slices"
	"testing"

	_ "github.com/ogudf/guilan"
	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/protocol"
)

func TestVersions(t *testing.T) {
	if p, ok := data.Protocol("1.20.5"); !ok || p != 766 {
		t.Errorf("Protocol(1.20.5) = %d, %v", p, ok)
	}
	if got := data.Versions[766]; !slices.Equal(got, []string{"1.20.5", "1.20.6"}) {
		t.Errorf("Versions[766] = %v", got)
	}
	// Every supported protocol is listed, with the name its codec shows.
	for _, p := range protocol.Versions() {
		c, _ := protocol.NewCodec(p)
		if !slices.Contains(data.Versions[p], c.VersionName()) {
			t.Errorf("%d: codec is %q, data has %v", p, c.VersionName(), data.Versions[p])
		}
	}
}
