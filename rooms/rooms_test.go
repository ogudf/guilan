package rooms_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/ogudf/guilan"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/rooms"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	// Returns as soon as ok does. The limit is wide because under -race the
	// first leave takes about 2 s, behind the chunks of four players, and
	// several times that on a busy machine.
	for end := time.Now().Add(30 * time.Second); !ok(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal(what)
		}
	}
}

// Fullest first, a new room when full, none kept empty, and a votekick that
// moves its target for good.
func TestRooms(t *testing.T) {
	var m *rooms.Manager
	h, err := guilan.Start(guilan.Config{Addr: "127.0.0.1:0", Setup: func(s *server.Server) (err error) {
		m, err = rooms.Attach(s, rooms.Options{Capacity: 3, New: func(id int) (*server.World, error) {
			return s.NewWorld("room"+strconv.Itoa(id), world.NewFlat(8, 64))
		}})
		return err
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Stop(protocol.T("end"), 2*time.Second)
	bots := map[string]*testbot.Bot{}
	where := func(name string) string {
		p := h.Server.Player(name)
		if p == nil || p.World() == nil {
			return ""
		}
		return p.World().Name()
	}
	join := func(name, room string) {
		t.Helper()
		b, err := testbot.Dial(h.Addr(), testbot.Options{Name: name})
		if err != nil {
			t.Fatal(err)
		}
		bots[name] = b
		eventually(t, name+" not in "+room+", but "+where(name), func() bool { return where(name) == "guilan:"+room })
	}
	leave := func(name string) {
		bots[name].Close()
		eventually(t, name+" did not leave", func() bool { return h.Server.Player(name) == nil })
	}
	join("aaa", "room1")
	join("bbb", "room1")
	join("ccc", "room1")
	join("ddd", "room2")
	leave("ccc")
	join("eee", "room1") // the fullest, not the newest
	if m.Together(h.Server.Player("aaa"), h.Server.Player("ddd")) {
		t.Error("a and d are in different rooms")
	}

	say := func(name, line string) {
		t.Helper()
		eventually(t, "not spawned", func() bool { return bots[name].Spawned() == nil })
		if err := bots[name].Chat(line); err != nil {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)
	}
	say("aaa", "/votekick eee")
	say("bbb", "/sim")
	eventually(t, "e was not moved", func() bool { return where("eee") == "guilan:room2" })
	leave("bbb")
	leave("eee")
	join("eee", "room2") // room1 is as empty, but banned it
	leave("ddd")
	leave("eee")
	leave("aaa")
	eventually(t, "empty rooms left", func() bool { return m.Count() == 0 })
	join("fff", "room3")
}
