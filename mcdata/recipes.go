// Recipes, advancements and item tags of the newest supported release. Item
// names are those of this package, without "minecraft:". Older clients may lack
// some of the items: see Origin, Show and RecipesFor.

package mcdata

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"sync"
)

//go:generate go run ./gen $CLIENT_JAR

//go:embed recipes.json.gz
var bookData []byte

// Recipe types kept. The others (special crafting, dyeing, brewing, trims) are
// rules more than recipes and are not listed.
const (
	Shaped       = "crafting_shaped"
	Shapeless    = "crafting_shapeless"
	Transmute    = "crafting_transmute"
	Stonecutting = "stonecutting"
	Smelting     = "smelting"
	Blasting     = "blasting"
	Smoking      = "smoking"
	Campfire     = "campfire_cooking"
	Smithing     = "smithing_transform"
)

// Ingredient is the items accepted in one place; empty is an empty place.
type Ingredient []string

// Recipe is one recipe of the game.
type Recipe struct {
	ID              string // "minecraft:stick"
	Type            string
	Group, Category string
	// Width and Height are the size of a Shaped pattern.
	Width, Height int
	// Ingredients are row by row when Shaped (Width*Height of them), and
	// template, base and addition when Smithing.
	Ingredients []Ingredient
	Result      string
	Count       int
	Time        int // ticks of cooking
	Experience  float64
}

// Display is how an advancement is drawn.
type Display struct {
	Icon string
	// Components are those of the icon, as in the game's files.
	Components         map[string]json.RawMessage
	Title, Description string // translation keys
	Frame              string // "task", "goal" or "challenge"
	Background         string // texture, only on the root of a tab
	Toast, Chat        bool
	Hidden             bool
}

// Criterion is something to be done. Conditions are as in the game's files.
type Criterion struct {
	Trigger    string          `json:"trigger"`
	Conditions json.RawMessage `json:"conditions"`
}

// Advancement is one advancement of the game.
type Advancement struct {
	ID, Parent string
	Display    *Display // nil: never shown, such as the recipe unlocks
	Criteria   map[string]Criterion
	// Requirements is met when every group has one criterion done.
	Requirements [][]string
	Recipes      []string // recipes it unlocks
	Experience   int
}

var keptRecipes = []string{Shaped, Shapeless, Transmute, Stonecutting, Smelting, Blasting, Smoking, Campfire, Smithing}

type bookContent struct {
	version      string
	recipes      []Recipe
	advancements []Advancement
	tags         map[string][]string
}

var loadBook = sync.OnceValue(func() *bookContent {
	c, err := parseBook(bookData)
	if err != nil {
		panic(err) // the file is embedded: the tests read it
	}
	return c
})

// BookVersion is the release the content is from.
func BookVersion() string { return loadBook().version }

// Recipes lists the recipes by ID. Do not modify them.
func Recipes() []Recipe { return loadBook().recipes }

// Advancements lists the advancements by ID. Do not modify them.
func Advancements() []Advancement { return loadBook().advancements }

// ItemTag is the items of an item tag, such as "planks"; nil if there is none.
func ItemTag(name string) []string { return loadBook().tags[trimNamespace(name)] }

func trimNamespace(s string) string { return strings.TrimPrefix(s, "minecraft:") }

type bookFile struct {
	Version      string
	Recipes      map[string]json.RawMessage
	Advancements map[string]json.RawMessage
	Tags         map[string]struct{ Values []string }
}

// ingredientChoices reads "item", "#tag" or a list of them.
type ingredientChoices []string

func (c *ingredientChoices) UnmarshalJSON(b []byte) error {
	var one string
	if json.Unmarshal(b, &one) == nil {
		*c = ingredientChoices{one}
		return nil
	}
	return json.Unmarshal(b, (*[]string)(c))
}

func parseBook(b []byte) (*bookContent, error) {
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	var f bookFile
	if err := json.NewDecoder(z).Decode(&f); err != nil {
		return nil, err
	}
	c := &bookContent{version: f.Version, tags: map[string][]string{}}

	var expand func(values []string) []string
	expand = func(values []string) []string {
		var out []string
		for _, v := range values {
			if tag, ok := strings.CutPrefix(v, "#"); ok {
				out = append(out, expand(f.Tags[tag].Values)...)
			} else if v != "" {
				out = append(out, trimNamespace(v))
			}
		}
		return out
	}
	for name, t := range f.Tags {
		c.tags[trimNamespace(name)] = expand(t.Values)
	}

	for _, id := range slices.Sorted(maps.Keys(f.Recipes)) {
		var kind struct{ Type string }
		if err := json.Unmarshal(f.Recipes[id], &kind); err != nil {
			return nil, err
		}
		// The others are not read: their fields have other shapes.
		if !slices.Contains(keptRecipes, trimNamespace(kind.Type)) {
			continue
		}
		var r struct {
			Type, Group, Category                                 string
			Pattern                                               []string
			Key                                                   map[string]ingredientChoices
			Ingredients                                           []ingredientChoices
			Ingredient, Input, Material, Template, Base, Addition ingredientChoices
			Cookingtime                                           int
			Experience                                            float64
			Result                                                struct {
				ID    string
				Count int
			}
		}
		if err := json.Unmarshal(f.Recipes[id], &r); err != nil {
			return nil, err
		}
		out := Recipe{ID: id, Type: trimNamespace(r.Type), Group: r.Group, Category: r.Category,
			Result: trimNamespace(r.Result.ID), Count: max(r.Result.Count, 1), Time: r.Cookingtime, Experience: r.Experience}
		if out.Result == "" { // the result is the input, such as cloning a map
			continue
		}
		var list []ingredientChoices
		switch out.Type {
		case Shaped:
			out.Height = len(r.Pattern)
			for _, row := range r.Pattern {
				out.Width = len([]rune(row))
				for _, k := range row {
					list = append(list, r.Key[string(k)])
				}
			}
		case Shapeless:
			list = r.Ingredients
		case Transmute:
			list = []ingredientChoices{r.Input, r.Material}
		case Stonecutting, Smelting, Blasting, Smoking, Campfire:
			list = []ingredientChoices{r.Ingredient}
		case Smithing:
			list = []ingredientChoices{r.Template, r.Base, r.Addition}
		}
		for _, in := range list {
			out.Ingredients = append(out.Ingredients, expand(in))
		}
		c.recipes = append(c.recipes, out)
	}

	for _, id := range slices.Sorted(maps.Keys(f.Advancements)) {
		var a struct {
			Parent  string
			Display *struct {
				Icon struct {
					ID         string
					Components map[string]json.RawMessage
				}
				Title, Description struct{ Translate string }
				Frame, Background  string
				Toast              *bool `json:"show_toast"`
				Chat               *bool `json:"announce_to_chat"`
				Hidden             bool
			}
			Criteria     map[string]Criterion
			Requirements [][]string
			Rewards      struct {
				Recipes    []string
				Experience int
			}
		}
		if err := json.Unmarshal(f.Advancements[id], &a); err != nil {
			return nil, err
		}
		out := Advancement{ID: id, Parent: a.Parent, Criteria: a.Criteria, Requirements: a.Requirements,
			Recipes: a.Rewards.Recipes, Experience: a.Rewards.Experience}
		if len(out.Requirements) == 0 { // every criterion
			for _, name := range slices.Sorted(maps.Keys(a.Criteria)) {
				out.Requirements = append(out.Requirements, []string{name})
			}
		}
		if d := a.Display; d != nil {
			frame := d.Frame
			if frame == "" {
				frame = "task"
			}
			out.Display = &Display{Icon: trimNamespace(d.Icon.ID), Components: d.Icon.Components,
				Title: d.Title.Translate, Description: d.Description.Translate, Frame: frame,
				Background: d.Background, Toast: d.Toast == nil || *d.Toast, Chat: d.Chat == nil || *d.Chat,
				Hidden: d.Hidden}
		}
		c.advancements = append(c.advancements, out)
	}
	return c, nil
}

// hasItem reports whether a client of protocol has the item. The codecs declare
// what each version brought, so they must be imported (protocol/all).
func hasItem(protocol int32, name string) bool {
	_, ok := LookupItem(name)
	return ok && Origin(ItemContent, name) <= protocol
}

// RecipesFor are the recipes of the book of a client of protocol. A recipe is
// left out, never shown with a stand-in, if the client lacks its result or
// every item accepted in one of its places. Accepted items it lacks are removed
// from the place, so a recipe with planks stays where only some woods exist.
// Items mcdata does not know count as lacking.
func RecipesFor(protocol int32) []Recipe {
	var out []Recipe
next:
	for _, r := range Recipes() {
		if !hasItem(protocol, r.Result) {
			continue
		}
		places := make([]Ingredient, len(r.Ingredients))
		for i, in := range r.Ingredients {
			for _, name := range in {
				if hasItem(protocol, name) {
					places[i] = append(places[i], name)
				}
			}
			if len(in) > 0 && len(places[i]) == 0 {
				continue next
			}
		}
		r.Ingredients = places
		out = append(out, r)
	}
	return out
}

// AdvancementsFor are the advancements shown to a client of protocol, parents
// first, without those never shown. An icon the client lacks is replaced by
// its stand-in (see Show); if it has none either, the advancement is left out,
// with those under it.
func AdvancementsFor(protocol int32) []Advancement {
	var out []Advancement
	in := map[string]bool{"": true}
	for added := true; added; {
		added = false
		for _, a := range Advancements() {
			if in[a.ID] || !in[a.Parent] || a.Display == nil {
				continue
			}
			d := *a.Display
			if !hasItem(protocol, d.Icon) {
				d.Icon = Show(ItemContent, protocol, d.Icon)
			}
			if hasItem(protocol, d.Icon) {
				a.Display = &d
				in[a.ID], added = true, true
				out = append(out, a)
			}
		}
	}
	return out
}
