package messagepack

import (
	"bytes"
	"io"
)

type decoderReuseReaderCase struct {
	name string
	make func(wire []byte) io.Reader
}

func decoderReuseReaders() (cases []decoderReuseReaderCase) {
	return []decoderReuseReaderCase{
		{
			name: "bytes.Reader",
			make: func(wire []byte) (inputReader io.Reader) {
				return bytes.NewReader(append([]byte(nil), wire...))
			},
		},
		{
			name: "bytes.Buffer",
			make: func(wire []byte) (inputReader io.Reader) {
				return bytes.NewBuffer(append([]byte(nil), wire...))
			},
		},
		{
			name: "streaming",
			make: func(wire []byte) (inputReader io.Reader) {
				return &decoderTestReader{data: append([]byte(nil), wire...), maxRead: 1}
			},
		},
	}
}
