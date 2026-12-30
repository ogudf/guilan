package menu

import (
	"github.com/ogudf/guilan/protocol"
)

type viewer struct{ sent []protocol.Packet }

func (v *viewer) ID() protocol.UUID { return protocol.OfflineUUID("v") }

func (v *viewer) Name() string { return "v" }

func (v *viewer) Send(p protocol.Packet) { v.sent = append(v.sent, p) }
