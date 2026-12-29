// Package ranking orders scores and shows them on floating boards.
package ranking

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/server"
)

// Entry is one player's score.
type Entry struct {
	Name  string
	Score int64
}

// Top returns the best n entries with a score above zero, ties by name.
func Top(entries []Entry, n int) []Entry {
	out := slices.DeleteFunc(slices.Clone(entries), func(e Entry) bool { return e.Score <= 0 })
	slices.SortFunc(out, func(a, b Entry) int { return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.Name, b.Name)) })
	return out[:min(n, len(out))]
}

// Lines writes a ranking: the title and rows numbered lines, "-" for the
// missing ones. score nil writes the number.
func Lines(title protocol.Text, entries []Entry, rows int, score func(int64) string) []protocol.Text {
	if score == nil {
		score = func(v int64) string { return strconv.FormatInt(v, 10) }
	}
	top := Top(entries, rows)
	out := []protocol.Text{title}
	for i := range rows {
		line := strconv.Itoa(i+1) + ". -"
		if i < len(top) {
			line = strconv.Itoa(i+1) + ". " + top[i].Name + " · " + score(top[i].Score)
		}
		out = append(out, protocol.C("yellow", line))
	}
	return out
}

// Board is floating text of several lines, one entity each, so that every
// client version shows it. Its methods run on the world goroutine.
type Board struct {
	w     *server.World
	at    protocol.Vec3 // of the first line
	lines []*server.Entity
}

// NewBoard shows lines below at.
func NewBoard(w *server.World, at protocol.Vec3, lines ...protocol.Text) *Board {
	b := &Board{w: w, at: at}
	b.Set(lines...)
	return b
}

// Set changes the lines; no lines removes the board.
func (b *Board) Set(lines ...protocol.Text) {
	for i, l := range lines {
		if i < len(b.lines) {
			b.lines[i].SetText(l)
			continue
		}
		at := b.at
		at.Y -= 0.3 * float64(i)
		b.lines = append(b.lines, b.w.Spawn(server.NewHologram(at, l)))
	}
	for _, e := range b.lines[len(lines):] {
		e.Remove()
	}
	b.lines = b.lines[:len(lines)]
}
