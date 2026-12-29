package items_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/protocol"
)

func TestSaveLoad(t *testing.T) {
	it := items.New("diamond_sword").Name(protocol.T("x")).Lore(protocol.T("y")).Enchant("sharpness", 3).Tag("k").Unbreakable().Stack()
	it.Extra = protocol.Compound{"Potion": "minecraft:strength", "n": int32(3)}
	b, err := json.Marshal(items.Save(it))
	if err != nil {
		t.Fatal(err)
	}
	var s items.Saved
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	got, ok := items.Load(s)
	if !ok || !reflect.DeepEqual(got, it) {
		t.Fatalf("got %#v\nwant %#v", got, it)
	}
	if _, ok := items.Lookup("no_such_item", 1); ok {
		t.Fatal("unknown item found")
	}
}
