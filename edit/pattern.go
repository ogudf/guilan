package edit

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ogudf/guilan/mcdata"
)

// alias of the block names typed by moderators.
var alias = map[string]string{"ar": "air", "nada": "air", "pedra": "stone", "agua": "water", "lava": "lava", "vidro": "glass", "grama": "grass_block", "terra": "dirt"}

func parseBlock(s, hand string) (uint16, error) {
	s = strings.ToLower(strings.TrimPrefix(s, "minecraft:"))
	if s == "mao" || s == "mão" {
		if hand == "" {
			return 0, errors.New("segure um bloco na mão")
		}
		s = hand
	}
	if a := alias[s]; a != "" {
		s = a
	}
	state, err := mcdata.ParseSpec(s)
	if err == nil && int(state) >= mcdata.States() {
		err = fmt.Errorf("o bloco %s não pode ser colocado", s)
	}
	return state, err
}

// splitList cuts at the commas outside [ ].
func splitList(s string) (out []string) {
	depth, last := 0, 0
	for i, r := range s {
		switch r {
		case '[':
			depth++
		case ']':
			depth--
		case ',':
			if depth == 0 {
				out, last = append(out, s[last:i]), i+1
			}
		}
	}
	return append(out, s[last:])
}

// pattern chooses the block to write, by weight.
type pattern struct {
	states []uint16
	sum    []float64
}

// parsePattern reads "stone" or "50%stone,50%cobblestone".
func parsePattern(s, hand string) (pattern, error) {
	var p pattern
	total := 0.0
	parts := splitList(s)
	if len(parts) > 32 {
		return p, errors.New("padrão com blocos demais")
	}
	for _, part := range parts {
		weight := 1.0
		if w, rest, ok := strings.Cut(part, "%"); ok {
			v, err := strconv.ParseFloat(w, 64)
			if err != nil || !(v > 0 && v <= 1e6) {
				return p, fmt.Errorf("porcentagem inválida %q", w)
			}
			weight, part = v, rest
		}
		state, err := parseBlock(part, hand)
		if err != nil {
			return p, err
		}
		total += weight
		p.states, p.sum = append(p.states, state), append(p.sum, total)
	}
	return p, nil
}

// pick is stable for a position and seed: what the preview shows is what gets
// written.
func (p pattern) pick(at pos, seed uint64) uint16 {
	if len(p.states) == 1 {
		return p.states[0]
	}
	h := seed ^ (uint64(uint32(at.X))<<32 | uint64(uint32(at.Z))) ^ uint64(uint32(at.Y))*0x9e3779b97f4a7c15
	h = (h ^ h>>30) * 0xbf58476d1ce4e5b9 // splitmix64
	h = (h ^ h>>27) * 0x94d049bb133111eb
	h ^= h >> 31
	r := float64(h>>11) / (1 << 53) * p.sum[len(p.sum)-1]
	i, _ := slices.BinarySearch(p.sum, r)
	return p.states[min(i, len(p.states)-1)]
}

// mask restricts which current blocks an edit may touch. The zero value
// accepts everything.
type mask struct {
	names  map[string]bool // any state of the block
	states map[uint16]bool // exact states
	not    bool
	text   string
}

// parseMask reads "stone,dirt", "!air" or "#existente" (anything but air).
func parseMask(s, hand string) (mask, error) {
	m := mask{names: map[string]bool{}, states: map[uint16]bool{}, text: s}
	if s == "#existente" {
		s = "!air"
	}
	s, m.not = strings.CutPrefix(s, "!")
	parts := splitList(s)
	if len(parts) > 64 {
		return m, errors.New("máscara com blocos demais")
	}
	for _, part := range parts {
		state, err := parseBlock(part, hand)
		if err != nil {
			return m, err
		}
		if strings.Contains(part, "[") {
			m.states[state] = true
		} else {
			m.names[mcdata.BlockName(state)] = true
		}
	}
	return m, nil
}

func (m mask) match(state uint16) bool {
	if m.names == nil {
		return true
	}
	return (m.states[state] || m.names[mcdata.BlockName(state)]) != m.not
}
