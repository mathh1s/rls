// Package wire is the binary format between server and browser.
package wire

import (
	"encoding/binary"
	"errors"
	"math"
)

var ErrShort = errors.New("message too short")

// codec writes or reads depending on its mode, so both directions share one field list.
type codec struct {
	data    []byte
	reading bool
	err     error
}

func (c *codec) take(size int) []byte {
	if len(c.data) < size {
		c.err = ErrShort
		c.data = nil
		return make([]byte, size)
	}
	field := c.data[:size]
	c.data = c.data[size:]
	return field
}

func (c *codec) uint32(v *uint32) {
	if c.reading {
		*v = binary.LittleEndian.Uint32(c.take(4))
		return
	}
	c.data = binary.LittleEndian.AppendUint32(c.data, *v)
}

func (c *codec) byte(v *byte) {
	if c.reading {
		*v = c.take(1)[0]
		return
	}
	c.data = append(c.data, *v)
}

func (c *codec) float(v *float64) {
	bits := math.Float32bits(float32(*v))
	c.uint32(&bits)
	*v = float64(math.Float32frombits(bits))
}

func (c *codec) int(v *int) {
	raw := uint32(int32(*v))
	c.uint32(&raw)
	*v = int(int32(raw))
}

func (c *codec) bools(values ...*bool) {
	var flags byte
	for i, v := range values {
		if *v {
			flags |= 1 << i
		}
	}
	c.byte(&flags)
	for i, v := range values {
		*v = flags&(1<<i) != 0
	}
}
