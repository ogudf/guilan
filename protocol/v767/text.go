package v767

import (
	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v763"
)

// TextNBT is the component of 1.21.5, which renamed the events and flattened
// their arguments.
func TextNBT(t p.Text) p.Compound {
	c := v763.TextNBT(t)
	renameEvents(c)
	return c
}

func renameEvents(c p.Compound) {
	if h, ok := c["hoverEvent"].(p.Compound); ok {
		delete(c, "hoverEvent")
		if contents, ok := h["contents"].(p.Compound); ok {
			renameEvents(contents)
			c["hover_event"] = p.Compound{"action": h["action"], "value": contents}
		}
	}
	if a, ok := c["clickEvent"].(p.Compound); ok {
		delete(c, "clickEvent")
		key := "value"
		switch a["action"] {
		case "open_url":
			key = "url"
		case "run_command", "suggest_command":
			key = "command"
		}
		c["click_event"] = p.Compound{"action": a["action"], key: a["value"]}
	}
	for _, key := range []string{"extra", "with"} {
		list, _ := c[key].([]any)
		for _, x := range list {
			if e, ok := x.(p.Compound); ok {
				renameEvents(e)
			}
		}
	}
}
