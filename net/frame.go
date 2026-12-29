// Package mcnet is the network layer: framing, compression, encryption, the
// handshake/status/login states, LAN announcement and per-connection
// goroutines. It knows nothing about game logic.
package mcnet

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"crypto/cipher"
	"errors"
	"io"
	"sync"

	"github.com/ogudf/guilan/protocol"
)

const (
	maxFrame     = 1<<21 - 1 // 3 byte VarInt
	maxLoginSize = 4096
	maxPlaySize  = 1 << 17 // serverbound, compressed or not
	maxInflated  = 1 << 20
)

var errFrame = errors.New("mcnet: bad frame")

// readVarInt reads a length prefix of at most 3 bytes.
func readVarInt(r io.ByteReader) (int, error) {
	v := 0
	for i := 0; i < 3; i++ {
		b, err := r.ReadByte()
		if err != nil {
			return 0, err
		}
		v |= int(b&0x7f) << (7 * i)
		if b&0x80 == 0 {
			return v, nil
		}
	}
	return 0, errFrame
}

// readRaw reads one length prefixed body of at most limit bytes.
func readRaw(r *bufio.Reader, limit int) ([]byte, error) {
	n, err := readVarInt(r)
	if err != nil {
		return nil, err
	}
	if n <= 0 || n > limit {
		return nil, errFrame
	}
	buf := make([]byte, n)
	_, err = io.ReadFull(r, buf)
	return buf, err
}

// inflate undoes the compression layer. threshold<0 means it is off.
func inflate(buf []byte, threshold int) ([]byte, error) {
	if threshold < 0 {
		return buf, nil
	}
	pr := &protocol.Reader{B: buf}
	size := int(pr.VarInt())
	switch {
	case pr.Err != nil || size < 0 || size > maxInflated:
		return nil, errFrame
	case size == 0:
		if len(pr.B) == 0 {
			return nil, errFrame
		}
		return pr.B, nil
	case size < threshold:
		return nil, errFrame
	}
	z, err := zlib.NewReader(bytes.NewReader(pr.B))
	if err != nil {
		return nil, errFrame
	}
	// Grow with what actually comes out, not with what the frame claims.
	b := bytes.NewBuffer(make([]byte, 0, min(size, 4096)+bytes.MinRead))
	if _, err := io.CopyN(b, z, int64(size)); err != nil {
		return nil, errFrame
	}
	out := b.Bytes()
	if n, _ := z.Read(make([]byte, 1)); n != 0 {
		return nil, errFrame // longer than declared
	}
	return out, nil
}

// ReadFrame reads and decompresses one packet of at most limit bytes on the
// wire.
func ReadFrame(r *bufio.Reader, threshold, limit int) ([]byte, error) {
	buf, err := readRaw(r, limit)
	if err != nil {
		return nil, err
	}
	return inflate(buf, threshold)
}

var zlibPool = sync.Pool{New: func() any { w, _ := zlib.NewWriterLevel(nil, zlib.BestSpeed); return w }}

// WriteFrame writes one packet.
func WriteFrame(w io.Writer, data []byte, threshold int) error {
	body := data
	if threshold >= 0 {
		if len(data) >= threshold {
			var b bytes.Buffer
			b.Write(protocol.AppendVarInt(nil, int32(len(data))))
			z := zlibPool.Get().(*zlib.Writer)
			z.Reset(&b)
			z.Write(data)
			z.Close()
			zlibPool.Put(z)
			body = b.Bytes()
		} else {
			body = append([]byte{0}, data...)
		}
	}
	if len(body) > maxFrame {
		return errFrame
	}
	if _, err := w.Write(protocol.AppendVarInt(nil, int32(len(body)))); err != nil {
		return err
	}
	_, err := w.Write(body)
	return err
}

// cfb8 is AES/CFB8, which the standard library does not provide.
type cfb8 struct {
	b       cipher.Block
	sr, tmp []byte
	decrypt bool
}

// NewCFB8 returns the stream used by the protocol (IV = key).
func NewCFB8(b cipher.Block, iv []byte, decrypt bool) cipher.Stream {
	return &cfb8{b: b, sr: bytes.Clone(iv), tmp: make([]byte, b.BlockSize()), decrypt: decrypt}
}

func (c *cfb8) XORKeyStream(dst, src []byte) {
	for i, in := range src {
		c.b.Encrypt(c.tmp, c.sr)
		out := in ^ c.tmp[0]
		copy(c.sr, c.sr[1:])
		if c.decrypt {
			c.sr[len(c.sr)-1] = in
		} else {
			c.sr[len(c.sr)-1] = out
		}
		dst[i] = out
	}
}
