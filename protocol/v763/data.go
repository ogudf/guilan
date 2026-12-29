package v763

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/gob"
	"sync"

	"github.com/ogudf/guilan/mcdata"
	"github.com/ogudf/guilan/protocol/v763/table"
)

type tableData = table.Table

//go:embed data.gob.gz
var raw []byte

var load = sync.OnceValue(func() map[int32]*tableData {
	var all map[int32]*tableData
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err == nil {
		err = gob.NewDecoder(z).Decode(&all)
	}
	if err != nil {
		panic(err)
	}
	for v, t := range all {
		t.States = mcdata.ExtendStates(t.States, v)
		t.Blocks = mcdata.ExtendBlocks(t.Blocks, v)
		t.Items = mcdata.ExtendItems(t.Items, v)
	}
	return all
})
