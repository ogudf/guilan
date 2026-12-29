// Package testbot is a minimal, independent Minecraft 1.17.1 client used to
// test the server. It shares no packet code with the server's codec.
package testbot

import (
	"bufio"
	"crypto/aes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	"github.com/ogudf/guilan/protocol"
)

// Options configure a connection.
type Options struct {
	Name     string
	LocalIP  string // source address, e.g. 127.0.0.2
	Protocol int32  // default 756
}

// Bot is a connected client.
type Bot struct {
	conn      net.Conn
	br        *bufio.Reader
	w         io.Writer
	threshold int

	wmu sync.Mutex

	mu        sync.Mutex
	EntityID  int32
	Pos       protocol.Vec3
	Chunks    map[[2]int32]bool
	Messages  []string
	Blocks    map[protocol.BlockPos]uint16
	Players   map[int32]bool // spawned player entities
	Kicked    string
	Declared  string // payload of the last command list
	Encrypted bool
	spawned   bool
	closed    bool
	changed   chan struct{}
}

func dial(addr, localIP string) (net.Conn, error) {
	d := net.Dialer{Timeout: 5 * time.Second}
	if localIP != "" {
		d.LocalAddr = &net.TCPAddr{IP: net.ParseIP(localIP)}
	}
	return d.Dial("tcp", addr)
}

func handshake(addr string, version, next int32) []byte {
	host, _, _ := net.SplitHostPort(addr)
	var w protocol.Writer
	w.VarInt(0)
	w.VarInt(version)
	w.String(host)
	w.I16(25565)
	w.VarInt(next)
	return w.B
}

// Ping returns the status JSON.
func Ping(addr, localIP string) (string, error) {
	c, err := dial(addr, localIP)
	if err != nil {
		return "", err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	if err := mcnet.WriteFrame(c, handshake(addr, 756, 1), -1); err != nil {
		return "", err
	}
	if err := mcnet.WriteFrame(c, []byte{0}, -1); err != nil {
		return "", err
	}
	data, err := mcnet.ReadFrame(bufio.NewReader(c), -1, 1<<20)
	if err != nil {
		return "", err
	}
	r := &protocol.Reader{B: data}
	r.VarInt()
	return r.String(1 << 18), r.Err
}

type streamWriter struct {
	s interface{ XORKeyStream(dst, src []byte) }
	w io.Writer
}

func (s streamWriter) Write(b []byte) (int, error) {
	out := make([]byte, len(b))
	s.s.XORKeyStream(out, b)
	return s.w.Write(out)
}

type streamReader struct {
	s interface{ XORKeyStream(dst, src []byte) }
	r io.Reader
}

func (s streamReader) Read(b []byte) (int, error) {
	n, err := s.r.Read(b)
	s.s.XORKeyStream(b[:n], b[:n])
	return n, err
}

// Dial logs in and starts reading. A refused login returns a Bot with Kicked
// set and an error.
func Dial(addr string, o Options) (*Bot, error) {
	if o.Protocol == 0 {
		o.Protocol = 756
	}
	c, err := dial(addr, o.LocalIP)
	if err != nil {
		return nil, err
	}
	b := &Bot{conn: c, br: bufio.NewReader(c), w: c, threshold: -1, changed: make(chan struct{}),
		Chunks: map[[2]int32]bool{}, Blocks: map[protocol.BlockPos]uint16{}, Players: map[int32]bool{}}
	fail := func(err error) (*Bot, error) { c.Close(); return b, err }
	c.SetDeadline(time.Now().Add(10 * time.Second))
	if err := b.write(handshake(addr, o.Protocol, 2)); err != nil {
		return fail(err)
	}
	var start protocol.Writer
	start.VarInt(0)
	start.String(o.Name)
	if err := b.write(start.B); err != nil {
		return fail(err)
	}
	for {
		data, err := mcnet.ReadFrame(b.br, b.threshold, 1<<22)
		if err != nil {
			return fail(err)
		}
		r := &protocol.Reader{B: data}
		switch id := r.VarInt(); id {
		case 0:
			b.Kicked = r.String(1 << 18)
			return fail(errors.New("refused: " + b.Kicked))
		case 1:
			if err := b.encrypt(r); err != nil {
				return fail(err)
			}
		case 2:
			c.SetDeadline(time.Time{})
			go b.read()
			return b, nil
		case 3:
			b.threshold = int(r.VarInt())
		default:
			return fail(fmt.Errorf("login packet %d", id))
		}
	}
}

func (b *Bot) encrypt(r *protocol.Reader) error {
	r.String(20)
	der := r.ByteArray(1024)
	token := r.ByteArray(64)
	pub, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return err
	}
	key, ok := pub.(*rsa.PublicKey)
	if !ok {
		return errors.New("not an RSA key")
	}
	secret := make([]byte, 16)
	rand.Read(secret)
	var w protocol.Writer
	w.VarInt(1)
	for _, v := range [][]byte{secret, token} {
		enc, err := rsa.EncryptPKCS1v15(rand.Reader, key, v)
		if err != nil {
			return err
		}
		w.VarInt(int32(len(enc)))
		w.Bytes(enc)
	}
	if err := b.write(w.B); err != nil {
		return err
	}
	block, err := aes.NewCipher(secret)
	if err != nil {
		return err
	}
	b.br = bufio.NewReader(streamReader{mcnet.NewCFB8(block, secret, true), b.conn})
	b.w = streamWriter{mcnet.NewCFB8(block, secret, false), b.conn}
	b.Encrypted = true
	return nil
}

func (b *Bot) write(data []byte) error {
	b.wmu.Lock()
	defer b.wmu.Unlock()
	return mcnet.WriteFrame(b.w, data, b.threshold)
}

func (b *Bot) send(id int32, body func(w *protocol.Writer)) error {
	var w protocol.Writer
	w.VarInt(id)
	if body != nil {
		body(&w)
	}
	return b.write(w.B)
}

func (b *Bot) read() {
	defer func() {
		b.mu.Lock()
		b.closed = true
		close(b.changed)
		b.changed = make(chan struct{})
		b.mu.Unlock()
	}()
	for {
		data, err := mcnet.ReadFrame(b.br, b.threshold, 1<<23)
		if err != nil {
			return
		}
		b.handle(&protocol.Reader{B: data})
	}
}

func (b *Bot) handle(r *protocol.Reader) {
	id := r.VarInt()
	var reply func()
	b.mu.Lock()
	switch id {
	case 0x12: // declare commands
		b.Declared = string(r.B)
	case 0x26:
		b.EntityID = r.I32()
	case 0x22:
		b.Chunks[[2]int32{r.I32(), r.I32()}] = true
	case 0x38:
		b.Pos = protocol.Vec3{X: r.F64(), Y: r.F64(), Z: r.F64()}
		r.F32()
		r.F32()
		r.Byte()
		tp := r.VarInt()
		b.spawned = true
		reply = func() { b.send(0x00, func(w *protocol.Writer) { w.VarInt(tp) }) }
	case 0x0f:
		b.Messages = append(b.Messages, r.String(1<<18))
	case 0x21:
		ka := r.I64()
		reply = func() { b.send(0x0f, func(w *protocol.Writer) { w.I64(ka) }) }
	case 0x1a:
		b.Kicked = r.String(1 << 18)
	case 0x0c:
		pos := r.Position()
		b.Blocks[pos] = uint16(r.VarInt())
	case 0x3f: // multi block change
		sec := r.I64()
		sx, sz, sy := int32(sec>>42), int32(sec<<22>>42), int32(sec<<44>>44)
		r.Bool()
		for n := r.VarInt(); n > 0 && r.Err == nil; n-- {
			v := r.VarLong()
			b.Blocks[protocol.BlockPos{X: sx<<4 | int32(v>>8&15), Y: sy<<4 | int32(v&15), Z: sz<<4 | int32(v>>4&15)}] = uint16(v >> 12)
		}
	case 0x04:
		b.Players[r.VarInt()] = true
	case 0x3a: // 1.17.1: array
		for n := r.VarInt(); n > 0 && r.Err == nil; n-- {
			delete(b.Players, r.VarInt())
		}
	}
	close(b.changed)
	b.changed = make(chan struct{})
	b.mu.Unlock()
	if reply != nil {
		reply()
	}
}

// Wait blocks until ok (called with the bot locked) returns true.
func (b *Bot) Wait(timeout time.Duration, ok func() bool) error {
	deadline := time.After(timeout)
	for {
		b.mu.Lock()
		done, closed, ch, kicked := ok(), b.closed, b.changed, b.Kicked
		b.mu.Unlock()
		switch {
		case done:
			return nil
		case closed:
			return errors.New("disconnected " + kicked)
		}
		select {
		case <-ch:
		case <-deadline:
			return errors.New("timeout")
		}
	}
}

// Spawned waits for the first position and the chunk under it.
func (b *Bot) Spawned() error {
	return b.Wait(10*time.Second, func() bool { return b.spawned && len(b.Chunks) > 0 })
}

// Move sends a position update.
func (b *Bot) Move(p protocol.Vec3) error {
	return b.send(0x11, func(w *protocol.Writer) { w.F64(p.X); w.F64(p.Y); w.F64(p.Z); w.Bool(true) })
}

// Chat sends a chat line or command.
func (b *Bot) Chat(s string) error {
	return b.send(0x03, func(w *protocol.Writer) { w.String(s) })
}

// Raw sends an arbitrary play packet.
func (b *Bot) Raw(data []byte) error { return b.write(data) }

// Close disconnects.
func (b *Bot) Close() { b.conn.Close() }
