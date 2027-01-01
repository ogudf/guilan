package a15_test

import (
	"compress/gzip"
	"encoding/json"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
	_ "github.com/ogudf/guilan/protocol/april/a15"
	"github.com/ogudf/guilan/protocol/v110"
	"github.com/ogudf/guilan/protocol/v110/v110test"
)

const number = 48

func codec() *v110.Codec {
	c, _ := p.NewCodec(number)
	return c.(*v110.Codec)
}

func TestVersion(t *testing.T) {
	if c := codec(); c.Protocol() != 47 || c.VersionName() != "15w14a" {
		t.Fatal(c.Protocol(), c.VersionName())
	}
}

// Every clientbound packet is laid out as the schema of 1.8, whose packets the
// snapshot kept.
func TestSchema(t *testing.T) {
	v110test.Older(t, map[int32]string{number: "1.8"}, []p.Packet{&p.SetCooldown{}, &p.BossBar{}})
}

func TestServerbound(t *testing.T) {
	s := v110test.LoadServerbound(t, "testdata/1.8.json")
	c := codec()
	for name, id := range c.Release().IDs[p.StatePlay].Serverbound {
		read := c.Dialect().Decoder(p.StatePlay, name)
		if read == nil {
			continue
		}
		rng := rand.New(rand.NewPCG(1, uint64(id)))
		for range 200 {
			body, ok := s.Random(t, name, rng)
			if !ok {
				t.Fatal(name, "is not in the schema")
			}
			r := &p.Reader{B: body}
			if read(c, r); r.Err != nil || len(r.B) != 0 {
				t.Fatalf("%s: %x: %v, %d bytes left", name, body, r.Err, len(r.B))
			}
		}
	}
}

// jar are the numbers and names the snapshot's server.jar registers.
func jar(t *testing.T) (reg struct{ Blocks, Items, Entities map[string]string }) {
	f, err := os.Open("testdata/jar.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err == nil {
		err = json.NewDecoder(z).Decode(&reg)
	}
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

// Everything sent exists in the snapshot.
func TestContent(t *testing.T) {
	reg, c := jar(t), codec()
	for s := range mcdata.States() {
		id := int(c.State(uint16(s))) >> 4
		if id != 0 && reg.Blocks[strconv.Itoa(id)] == "" {
			t.Fatalf("%s: block %d", mcdata.BlockName(uint16(s)), id)
		}
	}
	for i := int32(1); mcdata.ItemName(i) != ""; i++ {
		id, _ := c.Item(i)
		key := strconv.Itoa(int(id))
		if id != 0 && (id == 432 || reg.Items[key] == "" && reg.Blocks[key] == "") {
			t.Fatalf("%s: item %d", mcdata.ItemName(i), id)
		}
	}
	for i := int32(0); mcdata.EntityName(i) != ""; i++ {
		if id, ok := c.EntityType(i); ok && reg.Entities[strconv.Itoa(int(id))] == "" {
			t.Fatalf("%s: entity %d", mcdata.EntityName(i), id)
		}
	}
}

// The carrot on a stick, which the snapshot lost, is a named fishing rod that
// comes back as itself; the obsidian boat is nothing.
func TestItems(t *testing.T) {
	c := codec()
	stick := p.Stack(mcdata.ItemID("carrot_on_a_stick"), 1)
	stick.Damage = 7
	w := &p.Writer{}
	c.Dialect().WriteSlot(c, w, stick)
	if id := int(w.B[0])<<8 | int(w.B[1]); id != 346 {
		t.Fatal("sent as", id)
	}
	r := &p.Reader{B: w.B}
	if got := c.Dialect().ReadSlot(c, r); got.ID != stick.ID || got.Damage != 7 || got.Name != nil || len(r.B) != 0 {
		t.Fatalf("%+v", got)
	}
	r = &p.Reader{B: []byte{1, 176, 1, 0, 0, 0}} // item 432
	if got := c.Dialect().ReadSlot(c, r); !got.Empty() || r.Err != nil || len(r.B) != 0 {
		t.Fatalf("%+v %v", got, r.Err)
	}
}
