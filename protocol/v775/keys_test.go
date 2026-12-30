package v775

import (
	"bufio"
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"

	mcnet "github.com/ogudf/guilan/net"
	p "github.com/ogudf/guilan/protocol"
)

// The expected bytes come from the JDK: java.util.Random seeded with
// Arrays.hashCode of the input, two nextBytes(16).
func TestJavaRandom(t *testing.T) {
	in := make([]byte, 32)
	for i := range in {
		in[i] = byte(i*13 - 90)
	}
	r := javaRandom(javaHash(in))
	for _, want := range []string{"927b8dd68eaa77937f0e6a26845dadf1", "1281d712b78f02a94eb279f538f0c0ed"} {
		if got := hex.EncodeToString(r.bytes(16)); got != want {
			t.Fatal(got, want)
		}
	}
}

// The client here follows the same reading of the jar as the server: this
// checks framing and symmetry, not compatibility with a real client.
func TestKeyExchange(t *testing.T) {
	for _, protocol := range []int32{778, 779} {
		c := codec(t, protocol)
		request, finish, err := c.StartKeyExchange("Steve", true)
		if err != nil {
			t.Fatal(err)
		}
		r := &p.Reader{B: request}
		id, salt, name := r.VarInt(), r.Bytes(8), r.String(20)
		serverDER := r.ByteArray(128)
		if auth := r.Bool(); id != 1 || name != "server" || !auth || r.Err != nil || len(r.B) != 0 {
			t.Fatal("bad request", id, name, r.Err)
		}
		parsed, err := x509.ParsePKIXPublicKey(serverDER)
		if err != nil {
			t.Fatal(err)
		}
		own, _ := ecdh.X25519().GenerateKey(rand.Reader)
		clientDER, _ := x509.MarshalPKIXPublicKey(own.PublicKey())
		shared, _ := own.ECDH(parsed.(*ecdh.PublicKey))
		s := derive(shared, binary.BigEndian.Uint64(salt), "Steve", protocol)
		sign := s.integrityDigest(salt, serverDER, clientDER, "Steve", protocol)
		response := func(signature []byte) []byte {
			w := &p.Writer{}
			w.VarInt(1)
			w.VarInt(int32(len(clientDER)))
			w.Bytes(clientDER)
			w.Bytes(signature)
			return w.B
		}
		digest, keys, enable, err := finish(response(sign))
		if err != nil || len(digest) != 40 || !bytes.Equal(enable, []byte{6, 1}) {
			t.Fatal(digest, enable, err)
		}
		if !bytes.Equal(keys.EncryptKey, s.aToB) || !bytes.Equal(keys.DecryptKey, s.bToA) || len(keys.EncryptIV) != 16 ||
			bytes.Equal(keys.EncryptIV, keys.DecryptIV) {
			t.Fatal("keys")
		}
		sign[0] ^= 1
		if _, _, _, err := finish(response(sign)); err == nil {
			t.Fatal("accepted a bad signature")
		}
		if _, _, _, err := finish([]byte{1, 2, 3}); err == nil {
			t.Fatal("accepted garbage")
		}
		if !c.OptionsApplied([]byte{5}) || c.OptionsApplied([]byte{3}) {
			t.Fatal("options applied")
		}
		if _, err := c.Encode(p.StateLogin, &p.EncryptionRequest{}); err == nil {
			t.Fatal("RSA request on 26.4")
		}
	}
	if req, _, err := codec(t, 777).StartKeyExchange("a", true); req != nil || err != nil {
		t.Fatal(req, err)
	}
}

type backend struct{ joined chan mcnet.Profile }

func (backend) Status() mcnet.StatusInfo { return mcnet.StatusInfo{} }

func (backend) ReserveName(string) (func(), bool) { return func() {}, true }

func (b backend) Join(_ *mcnet.Session, who mcnet.Profile, _ func()) (mcnet.Receiver, error) {
	b.joined <- who
	return nil, mcnet.Kick("end of test")
}

type premium struct{ digest chan string }

func (premium) Begin(context.Context, string, netip.Addr) (bool, error) { return true, nil }

func (a premium) Verify(_ context.Context, name, digest string, _ netip.Addr) (mcnet.Profile, error) {
	a.digest <- digest
	return mcnet.Profile{Name: name}, nil
}

func login(t *testing.T, protocol int32, auth mcnet.Authenticator, digests chan string) {
	t.Helper()
	b := backend{make(chan mcnet.Profile, 1)}
	l, err := mcnet.Listen("127.0.0.1:0", mcnet.Config{Backend: b, Auth: auth,
		Options: func() mcnet.Options { return mcnet.Options{CompressionThreshold: 256} }})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close(time.Second)
	conn, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	var w io.Writer = conn
	r := bufio.NewReader(conn)
	send := func(threshold int, build func(w *p.Writer)) {
		t.Helper()
		var pw p.Writer
		build(&pw)
		if err := mcnet.WriteFrame(w, pw.B, threshold); err != nil {
			t.Fatal(err)
		}
	}
	read := func(threshold int) []byte {
		t.Helper()
		data, err := mcnet.ReadFrame(r, threshold, 1<<20)
		if err != nil {
			t.Fatal(protocol, err)
		}
		return data
	}
	send(-1, func(w *p.Writer) { w.VarInt(0); w.VarInt(protocol); w.String("x"); w.U16(1); w.VarInt(2) })
	send(-1, func(w *p.Writer) { w.VarInt(0); w.String("Steve"); w.UUID(p.UUID{}) })

	if digests != nil {
		q := &p.Reader{B: read(-1)}
		q.VarInt()
		salt := q.Bytes(8)
		q.String(20)
		serverDER := q.ByteArray(128)
		parsed, err := x509.ParsePKIXPublicKey(serverDER)
		if err != nil {
			t.Fatal(err)
		}
		own, _ := ecdh.X25519().GenerateKey(rand.Reader)
		clientDER, _ := x509.MarshalPKIXPublicKey(own.PublicKey())
		shared, _ := own.ECDH(parsed.(*ecdh.PublicKey))
		s := derive(shared, binary.BigEndian.Uint64(salt), "Steve", protocol)
		sign := s.integrityDigest(salt, serverDER, clientDER, "Steve", protocol)
		send(-1, func(w *p.Writer) { w.VarInt(1); w.VarInt(int32(len(clientDER))); w.Bytes(clientDER); w.Bytes(sign) })

		mac := hmac.New(sha256.New, s.auth)
		mac.Write(serverDER)
		mac.Write([]byte{'+'})
		mac.Write(clientDER)
		if got, want := <-digests, base32.HexEncoding.EncodeToString(mac.Sum(nil)[:25]); got != want {
			t.Fatal(got, want)
		}
		if enable := read(-1); len(enable) != 2 || enable[0] != 6 || enable[1] != 1 {
			t.Fatal(enable)
		}
		send(-1, func(w *p.Writer) { w.VarInt(5) })
		ivs := javaRandom(javaHash(sign))
		serverIV, clientIV := ivs.bytes(16), ivs.bytes(16)
		in, _ := aes.NewCipher(s.aToB)
		out, _ := aes.NewCipher(s.bToA)
		r = bufio.NewReader(cipher.StreamReader{S: mcnet.NewCFB8(in, serverIV, true), R: r})
		w = cipher.StreamWriter{S: mcnet.NewCFB8(out, clientIV, false), W: conn}
	}

	if got := read(-1); got[0] != 3 {
		t.Fatal("want set compression", got)
	}
	success := read(-1) // still uncompressed
	if success[0] != 2 || success[len(success)-1] != optionCompression {
		t.Fatal("bad login success", success)
	}
	send(-1, func(w *p.Writer) { w.VarInt(3) })

	c := codec(t, protocol)
	ids := c.Release().IDs[p.StateConfig]
	for {
		q := &p.Reader{B: read(256)}
		if q.VarInt() == ids.Clientbound["finish_configuration"] {
			break
		}
	}
	send(256, func(w *p.Writer) { w.VarInt(ids.Serverbound["finish_configuration"]) })
	select {
	case who := <-b.joined:
		if who.Online != (digests != nil) {
			t.Fatal(who)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("did not join")
	}
}

// Logs in through the real network layer. The client is ours, built from the
// same reading of the 26.4 jar: it does not replace a test with the real game.
func TestLoginThroughNetwork(t *testing.T) {
	for _, protocol := range []int32{778, 779} {
		login(t, protocol, nil, nil)
		digests := make(chan string, 1)
		login(t, protocol, premium{digests}, digests)
	}
}
