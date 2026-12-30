package v775

import (
	"testing"

	p "github.com/ogudf/guilan/protocol"
)

func TestLoginOptions(t *testing.T) {
	for _, threshold := range []bool{false, true} {
		old, c := codec(t, 777), codec(t, 778)
		if threshold {
			c.Encode(p.StateLogin, &p.SetCompression{Threshold: 256})
		}
		a, _ := old.Encode(p.StateLogin, &p.LoginSuccess{Name: "a"})
		b, _ := c.Encode(p.StateLogin, &p.LoginSuccess{Name: "a"})
		want := byte(0)
		if threshold {
			want = 2
		}
		if len(b[0]) != len(a[0])+1 || b[0][len(b[0])-1] != want {
			t.Fatal(b[0])
		}
		if old.CompressionAfterLoginAck() || !c.CompressionAfterLoginAck() {
			t.Fatal("compression rule")
		}
	}
}

func TestLoginSuccessSession(t *testing.T) {
	a, _ := codec(t, 775).Encode(p.StateLogin, &p.LoginSuccess{Name: "a"})
	b, _ := codec(t, 776).Encode(p.StateLogin, &p.LoginSuccess{Name: "a"})
	if len(b[0]) != len(a[0])+16 {
		t.Fatal(len(a[0]), len(b[0]))
	}
}
