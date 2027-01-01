package v759

import "github.com/ogudf/guilan/protocol/v110"

// Tables are the data of a release or of a snapshot based on 1.19.4, complete:
// With extends nothing.
type Tables = tables

// With is New with other tables.
func With(t *Tables) *v110.Dialect { return assemble(t, release1194) }

// PlayIDs are the play packet numbers of 1.19.4.
func PlayIDs() v110.PacketIDs {
	t := load()[release1194]
	ids := v110.PacketIDs{Clientbound: t.ClientID, Serverbound: map[string]int32{}}
	for id, n := range t.ServerName {
		ids.Serverbound[n] = id
	}
	return ids
}
