package server

import "github.com/ogudf/guilan/protocol"

// playerChatProtocol is 1.19, the first version that tells player chat apart.
const playerChatProtocol = 759

func (p *Player) trackList(info *protocol.PlayerInfo) {
	for _, e := range info.Entries {
		switch info.Action {
		case protocol.InfoAdd:
			p.listed.Store(e.UUID, true)
		case protocol.InfoRemove:
			p.listed.Delete(e.UUID)
		}
	}
}

// chatPacket is how p receives a line said by from: unsigned player chat,
// which the client marks as not verified, or a system message where that is
// not possible (before 1.19, or with from missing from p's player list, which
// clients reject), or when it has a link: only a system message can make it
// clickable.
func (p *Player) chatPacket(from *Player, message string) protocol.Packet {
	if _, ok := p.listed.Load(from.uuid); ok && p.Protocol() >= playerChatProtocol && !protocol.HasLink(message) {
		return &protocol.PlayerChat{Sender: from.uuid, Name: protocol.T(from.name), Message: message}
	}
	return &protocol.Chat{Message: protocol.T("<" + from.name + "> " + message), Position: 1}
}
