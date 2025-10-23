package bencode

import (
	"io"

	"github.com/jackpal/bencode-go"
)

// Marshal encodes v into bencode format and writes to w
func Marshal(w io.Writer, v any) error {
	return bencode.Marshal(w, v)
}

// Unmarshal decodes bencode data from r into v
func Unmarshal(r io.Reader, v any) error {
	return bencode.Unmarshal(r, v)
}
