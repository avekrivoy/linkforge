
package shortid

import (
	"fmt"
	"io"
	"strings"
)

const (
	randomBits  = 19
	counterBits = 16
	codeWidth   = 6

	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

type CodeGenerator struct {
	random  io.Reader
	counter uint16
}

var _ Generator = (*CodeGenerator)(nil)

func NewCodeGenerator(random io.Reader) *CodeGenerator {
	return &CodeGenerator{
		random: random,
	}
}

func (g *CodeGenerator) Next() (string, error) {
	var buf [3]byte

	if _, err := io.ReadFull(g.random, buf[:]); err != nil {
		return "", fmt.Errorf("shortid: read random bytes: %w", err)
	}

	randomValue := uint64(buf[0])<<16 |
		uint64(buf[1])<<8 |
		uint64(buf[2])

	r := randomValue & ((1 << randomBits) - 1)
	value := (r << counterBits) | uint64(g.counter)

	code := encodeWidth(value, codeWidth)

	g.counter++

	return code, nil
}

// encode renders a number in Base62 without padding.
func encode(v uint64) string {
	var encoded [11]byte
	i := len(encoded) - 1

	for {
		quotient, remainder := v/62, v%62
		encoded[i] = alphabet[remainder]

		if quotient == 0 {
			break
		}

		v = quotient
		i--
	}

	return string(encoded[i:])
}

// encodeWidth encodes a number and left-pads it with zeroes
// to at least the specified width. The value is never truncated.
func encodeWidth(v uint64, width int) string {
	encoded := encode(v)

	if width > len(encoded) {
		fillers := strings.Repeat("0", width-len(encoded))
		return fillers + encoded
	}

	return encoded
}
