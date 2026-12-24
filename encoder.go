package messagepack

import (
	"bytes"
	"fmt"
	"io"
	"reflect"
)

// NewEncoder attaches an Encoder to w without taking ownership or buffering output.
// A nil interface leaves the Encoder unattached.
func NewEncoder(w io.Writer) (out *Encoder) {
	var e Encoder
	e.reflected.writer.resetWithState(&e.writerState, w)
	return &e
}

// Encoder writes Go values to a caller-owned writer, preferring Encodee hooks.
// Reflection encoding reuses instance-owned scratch and cached per-type handlers.
// Its zero value is unattached. Encoding failures are terminal;
// instances must not be copied after first use or used concurrently.
type Encoder struct {
	reflected   reflectedEncoder
	writerState writerState
	stage       *bytes.Buffer
	closed      bool
}

// Encode uses Encodee when available and otherwise reflects supported Go values.
// Unsupported root kinds return ErrUnsupportedType without output or a terminal failure.
// Failures during encoding may leave partial output and prevent further encoding.
func (e *Encoder) Encode(value any) (err error) {
	if e.closed {
		return ErrClosed
	}

	if err = e.reflected.writer.ready(); err != nil {
		return err
	}

	var (
		s     = e.reflected.writer.state
		stage *bytes.Buffer
	)

	if s.bufferWriter == nil {
		stage = e.stage
		if stage == nil {
			stage = bytes.NewBuffer(make([]byte, 0, stageInitialSize))
			e.stage = stage
		} else {
			stage.Reset()
		}

		s.bufferWriter = stage
	}

	if hook, ok := value.(Encodee); ok {
		err = hook.EncodeMessagePack(e.reflected.writer)
	} else {
		var handled bool
		if handled, err = e.reflected.encodeConcrete(value, 0); !handled {
			var reflected = reflect.ValueOf(value)
			if reflected.IsValid() && !supportsReflection(reflected.Kind()) {
				if stage != nil && s.bufferWriter == stage {
					s.bufferWriter = nil
				}

				return ErrUnsupportedType
			}

			e.reflected.nonAddressable = false
			err = e.reflected.encode(reflected, 0)
		}
	}

	// A hook may have reset the writer and detached our stage.
	if stage != nil && s.bufferWriter == stage {
		s.bufferWriter = nil
		if stage.Len() > 0 {
			var (
				savedErr = s.err
				data     = stage.Bytes()
			)

			if len(data) <= payloadBufferSize {
				if n, writeErr := s.writer.Write(data); (writeErr != nil || n != len(data)) && savedErr == nil {
					e.recordWriteFailure(writeErr)
				}
			} else {
				e.flushLargeStage(data, savedErr)
			}

			stage.Reset()
		}
	}

	if s.err != nil {
		return s.err
	}

	if err != nil {
		s.err = fmt.Errorf("messagepack: encode value: %w", err)
		return s.err
	}

	return nil
}

func (e *Encoder) recordWriteFailure(err error) {
	if err == nil {
		err = io.ErrShortWrite
	}

	_ = e.reflected.writer.destinationError("encode value", err)
}

// Flush partial output even on failure, preserving the first writer error.
func (e *Encoder) flushLargeStage(data []byte, savedErr error) {
	var s = e.reflected.writer.state
	if err := e.reflected.writer.writeStagedBytes("encode value", data); err != nil && savedErr != nil {
		s.err = savedErr
	}
}

// Close releases the output and internal scratch without flushing or closing the output.
// It prevents further encoding; repeated calls return the stored encoding failure, if any.
func (e *Encoder) Close() (err error) {
	e.closed = true
	e.reflected.lastType = nil
	e.reflected.lastPlan = nil
	e.stage = nil
	if e.reflected.writer.state == nil {
		return nil
	}

	var s = e.reflected.writer.state
	s.writer = nil
	s.bufferWriter = nil
	s.buffer = nil
	return s.err
}
