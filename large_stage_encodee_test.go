package messagepack

import "bytes"

type largeStageEncodee struct {
	size    int
	failErr error
}

// EncodeMessagePack fills the stage directly to exercise oversized flushes.
func (l largeStageEncodee) EncodeMessagePack(w Writer) (err error) {
	var data = bytes.Repeat([]byte{0x41}, l.size)
	if w.state.bufferWriter != nil {
		_, _ = w.state.bufferWriter.Write(data)
		if l.failErr != nil {
			w.state.err = l.failErr
		}

		return l.failErr
	}

	if err = w.EncodeBytes(data); err != nil {
		return err
	}

	return l.failErr
}
