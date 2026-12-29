package mcnet

import (
	"bufio"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ogudf/guilan/protocol"
)

const (
	rawQueue     = 128  // undecoded frames per session
	outQueue     = 8192 // semantic packets per session
	writeQueue   = 16   // encoded batches waiting for the socket
	writeTimeout = 15 * time.Second
	kickGrace    = 3 * time.Second
	readTimeout  = 30 * time.Second
)

// Session is a connection in play state. A reader goroutine splits frames, a
// writer goroutine writes bytes, and all decoding and encoding happens on the
// session's group thread.
type Session struct {
	conn      net.Conn
	codec     protocol.Codec
	w         io.Writer // conn, possibly encrypted
	br        *bufio.Reader
	ip        netip.Addr
	host      string // address the client connected to
	port      uint16
	resumed   bool
	encrypted bool
	threshold int
	log       *slog.Logger

	raw      chan []byte
	out      chan protocol.Packet
	wire     chan []byte
	done     chan struct{}
	detached chan struct{} // closed when the group dropped the session
	once     sync.Once
	group    atomic.Pointer[group]

	// written by the reader, drained by the group's accounting
	inPackets, inBytes, dropped atomic.Int64
	isolated                    atomic.Bool
	penalty                     atomic.Int64

	recv atomic.Pointer[Receiver] // see Rebind

	// owned by the group
	pending   protocol.Packet
	finishing bool
	use       usage
}

// closeAfter flushes what is queued and then closes.
type closeAfter struct{}

func (s *Session) receiver() Receiver { return *s.recv.Load() }

// Rebind gives the session's packets to r from now on, for a connection that
// moves to another game server. A session already closed may not call
// r.Closed: check Done afterwards.
func (s *Session) Rebind(r Receiver) { s.recv.Store(&r) }

// IP is the remote address.
func (s *Session) IP() netip.Addr { return s.ip }

// Address is the server address the client connected to.
func (s *Session) Address() (host string, port uint16) { return s.host, s.port }

// Resumed reports a login that Config.Resume vouched for.
func (s *Session) Resumed() bool { return s.resumed }

// Encrypted reports whether the connection is encrypted, verified or not.
func (s *Session) Encrypted() bool { return s.encrypted }

// Transfer sends the client to Address again, which reaches whoever accepts
// there now; kick is shown if the client does not leave. It reports false, doing
// nothing, for clients older than 1.20.5.
func (s *Session) Transfer(kick protocol.Text) bool { return s.TransferPort(s.port, kick) }

// TransferPort is Transfer to another port of the same host: a different server
// on the same machine.
func (s *Session) TransferPort(port uint16, kick protocol.Text) bool {
	return s.TransferTo("", port, kick)
}

// TransferTo is TransferPort to another host; "" is the one the client used.
func (s *Session) TransferTo(host string, port uint16, kick protocol.Text) bool {
	if host == "" {
		host = s.host
	}
	if s.Protocol() < skipAuthProtocol || s.host == "" {
		return false
	}
	if s.Send(&protocol.Transfer{Host: host, Port: int32(port)}) {
		time.AfterFunc(kickGrace, func() { s.Kick(kick) })
	}
	return true
}

// Protocol is the client's protocol version.
func (s *Session) Protocol() int32 { return s.codec.Protocol() }

// Isolated reports whether the session runs on its own low priority thread.
func (s *Session) Isolated() bool { return s.isolated.Load() }

// Penalize counts abuse seen by upper layers (command spam, cheating). Enough
// points within a second isolate the session.
func (s *Session) Penalize(points int) { s.penalty.Add(int64(points)) }

func (s *Session) wake() {
	if g := s.group.Load(); g != nil {
		g.poke()
	}
}

// Send queues a packet without blocking. A client too slow to drain its queue
// is disconnected. Safe for concurrent use.
func (s *Session) Send(p protocol.Packet) bool {
	select {
	case <-s.done:
		return false
	default:
	}
	select {
	case s.out <- p:
		s.wake()
		return true
	default:
		s.log.Warn("slow client dropped", "ip", s.ip)
		s.Close()
		return false
	}
}

// Kick disconnects with a reason.
func (s *Session) Kick(reason protocol.Text) {
	if s.Send(&protocol.Disconnect{Reason: reason}) && s.Send(closeAfter{}) {
		time.AfterFunc(kickGrace, s.Close)
	}
}

// Close drops the connection. Safe to call repeatedly.
func (s *Session) Close() {
	s.once.Do(func() {
		close(s.done)
		s.conn.Close()
		s.wake()
	})
}

// Done is closed when the session ends.
func (s *Session) Done() <-chan struct{} { return s.done }

func (s *Session) writeLoop() {
	defer func() {
		if r := recover(); r != nil {
			s.log.Error("panic in writer", "panic", r, "stack", string(debug.Stack()))
		}
		s.Close()
	}()
	for {
		select {
		case b, ok := <-s.wire:
			if !ok {
				return // kicked: everything is written
			}
			s.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if _, err := s.w.Write(b); err != nil {
				return
			}
			s.wake() // room for more
		case <-s.done:
			return
		}
	}
}

// readLoop only moves frames. A full queue pushes back on TCP, except for
// isolated sessions, whose excess is discarded.
func (s *Session) readLoop() {
	for {
		s.conn.SetReadDeadline(time.Now().Add(readTimeout))
		data, err := readRaw(s.br, maxPlaySize)
		if err != nil {
			return
		}
		n := s.inPackets.Add(1)
		b := s.inBytes.Add(int64(len(data)))
		if n > kickPackets || b > kickBytes {
			s.log.Warn("flood, disconnecting", "ip", s.ip, "packets", n, "bytes", b)
			return
		}
		select {
		case s.raw <- data:
		default:
			if s.isolated.Load() {
				s.dropped.Add(1)
				continue
			}
			s.wake()
			select {
			case s.raw <- data:
			case <-s.done:
				return
			}
		}
		s.wake()
	}
}
