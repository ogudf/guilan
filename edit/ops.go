package edit

import (
	"bufio"
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
	"github.com/ogudf/guilan/world"
)

// Edits run on their own goroutine, one section (16x16x16) at a time: the world
// goroutine only hands out immutable sections and installs the new ones, which
// workers compute in parallel. There is no limit on the size of an operation.
const (
	batchSections = 64 // computed per round
	// visibleRate is how many sections per tick are sent to players: more
	// would overflow their queues.
	visibleRate = 24
	maxHistory  = 20 // undo steps kept per builder
	minFreeMem  = 512 << 20
)

// operation changes the blocks inside boxes. set is pure and safe to call from
// several goroutines; it returns old to leave the block.
type operation struct {
	boxes []box
	set   func(at pos, old uint16) uint16
}

func (o operation) volume() (n int64) {
	for _, b := range o.boxes {
		n += b.clampY().volume()
	}
	return n
}

// diff is one block change inside a section.
type diff struct{ index, old, new uint16 }

// task is the work on one section.
type task struct {
	key  pos // section coordinates
	edit func(blocks *[4096]uint16)

	old, new *protocol.ChunkSection
	diffs    []diff
}

func (t *task) at(i int) pos {
	return pos{X: t.key.X<<4 + int32(i&15), Y: t.key.Y<<4 + int32(i>>8), Z: t.key.Z<<4 + int32(i>>4&15)}
}

func (t *task) compute() {
	var blocks [4096]uint16
	if t.old != nil {
		blocks = t.old.Blocks
	}
	before := blocks
	t.edit(&blocks)
	t.diffs, t.new = t.diffs[:0], nil
	air := 0
	for i := range blocks {
		if blocks[i] == 0 {
			air++
		}
		if blocks[i] != before[i] {
			t.diffs = append(t.diffs, diff{uint16(i), before[i], blocks[i]})
		}
	}
	if len(t.diffs) > 0 && air < 4096 {
		t.new = &protocol.ChunkSection{Blocks: blocks, NonAir: 4096 - air}
	}
}

// source yields the tasks of a job.
type source interface {
	next(n int) ([]*task, error) // none at the end
	total() int64                // sections, for the progress
}

// keys walks the sections of the boxes of an operation, each one once.
type keys struct {
	op       operation
	sections []box // section coordinates
	i        int
	n        int64
}

func newKeys(op operation) *keys {
	k := &keys{op: op}
	for _, b := range op.boxes {
		b = b.clampY()
		if b.min.Y > b.max.Y {
			continue
		}
		k.sections = append(k.sections, box{pos{X: b.min.X >> 4, Y: b.min.Y >> 4, Z: b.min.Z >> 4}, pos{X: b.max.X >> 4, Y: b.max.Y >> 4, Z: b.max.Z >> 4}})
	}
	return k
}

func (k *keys) total() (n int64) {
	for _, b := range k.sections {
		n += b.volume()
	}
	return n
}

func (k *keys) next(max int) (out []*task, _ error) {
	for k.i < len(k.sections) && len(out) < max {
		b := k.sections[k.i]
		if k.n >= b.volume() {
			k.i, k.n = k.i+1, 0
			continue
		}
		key := b.at(k.n)
		k.n++
		seen := false
		for _, earlier := range k.sections[:k.i] {
			seen = seen || earlier.contains(key)
		}
		if seen {
			continue
		}
		t := &task{key: key}
		t.edit = func(blocks *[4096]uint16) {
			for i := range blocks {
				at := t.at(i)
				for _, b := range k.op.boxes {
					if b.contains(at) {
						blocks[i] = k.op.set(at, blocks[i])
						break
					}
				}
			}
		}
		out = append(out, t)
	}
	return out, nil
}

// record is what an operation changed. The changes live in a file, so undo is
// not limited by memory.
type record struct {
	world    *server.World
	path     string
	sections int64
	blocks   int64
}

func (r *record) remove() { os.Remove(r.path) }

// append writes the changes of the tasks: section key, length, deflated diffs.
func (r *record) append(tasks []*task) error {
	var out, raw bytes.Buffer
	z, _ := flate.NewWriter(nil, flate.BestSpeed)
	for _, t := range tasks {
		if len(t.diffs) == 0 {
			continue
		}
		raw.Reset()
		for _, d := range t.diffs {
			binary.Write(&raw, binary.LittleEndian, [3]uint16{d.index, d.old, d.new})
		}
		var packed bytes.Buffer
		z.Reset(&packed)
		z.Write(raw.Bytes())
		if err := z.Close(); err != nil {
			return err
		}
		binary.Write(&out, binary.LittleEndian, [4]int32{t.key.X, t.key.Y, t.key.Z, int32(packed.Len())})
		out.Write(packed.Bytes())
	}
	f, err := os.OpenFile(r.path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(out.Bytes())
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	for _, t := range tasks {
		if len(t.diffs) > 0 {
			r.sections++
			r.blocks += int64(len(t.diffs))
		}
	}
	return nil
}

// replay reads a record back, restoring the old blocks or the new ones.
type replay struct {
	r    *record
	undo bool
	f    *os.File
	in   *bufio.Reader
}

func (p *replay) total() int64 { return p.r.sections }

func (p *replay) next(n int) (out []*task, err error) {
	if p.f == nil {
		if p.f, err = os.Open(p.r.path); err != nil {
			return nil, err
		}
		p.in = bufio.NewReader(p.f)
	}
	for len(out) < n {
		var head [4]int32
		if err := binary.Read(p.in, binary.LittleEndian, &head); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		if head[3] < 0 || head[3] > 1<<16 {
			return nil, errors.New("histórico corrompido")
		}
		packed := make([]byte, head[3])
		if _, err := io.ReadFull(p.in, packed); err != nil {
			return nil, err
		}
		raw, err := io.ReadAll(flate.NewReader(bytes.NewReader(packed)))
		if err != nil {
			return nil, err
		}
		undo := p.undo
		out = append(out, &task{key: pos{X: head[0], Y: head[1], Z: head[2]}, edit: func(blocks *[4096]uint16) {
			for i := 0; i+6 <= len(raw); i += 6 {
				index := binary.LittleEndian.Uint16(raw[i:])
				value := binary.LittleEndian.Uint16(raw[i+4:])
				if undo {
					value = binary.LittleEndian.Uint16(raw[i+2:])
				}
				blocks[index&4095] = value
			}
		}})
	}
	return out, nil
}

type job struct{ cancelled atomic.Bool }

// parallel runs f(0..n-1) on every core; a panic becomes the error.
func parallel(n int, f func(int)) (err error) {
	var next atomic.Int64
	var wg sync.WaitGroup
	var once sync.Once
	for range min(runtime.GOMAXPROCS(0), n) {
		wg.Go(func() {
			defer func() {
				if e := recover(); e != nil {
					once.Do(func() { err = fmt.Errorf("erro interno: %v\n%s", e, debug.Stack()) })
				}
			}()
			for i := int(next.Add(1)) - 1; i < n; i = int(next.Add(1)) - 1 {
				f(i)
			}
		})
	}
	wg.Wait()
	return err
}

// freeMemory is what the system can still give; huge if unknown.
func freeMemory() int64 {
	b, _ := os.ReadFile("/proc/meminfo")
	_, rest, ok := strings.Cut(string(b), "MemAvailable:")
	if ok {
		if fields := strings.Fields(rest); len(fields) > 0 {
			if kb, err := strconv.ParseInt(fields[0], 10, 64); err == nil {
				return kb << 10
			}
		}
	}
	return 1 << 62
}

// call runs f on the world goroutine and waits for it.
func (m *Manager) call(w *server.World, f func()) error {
	done := make(chan struct{})
	ok := false
	if !w.Post(func() {
		defer close(done)
		f()
		ok = true
	}) {
		return errors.New("o mundo foi descarregado")
	}
	select {
	case <-done:
		if !ok {
			return errors.New("erro interno no mundo")
		}
		return nil
	case <-m.srv.Context().Done():
		return errors.New("servidor desligando")
	case <-time.After(30 * time.Second):
		return errors.New("o mundo não respondeu")
	}
}

// start runs src on w from a new goroutine. finished is called on that goroutine
// with what was changed, even if interrupted. rec may be nil (undo and redo).
// Any goroutine.
func (m *Manager) start(w *server.World, p *server.Player, label string, src source, rec *record, finished func(blocks int64, err error)) bool {
	m.mu.Lock()
	if m.busy[w] != nil {
		m.mu.Unlock()
		p.Message(red("Há outra edição em andamento neste mundo."))
		return false
	}
	j := &job{}
	m.busy[w] = j
	m.mu.Unlock()
	go func() {
		var blocks int64
		var err error
		defer func() {
			if e := recover(); e != nil {
				err = fmt.Errorf("erro interno: %v", e)
				m.opt.Log.Error("panic in edit", "panic", e, "stack", string(debug.Stack()))
			}
			if r, ok := src.(*replay); ok && r.f != nil {
				r.f.Close()
			}
			m.mu.Lock()
			delete(m.busy, w)
			m.mu.Unlock()
			finished(blocks, err)
		}()
		blocks, err = m.work(w, p, label, src, rec, j)
	}()
	return true
}

var errStopped = errors.New("interrompido")

func (m *Manager) work(w *server.World, p *server.Player, label string, src source, rec *record, j *job) (blocks int64, err error) {
	total, done, shown := src.total(), int64(0), time.Now()
	for {
		if j.cancelled.Load() {
			return blocks, errStopped
		}
		if freeMemory() < minFreeMem {
			return blocks, errors.New("memória do servidor quase no fim")
		}
		tasks, err := src.next(batchSections)
		if err != nil || len(tasks) == 0 {
			return blocks, err
		}
		if err := m.call(w, func() {
			for _, t := range tasks {
				t.old = w.Blocks.Section(t.key.X, t.key.Y, t.key.Z)
			}
		}); err != nil {
			return blocks, err
		}
		if err := parallel(len(tasks), func(i int) { tasks[i].compute() }); err != nil {
			return blocks, err
		}
		start, visible := time.Now(), 0
		install := func() {
			for _, t := range tasks {
				// Someone changed the section meanwhile: compute it again.
				if now := w.Blocks.Section(t.key.X, t.key.Y, t.key.Z); now != t.old {
					t.old = now
					t.compute()
				}
				if len(t.diffs) == 0 {
					continue
				}
				w.Blocks.PutSection(t.key.X, t.key.Y, t.key.Z, t.new)
				changes := make([]protocol.BlockChange, len(t.diffs))
				for i, d := range t.diffs {
					changes[i] = protocol.BlockChange{Pos: t.at(int(d.index)), State: d.new}
				}
				if w.SendChanges(world.ChunkPos{X: t.key.X, Z: t.key.Z}, changes) {
					visible++
				}
			}
		}
		if err := m.call(w, install); err != nil {
			return blocks, err
		}
		if rec != nil {
			if err := rec.append(tasks); err != nil {
				// A change that cannot be undone is taken back.
				back := make([]*task, len(tasks))
				for i, t := range tasks {
					undone := t.diffs
					back[i] = &task{key: t.key, edit: func(b *[4096]uint16) {
						for _, c := range undone {
							b[c.index] = c.old
						}
					}}
				}
				tasks = back
				m.call(w, func() {
					for _, t := range tasks {
						t.old = w.Blocks.Section(t.key.X, t.key.Y, t.key.Z)
						t.compute()
					}
					install()
				})
				return blocks, fmt.Errorf("não foi possível gravar o desfazer: %w", err)
			}
		}
		for _, t := range tasks {
			blocks += int64(len(t.diffs))
		}
		done += int64(len(tasks))
		if time.Since(shown) >= time.Second && total > 0 {
			shown = time.Now()
			p.ActionBar(protocol.C("aqua", fmt.Sprintf("%s: %d%% (%d blocos)", label, done*100/total, blocks)))
		}
		if wait := time.Duration(visible)*(time.Second/server.TickRate)/visibleRate - time.Since(start); wait > 0 {
			time.Sleep(wait)
		}
	}
}

// newRecord creates the undo file of an operation.
func (m *Manager) newRecord(w *server.World) (*record, error) {
	dir := filepath.Join(m.opt.Dir, "mundos", ".desfazer")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(dir, "*")
	if err != nil {
		return nil, err
	}
	return &record{world: w, path: f.Name()}, f.Close()
}

// after redraws p once a job is over. Any goroutine.
func (m *Manager) after(p *server.Player, s *session, w *server.World) {
	p.Do(func() {
		if p.World() == w {
			m.redrawSoon(p, s)
		}
	})
}

func ending(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, errStopped):
		return " (interrompido)"
	}
	return " (parou: " + err.Error() + ")"
}

// run applies a new operation on w for p, recording it for undo. done, if set,
// runs when it ends. Any goroutine.
func (m *Manager) run(w *server.World, p *server.Player, label string, src source, done func(error)) bool {
	s := m.session(p)
	rec, err := m.newRecord(w)
	if err != nil {
		p.Message(red("Não é possível gravar o desfazer, nada foi feito: " + err.Error()))
		return false
	}
	started := m.start(w, p, label, src, rec, func(blocks int64, err error) {
		var dropped []*record
		m.mu.Lock()
		alive := m.sessions[p.ID()] == s
		if rec.blocks == 0 || !alive {
			dropped = append(dropped, rec)
		} else {
			s.undo = append(s.undo, rec)
			dropped = append(dropped, s.redo...)
			s.redo = nil
			if len(s.undo) > maxHistory {
				dropped = append(dropped, s.undo[0])
				s.undo = s.undo[1:]
				p.Message(gray(fmt.Sprintf("O desfazer guarda %d operações: a mais antiga saiu.", maxHistory)))
			}
		}
		m.mu.Unlock()
		for _, r := range dropped {
			r.remove()
		}
		if done != nil {
			done(err)
		}
		p.Message(green(fmt.Sprintf("%s: %d bloco(s) alterado(s)%s.", label, blocks, ending(err))))
		m.after(p, s, w)
	})
	if !started {
		rec.remove()
	}
	return started
}

// step undoes (or redoes) the last record. World goroutine of p.
func (m *Manager) step(p *server.Player, undo bool) {
	s := m.session(p)
	m.mu.Lock()
	from := &s.undo
	if !undo {
		from = &s.redo
	}
	var r *record
	if n := len(*from); n > 0 {
		r = (*from)[n-1]
	}
	m.mu.Unlock()
	switch {
	case r == nil:
		p.Message(red("Não há o que desfazer ou refazer."))
		return
	case r.world != p.World():
		p.Message(red("Essa edição foi feita em outro mundo; volte para ele."))
		return
	}
	word := map[bool]string{true: "Desfazer", false: "Refazer"}[undo]
	m.start(r.world, p, word, &replay{r: r, undo: undo}, nil, func(blocks int64, err error) {
		m.mu.Lock()
		src, dst := &s.undo, &s.redo
		if !undo {
			src, dst = &s.redo, &s.undo
		}
		// Interrupted, it stays: applying it again completes it.
		if k := len(*src); err == nil && k > 0 && (*src)[k-1] == r {
			*src = (*src)[:k-1]
			*dst = append(*dst, r)
		}
		m.mu.Unlock()
		p.Message(green(fmt.Sprintf("%s: %d bloco(s)%s.", word, blocks, ending(err))))
		m.after(p, s, r.world)
	})
}
