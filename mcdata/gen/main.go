// Command gen writes the generated files of package mcdata. Run it in the mcdata
// directory:
//
//	go run ./gen reports
//	go run ./gen client.jar
//
// The first writes items.json.gz: the items the older tables lack and their wire
// IDs in each release. The second writes recipes.json.gz from the client jar of
// the newest release of package data.
//
// reports has one directory per protocol, holding the generated/reports of the
// data generator of its server jar:
//
//	java -DbundlerMainClass=net.minecraft.data.Main -jar server.jar --reports
//
// The order of the items is their ID: it is kept and new ones are appended.
package main

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/ogudf/guilan/mcdata"
)

const out = "items.json.gz"

func read(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("uso: go run ./gen <relatórios | client.jar>")
	}
	if strings.HasSuffix(os.Args[1], ".jar") {
		writeRecipes(os.Args[1])
		return
	}
	var old mcdata.Added
	if f, err := os.Open(out); err == nil {
		z, err := gzip.NewReader(f)
		if err != nil {
			log.Fatal(err)
		}
		if err := json.NewDecoder(z).Decode(&old); err != nil {
			log.Fatal(err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		log.Fatal(err)
	}
	listed := map[string]bool{}
	for _, it := range old.Items {
		listed[it.Name] = true
	}

	dirs, err := os.ReadDir(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	var protocols []int
	for _, d := range dirs {
		if p, err := strconv.Atoi(d.Name()); err == nil {
			protocols = append(protocols, p)
		}
	}
	slices.Sort(protocols)

	a := mcdata.Added{Items: old.Items, IDs: map[int32]map[string]int32{}}
	var fresh []mcdata.AddedItem
	for _, p := range protocols {
		dir := filepath.Join(os.Args[1], strconv.Itoa(p), "generated", "reports")
		var r map[string]struct {
			Entries map[string]struct {
				ID int32 `json:"protocol_id"`
			}
		}
		if err := read(filepath.Join(dir, "registries.json"), &r); err != nil {
			log.Fatal(err)
		}
		ids := map[string]int32{}
		for full, e := range r["minecraft:item"].Entries {
			name := mcdata.Current(strings.TrimPrefix(full, "minecraft:"))
			// What the registry already had is mapped by the codecs' tables.
			if _, known := mcdata.LookupItem(name); name == "air" || known && !listed[name] {
				continue
			}
			ids[name] = e.ID
			if !listed[name] {
				listed[name] = true
				fresh = append(fresh, mcdata.AddedItem{Name: name, Since: int32(p)})
			}
		}
		a.IDs[int32(p)] = ids
	}
	slices.SortFunc(fresh, func(a, b mcdata.AddedItem) int {
		return cmp.Or(cmp.Compare(a.Since, b.Since), strings.Compare(a.Name, b.Name))
	})
	a.Items = append(a.Items, fresh...)

	// Stack sizes are those of the newest release.
	last := filepath.Join(os.Args[1], strconv.Itoa(protocols[len(protocols)-1]), "generated", "reports")
	for i, it := range a.Items {
		var c struct {
			Components struct {
				Max int `json:"minecraft:max_stack_size"`
			}
		}
		if err := read(filepath.Join(last, "minecraft", "components", "item", it.Name+".json"), &c); err != nil {
			log.Fatal(err)
		}
		a.Items[i].Max = c.Components.Max
	}

	var b bytes.Buffer
	z, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
	if err := json.NewEncoder(z).Encode(a); err != nil {
		log.Fatal(err)
	}
	if err := z.Close(); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(out, b.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("%d itens, %d novos", len(a.Items), len(fresh))
}
