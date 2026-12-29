package menu

import (
	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
)

func arrow(name string) protocol.ItemStack {
	it := protocol.Stack(mcdata.ItemID("arrow"), 1)
	t := protocol.C("yellow", name)
	t.NoItalic = true
	it.Name = &t
	return it
}

// Paged lists buttons over as many pages as needed, with a row to turn them
// and, if back is set, to return to the previous menu. list runs on every
// redraw.
func Paged(title protocol.Text, rows int, list func() []Button, back func() Menu) Menu {
	rows = min(max(rows, 2), 6)
	per, page := (rows-1)*9, 0
	return Menu{Title: title, Rows: rows, Build: func() map[int]Button {
		all := list()
		page = max(0, min(page, (len(all)-1)/per))
		out := map[int]Button{}
		for i, b := range all[page*per : min(len(all), (page+1)*per)] {
			out[i] = b
		}
		if page > 0 {
			out[per] = Button{Item: arrow("Página anterior"), OnClick: func(Click) { page-- }}
		}
		if (page+1)*per < len(all) {
			out[per+8] = Button{Item: arrow("Próxima página"), OnClick: func(Click) { page++ }}
		}
		if back != nil {
			out[per+4] = Button{Item: arrow("Voltar"), OnClick: func(c Click) { c.Menus.Open(c.Viewer, back()) }}
		}
		return out
	}}
}
