package items

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

// titles.json.gz is the game's own Portuguese translation (tools/gentitles).
//
//go:embed titles.json.gz
var titlesData []byte

var titles = sync.OnceValue(func() (m map[string]string) {
	z, err := gzip.NewReader(bytes.NewReader(titlesData))
	if err == nil {
		err = json.NewDecoder(z).Decode(&m)
	}
	if err != nil {
		panic("items: titles.json.gz: " + err.Error())
	}
	return m
})

// Title names an item for players; those without a translation keep the English name.
func Title(name string) string {
	if t := titles()[name]; t != "" {
		return t
	}
	s := strings.ReplaceAll(name, "_", " ")
	if s != "" {
		s = strings.ToUpper(s[:1]) + s[1:]
	}
	return s
}
