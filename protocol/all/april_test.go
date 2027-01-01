package all_test

import (
	"bufio"
	"bytes"
	"io"
	"log/slog"
	"math/rand/v2"
	"net"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/ogudf/guilan/mcdata"
	mcnet "github.com/ogudf/guilan/net"
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// aprilFools are the snapshots, by the number of their handshake, and the
// release each counts as.
var aprilFools = map[int32]struct {
	name string
	base int32
}{
	48:         {"15w14a", 47},
	1:          {"3D Shareware v1.34", 477},
	709:        {"20w14infinite", 736},
	1073741901: {"22w13oneBlockAtATime", 758},
	1073741953: {"23w13a_or_b", 762},
	1073742007: {"24w14potato", 766},
	1073742068: {"25w14craftmine", 770},
	1073742129: {"26w14a", 775},
}

func TestAprilFoolsRegistered(t *testing.T) {
	if got := p.Snapshots(); len(got) != len(aprilFools) {
		t.Error(got)
	}
	for n, want := range aprilFools {
		c, ok := p.NewCodec(n)
		if !ok || c.Protocol() != want.base || c.VersionName() != want.name {
			t.Error(n, want, ok)
		}
		if slices.Contains(p.Versions(), n) {
			t.Error(n, "listed as a release")
		}
	}
}

// What its base release shows, a snapshot shows too: no block, item or entity
// is missing in one and not in the other.
func TestAprilFoolsContent(t *testing.T) {
	for n, v := range aprilFools {
		c, base := chain(t, n), chain(t, v.base)
		for s := range mcdata.States() {
			if (c.State(uint16(s)) == 0) != (base.State(uint16(s)) == 0) {
				t.Error(v.name, "block", mcdata.BlockName(uint16(s)))
			}
		}
		for id := int32(1); mcdata.ItemName(id) != ""; id++ {
			a, _ := c.Item(id)
			b, _ := base.Item(id)
			if (a == 0) != (b == 0) {
				t.Error(v.name, "item", mcdata.ItemName(id))
			}
		}
		for _, name := range mcdata.EntityNames() {
			id := mcdata.EntityID(name)
			var pk p.Packet = &p.SpawnEntity{EntityID: 9, Type: id}
			if _, living := mcdata.EntityHealth(id); living {
				pk = &p.SpawnLiving{EntityID: 9, Type: id}
			}
			a, err := c.Encode(p.StatePlay, pk)
			b, _ := base.Encode(p.StatePlay, pk)
			// An unseen entity the snapshot did not have yet.
			if name == "ominous_item_spawner" && len(a) == 0 {
				continue
			}
			if err != nil || (len(a) == 0) != (len(b) == 0) {
				t.Error(v.name, "entity", name, len(a), len(b), err)
			}
		}
	}
}

func TestAprilFoolsHostileInput(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 6))
	bytes := []byte{0, 0, 0, 1, 2, 3, 8, 9, 10, 11, 12, 0x7f, 0x80, 0xff, 0xc0, 0xed}
	for n, v := range aprilFools {
		for _, state := range []p.State{p.StateLogin, p.StateConfig, p.StatePlay} {
			if state == p.StateConfig && v.base < 764 {
				continue
			}
			for id := range 0x70 {
				for range 60 {
					data := []byte{byte(id)}
					for range rng.IntN(48) {
						data = append(data, bytes[rng.IntN(len(bytes))])
					}
					decode(t, n, state, data)
				}
			}
		}
	}
}

// A client of each snapshot logs in through the real listener with compression
// on, gets a world, answers its position and is heard. So does one of the bases
// no other test logs in with.
func TestAprilFoolsLogin(t *testing.T) {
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
	addr := l.Addr().String()
	for n, v := range aprilFools {
		t.Run(v.name, func(t *testing.T) {
			switch {
			case v.base < 107:
				oldLogin(t, addr, n)
			case v.base < 764:
				middleLogin(t, addr, v.base)
				middleLogin(t, addr, n)
			default:
				login(t, addr, n, chain(t, n).Release())
			}
		})
	}
}

// middleLogin is login for the releases from 1.9 to 1.20.1.
func middleLogin(t *testing.T, addr string, wire int32) {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(20 * time.Second))
	c := &testClient{t: t, n: wire, conn: conn, r: bufio.NewReader(conn), threshold: -1}
	release := chain(t, wire).Release()
	n, play := release.Protocol, release.IDs[p.StatePlay]

	c.send(0, func(w *p.Writer) { // handshake
		w.VarInt(wire)
		w.String("localhost")
		w.U16(25565)
		w.VarInt(2)
	})
	c.send(0, func(w *p.Writer) { // login start
		w.String("Mid" + strconv.Itoa(int(wire)))
		if n >= 761 {
			w.Bool(false) // no UUID
		}
	})
	for done := false; !done; {
		switch id, r := c.read("login success"); id {
		case 0:
			t.Fatal(wire, "refused: ", r.String(1<<16))
		case 3:
			c.threshold = int(r.VarInt())
		case 2:
			done = true
		default:
			t.Fatal(wire, "login packet", id)
		}
	}

	said, heardIn := "chat", []string{"chat"}
	if n >= 759 {
		said, heardIn = "chat_message", []string{"system_chat", "player_chat", "profileless_chat"}
	}
	got := map[string]bool{}
	sent, heard := false, false
	for !heard {
		id, r := c.read("the world and the chat")
		switch id {
		case play.Clientbound["kick_disconnect"]:
			t.Fatalf("%d: kicked: %s", wire, r.B)
		case play.Clientbound["login"]:
			got["login"] = true
		case play.Clientbound["map_chunk"]:
			got["chunk"] = true
		case play.Clientbound["position"]:
			r.Bytes(3*8 + 2*4 + 1)
			teleport := r.VarInt()
			c.send(play.Serverbound["teleport_confirm"], func(w *p.Writer) { w.VarInt(teleport) })
			got["position"] = true
		default:
			for _, name := range heardIn {
				if k, ok := play.Clientbound[name]; ok && id == k {
					heard = sent && bytes.Contains(r.B, []byte("ola mundo"))
				}
			}
		}
		if !sent && got["login"] && got["chunk"] && got["position"] {
			sent = true
			c.send(play.Serverbound[said], func(w *p.Writer) {
				w.String("ola mundo")
				if n >= 761 {
					w.Bytes(make([]byte, 16)) // timestamp and salt
					w.Bool(false)             // unsigned
					w.VarInt(0)
					w.Bytes(make([]byte, 3)) // acknowledged
				}
			})
		}
	}
}
