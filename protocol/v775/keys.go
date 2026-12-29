package v775

// The 26.4 (778) login. The network layer drives it through v110.KeyExchange:
//
//	offline: SetCompression, LoginSuccess, read Login Acknowledged, and only
//	         then turn compression on.
//	online:  the request instead of EncryptionRequest; finish(Key frame);
//	         hasJoined(digest); send enable; read a frame for which
//	         OptionsApplied is true; turn AES/CFB8 on with the returned keys
//	         and IVs; then continue as offline.

import (
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"strconv"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

const (
	optionEncryption  = 1
	optionCompression = 2

	loginKey            = 1 // both directions
	loginOptionsApplied = 5 // serverbound
	loginApplyOptions   = 6 // clientbound

	serverName = "server" // the server's name in the key derivation
)

// kdfSalt is the constant part of the HKDF salt (SessionKeyExchange.SALT).
var kdfSalt = func() (b []byte) {
	for _, v := range []uint64{3195254534265565831, 8302438179253405948, 6794457759077931664} {
		b = binary.BigEndian.AppendUint64(b, v)
	}
	return b
}()

// exchange implements v110.KeyExchange.
type exchange struct{}

// Start begins the X25519 exchange with a client that claims name.
func (exchange) Start(protocol int32, name string, authenticate bool) (request []byte, finish v110.KeyFinish, err error) {
	own, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	der, err := x509.MarshalPKIXPublicKey(own.PublicKey())
	if err != nil {
		return nil, nil, err
	}
	var salt [8]byte
	rand.Read(salt[:])

	w := &p.Writer{}
	w.VarInt(loginKey)
	w.Bytes(salt[:])
	w.String(serverName)
	w.VarInt(int32(len(der)))
	w.Bytes(der)
	w.Bool(authenticate) // with Mojang

	finish = func(response []byte) (string, v110.SessionKeys, []byte, error) {
		var none v110.SessionKeys
		r := &p.Reader{B: response}
		id := r.VarInt()
		clientDER := r.ByteArray(128)
		signature := r.Bytes(32)
		if r.Err != nil || id != loginKey || len(r.B) != 0 {
			return "", none, nil, errors.New("v775: bad key packet")
		}
		parsed, err := x509.ParsePKIXPublicKey(clientDER)
		if err != nil {
			return "", none, nil, err
		}
		client, ok := parsed.(*ecdh.PublicKey)
		if !ok || client.Curve() != ecdh.X25519() {
			return "", none, nil, errors.New("v775: key is not X25519")
		}
		shared, err := own.ECDH(client)
		if err != nil {
			return "", none, nil, err
		}
		s := derive(shared, binary.BigEndian.Uint64(salt[:]), name, protocol)
		want := s.integrityDigest(salt[:], der, clientDER, name, protocol)
		if !hmac.Equal(signature, want) {
			return "", none, nil, errors.New("v775: key signature mismatch")
		}
		ivs := javaRandom(javaHash(want))
		keys := v110.SessionKeys{DecryptKey: s.bToA, EncryptKey: s.aToB}
		keys.EncryptIV = ivs.bytes(16) // server to client is drawn first
		keys.DecryptIV = ivs.bytes(16)

		a := &p.Writer{}
		a.VarInt(loginApplyOptions)
		a.Byte(optionEncryption)

		mac := hmac.New(sha256.New, s.auth)
		mac.Write(der)
		mac.Write([]byte{'+'})
		mac.Write(clientDER)
		digest := base32.HexEncoding.EncodeToString(mac.Sum(nil)[:25])
		return digest, keys, a.B, nil
	}
	return w.B, finish, nil
}

// OptionsApplied reports whether a login frame is the client's confirmation of
// Apply Options.
func (exchange) OptionsApplied(frame []byte) bool {
	return len(frame) == 1 && frame[0] == loginOptionsApplied
}

// secrets are the four derived keys; side A is the server.
type secrets struct{ aToB, bToA, auth, verify []byte }

func derive(shared []byte, salt uint64, client string, protocol int32) secrets {
	full := append(binary.BigEndian.AppendUint64(nil, salt), kdfSalt...)
	names := "a=" + serverName + ";b=" + client
	connection := names + ";protocol=" + itoa(protocol)
	key := func(info string, n int) []byte {
		k, err := hkdf.Key(sha256.New, shared, full, info, n)
		if err != nil {
			panic(err) // only for absurd lengths
		}
		return k
	}
	return secrets{
		aToB:   key("a_to_b;"+connection, 16),
		bToA:   key("b_to_a;"+connection, 16),
		auth:   key("authenticate;"+names, 32),
		verify: key("verify;"+names, 32),
	}
}

func itoa(v int32) string { return strconv.Itoa(int(v)) }

// integrityDigest is what the client signs its Key packet with.
func (s secrets) integrityDigest(salt, serverDER, clientDER []byte, client string, protocol int32) []byte {
	mac := hmac.New(sha256.New, s.verify)
	mac.Write(binary.BigEndian.AppendUint32(nil, uint32(protocol)))
	mac.Write([]byte{'+'})
	mac.Write(salt)
	mac.Write([]byte{'+', 1}) // 1: authentication requested
	for _, peer := range []struct {
		name string
		key  []byte
	}{{serverName, serverDER}, {client, clientDER}} {
		mac.Write([]byte("+" + peer.name + "+"))
		mac.Write(peer.key)
	}
	return mac.Sum(nil)
}

// javaHash is java.util.Arrays.hashCode(byte[]).
func javaHash(b []byte) int32 {
	h := int32(1)
	for _, v := range b {
		h = 31*h + int32(int8(v))
	}
	return h
}

// random is java.util.Random, which the game derives the IVs with.
type random struct{ seed uint64 }

func javaRandom(seed int32) *random {
	return &random{(uint64(int64(seed)) ^ 0x5DEECE66D) & (1<<48 - 1)}
}

// bytes is Random.nextBytes.
func (r *random) bytes(n int) []byte {
	out := make([]byte, 0, n)
	for len(out) < n {
		r.seed = (r.seed*0x5DEECE66D + 0xB) & (1<<48 - 1)
		v := int32(r.seed >> 16)
		for range min(n-len(out), 4) {
			out = append(out, byte(v))
			v >>= 8
		}
	}
	return out
}
