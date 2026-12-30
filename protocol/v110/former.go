package v110

import (
	"maps"
	"slices"

	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

// FormerContents gives the items inside the BlockEntityTag of tag (shulker
// boxes) the names a client of protocol knows them by. tag is not modified: a
// changed copy is returned.
func FormerContents(protocol int32, tag p.Compound) p.Compound {
	be, _ := tag["BlockEntityTag"].(p.Compound)
	list, ok := be["Items"].([]any)
	if !ok {
		return tag
	}
	list = slices.Clone(list)
	for i, v := range list {
		e, ok := v.(p.Compound)
		if !ok {
			continue
		}
		if id, ok := e["id"].(string); ok {
			e = maps.Clone(e)
			e["id"] = "minecraft:" + mcdata.Former(protocol, id)
			list[i] = e
		}
	}
	be, tag = maps.Clone(be), maps.Clone(tag)
	be["Items"], tag["BlockEntityTag"] = list, be
	return tag
}
