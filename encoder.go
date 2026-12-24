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
		state     = e.reflected.writer.state
		stage     = e.beginStage()
		supported bool
	)

	supported, err = e.encodeValue(value)
	e.finishStage(stage, supported)
	if !supported {
		return ErrUnsupportedType
	}

	if state.err != nil {
		return state.err
	}

	if err != nil {
		state.err = fmt.Errorf("messagepack: encode value: %w", err)
		return state.err
	}

	return nil
}

func (e *Encoder) encodeValue(value any) (supported bool, err error) {
	if encodee, ok := value.(Encodee); ok {
		return true, encodee.EncodeMessagePack(e.reflected.writer)
	}

	var handled bool
	if handled, err = e.reflected.encodeConcrete(value); handled {
		return true, err
	}

	var reflected = reflect.ValueOf(value)
	if reflected.IsValid() && !supportsReflection(reflected.Kind()) {
		return false, ErrUnsupportedType
	}

	e.reflected.nonAddressable = false
	return true, e.reflected.encode(reflected, 0)
}

func (e *Encoder) beginStage() (out *bytes.Buffer) {
	var state = e.reflected.writer.state
	if state.bufferWriter != nil {
		return nil
	}

	if e.stage == nil {
		e.stage = bytes.NewBuffer(make([]byte, 0, stageInitialSize))
	} else {
		e.stage.Reset()
	}

	state.bufferWriter = e.stage
	return e.stage
}

func (e *Encoder) finishStage(stage *bytes.Buffer, supported bool) {
	var state = e.reflected.writer.state
	if stage == nil || state.bufferWriter != stage {
		return
	}

	state.bufferWriter = nil
	if !supported || stage.Len() == 0 {
		return
	}

	var (
		savedErr = state.err
		data     = stage.Bytes()
	)

	if len(data) <= payloadBufferSize {
		e.writeSmallStage(data, savedErr)
	} else if flushErr := e.reflected.writer.writeStagedBytes("encode value", data); flushErr != nil && savedErr != nil {
		state.err = savedErr
	}

	stage.Reset()
}

func (e *Encoder) writeSmallStage(data []byte, savedErr error) {
	var n, err = e.reflected.writer.state.writer.Write(data)
	if savedErr != nil || (err == nil && n == len(data)) {
		return
	}

	if err == nil {
		err = io.ErrShortWrite
	}

	_ = e.reflected.writer.destinationError("encode value", err)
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
