package mcdata

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Spec is the version independent name of a block state,
// "oak_stairs[facing=east,half=top,...]", with every property in the order the
// block declares them. It is what files should store instead of state IDs.
func Spec(state uint16) string {
	b := find(state)
	if len(b.Props) == 0 {
		return b.Name
	}
	idx := int(state) - b.Min
	v := make([]string, len(b.Props))
	for i := len(b.Props) - 1; i >= 0; i-- {
		p := b.Props[i]
		v[i] = p.Name + "=" + p.Values[idx%len(p.Values)]
		idx /= len(p.Values)
	}
	return b.Name + "[" + strings.Join(v, ",") + "]"
}

// ParseSpec is the inverse of Spec, for external input. Omitted properties take
// the value of the default state; "minecraft:" is accepted.
func ParseSpec(spec string) (uint16, error) {
	name, list, has := strings.Cut(spec, "[")
	state, ok := LookupState(name)
	if !ok {
		return 0, fmt.Errorf("bloco desconhecido %q", name)
	}
	if !has {
		return state, nil
	}
	list, ok = strings.CutSuffix(list, "]")
	if !ok {
		return 0, errors.New(`falta "]" nas propriedades`)
	}
	props := find(state).Props
	seen := make([]bool, len(props))
	for _, kv := range strings.Split(list, ",") {
		k, v, _ := strings.Cut(kv, "=")
		i := slices.IndexFunc(props, func(p property) bool { return p.Name == k })
		switch {
		case i < 0:
			return 0, fmt.Errorf("bloco %q não tem a propriedade %q", trim(name), k)
		case seen[i]:
			return 0, fmt.Errorf("propriedade %q repetida", k)
		case !slices.Contains(props[i].Values, v):
			return 0, fmt.Errorf("valor %q inválido para a propriedade %q", v, k)
		}
		seen[i] = true
		state = With(state, k, v)
	}
	return state, nil
}
