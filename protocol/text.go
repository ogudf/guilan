package protocol

import (
	"encoding/json"
	"strings"
)

// Text is a chat component. Colors use vanilla names ("red", "dark_aqua", ...).
type Text struct {
	Text          string  `json:"text"`
	Color         string  `json:"color,omitempty"`
	Bold          bool    `json:"bold,omitempty"`
	Italic        bool    `json:"italic,omitempty"`
	Underlined    bool    `json:"underlined,omitempty"`
	Strikethrough bool    `json:"strikethrough,omitempty"`
	Obfuscated    bool    `json:"obfuscated,omitempty"`
	NoItalic      bool    `json:"-"` // force italic:false (item names and lore)
	Extra         []Text  `json:"extra,omitempty"`
	Click         *Action `json:"clickEvent,omitempty"`
	Hover         *Hover  `json:"hoverEvent,omitempty"`
	// Translate is a key of the client's language, in place of Text, filled
	// with With.
	Translate string `json:"translate,omitempty"`
	With      []Text `json:"with,omitempty"`
}

// Action is a click event: run_command, suggest_command, open_url.
type Action struct {
	Action string `json:"action"`
	Value  string `json:"value"`
}

// Hover is a hover event ("show_text").
type Hover struct {
	Action   string `json:"action"`
	Contents Text   `json:"contents"`
}

// MarshalJSON emits italic:false when NoItalic is set and no text beside
// translate.
func (t Text) MarshalJSON() ([]byte, error) {
	type plain Text
	out := struct {
		Text *string `json:"text,omitempty"` // hides the one of plain
		plain
		Italic *bool `json:"italic,omitempty"`
	}{plain: plain(t)}
	if t.Translate == "" || t.Text != "" {
		out.Text = &t.Text
	}
	if t.Italic || t.NoItalic {
		out.Italic = &t.Italic
	}
	return json.Marshal(out)
}

// JSON renders the component.
func (t Text) JSON() string {
	b, _ := json.Marshal(t)
	return string(b)
}

// Inert returns t without click and hover events and without sharing anything
// with it: what a client wrote must not act when shown to others.
func (t Text) Inert() Text {
	t.Click, t.Hover = nil, nil
	extra := t.Extra
	t.Extra = nil
	for _, e := range extra {
		t.Extra = append(t.Extra, e.Inert())
	}
	with := t.With
	t.With = nil
	for _, e := range with {
		t.With = append(t.With, e.Inert())
	}
	return t
}

// T is plain text.
func T(s string) Text { return Text{Text: s} }

// C is colored text.
func C(color, s string) Text { return Text{Text: s, Color: color} }

// Join concatenates components without inheriting style between them.
func Join(parts ...Text) Text { return Text{Extra: parts} }

var colorCodes = map[string]byte{
	"black": '0', "dark_blue": '1', "dark_green": '2', "dark_aqua": '3', "dark_red": '4',
	"dark_purple": '5', "gold": '6', "gray": '7', "dark_gray": '8', "blue": '9',
	"green": 'a', "aqua": 'b', "red": 'c', "light_purple": 'd', "yellow": 'e', "white": 'f',
}

// ColorCode returns the legacy code of a color name, 'f' if unknown.
func ColorCode(name string) byte {
	if c, ok := colorCodes[name]; ok {
		return c
	}
	return 'f'
}

// ParseMarkup parses "[color:text]" segments. Anything outside brackets is
// white; brackets with an unknown color are kept literally (and white).
func ParseMarkup(s string) Text {
	var parts []Text
	plain := func(v string) {
		if v == "" {
			return
		}
		if n := len(parts); n > 0 && parts[n-1].Color == "white" {
			parts[n-1].Text += v
			return
		}
		parts = append(parts, C("white", v))
	}
	for s != "" {
		open := strings.IndexByte(s, '[')
		if open < 0 {
			break
		}
		end := strings.IndexByte(s[open:], ']')
		if end < 0 {
			break
		}
		end += open
		color, body, ok := strings.Cut(s[open+1:end], ":")
		color = strings.ToLower(color)
		if _, known := colorCodes[color]; ok && known {
			plain(s[:open])
			parts = append(parts, C(color, body))
			s = s[end+1:]
			continue
		}
		plain(s[:open+1])
		s = s[open+1:]
	}
	plain(s)
	return Join(parts...)
}

// Legacy renders with § codes (LAN broadcast, scoreboard entries).
func (t Text) Legacy() string {
	var b strings.Builder
	t.legacy(&b, "")
	return b.String()
}

func (t Text) legacy(b *strings.Builder, inherited string) {
	color := t.Color
	if color == "" {
		color = inherited
	}
	if t.Text != "" {
		if color != "" {
			b.WriteString("§")
			b.WriteString(string(ColorCode(color)))
		} else {
			b.WriteString("§r")
		}
		for _, f := range []struct {
			on   bool
			code string
		}{{t.Obfuscated, "§k"}, {t.Bold, "§l"}, {t.Strikethrough, "§m"}, {t.Underlined, "§n"}, {t.Italic, "§o"}} {
			if f.on {
				b.WriteString(f.code)
			}
		}
		b.WriteString(t.Text)
	}
	for _, e := range t.Extra {
		e.legacy(b, color)
	}
}

// Plain returns the text without formatting.
func (t Text) Plain() string {
	s := t.Text
	for _, e := range t.Extra {
		s += e.Plain()
	}
	return s
}

// WithHover returns t showing hover when the mouse is over it in chat. Codecs
// translate Hover/Click to their version's format (hover_event on 1.21.5+).
func (t Text) WithHover(hover Text) Text {
	t.Hover = &Hover{Action: "show_text", Contents: hover}
	return t
}

// WithClick returns t with a click action.
func (t Text) WithClick(action, value string) Text {
	t.Click = &Action{Action: action, Value: value}
	return t
}
