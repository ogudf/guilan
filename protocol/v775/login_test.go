package v775

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/x509"
	"encoding/binary"
	"encoding/hex"
	"reflect"
	"testing"

	"github.com/ogudf/guilan/mcdata"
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

func TestLoginOptions(t *testing.T) {
	for _, threshold := range []bool{false, true} {
		old, c := codec(t, 777), codec(t, 778)
		if threshold {
			c.Encode(p.StateLogin, &p.SetCompression{Threshold: 256})
		}
		a, _ := old.Encode(p.StateLogin, &p.LoginSuccess{Name: "a"})
		b, _ := c.Encode(p.StateLogin, &p.LoginSuccess{Name: "a"})
		want := byte(0)
		if threshold {
			want = 2
		}
		if len(b[0]) != len(a[0])+1 || b[0][len(b[0])-1] != want {
			t.Fatal(b[0])
		}
		if old.CompressionAfterLoginAck() || !c.CompressionAfterLoginAck() {
			t.Fatal("compression rule")
		}
	}
}

func TestKits264(t *testing.T) {
	for _, protocol := range []int32{778, 779} {
		c := codec(t, protocol)
		for _, n := range [][2]string{{"item", "ice_ball"}, {"item", "icicle"}, {"item", "tipped_arrow"},
			{"entity_type", "ice_ball"}, {"mob_effect", "freezing"}, {"potion", "freezing"},
			{"sound_event", "entity.ice_ball.throw"}, {"sound_event", "entity.ice_ball.break"},
			{"sound_event", "block.icicle.land"}} {
			number(t, protocol, n[0], n[1])
		}
		for _, pk := range []p.Packet{
			&p.SetSlot{Item: p.Stack(mcdata.ItemID("ice_ball"), 16)},
			&p.SetSlot{Item: p.Stack(mcdata.ItemID("icicle"), 1)},
			&p.SpawnEntity{EntityID: 2, Type: mcdata.EntityIceBall},
			&p.EntityEffect{EntityID: 1, Effect: mcdata.EffectFreezing, Ticks: 20},
		} {
			if out, err := c.Encode(p.StatePlay, pk); err != nil || len(out) == 0 {
				t.Error(protocol, pk, err)
			}
		}
		out, _ := c.Encode(p.StatePlay, &p.BlockChange{State: mcdata.StateIcicle})
		r := &p.Reader{B: out[0]}
		r.VarInt()
		r.Position()
		if got := r.VarInt(); got == 0 || got != int32(load()[protocol].Icicle) {
			t.Error(protocol, "icicle state", got)
		}
		// Knockback travels in its own packet.
		c.Encode(p.StatePlay, &p.JoinGame{EntityID: 9})
		out, err := c.Encode(p.StatePlay, &p.Explosion{Radius: 2, PlayerMotion: p.Vec3{Y: 1}})
		if err != nil || len(out) != 2 {
			t.Fatal(protocol, len(out), err)
		}
		r = &p.Reader{B: out[1]}
		if id, who := r.VarInt(), r.VarInt(); id != c.Release().IDs[p.StatePlay].Clientbound["add_entity_motion"] || who != 9 {
			t.Fatal(id, who)
		}
		if v := readVec3(r); v.Y < 0.99 || v.Y > 1.01 || r.Err != nil || len(r.B) != 0 {
			t.Fatal(v, r.Err)
		}
	}
}

func TestFreezingArrow(t *testing.T) {
	for _, protocol := range []int32{778, 779} {
		c := codec(t, protocol)
		arrow := p.Stack(mcdata.ItemID("tipped_arrow"), 16)
		arrow.Extra = p.Compound{"Potion": "minecraft:freezing"}
		out, err := c.Encode(p.StatePlay, &p.SetSlot{Item: arrow})
		if err != nil || len(out) != 1 {
			t.Fatal(err)
		}
		component := load()[protocol].T.Components["potion_contents"]
		potion := number(t, protocol, "potion", "freezing")
		want := p.AppendVarInt(nil, component)
		want = append(want, 1)
		want = p.AppendVarInt(want, potion)
		if !bytes.Contains(out[0], want) {
			t.Fatalf("%d: no freezing potion in %x", protocol, out[0])
		}
	}
}

// The kit editor gets semantic items back from creative slots.
func TestCreativeSlot(t *testing.T) {
	for protocol := int32(775); protocol <= 779; protocol++ {
		c := codec(t, protocol)
		names := []string{"mace", "tipped_arrow"}
		if protocol >= 778 {
			names = append(names, "ice_ball", "icicle")
		}
		for _, name := range names {
			want := p.ItemStack{ID: mcdata.ItemID(name), Count: 1, Damage: 3}
			item := number(t, protocol, "item", name)
			damage := load()[protocol].T.Components["damage"]
			var w p.Writer
			w.VarInt(packet(c, "set_creative_slot"))
			w.I16(36)
			w.VarInt(1) // count
			w.VarInt(item)
			n := int32(1)
			if name == "tipped_arrow" && protocol >= 778 {
				n = 2
			}
			w.VarInt(n)
			w.VarInt(0) // removed
			w.VarInt(damage)
			w.VarInt(1) // component length
			w.VarInt(3)
			if n == 2 {
				contents := load()[protocol].T.Components["potion_contents"]
				potion := number(t, protocol, "potion", "freezing")
				var body p.Writer
				body.Bool(true)
				body.VarInt(potion)
				body.Bool(false)
				body.VarInt(0)
				body.Bool(false)
				w.VarInt(contents)
				w.VarInt(int32(len(body.B)))
				w.Bytes(body.B)
				want.Extra = p.Compound{"Potion": "minecraft:freezing"}
			}
			got, err := c.Decode(p.StatePlay, w.B)
			if err != nil {
				t.Fatal(protocol, name, err)
			}
			if s, ok := got.(*p.CreativeSlot); !ok || s.Slot != 36 || !reflect.DeepEqual(s.Item, want) {
				t.Fatalf("%d %s: %+v", protocol, name, got)
			}
		}
	}
}
