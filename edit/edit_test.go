package edit

import (
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ogudf/guilan/mcdata"
	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/v755"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/testbot"
	"github.com/ogudf/guilan/world"
)

func TestTransform(t *testing.T) {
	stairs := mcdata.StateWith("oak_stairs", "facing", "north", "shape", "inner_left")
	got := transform{turns: 1}.state(stairs)
	if mcdata.Property(got, "facing") != "east" || mcdata.Property(got, "shape") != "inner_left" {
		t.Error("turned:", mcdata.Spec(got))
	}
	got = transform{mirrorX: true}.state(mcdata.StateWith("oak_stairs", "facing", "east", "shape", "inner_left"))
	if mcdata.Property(got, "facing") != "west" || mcdata.Property(got, "shape") != "inner_right" {
		t.Error("mirrored:", mcdata.Spec(got))
	}
	for name, props := range map[string][2]string{"oak_log": {"axis", "x"}, "oak_fence": {"east", "true"}, "rail": {"shape", "north_east"}} {
		s := mcdata.StateWith(name, props[0], props[1])
		four := s
		for range 4 {
			four = transform{turns: 1}.state(four)
		}
		if four != s || (transform{turns: 1}).state(s) == s {
			t.Error("rotation of", mcdata.Spec(s))
		}
	}
	// Four quarter turns of a clip give it back.
	cl := &clip{offset: pos{X: 1, Y: 0, Z: 2}, sx: 3, sy: 2, sz: 1, states: []uint16{1, 0, 0, 0, 0, stairs}}
	r := cl
	for range 4 {
		r = r.apply(transform{turns: 1})
	}
	if r.offset != cl.offset || r.sx != 3 || r.states[5] != stairs || r.states[0] != 1 {
		t.Errorf("clip %+v", r)
	}
}

func TestPatternMaskRules(t *testing.T) {
	p, err := parsePattern("50%stone,50%oak_stairs[facing=east,half=top]", "")
	if err != nil || len(p.states) != 2 {
		t.Fatal(p, err)
	}
	if _, err := parsePattern("-1%stone", ""); err == nil {
		t.Error("negative weight accepted")
	}
	m, err := parseMask("!stone", "")
	if err != nil || m.match(mcdata.State("stone")) || !m.match(0) {
		t.Error("mask", err)
	}
	at := pos{X: 1, Y: 2, Z: 3}
	door := mcdata.State("oak_door")
	rules := []rule{
		{ID: 1, World: "*", Scope: scopeType, Block: "portas", Event: evClick, Action: actDeny},
		{ID: 2, World: "w", Scope: scopeBlock, Min: at, Max: at, Event: evClick, Action: actAllow},
		{ID: 3, World: "w", Scope: scopeType, Block: "portas", Event: evClick, Action: actOpen},
	}
	if v := decide(rules, "w", evClick, at, door); v.deny || !v.allow || len(v.actions) != 1 {
		t.Errorf("specific block: %+v", v)
	}
	if v := decide(rules, "w", evClick, pos{}, door); !v.deny {
		t.Errorf("type: %+v", v)
	}
}

func TestInGame(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	dir := t.TempDir()
	var demoted atomic.Bool
	var l *mcnet.Listener
	srv := server.New(server.Options{Log: log, ViewDistance: 2, Threads: func() mcnet.ThreadStats { return l.Threads() }})
	spawn, err := srv.NewWorld("spawn", world.NewFlat(20, 64))
	if err != nil {
		t.Fatal(err)
	}
	m := Attach(Options{Server: srv, Log: log, Dir: dir,
		IsAdmin: func(p *server.Player) bool { return p.Name() == "Mod" && !demoted.Load() }})
	l, err = mcnet.Listen("127.0.0.1:0", mcnet.Config{Backend: srv, Log: log, Options: func() mcnet.Options {
		return mcnet.Options{MOTD: "x", CompressionThreshold: 256}
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		l.StopAccepting()
		srv.Stop(protocol.T("fim"), 3*time.Second)
		l.Close(3 * time.Second)
	}()
	join := func(name string) *testbot.Bot {
		b, err := testbot.Dial(l.Addr().String(), testbot.Options{Name: name})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(b.Close)
		if err := b.Spawned(); err != nil {
			t.Fatal(err)
		}
		return b
	}
	bot := join("Mod")
	p := srv.Player("Mod")

	// on runs f on the goroutine of the player's world.
	on := func(f func(w *server.World)) {
		t.Helper()
		for {
			w, done, ran := p.World(), make(chan struct{}), false
			w.Post(func() {
				defer close(done)
				if p.World() == w {
					f(w)
					ran = true
				}
			})
			if <-done; ran {
				return
			}
		}
	}
	until := func(what string, ok func(w *server.World) bool) {
		t.Helper()
		for end := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			got := false
			on(func(w *server.World) { got = ok(w) })
			if got {
				return
			}
			if time.Now().After(end) {
				var msgs []string
				bot.Wait(time.Second, func() bool { msgs = append(msgs, bot.Messages...); return true })
				t.Fatal(what, msgs[max(0, len(msgs)-6):])
			}
		}
	}
	cmd := func(line string) {
		time.Sleep(150 * time.Millisecond)
		bot.Chat(line)
		time.Sleep(150 * time.Millisecond)
	}
	block := func(x, y, z int32, name string) {
		t.Helper()
		until(line(x, y, z)+" = "+name, func(w *server.World) bool { return mcdata.BlockName(w.Block(pos{X: x, Y: y, Z: z})) == name })
	}
	goTo := func(x, y, z float64) {
		on(func(*server.World) { p.Teleport(nil, protocol.At(x, y, z)) })
		time.Sleep(200 * time.Millisecond)
	}
	send := func(id int32, f func(w *protocol.Writer)) {
		var w protocol.Writer
		w.VarInt(id)
		f(&w)
		bot.Raw(w.B)
	}
	dig := func(at pos) {
		send(0x1a, func(w *protocol.Writer) { w.VarInt(0); w.Position(at); w.Byte(1) })
	}
	click := func(at pos) {
		send(0x2e, func(w *protocol.Writer) {
			w.VarInt(0)
			w.Position(at)
			w.VarInt(1)
			w.F32(0.5)
			w.F32(1)
			w.F32(0.5)
			w.Bool(false)
		})
		time.Sleep(200 * time.Millisecond)
	}
	// hold selects a tool; use is a right click in the air with it.
	hold := func(slot int) {
		send(0x25, func(w *protocol.Writer) { w.I16(int16(slot)) })
		time.Sleep(60 * time.Millisecond)
	}
	use := func(slot int) {
		hold(slot)
		send(0x2f, func(w *protocol.Writer) { w.VarInt(0) })
		time.Sleep(200 * time.Millisecond)
	}
	sneak := func(on bool) {
		action := int32(1)
		if on {
			action = 0
		}
		send(0x1b, func(w *protocol.Writer) { w.VarInt(0); w.VarInt(action); w.VarInt(0) })
		time.Sleep(100 * time.Millisecond)
	}
	// press clicks a button of the open menu. The bot does not read the window
	// id, so it follows the session's menu counter.
	windows := 0
	press := func(slot int, right bool) {
		send(0x08, func(w *protocol.Writer) {
			w.Byte(byte(windows))
			w.VarInt(1)
			w.I16(int16(slot))
			if right {
				w.Byte(1)
			} else {
				w.Byte(0)
			}
			w.VarInt(0)
			w.VarInt(0)
			w.Bool(false)
		})
		time.Sleep(200 * time.Millisecond)
	}
	menu := func(tool, slot int) {
		use(tool)
		windows++
		press(slot, false)
	}
	ghost := func(at pos, name string) {
		t.Helper()
		want := mcdata.State(name)
		if err := bot.Wait(5*time.Second, func() bool { return bot.Blocks[at] == want }); err != nil {
			t.Fatalf("ghost %v = %s: got %s", at, name, mcdata.Spec(bot.Blocks[at]))
		}
	}
	setSel := func(x1, y1, z1, x2, y2, z2 float64) {
		goTo(x1, y1, z1)
		hold(toolWand)
		on(func(*server.World) { m.setPos(p, m.session(p), 0, feet(p)) })
		goTo(x2, y2, z2)
		on(func(*server.World) { m.setPos(p, m.session(p), 1, feet(p)) })
	}

	// /build on saves the inventory and hands out the tools.
	goTo(0.5, 65, 0.5)
	on(func(*server.World) { p.Inventory().Set(20, protocol.Stack(mcdata.ItemID("apple"), 3)) })
	cmd("/build on")
	until("building", func(*server.World) bool {
		return m.Building(p) && p.Inventory().Get(server.SlotHotbar).ID == mcdata.ItemID("wooden_axe") && p.Inventory().Get(20).Empty()
	})

	// Slot 9 hides the tools: the builder's own hotbar comes back, is kept
	// across show, hide, off and on, and blocks can be placed and broken.
	slot := func(i int) protocol.ItemStack { return p.Inventory().Get(server.SlotHotbar + i) }
	wandID, starID, dirtID := mcdata.ItemID("wooden_axe"), mcdata.ItemID("nether_star"), mcdata.ItemID("dirt")
	creative := func(i int, id int32) {
		send(0x28, func(w *protocol.Writer) {
			w.I16(int16(server.SlotHotbar + i))
			w.Bool(id != 0)
			if id != 0 {
				w.VarInt(id)
				w.Byte(1)
				w.Byte(0) // no NBT
			}
		})
		time.Sleep(200 * time.Millisecond)
	}
	shown := func(what string) {
		until(what, func(*server.World) bool { return slot(0).ID == wandID && slot(toggleSlot).ID == starID })
	}
	putAway := func(what string) {
		until(what, func(*server.World) bool {
			return slot(0).ID == dirtID && slot(1).Empty() && slot(toggleSlot).ID == starID
		})
	}
	shown("tools")
	creative(0, dirtID)          // refused: it would replace the wand
	creative(toggleSlot, dirtID) // refused
	shown("tools kept")
	use(toggleSlot)
	until("own", func(*server.World) bool { return slot(0).ID == mcdata.ItemID("stone") && slot(toggleSlot).ID == starID })
	creative(0, dirtID)
	creative(toggleSlot, 0) // the toggle cannot be removed
	putAway("picked")
	hold(0)
	click(pos{X: 3, Y: 64, Z: -3})
	block(3, 65, -3, "dirt")
	dig(pos{X: 3, Y: 65, Z: -3})
	block(3, 65, -3, "air")
	use(toggleSlot)
	shown("shown")
	use(toggleSlot)
	putAway("hidden again")
	cmd("/build off") // while hidden
	until("off", func(*server.World) bool {
		return !m.Building(p) && slot(0).Empty() && slot(toggleSlot).Empty() && p.Inventory().Get(20).Count == 3 && p.GameMode() == protocol.Survival
	})
	cmd("/build on")
	shown("on")
	until("creative", func(*server.World) bool { return p.GameMode() == protocol.Creative && p.Inventory().Get(20).Empty() })
	use(toggleSlot)
	putAway("own kept after off")
	use(toggleSlot)
	cmd("/build off") // while shown
	cmd("/build on")
	use(toggleSlot)
	putAway("own kept after off with tools shown")
	use(toggleSlot)

	// The wand marks the two corners.
	hold(toolWand)
	dig(pos{X: 2, Y: 64, Z: 2})
	click(pos{X: 4, Y: 64, Z: 3})
	until("wand", func(*server.World) bool {
		s := m.peek(p)
		m.mu.Lock()
		defer m.mu.Unlock()
		return s.sel == [2]pos{{X: 2, Y: 64, Z: 2}, {X: 4, Y: 64, Z: 3}}
	})
	block(2, 64, 2, "grass_block") // the wand does not break

	// Choose glass, preview the fill, confirm.
	setSel(2.5, 66, 2.5, 4.5, 65, 3.5)
	use(toolBlocks)
	windows++
	press(46, false) // clear the pattern
	press(18, false) // white_wool is the first of the third row
	press(53, false)
	menu(toolShapes, 0)
	ghost(pos{X: 2, Y: 65, Z: 2}, "white_wool")
	block(2, 65, 2, "air") // only a preview
	use(toolConfirm)
	block(2, 65, 2, "white_wool")
	block(4, 66, 3, "white_wool")
	use(toolHistory)
	block(4, 66, 3, "air")
	sneak(true)
	use(toolHistory)
	sneak(false)
	block(4, 66, 3, "white_wool")

	// Cancelling restores what the client sees.
	menu(toolShapes, 4) // empty the selection
	ghost(pos{X: 3, Y: 65, Z: 2}, "red_stained_glass")
	sneak(true)
	use(toolConfirm)
	sneak(false)
	ghost(pos{X: 3, Y: 65, Z: 2}, "white_wool")

	// Copy, save as a schematic through the chat, load and paste.
	goTo(2.5, 65, 2.5)
	menu(toolClipboard, 0)
	menu(toolFiles, 0)
	cmd("muro")
	until("schematic", func(*server.World) bool { return len(files(filepath.Join(dir, "esquemas"), schemExt)) == 1 })
	goTo(-5.5, 70, -5.5)
	menu(toolFiles, 1)
	windows++
	press(0, false) // the only schematic
	ghost(pos{X: -6, Y: 70, Z: -6}, "white_wool")
	use(toolConfirm)
	block(-6, 70, -6, "white_wool")

	// No size limit: 800 thousand blocks, on several goroutines, while the
	// world keeps answering.
	setSel(-100.5, 100, -100.5, 99.5, 119, 99.5)
	menu(toolShapes, 0)
	ghost(pos{X: -101, Y: 100, Z: -101}, "yellow_stained_glass") // too big: a frame
	use(toolConfirm)
	var slowest time.Duration
	for end := time.Now().Add(60 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		begin, finished := time.Now(), false
		on(func(w *server.World) {
			m.mu.Lock()
			defer m.mu.Unlock()
			finished = m.busy[w] == nil
		})
		slowest = max(slowest, time.Since(begin))
		if finished {
			break
		}
		if time.Now().After(end) {
			t.Fatal("large edit never finished")
		}
	}
	if slowest > time.Second {
		t.Error("world stalled for", slowest)
	}
	idle := func() {
		until("idle", func(w *server.World) bool {
			m.mu.Lock()
			defer m.mu.Unlock()
			return m.busy[w] == nil
		})
	}
	block(-101, 100, -101, "white_wool")
	block(99, 119, 99, "white_wool")
	use(toolHistory)
	idle()
	block(99, 119, 99, "air")
	block(-101, 100, -101, "air")
	sneak(true)
	use(toolHistory)
	sneak(false)
	idle()
	block(50, 110, -50, "white_wool")
	use(toolHistory)
	idle()
	block(50, 110, -50, "air")

	// "Mundo Próprio": a copy nobody else sees, applied or thrown away.
	mark := pos{X: -8, Y: 80, Z: -8}
	inSpawn := func() (state uint16) {
		done := make(chan struct{})
		spawn.Post(func() { state = spawn.Block(mark); close(done) })
		<-done
		return
	}
	private := func(what string) { until(what, func(w *server.World) bool { return isPrivate(w) && m.Building(p) }) }
	normal := func(what string) { until(what, func(w *server.World) bool { return w == spawn && m.Building(p) }) }
	menu(toolFiles, 18)
	private("own world")
	on(func(w *server.World) { w.SetBlock(mark, mcdata.State("diamond_block")) })
	menu(toolFiles, 18)
	normal("back to normal")
	if inSpawn() != 0 {
		t.Fatal("the copy leaked into the normal world")
	}
	menu(toolFiles, 18)
	private("own world again")
	block(-8, 80, -8, "diamond_block") // the copy is kept
	menu(toolFiles, 19)                // apply
	for end := time.Now().Add(10 * time.Second); inSpawn() != mcdata.State("diamond_block"); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("not applied")
		}
	}
	menu(toolFiles, 18)
	normal("normal after apply")
	use(toolHistory) // applying can be undone
	block(-8, 80, -8, "air")
	menu(toolFiles, 18)
	private("third visit")
	cmd("/build off") // leaves the copy too, and restores the inventory
	until("off from own world", func(w *server.World) bool {
		return w == spawn && !m.Building(p) && p.Inventory().Get(20).Count == 3 && p.Inventory().Get(server.SlotHotbar).Empty()
	})
	cmd("/build on")
	shown("tools after own world")
	menu(toolFiles, 18)
	private("fourth visit")
	use(toolFiles)
	windows++
	send(0x08, func(w *protocol.Writer) { // shift click discards
		w.Byte(byte(windows))
		w.VarInt(1)
		w.I16(20)
		w.Byte(0)
		w.VarInt(1)
		w.VarInt(0)
		w.Bool(false)
	})
	normal("discarded")
	until("copy gone", func(*server.World) bool {
		m.mu.Lock()
		defer m.mu.Unlock()
		return len(m.privates) == 0
	})

	// Behaviour from the menu: a door that opens on click.
	goTo(0.5, 65, 0.5)
	on(func(w *server.World) {
		w.SetBlock(pos{X: 2, Y: 65}, mcdata.State("oak_door"))
		w.SetBlock(pos{X: 2, Y: 66}, mcdata.StateWith("oak_door", "half", "upper"))
	})
	hold(toolRules)
	click(pos{X: 2, Y: 65})
	windows++
	press(0, false)  // this block -> selection
	press(0, false)  // -> this type
	press(11, false) // open and close
	until("rule", func(*server.World) bool {
		l := m.rules.list()
		return len(l) == 1 && l[0].Scope == scopeType && l[0].Block == "oak_door" && l[0].Action == actOpen
	})
	// A message, asked in the chat, when stepping on a plate.
	on(func(w *server.World) { w.SetBlock(pos{X: 6, Y: 65}, mcdata.State("stone_pressure_plate")) })
	hold(toolRules)
	click(pos{X: 6, Y: 65})
	windows++
	for range 3 {
		press(1, false) // click -> step
	}
	press(15, false)
	cmd("Ola mundo")
	until("message rule", func(*server.World) bool {
		l := m.rules.list()
		return len(l) == 2 && l[1].Event == evStep && l[1].Text == "Ola mundo"
	})

	// /build off restores, and the rules work for the player.
	cmd("/build off")
	until("off", func(*server.World) bool {
		return !m.Building(p) && p.GameMode() != protocol.Creative && p.Inventory().Get(20).Count == 3 && p.Inventory().Get(server.SlotHotbar).Empty() && p.GameMode() == protocol.Survival
	})
	click(pos{X: 2, Y: 65})
	until("door open", func(w *server.World) bool {
		return mcdata.Property(w.Block(pos{X: 2, Y: 65}), "open") == "true" && mcdata.Property(w.Block(pos{X: 2, Y: 66}), "open") == "true"
	})
	bot.Move(protocol.Vec3{X: 6.5, Y: 65, Z: 0.5})
	if err := bot.Wait(5*time.Second, func() bool { return strings.Contains(strings.Join(bot.Messages, ""), "Ola mundo") }); err != nil {
		t.Error("no message on the plate")
	}
	if got := openRules(filepath.Join(dir, "mundos", "regras.json"), log).list(); len(got) != 2 {
		t.Error("rules not saved", got)
	}

	// Worlds, from the file menu. Changing world restores the inventory.
	name := "teste" + string(rune('a'+rand.IntN(26)))
	cmd("/build on")
	menu(toolFiles, 11)
	cmd(name)
	until("new world", func(w *server.World) bool {
		return IsCustom(w) && !m.Building(p) && p.Inventory().Get(20).Count == 3
	})
	goTo(0.5, 65, 0.5)
	cmd("/build on")
	on(func(w *server.World) { w.SetBlock(pos{Y: 65}, mcdata.State("gold_block")) })
	menu(toolFiles, 9) // save
	until("saved", func(*server.World) bool { return len(files(filepath.Join(dir, "mundos"), "")) == 1 })
	menu(toolFiles, 10)
	windows++
	press(0, false) // spawn
	until("spawn", func(w *server.World) bool { return w == spawn && !m.Building(p) })
	cmd("/build on")
	menu(toolFiles, 10)
	windows++
	send(0x08, func(w *protocol.Writer) { // shift click unloads
		w.Byte(byte(windows))
		w.VarInt(1)
		w.I16(1)
		w.Byte(0)
		w.VarInt(1)
		w.VarInt(0)
		w.Bool(false)
	})
	until("unloaded", func(*server.World) bool { return m.find(name) == nil })
	menu(toolFiles, 10)
	windows++
	press(1, false)
	until("loaded", func(w *server.World) bool { return IsCustom(w) })
	block(0, 65, 0, "gold_block")

	// Losing the role turns build mode off and gives the inventory back.
	// Death, with the tools hidden.
	cmd("/build on")
	until("building", func(*server.World) bool { return m.Building(p) })
	use(toggleSlot)
	on(func(*server.World) { p.SetHealth(0) })
	until("dead", func(*server.World) bool { return !m.Building(p) && p.Inventory().Get(20).Count == 3 })
	on(func(*server.World) { p.SetHealth(20) })
	cmd("/build on")
	until("building again", func(*server.World) bool { return m.Building(p) })
	use(toggleSlot) // demoted while hidden
	use(toggleSlot)
	demoted.Store(true)
	until("demoted", func(*server.World) bool {
		return !m.Building(p) && p.GameMode() != protocol.Creative && p.Inventory().Get(20).Count == 3 && p.Inventory().Get(server.SlotHotbar).Empty()
	})

	// Other players have no tools.
	other := join("Ana")
	other.Chat("/build on")
	if err := other.Wait(5*time.Second, func() bool {
		return strings.Contains(strings.Join(other.Messages, ""), "Comando desconhecido")
	}); err != nil {
		t.Error("common player got the tools")
	}
}

func line(x, y, z int32) string { return fmt.Sprintf("%d %d %d", x, y, z) }
