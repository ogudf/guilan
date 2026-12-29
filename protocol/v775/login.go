package v775

import (
	"crypto/rand"

	p "github.com/ogudf/guilan/protocol"
	"github.com/ogudf/guilan/protocol/v110"
)

// compressed marks a connection that was sent Set Compression.
type compressed struct{}

func (g *release) login(d *v110.Dialect) {
	const s = p.StateLogin
	if g.version < release262 {
		return
	}
	compression := v110.EncoderOf[p.SetCompression](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.SetCompression) ([][]byte, error) {
		*c.Local(compressed{}, func() any { return new(bool) }).(*bool) = true
		return compression(c, v)
	})
	success := v110.EncoderOf[p.LoginSuccess](d, s)
	v110.On(d, s, func(c *v110.Codec, v *p.LoginSuccess) ([][]byte, error) {
		out, err := success(c, v)
		if err != nil {
			return nil, err
		}
		// 26.2 added a session ID.
		var session [16]byte
		rand.Read(session[:])
		out[0] = append(out[0], session[:]...)
		// 26.4 confirms which connection options to switch on.
		if g.version >= release264 {
			var options byte
			if *c.Local(compressed{}, func() any { return new(bool) }).(*bool) {
				options = optionCompression
			}
			out[0] = append(out[0], options)
		}
		return out, nil
	})
	if g.version < release264 {
		return
	}
	d.KeyExchange = exchange{}
	v110.On(d, s, func(_ *v110.Codec, v *p.EncryptionRequest) ([][]byte, error) {
		return nil, p.ErrUnsupported(s, v)
	})
}
