package server

import (
	"reflect"
	"testing"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func TestShownEquipment(t *testing.T) {
	sword := protocol.Stack(mcdata.ItemID("diamond_sword"), 1)
	secret := sword
	secret.Enchants = []protocol.Enchant{{ID: "sharpness", Level: 5}}
	secret.Damage, secret.Tag, secret.Lore = 40, "kit", []protocol.Text{protocol.T("Sharpness V")}

	var inv Inventory
	inv.slots[SlotHotbar] = secret
	inv.slots[SlotHelmet] = secret
	inv.slots[SlotOffhand] = secret

	want := sword
	want.Glint = true
	e := inv.shownEquipment()
	for _, slot := range []int{protocol.EquipMainHand, protocol.EquipHead} {
		if !reflect.DeepEqual(e[slot], want) {
			t.Errorf("slot %d = %+v, want %+v", slot, e[slot], want)
		}
	}
	if !e[protocol.EquipOffHand].Empty() {
		t.Errorf("off hand sent: %+v", e[protocol.EquipOffHand])
	}
	if inv.slots[SlotHotbar].Damage != 40 || len(inv.slots[SlotHotbar].Enchants) != 1 {
		t.Error("the owner's item changed")
	}
}
