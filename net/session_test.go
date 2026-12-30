package mcnet

import (
	"bufio"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"sync/atomic"
	"testing"

	"github.com/ogudf/guilan/protocol"
)

type echoCodec struct {
	fake26
	version int32
}

func (c echoCodec) Protocol() int32 {
	if c.version != 0 {
		return c.version
	}
	return fakeProtocol
}

type testReceiver struct {
	got            atomic.Int32
	full, isolated atomic.Bool
}

func (r *testReceiver) Filter(protocol.Packet) bool { return true }
func (r *testReceiver) SetIsolated(v bool)          { r.isolated.Store(v) }
func (r *testReceiver) Closed()                     {}
func (r *testReceiver) Packet(protocol.Packet) bool {
	if r.full.Load() {
		return false
	}
	r.got.Add(1)
	return true
}

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// testSession is a session over a pipe, without its reader and writer.
func testSession(t *testing.T) (*Session, net.Conn, *testReceiver) {
	a, b := net.Pipe()
	t.Cleanup(func() { a.Close(); b.Close() })
	s := &Session{conn: a, w: a, codec: echoCodec{}, ip: netip.MustParseAddr("10.0.0.1"), host: "mc.example", port: 25565,
		threshold: -1, log: quiet(), raw: make(chan []byte, rawQueue), out: make(chan protocol.Packet, 4),
		wire: make(chan []byte, writeQueue), done: make(chan struct{}), detached: make(chan struct{})}
	r := &testReceiver{}
	s.Rebind(r)
	return s, b, r
}

func TestSessionQueue(t *testing.T) {
	s, _, _ := testSession(t)
	if host, port := s.Address(); host != "mc.example" || port != 25565 || s.IP().String() != "10.0.0.1" || s.Resumed() || s.Encrypted() {
		t.Fatal("address")
	}
	s.Penalize(3)
	if s.penalty.Load() != 3 {
		t.Fatal("penalty")
	}
	for range cap(s.out) {
		if !s.Send(&protocol.KeepAlive{}) {
			t.Fatal("refused")
		}
	}
	if s.Send(&protocol.KeepAlive{}) {
		t.Fatal("a slow client keeps queuing")
	}
	select {
	case <-s.Done():
	default:
		t.Fatal("slow client not dropped")
	}
	s.Close()
	if s.Send(&protocol.KeepAlive{}) {
		t.Fatal("sent after close")
	}
}

func TestSessionTransfer(t *testing.T) {
	s, _, _ := testSession(t)
	s.codec = echoCodec{version: skipAuthProtocol - 1}
	if s.Transfer(protocol.T("x")) {
		t.Fatal("an old client cannot transfer")
	}
	s.codec = echoCodec{}
	if !s.TransferPort(1234, protocol.T("x")) {
		t.Fatal("refused")
	}
	if pk := (<-s.out).(*protocol.Transfer); pk.Host != "mc.example" || pk.Port != 1234 {
		t.Fatalf("%+v", pk)
	}
	s.TransferTo("other", 1, protocol.T("x"))
	if pk := (<-s.out).(*protocol.Transfer); pk.Host != "other" {
		t.Fatalf("%+v", pk)
	}
}

func TestSessionLoops(t *testing.T) {
	s, client, _ := testSession(t)
	s.br = bufio.NewReader(s.conn)
	done := make(chan struct{})
	go func() { s.readLoop(); close(done) }()
	go s.writeLoop()
	if err := WriteFrame(client, []byte("oi"), -1); err != nil {
		t.Fatal(err)
	}
	if got := <-s.raw; string(got) != "oi" {
		t.Fatalf("%q", got)
	}
	s.wire <- []byte("out")
	buf := make([]byte, 3)
	if _, err := io.ReadFull(client, buf); err != nil || string(buf) != "out" {
		t.Fatal(string(buf), err)
	}
	client.Close()
	<-done
}
