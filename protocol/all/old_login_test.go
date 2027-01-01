package all_test

import (
	"bufio"
	"bytes"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// A client of each release before 1.9 logs in through the real listener with
// compression on, gets a world, answers its position and is heard.
func TestOldLoginThroughListener(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	var l *mcnet.Listener
	srv := server.New(server.Options{Log: log, ViewDistance: 2, Threads: func() mcnet.ThreadStats { return l.Threads() }})
	if _, err := srv.NewWorld("spawn", world.NewFlat(32, 64)); err != nil {
		t.Fatal(err)
	}
	l, err := mcnet.Listen("127.0.0.1:0", mcnet.Config{Backend: srv, Log: log, Options: func() mcnet.Options {
		return mcnet.Options{CompressionThreshold: 256}
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		l.StopAccepting()
		srv.Stop(p.T("fim"), 3*time.Second)
		l.Close(3 * time.Second)
	})
	for _, n := range []int32{4, 5, 47} {
		oldLogin(t, l.Addr().String(), n)
	}
}

func oldLogin(t *testing.T, addr string, n int32) {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(20 * time.Second))
	c := &testClient{t: t, n: n, conn: conn, r: bufio.NewReader(conn), threshold: -1}
	play := chain(t, n).Release().IDs[p.StatePlay]

	c.send(0, func(w *p.Writer) { // handshake
		w.VarInt(n)
		w.String("localhost")
		w.U16(25565)
		w.VarInt(2)
	})
	c.send(0, func(w *p.Writer) { w.String("Old" + string(rune('a'+n%26))) })
	for done := false; !done; {
		switch id, r := c.read("login success"); id {
		case 0:
			t.Fatal(n, "refused: ", r.String(1<<16))
		case 3:
			if n < 47 {
				t.Fatal(n, "was told to compress")
			}
			c.threshold = int(r.VarInt())
		case 2:
			done = true
		default:
			t.Fatal(n, "login packet", id)
		}
	}

	got := map[string]bool{}
	sent, heard := false, false
	for !heard {
		id, r := c.read("the world and the chat")
		switch id {
		case play.Clientbound["kick_disconnect"]:
			t.Fatalf("%d: kicked: %s", n, r.B)
		case play.Clientbound["login"]:
			got["login"] = true
		case play.Clientbound["map_chunk"]:
			got["chunk"] = true
		case play.Clientbound["position"]:
			x, y, z := r.F64(), r.F64(), r.F64()
			yaw, pitch := r.F32(), r.F32()
			c.send(play.Serverbound["position_look"], func(w *p.Writer) {
				w.F64(x)
				if n < 47 { // it was sent the eyes: the feet and the eyes go back
					w.F64(y - 1.62)
				}
				w.F64(y)
				w.F64(z)
				w.F32(yaw)
				w.F32(pitch)
				w.Bool(false)
			})
			got["position"] = true
		case play.Clientbound["chat"]:
			heard = sent && bytes.Contains(r.B, []byte("ola mundo"))
		}
		if !sent && got["login"] && got["chunk"] && got["position"] {
			sent = true
			c.send(play.Serverbound["chat"], func(w *p.Writer) { w.String("ola mundo") })
		}
	}
}
