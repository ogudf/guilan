package menu

import (
	"testing"

	"github.com/ogudf/guilan/protocol"
)

func TestPaged(t *testing.T) {
	count, pressed := 20, -1
	list := func() (out []Button) {
		for i := range count {
			out = append(out, Button{OnClick: func(Click) { pressed = i }})
		}
		return out
	}
	back := Menu{Rows: 3, Build: func() map[int]Button { return nil }}
	m := Paged(protocol.T("p"), 1, list, func() Menu { return back })
	if m.Rows != 2 {
		t.Fatal("rows", m.Rows)
	}
	first := m.Build() // 9 per page
	if len(first) != 11 || first[9].OnClick != nil || first[17].OnClick == nil || first[13].OnClick == nil {
		t.Fatal("first page", len(first))
	}
	first[17].OnClick(Click{})
	first[17].OnClick(Click{})
	last := m.Build()
	if len(last) != 4 || last[9].OnClick == nil {
		t.Fatal("last page", len(last))
	}
	last[0].OnClick(Click{})
	if pressed != 18 {
		t.Error("pressed", pressed)
	}
	last[9].OnClick(Click{})
	if len(m.Build()) != 12 {
		t.Error("middle page")
	}
	count = 0 // the list shrank under the page
	if len(m.Build()) != 1 {
		t.Error("empty")
	}
	v, menus := &viewer{}, NewMenus()
	m.Build()[13].OnClick(Click{Viewer: v, Menus: menus})
	if got, _ := menus.Shown(v.ID()); got.Rows != 3 {
		t.Error("back", got.Rows)
	}
}
