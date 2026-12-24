package messagepack

import (
	"bytes"
	"errors"
	"io"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestReflectedEncoderOversizedContainerHeader(t *testing.T) {
	if math.MaxInt <= math.MaxUint32 {
		t.Skip("int cannot represent a length above the wire limit")
	}

	var (
		length = uint64(math.MaxUint32) + 1
		dst    bytes.Buffer
		e      = reflectedEncoder{writer: *NewWriter(&dst)}
	)

	if err := e.encodeSliceHeader(int(length), 0, true); !errors.Is(err, ErrOverflow) || dst.Len() != 0 {
		t.Fatalf("array header = %v, wrote %d bytes", err, dst.Len())
	}

	e.writer.Reset(&dst)
	if err := e.encodeMapHeader(int(length), 0, true); !errors.Is(err, ErrOverflow) || dst.Len() != 0 {
		t.Fatalf("map header = %v, wrote %d bytes", err, dst.Len())
	}
}

func TestReflectedEncoderEmptyStructGrowsFullBuffer(t *testing.T) {
	var (
		dst   bytes.Buffer
		e     = reflectedEncoder{writer: *NewWriter(&dst)}
		value = reflect.ValueOf(struct{}{})
		plan  = loadReflectionPlan(value.Type())
		out   *bytes.Buffer
		data  []byte
		pos   int
		err   error
	)

	if out, data, pos, err = e.encodeStructBufferInto(&dst, nil, 0, plan, value, 0); err != nil {
		t.Fatal(err)
	}

	if out != &dst || pos != 1 || data[0] != 0x80 {
		t.Fatalf("empty struct encoded %x, want empty map", data[:pos])
	}
}

func TestReflectedEncoderEmptyStructFlushError(t *testing.T) {
	var (
		dst   = &coverageStringWriter{failCall: 1, err: io.ErrClosedPipe}
		stage = bytes.NewBuffer(make([]byte, stageMaxSize))
		e     = reflectedEncoder{writer: *NewWriter(dst)}
		value = reflect.ValueOf(struct{}{})
		plan  = loadReflectionPlan(value.Type())
	)

	e.writer.state.bufferWriter = stage
	if _, _, _, err := e.encodeStructBufferInto(stage, nil, 0, plan, value, 0); !errors.Is(err, io.ErrClosedPipe) || dst.writes != 1 {
		t.Fatalf("flush = %v, writes = %d", err, dst.writes)
	}
}

func TestReflectedEncoderDynamicMapGrowth(t *testing.T) {
	var (
		key   = strings.Repeat("k", 512)
		value = map[string]any{key: int(-257)}
		dst   bytes.Buffer
		e     = reflectedEncoder{writer: *NewWriter(&dst)}
		got   map[string]int
	)

	if err := e.encodeBufferMapStringAny(value, 0); err != nil {
		t.Fatal(err)
	}

	if err := NewDecoder(&dst).Decode(&got); err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[key] != -257 || dst.Len() != 0 {
		t.Fatalf("got %v, %d trailing bytes", got, dst.Len())
	}
}

func TestReflectedEncoderDetachedDuringMapItem(t *testing.T) {
	var (
		buf  bytes.Buffer
		e    = reflectedEncoder{writer: *NewWriter(&buf)}
		hook = resetDuringEncodeHook{fn: func(w Writer) (err error) {
			e.writer = Writer{}
			return nil
		}}
	)

	if active, dst, err := e.encodeMapItem(&buf, hook, 0); !errors.Is(err, ErrUninitialized) || active != nil || dst != nil {
		t.Fatalf("detached encoder returned buffer %p, %d bytes, error %v", active, len(dst), err)
	}
}
