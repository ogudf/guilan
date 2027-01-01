package v4

import (
	"strings"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

func login(d *v110.Dialect) {
	const s = p.StateLogin
	// There is no Set Compression: the frames stay as they are.
	v110.Drop[p.SetCompression](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.EncryptionRequest) ([][]byte, error) {
		w := c.PacketIn(s, "encryption_begin")
		w.String(v.ServerID)
		w.I16(int16(len(v.PublicKey)))
		w.Bytes(v.PublicKey)
		w.I16(int16(len(v.VerifyToken)))
		w.Bytes(v.VerifyToken)
		return v110.One(w)
	})
	v110.On(d, s, func(c *v110.Codec, v *p.LoginSuccess) ([][]byte, error) {
		w := c.PacketIn(s, "success")
		id := v.UUID.String()
		if c.Protocol() < 5 { // 1.7.2 takes it without dashes
			id = strings.ReplaceAll(id, "-", "")
		}
		w.String(id)
		w.String(v.Name)
		return v110.One(w)
	})
	d.Read(s, "encryption_begin", func(_ *v110.Codec, r *p.Reader) p.Packet {
		bytes := func() []byte {
			n := r.I16()
			if n < 0 || n > 256 {
				r.Err = p.ErrBad
				return nil
			}
			return r.Bytes(int(n))
		}
		return &p.EncryptionResponse{SharedSecret: bytes(), VerifyToken: bytes()}
	})
}
