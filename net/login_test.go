package mcnet

import (
	"bufio"
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/ogudf/guilan/protocol"
)

// fake26 has the login behaviour of 26.4 with trivial packet formats, to test
// the listener's side of it (the real formats are tested in protocol/v775).
type fake26 struct{}

const fakeProtocol = 999999

func key(b byte) []byte { return bytes.Repeat([]byte{b}, 16) }

func (fake26) Protocol() int32                { return fakeProtocol }
func (fake26) VersionName() string            { return "fake" }
func (fake26) HasConfigPhase() bool           { return true }
func (fake26) CompressionAfterLoginAck() bool { return true }
func (fake26) OptionsApplied(f []byte) bool   { return string(f) == "applied" }
func (fake26) StartKeyExchange(_ string, authenticate bool) ([]byte, keyFinish, error) {
	request := "request"
	if !authenticate {
		request += " offline"
	}
	return []byte(request), func(r []byte) (string, sessionKeys, []byte, error) {
		return "digest-" + string(r), sessionKeys{DecryptKey: key(1), DecryptIV: key(2), EncryptKey: key(3), EncryptIV: key(4)}, []byte("enable"), nil
	}, nil
}

func (fake26) Encode(_ protocol.State, p protocol.Packet) ([][]byte, error) {
	switch v := p.(type) {
	case *protocol.SetCompression:
		return [][]byte{{3}}, nil
	case *protocol.LoginSuccess:
		return [][]byte{append([]byte{2}, v.Name...)}, nil
	case *protocol.ConfigStart:
		return nil, nil
	case *protocol.ConfigFinish:
		return [][]byte{bytes.Repeat([]byte{7}, 300)}, nil // gets compressed
	}
	return [][]byte{{0}}, nil
}

func (fake26) Decode(_ protocol.State, data []byte) (protocol.Packet, error) {
	switch data[0] {
	case 0:
		return &protocol.LoginStart{Name: string(data[1:])}, nil
	case 3:
		return &protocol.LoginAcknowledged{}, nil
	}
	return &protocol.ConfigFinishAck{}, nil
}

type fakeAuth struct{ digest chan string }

func (fakeAuth) Begin(context.Context, string, netip.Addr) (bool, error) { return true, nil }
func (a fakeAuth) Verify(_ context.Context, name, digest string, _ netip.Addr) (Profile, error) {
	a.digest <- digest
	return Profile{Name: name}, nil
}

type backend struct{ joined chan Profile }

func (backend) Status() StatusInfo                { return StatusInfo{} }
func (backend) ReserveName(string) (func(), bool) { return func() {}, true }
func (b backend) Join(_ *Session, p Profile, _ func()) (Receiver, error) {
	b.joined <- p
	return nil, Kick("fim")
}

func TestLogin264(t *testing.T) { testLogin264(t, false) }

// With TabAvatars an unverified player is encrypted too, without Mojang.
func TestLoginTabAvatars(t *testing.T) { testLogin264(t, true) }

func testLogin264(t *testing.T, offline bool) {
	protocol.Register(fakeProtocol, func() protocol.Codec { return fake26{} })
	auth, back := fakeAuth{make(chan string, 1)}, backend{make(chan Profile, 1)}
	var authenticator Authenticator = auth
	if offline {
		authenticator = Offline{}
	}
	l, err := Listen("127.0.0.1:0", Config{Backend: back, Auth: authenticator, Options: func() Options { return Options{CompressionThreshold: 64, TabAvatars: offline} }})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close(time.Second)
	c, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	br := bufio.NewReader(c)
	var w interface{ Write([]byte) (int, error) } = c
	send := func(data []byte, threshold int) {
		t.Helper()
		if err := WriteFrame(w, data, threshold); err != nil {
			t.Fatal(err)
		}
	}
	expect := func(prefix string, threshold int) {
		t.Helper()
		data, err := ReadFrame(br, threshold, 1<<16)
		if err != nil || !bytes.HasPrefix(data, []byte(prefix)) {
			t.Fatalf("want %q, got %q %v", prefix, data, err)
		}
	}
	var hs protocol.Writer
	hs.VarInt(0)
	hs.VarInt(fakeProtocol)
	hs.String("localhost")
	hs.I16(25565)
	hs.VarInt(2)
	send(hs.B, -1)
	send([]byte("\x00Alice"), -1)
	if offline {
		expect("request offline", -1)
	} else {
		expect("request", -1)
	}
	send([]byte("key"), -1)
	if !offline {
		if d := <-auth.digest; d != "digest-key" {
			t.Fatal(d)
		}
	}
	expect("enable", -1)
	send([]byte("applied"), -1)

	dec, _ := aes.NewCipher(key(3))
	enc, _ := aes.NewCipher(key(1))
	br = bufio.NewReader(cipher.StreamReader{S: NewCFB8(dec, key(4), true), R: c})
	w = cipher.StreamWriter{S: NewCFB8(enc, key(2), false), W: c}
	expect("\x03", -1)      // Set Compression
	expect("\x02Alice", -1) // Login Success is still uncompressed
	send([]byte{3}, -1)     // Login Acknowledged too
	expect("\x07\x07", 64)  // from here on compressed
	send([]byte{4}, 64)
	if p := <-back.joined; p.Name != "Alice" || p.Online == offline {
		t.Fatal(p)
	}
}
