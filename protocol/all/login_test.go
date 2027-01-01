package all_test

import (
	"bufio"
	"bytes"
	"io"
	"log/slog"
	"net"
	"strconv"
	"testing"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	p "github.com/ogudf/guilan/protocol"
	v110 "github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// testClient speaks the framing and the numbers of one release, no more.
type testClient struct {
	t         *testing.T
	n         int32
	conn      net.Conn
	r         *bufio.Reader
	threshold int
}

func (c *testClient) send(id int32, body func(w *p.Writer)) {
	w := &p.Writer{}
	w.VarInt(id)
	if body != nil {
		body(w)
	}
	if err := mcnet.WriteFrame(c.conn, w.B, c.threshold); err != nil {
		c.t.Fatal(c.n, err)
	}
}

func (c *testClient) read(what string) (int32, *p.Reader) {
	data, err := mcnet.ReadFrame(c.r, c.threshold, 1<<23)
	if err != nil {
		c.t.Fatal(c.n, "waiting for", what, err)
	}
	r := &p.Reader{B: data}
	return r.VarInt(), r
}

// A client of each release with a configuration phase logs in through the real
// listener, gets a world and is heard.
func TestLoginThroughListener(t *testing.T) {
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
	for n := int32(764); n <= 779; n++ {
		login(t, l.Addr().String(), n, chain(t, n).Release())
	}
}

// login plays as the client that sends wire in the handshake; release has the
// numbers of its packets.
func login(t *testing.T, addr string, wire int32, release *v110.Release) {
	t.Helper()
	n := release.Protocol
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(20 * time.Second))
	c := &testClient{t: t, n: n, conn: conn, r: bufio.NewReader(conn), threshold: -1}
	name := "Bot" + strconv.Itoa(int(wire))

	c.send(0, func(w *p.Writer) { // handshake
		w.VarInt(wire)
		w.String("localhost")
		w.U16(25565)
		w.VarInt(2)
	})
	c.send(0, func(w *p.Writer) { // login start
		w.String(name)
		w.Bytes(make([]byte, 16))
	})
	threshold := -1
	for done := false; !done; {
		switch id, r := c.read("login success"); id {
		case 0:
			t.Fatal(n, "refused: ", r.String(1<<16))
		case 3:
			// Since 26.4 compression starts after the login is acknowledged.
			if threshold = int(r.VarInt()); n < 778 {
				c.threshold = threshold
			}
		case 2:
			done = true
		default:
			t.Fatal(n, "login packet", id)
		}
	}
	c.send(3, nil) // login acknowledged
	c.threshold = threshold

	config, play := release.IDs[p.StateConfig], release.IDs[p.StatePlay]
	registries := 0
	for done := false; !done; {
		id, _ := c.read("finish configuration")
		switch id {
		case config.Clientbound["registry_data"]:
			registries++
		case config.Clientbound["select_known_packs"]:
			if n >= 766 {
				c.send(config.Serverbound["select_known_packs"], func(w *p.Writer) { w.VarInt(0) })
			}
		case config.Clientbound["disconnect"]:
			t.Fatal(n, "disconnected in configuration")
		case config.Clientbound["finish_configuration"]:
			done = true
		}
	}
	if registries == 0 {
		t.Fatal(n, "no registries")
	}
	c.send(config.Serverbound["finish_configuration"], nil)

	got := map[string]bool{}
	sent, heard := false, false
	for !heard {
		id, r := c.read("the world and the chat")
		switch id {
		case play.Clientbound["kick_disconnect"]:
			t.Fatalf("%d: kicked: %x", n, r.B)
		case play.Clientbound["login"]:
			got["login"] = true
		case play.Clientbound["map_chunk"]:
			got["chunk"] = true
		case play.Clientbound["keep_alive"]:
			key := r.Bytes(8)
			c.send(play.Serverbound["keep_alive"], func(w *p.Writer) { w.Bytes(key) })
		case play.Clientbound["position"]:
			var teleport int32
			if n >= 768 {
				teleport = r.VarInt()
			} else {
				r.Bytes(3*8 + 2*4 + 1)
				teleport = r.VarInt()
			}
			c.send(play.Serverbound["teleport_confirm"], func(w *p.Writer) {
				w.VarInt(teleport)
				if n >= 777 { // where the client ended up
					w.Bytes(make([]byte, 3*8+2*4))
				}
			})
			got["position"] = true
		case play.Clientbound["system_chat"], play.Clientbound["player_chat"], play.Clientbound["profileless_chat"]:
			heard = sent && bytes.Contains(r.B, []byte("ola mundo"))
		}
		if !sent && got["login"] && got["chunk"] && got["position"] {
			sent = true
			c.send(play.Serverbound["chat_message"], func(w *p.Writer) {
				w.String("ola mundo")
				w.Bytes(make([]byte, 16)) // timestamp and salt
				w.Bool(false)             // unsigned
				w.VarInt(0)
				w.Bytes(make([]byte, 3)) // acknowledged
				if n >= 770 {
					w.Bytes([]byte{0}) // checksum
				}
			})
		}
	}
}
