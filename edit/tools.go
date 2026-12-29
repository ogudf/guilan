package edit

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// The hotbar of a builder, by slot. toggleSlot shows and hides the others: while
// hidden they are the builder's own, to build by hand.
const (
	toolWand = iota
	toolBlocks
	toolShapes
	toolClipboard
	toolConfirm
	toolHistory
	toolFiles
	toolRules
	toggleSlot
)

var tools = [...]struct{ item, name, help string }{
	toolWand:      {"wooden_axe", "Varinha", "Esquerdo: posição 1. Direito: posição 2."},
	toolBlocks:    {"blaze_powder", "Blocos e máscara", "Direito: escolher."},
	toolShapes:    {"brick", "Operações e formas", "Direito: menu."},
	toolClipboard: {"paper", "Copiar e colar", "Direito: menu. Agachado num bloco: colar ali."},
	toolConfirm:   {"lime_dye", "Confirmar", "Direito: aplica a prévia. Agachado: cancela."},
	toolHistory:   {"clock", "Desfazer", "Direito: desfaz. Agachado: refaz."},
	toolFiles:     {"book", "Esquemas e mundos", "Direito: menu."},
	toolRules:     {"name_tag", "Regras de bloco", "Direito num bloco: criar. No ar: listar."},
	toggleSlot:    {"nether_star", "Mostrar/esconder ferramentas", "Direito: alterna."},
}

func named(item, name string, lore ...string) protocol.ItemStack {
	it := protocol.Stack(mcdata.ItemID(item), 1)
	title := protocol.C("yellow", name)
	it.Name = &title
	for _, l := range lore {
		it.Lore = append(it.Lore, gray(l))
	}
	return it
}

func giveTools(p *server.Player) {
	for i, t := range tools {
		p.Inventory().Set(server.SlotHotbar+i, named(t.item, t.name, t.help))
	}
	p.SyncInventory()
}

// keepHotbar remembers the builder's own hotbar. World goroutine of p.
func keepHotbar(p *server.Player, s *session) {
	for i := range s.own {
		s.own[i] = p.Inventory().Get(server.SlotHotbar + i)
	}
}

// toggle hides or shows the tools. World goroutine of p.
func (m *Manager) toggleTools(p *server.Player, s *session) {
	m.mu.Lock()
	hidden := !s.hidden
	s.hidden = hidden
	m.mu.Unlock()
	s.menu.Close(p)
	if hidden {
		for i, it := range s.own {
			p.Inventory().Set(server.SlotHotbar+i, it)
		}
		p.SyncInventory()
		p.ActionBar(gray("Ferramentas escondidas: construa à vontade."))
	} else {
		keepHotbar(p, s)
		giveTools(p)
		p.ActionBar(gray("Ferramentas à mostra."))
	}
	m.redraw(p, s)
}

// guard is a Packet hook: the creative inventory may not overwrite the toggle
// nor the tools.
func (m *Manager) guard(p *server.Player, pk protocol.Packet) bool {
	c, ok := pk.(*protocol.CreativeSlot)
	if !ok || !m.Building(p) {
		return true
	}
	i := int(c.Slot) - server.SlotHotbar
	if i < 0 || i > toggleSlot || i < toggleSlot && m.session(p).hidden {
		return true
	}
	p.SyncInventory()
	p.ActionBar(red("Esconda as ferramentas (slot 9) para pegar blocos."))
	return false
}

// tool is the tool, or the toggle, a builder holds.
func (m *Manager) tool(p *server.Player) (int, bool) {
	i := p.Inventory().Held()
	if i >= len(tools) || !m.builder(p) || p.Inventory().HeldItem().ID != mcdata.ItemID(tools[i].item) {
		return 0, false
	}
	return i, i == toggleSlot || !m.session(p).hidden
}

// command registers /build on|off, the only command of this package.
func (m *Manager) command() {
	m.srv.Commands.Register(server.Command{Name: "build", Help: "/build on|off - modo construção", Allow: m.allowed,
		Complete: func(*server.CommandContext) []string { return []string{"on", "off"} },
		Run: func(c *server.CommandContext) {
			p := c.Player
			if p == nil {
				c.Reply(red("Esse comando é usado dentro do jogo."))
				return
			}
			switch strings.ToLower(strings.Join(c.Args, " ")) {
			case "on":
				if !m.Editable(p.World()) {
					c.Reply(red("Não se edita este mundo (partidas, replays e login são protegidos)."))
				} else if m.enterBuild(p) {
					c.Reply(green("Modo construção ligado. As ferramentas estão na hotbar."))
				}
			case "off":
				if m.leaveBuild(p, true) {
					c.Reply(green("Modo construção desligado."))
				}
			default:
				c.Reply(red("Uso: /build on|off"))
			}
		}})
}

// useTool is a right click with a tool: block is nil in the air.
func (m *Manager) useTool(p *server.Player, tool int, block *protocol.PlayerPlace) {
	s := m.session(p)
	// A click on a block is followed by a click "in the air" for the same item.
	if time.Since(s.lastUse) < 120*time.Millisecond {
		return
	}
	s.lastUse = time.Now()
	sneaking := p.Meta().Flags&protocol.FlagSneaking != 0
	if block != nil {
		m.redrawSoon(p, s) // the correction of the click erases ghosts
	}
	switch tool {
	case toggleSlot:
		m.toggleTools(p, s)
	case toolWand:
		if block != nil {
			m.setPos(p, s, 1, block.Pos)
		}
	case toolBlocks:
		m.blockMenu(p, s)
	case toolShapes:
		m.shapeMenu(p, s)
	case toolClipboard:
		if sneaking && block != nil {
			m.previewPaste(p, s, block.Pos.Offset(block.Face), false)
		} else {
			m.clipMenu(p, s)
		}
	case toolConfirm:
		if sneaking {
			m.cancel(p, s)
		} else {
			m.confirm(p, s)
		}
	case toolHistory:
		m.clearPreview(p, s)
		m.step(p, !sneaking)
	case toolFiles:
		m.filesMenu(p, s)
	case toolRules:
		m.mu.Lock()
		pick := s.pick
		s.pick = nil
		m.mu.Unlock()
		switch {
		case block == nil && pick == nil:
			m.ruleList(p, s, 0)
		case block == nil:
			p.Message(red("Escolha cancelada."))
		case pick != nil:
			pick(p, block.Pos)
		default:
			m.ruleMenu(p, s, block.Pos)
		}
	}
}

// question is a free text asked in the chat after a button.
type question struct {
	until time.Time
	then  func(string)
}

// ask takes the next chat line of p as the answer; it is never published.
func (m *Manager) ask(p *server.Player, s *session, prompt string, then func(string)) {
	s.menu.Close(p)
	m.mu.Lock()
	s.ask = &question{time.Now().Add(time.Minute), then}
	m.mu.Unlock()
	p.Message(protocol.C("aqua", prompt+" Escreva no chat (só você vê) ou \"cancelar\"."))
}

// answer is a Packet hook: it swallows the chat line that answers a question.
func (m *Manager) answer(p *server.Player, pk protocol.Packet) bool {
	chat, ok := pk.(*protocol.ChatMessage)
	if !ok || strings.HasPrefix(chat.Message, "/") {
		return true
	}
	s := m.peek(p)
	if s == nil {
		return true
	}
	m.mu.Lock()
	q := s.ask
	s.ask = nil
	m.mu.Unlock()
	if q == nil || time.Now().After(q.until) || !m.builder(p) {
		return true
	}
	text := strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '§' || r < ' ' {
			return -1
		}
		return r
	}, chat.Message))
	switch {
	case strings.EqualFold(text, "cancelar") || text == "" || utf8.RuneCountInString(text) > 256:
		p.Message(red("Cancelado."))
	default:
		q.then(text)
	}
	return false
}
