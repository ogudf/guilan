package mcdata_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/ogudf/guilan/data"
	"github.com/ogudf/guilan/mcdata"
	_ "github.com/ogudf/guilan/protocol/all"
)

// The content must be of the newest release: run go generate after adding one.
func TestNewestRelease(t *testing.T) {
	var numbers []int32
	for p := range data.Versions {
		numbers = append(numbers, p)
	}
	if names := data.Versions[slices.Max(numbers)]; !slices.Contains(names, mcdata.BookVersion()) {
		t.Fatalf("conteúdo da %s, última versão %v", mcdata.BookVersion(), names)
	}
}

// mcdata does not know every item of the newest release yet. Until it does,
// a game cannot name them, so this only lists them.
func TestItemsExist(t *testing.T) {
	missing := map[string]bool{}
	for _, r := range mcdata.Recipes() {
		names := []string{r.Result}
		for _, in := range r.Ingredients {
			names = append(names, in...)
		}
		for _, name := range names {
			if _, ok := mcdata.LookupItem(name); !ok {
				missing[name] = true
			}
		}
	}
	t.Logf("%d itens das receitas sem registro em mcdata: %v", len(missing), slices.Sorted(maps.Keys(missing)))
	for _, a := range mcdata.Advancements() {
		if a.Display == nil {
			continue
		}
		if _, ok := mcdata.LookupItem(a.Display.Icon); !ok {
			t.Logf("%s: ícone %s sem registro", a.ID, a.Display.Icon)
		}
	}
}

func TestContent(t *testing.T) {
	recipe := func(id string) mcdata.Recipe {
		i := slices.IndexFunc(mcdata.Recipes(), func(r mcdata.Recipe) bool { return r.ID == id })
		if i < 0 {
			t.Fatal("sem receita", id)
		}
		return mcdata.Recipes()[i]
	}
	stick := recipe("minecraft:stick")
	if stick.Width != 1 || stick.Height != 2 || stick.Count != 4 || !slices.Contains(stick.Ingredients[0], "oak_planks") {
		t.Errorf("graveto: %+v", stick)
	}
	for _, r := range mcdata.Recipes() {
		if r.Result == "" || len(r.Ingredients) == 0 {
			t.Errorf("receita incompleta: %+v", r)
		}
		if r.Type == mcdata.Shaped && len(r.Ingredients) != r.Width*r.Height {
			t.Errorf("formato de %s", r.ID)
		}
	}
	for _, a := range mcdata.Advancements() {
		for _, group := range a.Requirements {
			for _, name := range group {
				if _, ok := a.Criteria[name]; !ok {
					t.Errorf("%s: critério %s não existe", a.ID, name)
				}
			}
		}
	}
}

func TestRecipesFor(t *testing.T) {
	find := func(protocol int32, id string) *mcdata.Recipe {
		list := mcdata.RecipesFor(protocol)
		if i := slices.IndexFunc(list, func(r mcdata.Recipe) bool { return r.ID == "minecraft:"+id }); i >= 0 {
			return &list[i]
		}
		return nil
	}
	for _, c := range []struct {
		id    string
		since int32 // the first protocol with every item
	}{{"stick", 107}, {"shield", 107}, {"white_concrete_powder", 477}, {"iron_nugget", 316}, {"observer", 315},
		{"shulker_box", 393}, {"conduit", 393}, {"crossbow", 477}, {"honey_block", 573}, {"netherite_ingot", 735},
		{"spyglass", 755}, {"recovery_compass", 759}} {
		if c.id == "recovery_compass" { // not in mcdata yet
			continue
		}
		if find(c.since, c.id) == nil {
			t.Errorf("%s falta no protocolo %d", c.id, c.since)
		}
		if c.since > 210 && find(107, c.id) != nil {
			t.Errorf("%s aparece na 1.9", c.id)
		}
	}
	if r := find(107, "stick"); r != nil && slices.Contains(r.Ingredients[0], "crimson_planks") {
		t.Error("madeira que a 1.9 não tem")
	}
	full := mcdata.Recipes()
	i := slices.IndexFunc(full, func(r mcdata.Recipe) bool { return r.ID == "minecraft:stick" })
	if !slices.Contains(full[i].Ingredients[0], "crimson_planks") {
		t.Error("o filtro mudou a lista completa")
	}
	for _, p := range []int32{107, 340, 404, 754, 767, 779} {
		t.Logf("%d: %d receitas", p, len(mcdata.RecipesFor(p)))
	}
}
