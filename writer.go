package messagepack

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

const payloadBufferSize = 32768

// NewWriter attaches a Writer to dst without taking ownership or buffering output.
// A nil interface leaves the Writer unattached until Reset supplies a destination.
func NewWriter(dst io.Writer) (out *Writer) {
	var w Writer
	w.Reset(dst)
	return &w
}

// Writer writes typed MessagePack values to a caller-owned writer.
// Its zero value is unattached. Initialized copies share output and failure state.
// I/O failures remain terminal until Reset; shared instances must not be used concurrently.
type Writer struct {
	state *writerState
}

// Reset attaches dst and clears the shared failure without flushing or closing.
// It cannot repair a partial message; callers must supply a known value boundary.
func (w *Writer) Reset(dst io.Writer) {
	if w.state == nil {
		w.state = newWriterState()
	}

	var s = w.state
	s.writer = dst
	s.bufferWriter, _ = dst.(*bytes.Buffer)
	s.err = nil
}

func (w *Writer) resetWithState(state *writerState, dst io.Writer) {
	w.state = state
	w.Reset(dst)
}

// EncodeNil writes a nil value, preserving the distinction from empty payloads.
func (w *Writer) EncodeNil() (err error) {
	return w.writeByte("encode nil", 0xc0)
}

// EncodeBool writes value without buffering output for later operations.
func (w *Writer) EncodeBool(value bool) (err error) {
	var tag byte = 0xc2
	if value {
		tag = 0xc3
	}

	return w.writeByte("encode bool", tag)
}

// EncodeInt64 writes the smallest integer representation of value.
// Nonnegative values encode identically to EncodeUint64.
func (w *Writer) EncodeInt64(value int64) (err error) {
	if value >= 0 {
		return w.encodeUint64("encode int64", uint64(value))
	}

	if value >= -32 {
		return w.writeByte("encode int64", byte(value))
	}

	if err = w.ready(); err != nil {
		return err
	}

	switch {
	case value >= math.MinInt8:
		w.state.scratch[0], w.state.scratch[1] = 0xd0, byte(value)
		_, err = w.writeReady("encode int64", w.state.scratch[:2])
		return err
	case value >= math.MinInt16:
		w.state.scratch[0] = 0xd1
		binary.BigEndian.PutUint16(w.state.scratch[1:3], uint16(value))
		_, err = w.writeReady("encode int64", w.state.scratch[:3])
		return err
	case value >= math.MinInt32:
		w.state.scratch[0] = 0xd2
		binary.BigEndian.PutUint32(w.state.scratch[1:5], uint32(value))
		_, err = w.writeReady("encode int64", w.state.scratch[:5])
		return err
	default:
		w.state.scratch[0] = 0xd3
		binary.BigEndian.PutUint64(w.state.scratch[1:9], uint64(value))
		_, err = w.writeReady("encode int64", w.state.scratch[:9])
		return err
	}
}

// EncodeUint64 writes the smallest integer representation of value.
func (w *Writer) EncodeUint64(value uint64) (err error) {
	return w.encodeUint64("encode uint64", value)
}

// encodeUint64 preserves the operation context for both signed and unsigned callers.
func (w *Writer) encodeUint64(operation string, value uint64) (err error) {
	if value <= 127 {
		return w.writeByte(operation, byte(value))
	}

	if err = w.ready(); err != nil {
		return err
	}

	switch {
	case value <= math.MaxUint8:
		w.state.scratch[0], w.state.scratch[1] = 0xcc, byte(value)
		_, err = w.writeReady(operation, w.state.scratch[:2])
		return err
	case value <= math.MaxUint16:
		w.state.scratch[0] = 0xcd
		binary.BigEndian.PutUint16(w.state.scratch[1:3], uint16(value))
		_, err = w.writeReady(operation, w.state.scratch[:3])
		return err
	case value <= math.MaxUint32:
		w.state.scratch[0] = 0xce
		binary.BigEndian.PutUint32(w.state.scratch[1:5], uint32(value))
		_, err = w.writeReady(operation, w.state.scratch[:5])
		return err
	default:
		w.state.scratch[0] = 0xcf
		binary.BigEndian.PutUint64(w.state.scratch[1:9], value)
		_, err = w.writeReady(operation, w.state.scratch[:9])
		return err
	}
}

// EncodeFloat32 preserves value's float32 width and bits, including NaN payloads.
func (w *Writer) EncodeFloat32(value float32) (err error) {
	if err = w.ready(); err != nil {
		return err
	}

	w.state.scratch[0] = 0xca
	binary.BigEndian.PutUint32(w.state.scratch[1:5], math.Float32bits(value))
	_, err = w.writeReady("encode float32", w.state.scratch[:5])
	return err
}

// EncodeFloat64 preserves value's float64 width and bits, including NaN payloads.
func (w *Writer) EncodeFloat64(value float64) (err error) {
	if err = w.ready(); err != nil {
		return err
	}

	w.state.scratch[0] = 0xcb
	binary.BigEndian.PutUint64(w.state.scratch[1:9], math.Float64bits(value))
	_, err = w.writeReady("encode float64", w.state.scratch[:9])
	return err
}

// EncodeArrayHeader writes only the header for count elements.
// Callers encode the children explicitly; this method does not validate them.
func (w *Writer) EncodeArrayHeader(count uint32) (err error) {
	if count <= 15 {
		return w.writeByte("encode array header", 0x90|byte(count))
	}

	if err = w.ready(); err != nil {
		return err
	}

	if count <= math.MaxUint16 {
		w.state.scratch[0] = 0xdc
		binary.BigEndian.PutUint16(w.state.scratch[1:3], uint16(count))
		_, err = w.writeReady("encode array header", w.state.scratch[:3])
		return err
	}

	w.state.scratch[0] = 0xdd
	binary.BigEndian.PutUint32(w.state.scratch[1:5], count)
	_, err = w.writeReady("encode array header", w.state.scratch[:5])
	return err
}

// EncodeMapHeader writes only the header for count key/value pairs.
// Callers encode both the keys and values explicitly.
func (w *Writer) EncodeMapHeader(count uint32) (err error) {
	if count <= 15 {
		return w.writeByte("encode map header", 0x80|byte(count))
	}

	if err = w.ready(); err != nil {
		return err
	}

	if count <= math.MaxUint16 {
		w.state.scratch[0] = 0xde
		binary.BigEndian.PutUint16(w.state.scratch[1:3], uint16(count))
		_, err = w.writeReady("encode map header", w.state.scratch[:3])
		return err
	}

	w.state.scratch[0] = 0xdf
	binary.BigEndian.PutUint32(w.state.scratch[1:5], count)
	_, err = w.writeReady("encode map header", w.state.scratch[:5])
	return err
}

// EncodeString preserves value's bytes without UTF-8 validation or normalization.
// It writes bounded chunks and retains no reference to value after returning.
func (w *Writer) EncodeString(value string) (err error) {
	if err = w.ready(); err != nil {
		return err
	}

	if uint64(len(value)) > math.MaxUint32 {
		return ErrOverflow
	}

	if buf := w.state.bufferWriter; buf != nil {
		switch {
		case len(value) <= 31:
			_ = buf.WriteByte(0xa0 | byte(len(value)))
		case len(value) <= math.MaxUint8:
			w.state.scratch[0], w.state.scratch[1] = 0xd9, byte(len(value))
			_, _ = buf.Write(w.state.scratch[:2])
		default:
			w.writeBufferPayloadHeader(uint64(len(value)), true)
		}

		if len(value) > 0 {
			_, _ = buf.WriteString(value)
		}

		return nil
	}

	var (
		headerLen int
		n         int
	)

	switch {
	case len(value) <= 31:
		w.state.scratch[0] = 0xa0 | byte(len(value))
		headerLen = 1
	case len(value) <= math.MaxUint8:
		w.state.scratch[0], w.state.scratch[1] = 0xd9, byte(len(value))
		headerLen = 2
	case len(value) <= math.MaxUint16:
		w.state.scratch[0] = 0xda
		binary.BigEndian.PutUint16(w.state.scratch[1:3], uint16(len(value)))
		headerLen = 3
	default:
		w.state.scratch[0] = 0xdb
		binary.BigEndian.PutUint32(w.state.scratch[1:5], uint32(len(value)))
		headerLen = 5
	}

	n, err = w.state.writer.Write(w.state.scratch[:headerLen])
	if err != nil || n != headerLen {
		if err == nil {
			err = io.ErrShortWrite
		}

		return w.destinationError("encode string", err)
	}

	if len(value) == 0 {
		return nil
	}

	if len(value) <= len(w.state.scratch) {
		copy(w.state.scratch[:], value)
		n, err = w.state.writer.Write(w.state.scratch[:len(value)])
	} else if sw, ok := w.state.writer.(io.StringWriter); ok {
		if len(value) > payloadBufferSize {
			return w.writeStringChunks("encode string", sw, value)
		}

		n, err = sw.WriteString(value)
	} else if len(value) <= payloadBufferSize {
		var buffer = w.payloadBuffer(len(value))
		copy(buffer, value)
		n, err = w.state.writer.Write(buffer)
	} else {
		var buffer = w.payloadBuffer(payloadBufferSize)
		for len(value) > 0 {
			n = copy(buffer, value)
			if _, err = w.writeReady("encode string", buffer[:n]); err != nil {
				return err
			}

			value = value[n:]
		}
		return nil
	}

	if err == nil && n == len(value) {
		return nil
	}

	if err == nil {
		err = io.ErrShortWrite
	}

	return w.destinationError("encode string", err)
}

// EncodeBytes writes value as binary in bounded chunks; nil means empty binary.
// Use EncodeNil for nil. No input storage is retained after returning.
func (w *Writer) EncodeBytes(value []byte) (err error) {
	if err = w.ready(); err != nil {
		return err
	}

	if uint64(len(value)) > math.MaxUint32 {
		return ErrOverflow
	}

	if w.state.bufferWriter != nil {
		w.writeBufferPayloadHeader(uint64(len(value)), false)
		if len(value) > 0 {
			_, _ = w.state.bufferWriter.Write(value)
		}

		return nil
	}

	if err = w.writePayloadHeaderReady("encode bytes", uint64(len(value)), false); err != nil {
		return err
	}

	for len(value) > 0 {
		var size = len(value)
		if size > payloadBufferSize {
			size = payloadBufferSize
		}

		if _, err = w.writeReady("encode bytes", value[:size]); err != nil {
			return err
		}

		value = value[size:]
	}
	return nil
}

// EncodeStringFrom writes exactly length source bytes as a byte-preserving string.
// The returned n counts destination-accepted payload bytes, excluding the header.
// Zero length permits nil src; early EOF fails and extra source bytes remain unread.
// Failures after output remain terminal until Reset.
func (w *Writer) EncodeStringFrom(length uint64, src io.Reader) (n uint64, err error) {
	return w.encodeFrom("encode string from", length, src, true)
}

// EncodeBytesFrom writes exactly length source bytes as binary using bounded memory.
// The returned n counts destination-accepted payload bytes, excluding the header.
// Zero length permits nil src; early EOF fails and extra source bytes remain unread.
// Failures after output remain terminal until Reset.
func (w *Writer) EncodeBytesFrom(length uint64, src io.Reader) (n uint64, err error) {
	return w.encodeFrom("encode bytes from", length, src, false)
}

func (w *Writer) writeBufferPayloadHeader(length uint64, isString bool) {
	var buf = w.state.bufferWriter
	if isString {
		switch {
		case length <= 31:
			_ = buf.WriteByte(0xa0 | byte(length))
		case length <= math.MaxUint8:
			w.state.scratch[0], w.state.scratch[1] = 0xd9, byte(length)
			_, _ = buf.Write(w.state.scratch[:2])
		case length <= math.MaxUint16:
			w.state.scratch[0] = 0xda
			binary.BigEndian.PutUint16(w.state.scratch[1:3], uint16(length))
			_, _ = buf.Write(w.state.scratch[:3])
		default:
			w.state.scratch[0] = 0xdb
			binary.BigEndian.PutUint32(w.state.scratch[1:5], uint32(length))
			_, _ = buf.Write(w.state.scratch[:5])
		}
		return
	}

	switch {
	case length <= math.MaxUint8:
		w.state.scratch[0], w.state.scratch[1] = 0xc4, byte(length)
		_, _ = buf.Write(w.state.scratch[:2])
	case length <= math.MaxUint16:
		w.state.scratch[0] = 0xc5
		binary.BigEndian.PutUint16(w.state.scratch[1:3], uint16(length))
		_, _ = buf.Write(w.state.scratch[:3])
	default:
		w.state.scratch[0] = 0xc6
		binary.BigEndian.PutUint32(w.state.scratch[1:5], uint32(length))
		_, _ = buf.Write(w.state.scratch[:5])
	}
}

func (w *Writer) writePayloadHeader(operation string, length uint64, isString bool) (err error) {
	if err = w.ready(); err != nil {
		return err
	}

	if length > math.MaxUint32 {
		return ErrOverflow
	}

	if w.state.bufferWriter != nil {
		w.writeBufferPayloadHeader(length, isString)
		return nil
	}

	return w.writePayloadHeaderReady(operation, length, isString)
}

func (w *Writer) writePayloadHeaderReady(operation string, length uint64, isString bool) (err error) {
	if isString {
		switch {
		case length <= 31:
			w.state.scratch[0] = 0xa0 | byte(length)
			_, err = w.writeReady(operation, w.state.scratch[:1])
			return err
		case length <= math.MaxUint8:
			w.state.scratch[0], w.state.scratch[1] = 0xd9, byte(length)
			_, err = w.writeReady(operation, w.state.scratch[:2])
			return err
		case length <= math.MaxUint16:
			w.state.scratch[0] = 0xda
			binary.BigEndian.PutUint16(w.state.scratch[1:3], uint16(length))
			_, err = w.writeReady(operation, w.state.scratch[:3])
			return err
		default:
			w.state.scratch[0] = 0xdb
			binary.BigEndian.PutUint32(w.state.scratch[1:5], uint32(length))
			_, err = w.writeReady(operation, w.state.scratch[:5])
			return err
		}
	}

	switch {
	case length <= math.MaxUint8:
		w.state.scratch[0], w.state.scratch[1] = 0xc4, byte(length)
		_, err = w.writeReady(operation, w.state.scratch[:2])
		return err
	case length <= math.MaxUint16:
		w.state.scratch[0] = 0xc5
		binary.BigEndian.PutUint16(w.state.scratch[1:3], uint16(length))
		_, err = w.writeReady(operation, w.state.scratch[:3])
		return err
	default:
		w.state.scratch[0] = 0xc6
		binary.BigEndian.PutUint32(w.state.scratch[1:5], uint32(length))
		_, err = w.writeReady(operation, w.state.scratch[:5])
		return err
	}
}

func (w *Writer) writeStringChunks(operation string, dst io.StringWriter, value string) (err error) {
	if len(value) <= payloadBufferSize {
		var n int
		n, err = dst.WriteString(value)
		if err == nil && n == len(value) {
			return nil
		}

		if err == nil {
			err = io.ErrShortWrite
		}

		return w.destinationError(operation, err)
	}

	for len(value) > 0 {
		var (
			size = len(value)
			n    int
		)

		if size > payloadBufferSize {
			size = payloadBufferSize
		}

		n, err = dst.WriteString(value[:size])
		if err == nil && n != size {
			err = io.ErrShortWrite
		}

		if err != nil {
			return w.destinationError(operation, err)
		}

		value = value[size:]
	}
	return nil
}

func (w *Writer) encodeFrom(operation string, length uint64, src io.Reader, isString bool) (n uint64, err error) {
	if err = w.ready(); err != nil {
		return 0, err
	}

	if length > math.MaxUint32 {
		return 0, ErrOverflow
	}

	if length > 0 && src == nil {
		return 0, ErrInvalidArgument
	}

	if w.state.bufferWriter != nil {
		w.writeBufferPayloadHeader(length, isString)
	} else if err = w.writePayloadHeaderReady(operation, length, isString); err != nil {
		return 0, err
	}

	return w.copyPayloadFrom(operation, length, src)
}

func (w *Writer) copyPayloadFrom(operation string, remaining uint64, src io.Reader) (n uint64, err error) {
	var (
		read    int
		written int
		empty   int
		readErr error
		chunk   []byte
	)

	for remaining > 0 {
		chunk = w.payloadBuffer(payloadBufferSize)
		if remaining < uint64(len(chunk)) {
			chunk = chunk[:int(remaining)]
		}

		read, readErr = src.Read(chunk)
		if read > 0 {
			written, err = w.write(operation, chunk[:read])
			n += uint64(written)
			if err != nil {
				return n, err
			}

			remaining -= uint64(read)
			empty = 0
		}

		if errors.Is(readErr, io.EOF) {
			if remaining == 0 {
				return n, nil
			}

			readErr = io.ErrUnexpectedEOF
		}

		if readErr != nil {
			return n, w.sourceError(operation, readErr)
		}

		if read == 0 {
			empty++
			if empty == maximumConsecutiveEmptyReads {
				return n, w.sourceError(operation, io.ErrNoProgress)
			}
		}
	}
	return n, nil
}

func (w *Writer) payloadBuffer(size int) (buffer []byte) {
	if size <= 0 {
		return nil
	}

	var buf = w.state.buffer
	if len(buf) < size {
		buf = make([]byte, size)
		w.state.buffer = buf
	}

	return buf[:size]
}

func (w *Writer) sourceError(operation string, err error) (out error) {
	w.state.err = fmt.Errorf("messagepack: %s source: %w", operation, err)
	return w.state.err
}

func (w *Writer) destinationError(operation string, err error) (out error) {
	w.state.err = fmt.Errorf("messagepack: %s destination: %w", operation, err)
	return w.state.err
}

func (w *Writer) ready() (err error) {
	if w.state == nil {
		return ErrUninitialized
	}

	if w.state.err != nil {
		return w.state.err
	}

	if w.state.writer == nil {
		return ErrUninitialized
	}

	return nil
}

func (w *Writer) writeByte(operation string, value byte) (err error) {
	if err = w.ready(); err != nil {
		return err
	}

	if w.state.bufferWriter != nil {
		_ = w.state.bufferWriter.WriteByte(value)
		return nil
	}

	w.state.scratch[0] = value
	var n int
	n, err = w.state.writer.Write(w.state.scratch[:1])
	if err == nil && n == 1 {
		return nil
	}

	if err == nil {
		err = io.ErrShortWrite
	}

	return w.destinationError(operation, err)
}

func (w *Writer) write(operation string, src []byte) (n int, err error) {
	if err = w.ready(); err != nil {
		return 0, err
	}

	if w.state.bufferWriter != nil {
		n, _ = w.state.bufferWriter.Write(src)
		return n, nil
	}

	n, err = w.state.writer.Write(src)
	if err == nil && n == len(src) {
		return n, nil
	}

	if err == nil {
		err = io.ErrShortWrite
	}

	return n, w.destinationError(operation, err)
}

func (w *Writer) writeReady(operation string, src []byte) (n int, err error) {
	n, err = w.state.writer.Write(src)
	if err == nil && n == len(src) {
		return n, nil
	}

	if err == nil {
		err = io.ErrShortWrite
	}

	return n, w.destinationError(operation, err)
}

// writeEncoded emits cached wire fragments using the same bounded output requests.
func (w *Writer) writeEncoded(src []byte) (err error) {
	if err = w.ready(); err != nil {
		return err
	}

	if w.state.bufferWriter != nil {
		_, _ = w.state.bufferWriter.Write(src)
		return nil
	}

	for len(src) > 0 {
		var size = len(src)
		if size > payloadBufferSize {
			size = payloadBufferSize
		}

		if _, err = w.writeReady("encode cached prefix", src[:size]); err != nil {
			return err
		}

		src = src[size:]
	}
	return nil
}
