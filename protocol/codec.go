package protocol

import (
	"fmt"
	"slices"
)

// Codec translates between semantic packets and the wire format of one
// protocol version. One Codec value serves one connection. During login both
// methods run on the connection goroutine; in play Decode is called only by the
// reader and Encode only by the writer, so a stateful codec must guard state
// shared by the two.
type Codec interface {
	Protocol() int32
	// VersionName is shown to humans ("1.17.1").
	VersionName() string
	// HasConfigPhase reports 1.20.2+ login: LoginAcknowledged, ConfigStart,
	// ConfigFinish, ConfigFinishAck.
	HasConfigPhase() bool
	// Encode returns zero or more raw packets (VarInt id + body). Returning
	// none means the version has no equivalent; several means it splits it.
	Encode(state State, p Packet) ([][]byte, error)
	// Decode parses a serverbound raw packet. It returns (nil, nil) for
	// packets the server ignores.
	Decode(state State, data []byte) (Packet, error)
}

var codecs = map[int32]func() Codec{}

// Register adds a protocol version. Call from init.
func Register(protocol int32, factory func() Codec) { codecs[protocol] = factory }

// NewCodec returns a codec for the protocol number.
func NewCodec(protocol int32) (Codec, bool) {
	f, ok := codecs[protocol]
	if !ok {
		return nil, false
	}
	return f(), true
}

// Versions lists the registered protocol numbers in ascending order.
func Versions() []int32 {
	v := make([]int32, 0, len(codecs))
	for k := range codecs {
		v = append(v, k)
	}
	slices.Sort(v)
	return v
}

// ErrUnsupported is returned by Encode for packets invalid in a state.
func ErrUnsupported(state State, p Packet) error {
	return fmt.Errorf("protocol: cannot encode %T in state %d", p, state)
}
