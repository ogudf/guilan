package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"io/fs"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/ogudf/guilan/data"
)

// writeRecipes writes recipes.json.gz from the client jar.
func writeRecipes(jar string) {
	z, err := zip.OpenReader(jar)
	if err != nil {
		log.Fatal(err)
	}
	defer z.Close()

	var version struct {
		ID       string `json:"id"`
		Protocol int32  `json:"protocol_version"`
	}
	readJar(z, "version.json", &version)
	var numbers []int32
	for p := range data.Versions {
		numbers = append(numbers, p)
	}
	if latest := slices.Max(numbers); version.Protocol != latest {
		log.Fatalf("o jar é da %s (protocolo %d); a última versão suportada é o protocolo %d", version.ID, version.Protocol, latest)
	}

	out := map[string]any{"version": version.ID}
	for key, dir := range map[string]string{"recipes": "recipe", "advancements": "advancement", "tags": "tags/item"} {
		files := map[string]json.RawMessage{}
		root := "data/minecraft/" + dir + "/"
		err := fs.WalkDir(z, strings.TrimSuffix(root, "/"), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".json") {
				return err
			}
			var raw json.RawMessage
			readJar(z, path, &raw)
			files["minecraft:"+strings.TrimSuffix(strings.TrimPrefix(path, root), ".json")] = raw
			return nil
		})
		if err != nil {
			log.Fatal(err)
		}
		out[key] = files
	}

	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if err := json.NewEncoder(w).Encode(out); err != nil {
		log.Fatal(err)
	}
	if err := w.Close(); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("recipes.json.gz", b.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}
}

func readJar(z *zip.ReadCloser, name string, v any) {
	f, err := z.Open(name)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err == nil {
		err = json.Unmarshal(b, v)
	}
	if err != nil {
		log.Fatalf("%s: %v", name, err)
	}
}
