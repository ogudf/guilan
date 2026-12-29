// Package sidebar draws the scoreboard at the side of the screen. Layers let a
// mode (a duel, a match) cover what was there and give it back afterwards.
package sidebar

import (
	"reflect"
	"slices"
	"strconv"
	"sync"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

const (
	objective = "guilan_side"
	maxLines  = 15
)

type key struct{}

type layer struct {
	name  string
	title protocol.Text
	lines []protocol.Text
}

type state struct {
	mu     sync.Mutex
	layers []*layer // the last one is shown
	open   bool
	title  protocol.Text
	lines  []protocol.Text // on the client
}

func of(p *server.Player) *state {
	s, _ := p.Value(key{}).(*state)
	if s == nil {
		s = &state{}
		p.SetValue(key{}, s)
	}
	return s
}

// Show sets the title and lines (at most 15) of a layer, sending only what
// changed. A new layer goes on top. Call it on the goroutine of the player's
// world.
func Show(p *server.Player, name string, title protocol.Text, lines []protocol.Text) {
	s := of(p)
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.layers, func(l *layer) bool { return l.name == name })
	if i < 0 {
		s.layers = append(s.layers, &layer{name: name})
		i = len(s.layers) - 1
	}
	s.layers[i].title = title
	s.layers[i].lines = slices.Clone(lines[:min(len(lines), maxLines)])
	s.draw(p)
}

// Hide drops a layer, showing the one below.
func Hide(p *server.Player, name string) {
	s := of(p)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.layers = slices.DeleteFunc(s.layers, func(l *layer) bool { return l.name == name })
	s.draw(p)
}

// Lines are what the player sees now.
func Lines(p *server.Player) []protocol.Text {
	s := of(p)
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.lines)
}

// Each line is a team prefix on a fixed invisible entry, so changing text does
// not flicker and equal lines do not collide.
func entry(i int) string { return "§" + string("0123456789abcde"[i]) + "§r" }
func team(i int) string  { return "gside" + strconv.Itoa(i) }

func (s *state) draw(p *server.Player) {
	if len(s.layers) == 0 {
		if s.open {
			s.trim(p, 0)
			p.Send(&protocol.ScoreboardObjective{Name: objective, Mode: 1})
			s.open, s.lines = false, nil
		}
		return
	}
	top := s.layers[len(s.layers)-1]
	if !s.open {
		p.Send(&protocol.ScoreboardObjective{Name: objective, Mode: 0, Title: top.title, HideNumbers: true})
		p.Send(&protocol.DisplayObjective{Position: 1, Name: objective})
		s.open = true
	} else if !reflect.DeepEqual(s.title, top.title) {
		p.Send(&protocol.ScoreboardObjective{Name: objective, Mode: 2, Title: top.title, HideNumbers: true})
	}
	s.title = top.title
	for i, l := range top.lines {
		switch {
		case i >= len(s.lines):
			p.Send(&protocol.Teams{Name: team(i), Mode: 0, DisplayName: protocol.T(team(i)), Prefix: l, Members: []string{entry(i)}})
			// The score fixes the order: line 0 on top.
			p.Send(&protocol.UpdateScore{Entry: entry(i), Objective: objective, Value: int32(maxLines - i)})
		case !reflect.DeepEqual(l, s.lines[i]):
			p.Send(&protocol.Teams{Name: team(i), Mode: 2, DisplayName: protocol.T(team(i)), Prefix: l})
		}
	}
	s.trim(p, len(top.lines))
	s.lines = top.lines
}

// trim removes the lines from n on.
func (s *state) trim(p *server.Player, n int) {
	for i := n; i < len(s.lines); i++ {
		p.Send(&protocol.UpdateScore{Entry: entry(i), Objective: objective, Remove: true})
		p.Send(&protocol.Teams{Name: team(i), Mode: 1})
	}
}
