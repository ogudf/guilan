package v767

import "github.com/ogudf/guilan/protocol/v767/table"

// Table is a copy of the tables of a release, for the April Fools snapshots
// built on it. The maps and slices are shared: replace them, do not change
// them.
func Table(version int32) *table.Release {
	r := *load()[version]
	return &r
}
