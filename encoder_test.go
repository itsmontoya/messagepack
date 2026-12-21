package messagepack

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestEncoderEncodee(t *testing.T) {
	var (
		output = &encoderTestWriter{}
		e      = NewEncoder(output)
		value  = &encoderTestEncodee{encode: func(w Writer) (err error) {
			if err = w.EncodeArrayHeader(3); err != nil {
				return err
			}

			if err = w.EncodeString("id"); err != nil {
				return err
			}

			if err = w.EncodeUint64(42); err != nil {
				return err
			}

			return w.EncodeBytes([]byte{1, 2})
		}}
		want = []byte{0x93, 0xa2, 'i', 'd', 0x2a, 0xc4, 0x02, 0x01, 0x02}
		err  error
	)

	for count := 1; count <= 2; count++ {
		if err = e.Encode(value); err != nil {
			t.Fatal(err)
		}

		if value.calls != count || !bytes.Equal(output.data, bytes.Repeat(want, count)) {
			t.Fatalf("Encode call %d = (%x, %d dispatches)", count, output.data, value.calls)
		}
	}
	if output.flushes != 0 || output.closes != 0 {
		t.Fatal("Encode flushed or closed its output")
	}
}

func TestEncoderTypedNilEncodee(t *testing.T) {
	var (
		output bytes.Buffer
		value  *encoderTestEncodee
		err    = NewEncoder(&output).Encode(value)
	)

	if err != nil || !bytes.Equal(output.Bytes(), []byte{0xc0}) {
		t.Fatalf("Encode(typed nil) = (%x, %v), want (c0, nil)", output.Bytes(), err)
	}
}

func TestEncoderUnsupportedValues(t *testing.T) {
	tests := []struct {
		name  string
		value any
	}{
		{name: "channel", value: make(chan int)},
		{name: "function", value: func() {}},
		{name: "complex64", value: complex64(1)},
		{name: "complex128", value: complex128(1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				output = &encoderTestWriter{}
				e      = NewEncoder(output)
				value  = &encoderTestEncodee{encode: func(w Writer) (err error) { return w.EncodeBool(true) }}
				err    = e.Encode(tt.value)
			)

			if err != ErrUnsupportedType || output.writes != 0 {
				t.Fatalf("Encode(%T) = %v, writes %d", tt.value, err, output.writes)
			}

			if err = e.Encode(value); err != nil || value.calls != 1 || !bytes.Equal(output.data, []byte{0xc3}) {
				t.Fatalf("Encode after unsupported value = (%x, %v), dispatches %d", output.data, err, value.calls)
			}
		})
	}
}

func TestEncoderReflection(t *testing.T) {
	type identifier uint16
	type octet byte
	type score float32
	var (
		integer = 42
		tests   = []struct {
			name  string
			value any
			wire  []byte
		}{
			{name: "nil", wire: []byte{0xc0}},
			{name: "bool", value: true, wire: []byte{0xc3}},
			{name: "int", value: -1, wire: []byte{0xff}},
			{name: "int8", value: int8(-1), wire: []byte{0xff}},
			{name: "int16", value: int16(-1), wire: []byte{0xff}},
			{name: "int32", value: int32(-1), wire: []byte{0xff}},
			{name: "int64", value: int64(-1), wire: []byte{0xff}},
			{name: "uint", value: uint(42), wire: []byte{42}},
			{name: "uint8", value: uint8(42), wire: []byte{42}},
			{name: "uint16", value: uint16(42), wire: []byte{42}},
			{name: "uint32", value: uint32(42), wire: []byte{42}},
			{name: "uint64", value: uint64(42), wire: []byte{42}},
			{name: "uintptr", value: uintptr(42), wire: []byte{42}},
			{name: "named integer", value: identifier(42), wire: []byte{42}},
			{name: "float32", value: float32(1.5), wire: []byte{0xca, 0x3f, 0xc0, 0, 0}},
			{name: "float32 signaling NaN", value: math.Float32frombits(0x7f800001), wire: []byte{0xca, 0x7f, 0x80, 0, 1}},
			{name: "addressable float32 signaling NaN", value: &struct{ F float32 }{F: math.Float32frombits(0x7f800001)}, wire: []byte{0x81, 0xa1, 'F', 0xca, 0x7f, 0x80, 0, 1}},
			{name: "addressable named float32 signaling NaN", value: &struct{ F score }{F: score(math.Float32frombits(0x7f800001))}, wire: []byte{0x81, 0xa1, 'F', 0xca, 0x7f, 0x80, 0, 1}},
			{name: "float64", value: 1.5, wire: []byte{0xcb, 0x3f, 0xf8, 0, 0, 0, 0, 0, 0}},
			{name: "string", value: "id", wire: []byte{0xa2, 'i', 'd'}},
			{name: "bytes", value: []byte{1, 2}, wire: []byte{0xc4, 2, 1, 2}},
			{name: "named bytes", value: []octet{1, 2}, wire: []byte{0xc4, 2, 1, 2}},
			{name: "nil bytes", value: []byte(nil), wire: []byte{0xc4, 0}},
			{name: "array", value: [2]int{1, -1}, wire: []byte{0x92, 1, 0xff}},
			{name: "slice", value: []int{1, -1}, wire: []byte{0x92, 1, 0xff}},
			{name: "nil slice", value: []int(nil), wire: []byte{0xc0}},
			{name: "empty slice", value: []int{}, wire: []byte{0x90}},
			{name: "map", value: map[string]int{"id": 42}, wire: []byte{0x81, 0xa2, 'i', 'd', 42}},
			{name: "nil map", value: map[string]int(nil), wire: []byte{0xc0}},
			{name: "empty map", value: map[string]int{}, wire: []byte{0x80}},
			{name: "pointer", value: &integer, wire: []byte{42}},
			{name: "nil pointer", value: (*int)(nil), wire: []byte{0xc0}},
			{name: "struct", value: struct {
				ID     int
				hidden chan int
			}{ID: 42}, wire: []byte{0x81, 0xa2, 'I', 'D', 42}},
			{name: "nested", value: []any{map[string][]bool{"ok": {true}}}, wire: []byte{0x91, 0x81, 0xa2, 'o', 'k', 0x91, 0xc3}},
		}
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				output bytes.Buffer
				err    = NewEncoder(&output).Encode(tt.value)
			)

			if err != nil || !bytes.Equal(output.Bytes(), tt.wire) {
				t.Fatalf("Encode(%T) = (%x, %v), want %x", tt.value, output.Bytes(), err, tt.wire)
			}
		})
	}
}

func TestEncoderReflectionNestedHook(t *testing.T) {
	var (
		output bytes.Buffer
		value  = &struct{ Value encoderTestEncodee }{
			Value: encoderTestEncodee{encode: func(w Writer) (err error) { return w.EncodeBool(true) }},
		}
		want = []byte{0x81, 0xa5, 'V', 'a', 'l', 'u', 'e', 0xc3}
		err  = NewEncoder(&output).Encode(value)
	)

	if err != nil || value.Value.calls != 1 || !bytes.Equal(output.Bytes(), want) {
		t.Fatalf("Encode nested hook = (%x, %v), calls %d", output.Bytes(), err, value.Value.calls)
	}
}

func TestEncoderReflectionCachedHookAddressability(t *testing.T) {
	var (
		value = struct{ Value encoderTestEncodee }{
			Value: encoderTestEncodee{encode: func(w Writer) (err error) { return w.EncodeBool(true) }},
		}
		output bytes.Buffer
		e      = NewEncoder(&output)
		prefix = []byte{0x81, 0xa5, 'V', 'a', 'l', 'u', 'e'}
		err    error
	)

	if err = e.Encode(value); err != nil || value.Value.calls != 0 || !bytes.Equal(output.Bytes(), append(prefix, 0x80)) {
		t.Fatalf("unaddressable hook field = (%x, %v), calls %d", output.Bytes(), err, value.Value.calls)
	}

	output.Reset()
	if err = e.Encode(&value); err != nil || value.Value.calls != 1 || !bytes.Equal(output.Bytes(), append(prefix, 0xc3)) {
		t.Fatalf("addressable cached hook field = (%x, %v), calls %d", output.Bytes(), err, value.Value.calls)
	}
}

func TestEncoderReflectionWarmedAllocations(t *testing.T) {
	type score float32
	tests := []struct {
		name  string
		value any
	}{
		{name: "scalars", value: &struct {
			ID     uint64
			Count  int64
			Active bool
			Ratio  float64
		}{ID: 42, Count: -3, Active: true, Ratio: 1.5}},
		{name: "mixed", value: &struct {
			Name    string
			Payload []byte
			Samples [2]int64
		}{Name: "Ada", Payload: []byte{1, 2}, Samples: [2]int64{-1, 2}}},
		{name: "nested", value: &struct{ Child struct{ ID uint64 } }{Child: struct{ ID uint64 }{ID: 42}}},
		{name: "float32", value: &struct{ Score float32 }{Score: math.Float32frombits(0x7f800001)}},
		{name: "named float32", value: &struct{ Score score }{Score: score(math.Float32frombits(0x7f800001))}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				e   = NewEncoder(io.Discard)
				err error
			)

			if err = e.Encode(tt.value); err != nil {
				t.Fatal(err)
			}

			var allocs = testing.AllocsPerRun(100, func() {
				err = e.Encode(tt.value)
			})
			if err != nil || allocs != 0 {
				t.Fatalf("warmed struct Encode = %v, %.0f allocations, want zero", err, allocs)
			}
		})
	}
}

func TestEncoderReflectionCachedPrefixes(t *testing.T) {
	tests := []struct {
		name       string
		count      int
		nameLength int
	}{
		{name: "empty"},
		{name: "one field", count: 1},
		{name: "fixmap maximum", count: 15},
		{name: "map16", count: 16},
		{name: "fixstr maximum", count: 1, nameLength: 31},
		{name: "str8", count: 1, nameLength: 32},
		{name: "str16", count: 1, nameLength: 256},
		{name: "str32 and chunking", count: 1, nameLength: 65536},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				fields   = make([]reflect.StructField, tt.count)
				output   = &encoderTestWriter{}
				expected bytes.Buffer
				writer   = NewWriter(&expected)
				err      error
			)

			for index := range fields {
				var name = fmt.Sprintf("Field%d", index)
				if tt.nameLength > 0 {
					name = strings.Repeat("K", tt.nameLength)
				}

				fields[index] = reflect.StructField{Name: name, Type: reflect.TypeFor[uint64]()}
			}
			var value = reflect.New(reflect.StructOf(fields))
			if err = writer.EncodeMapHeader(uint32(tt.count)); err != nil {
				t.Fatal(err)
			}

			for index, field := range fields {
				value.Elem().Field(index).SetUint(uint64(index + 1))
				if err = writer.EncodeString(field.Name); err != nil {
					t.Fatal(err)
				}

				if err = writer.EncodeUint64(uint64(index + 1)); err != nil {
					t.Fatal(err)
				}
			}
			var e = NewEncoder(output)
			for iteration := 0; iteration < 2; iteration++ {
				output.data = output.data[:0]
				if err = e.Encode(value.Interface()); err != nil {
					t.Fatal(err)
				}

				if !bytes.Equal(output.data, expected.Bytes()) || output.maxRequest > payloadBufferSize {
					t.Fatalf("cached output differs from typed encoding; max request %d", output.maxRequest)
				}
			}
		})
	}
}

func TestEncoderReflectionCachedPrefixFailures(t *testing.T) {
	var failure = errors.New("test: cached prefix failure")
	tests := []struct {
		name    string
		limit   int
		err     error
		wantErr error
	}{
		{name: "short write", limit: 3, wantErr: io.ErrShortWrite},
		{name: "partial error", limit: 2, err: failure, wantErr: failure},
		{name: "full prefix error", limit: 7, err: failure, wantErr: failure},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				output = &encoderTestWriter{limited: true, limit: tt.limit, err: tt.err}
				e      = NewEncoder(output)
				hook   = &encoderTestEncodee{encode: func(w Writer) (err error) { return w.EncodeBool(true) }}
				first  = e.Encode(&struct{ Value *encoderTestEncodee }{Value: hook})
				err    error
			)

			if !errors.Is(first, tt.wantErr) || output.writes != 1 || hook.calls != 0 || len(output.data) != tt.limit {
				t.Fatalf("prefix Encode = %v, writes %d, dispatches %d, bytes %x", first, output.writes, hook.calls, output.data)
			}

			if err = e.Encode(hook); err != first || output.writes != 1 || hook.calls != 0 {
				t.Fatalf("terminal Encode = %v, writes %d, dispatches %d", err, output.writes, hook.calls)
			}

			if err = e.Close(); err != first || output.closes != 0 || output.flushes != 0 {
				t.Fatalf("Close = %v, closes %d, flushes %d", err, output.closes, output.flushes)
			}
		})
	}
}

func TestEncoderReflectionReusedContext(t *testing.T) {
	var (
		output bytes.Buffer
		e      = NewEncoder(&output)
		value  = struct{ ID uint64 }{ID: 1}
		err    error
	)

	if err = e.Encode(&value); err != nil {
		t.Fatal(err)
	}

	value.ID = 42
	if err = e.Encode(&value); err != nil {
		t.Fatal(err)
	}

	if err = e.Encode(true); err != nil {
		t.Fatal(err)
	}

	if err = e.Encode(&struct{ Name string }{Name: "Ada"}); err != nil {
		t.Fatal(err)
	}

	var want = []byte{0x81, 0xa2, 'I', 'D', 1, 0x81, 0xa2, 'I', 'D', 42, 0xc3, 0x81, 0xa4, 'N', 'a', 'm', 'e', 0xa3, 'A', 'd', 'a'}
	if !bytes.Equal(output.Bytes(), want) {
		t.Fatalf("reused context output = %x, want %x", output.Bytes(), want)
	}
}

func TestEncoderReflectionFailuresAreTerminal(t *testing.T) {
	var (
		cycle = make([]any, 1)
		tests = []struct {
			name    string
			value   any
			wantErr error
		}{
			{name: "unsupported child", value: []any{42, make(chan int)}, wantErr: ErrUnsupportedType},
			{name: "cycle", value: cycle, wantErr: ErrLimitExceeded},
		}
	)

	cycle[0] = cycle
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				output = &encoderTestWriter{}
				e      = NewEncoder(output)
				first  = e.Encode(tt.value)
				writes = output.writes
				err    error
			)

			if first != tt.wantErr || writes == 0 {
				t.Fatalf("Encode = %v, writes %d, want %v after output", first, writes, tt.wantErr)
			}

			if err = e.Encode(true); err != first || output.writes != writes {
				t.Fatalf("terminal Encode = %v, writes %d", err, output.writes)
			}

			if err = e.Close(); err != first {
				t.Fatalf("Close = %v, want %v", err, first)
			}
		})
	}
}

func TestEncoderReflectionDestinationFailure(t *testing.T) {
	var (
		destinationFailure = errors.New("test: reflection destination failure")
		output             = &encoderTestWriter{err: destinationFailure}
		e                  = NewEncoder(output)
		first              = e.Encode(true)
		writes             = output.writes
		err                error
	)

	if !errors.Is(first, destinationFailure) || first == destinationFailure {
		t.Fatalf("Encode = %v, want wrapped destination failure", first)
	}

	if err = e.Encode(true); err != first || output.writes != writes {
		t.Fatalf("terminal Encode = %v, writes %d", err, output.writes)
	}
}

func TestEncoderFailuresAreTerminal(t *testing.T) {
	var (
		customFailure      = errors.New("test: custom encoding failure")
		destinationFailure = errors.New("test: destination failure")
		tests              = []struct {
			name       string
			encode     func(w Writer) (err error)
			limit      int
			limited    bool
			outputErr  error
			wantErr    error
			wantWire   []byte
			wantWrites int
		}{
			{
				name: "custom before output",
				encode: func(w Writer) (err error) {
					return customFailure
				},
				wantErr: customFailure,
			},
			{
				name: "custom after output",
				encode: func(w Writer) (err error) {
					if err = w.EncodeArrayHeader(1); err != nil {
						return err
					}

					return customFailure
				},
				wantErr: customFailure, wantWire: []byte{0x91}, wantWrites: 1,
			},
			{
				name: "destination failure",
				encode: func(w Writer) (err error) {
					return w.EncodeUint64(128)
				},
				limited: true, outputErr: destinationFailure, wantErr: destinationFailure, wantWrites: 1,
			},
			{
				name: "short write",
				encode: func(w Writer) (err error) {
					return w.EncodeUint64(128)
				},
				limited: true, limit: 1, wantErr: io.ErrShortWrite, wantWire: []byte{0xcc}, wantWrites: 1,
			},
			{
				name: "ignored destination failure",
				encode: func(w Writer) (err error) {
					_ = w.EncodeUint64(128)
					return nil
				},
				limited: true, outputErr: destinationFailure, wantErr: destinationFailure, wantWrites: 1,
			},
			{
				name: "destination failure before custom failure",
				encode: func(w Writer) (err error) {
					_ = w.EncodeUint64(128)
					return customFailure
				},
				limited: true, outputErr: destinationFailure, wantErr: destinationFailure, wantWrites: 1,
			},
			{
				name: "source failure",
				encode: func(w Writer) (err error) {
					_, err = w.EncodeStringFrom(2, strings.NewReader("a"))
					return err
				},
				wantErr: io.ErrUnexpectedEOF, wantWire: []byte{0xa2, 'a'}, wantWrites: 2,
			},
		}
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				output = &encoderTestWriter{limited: tt.limited, limit: tt.limit, err: tt.outputErr}
				e      = NewEncoder(output)
				value  = &encoderTestEncodee{encode: tt.encode}
				later  = &encoderTestEncodee{encode: func(w Writer) (err error) { return w.EncodeNil() }}
				first  = e.Encode(value)
				err    error
			)

			if !errors.Is(first, tt.wantErr) || first == tt.wantErr {
				t.Fatalf("Encode error = %v, want context wrapping %v", first, tt.wantErr)
			}

			if err = e.Encode(later); err != first || later.calls != 0 {
				t.Fatalf("later Encode = %v, dispatches %d, want stored error without dispatch", err, later.calls)
			}

			if output.writes != tt.wantWrites || !bytes.Equal(output.data, tt.wantWire) {
				t.Fatalf("failed output = (%x, %d writes), want (%x, %d)", output.data, output.writes, tt.wantWire, tt.wantWrites)
			}

			for count := 0; count < 2; count++ {
				if err = e.Close(); err != first {
					t.Fatalf("Close = %v, want stored error %v", err, first)
				}
			}
			if output.flushes != 0 || output.closes != 0 {
				t.Fatal("failed Encoder flushed or closed its output")
			}
		})
	}
}

func TestEncoderCloseLeavesOutputOpen(t *testing.T) {
	var (
		output = &encoderTestWriter{}
		e      = NewEncoder(output)
		value  = &encoderTestEncodee{encode: func(w Writer) (err error) { return w.EncodeBool(true) }}
		err    = e.Encode(value)
		n      int
	)

	if err != nil {
		t.Fatal(err)
	}

	for count := 0; count < 2; count++ {
		if err = e.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err = e.Encode(value); err != ErrClosed || value.calls != 1 || output.writes != 1 {
		t.Fatalf("Encode after Close = %v, dispatches %d, writes %d", err, value.calls, output.writes)
	}

	if output.flushes != 0 || output.closes != 0 {
		t.Fatal("Close flushed or closed the caller-owned output")
	}

	n, err = output.Write([]byte{0xc0})
	if err != nil || n != 1 || !bytes.Equal(output.data, []byte{0xc3, 0xc0}) {
		t.Fatalf("caller output after Close = (%x, %d, %v)", output.data, n, err)
	}
}

func TestEncoderUninitialized(t *testing.T) {
	tests := []struct {
		name  string
		build func() (e *Encoder)
	}{
		{name: "zero value", build: func() (e *Encoder) { return &Encoder{} }},
		{name: "nil constructor", build: func() (e *Encoder) { return NewEncoder(nil) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				e     = tt.build()
				value = &encoderTestEncodee{encode: func(w Writer) (err error) { return w.EncodeNil() }}
				err   = e.Encode(value)
			)

			if err != ErrUninitialized || value.calls != 0 {
				t.Fatalf("unattached Encode = %v, dispatches %d", err, value.calls)
			}

			if err = e.Close(); err != nil {
				t.Fatal(err)
			}

			if err = e.Encode(value); err != ErrClosed || value.calls != 0 {
				t.Fatalf("closed Encode = %v, dispatches %d", err, value.calls)
			}
		})
	}
}

func TestEncoderReflectionMapHookAddressability(t *testing.T) {
	type holder struct {
		Value encoderTestEncodee
	}
	var (
		output bytes.Buffer
		e      = NewEncoder(&output)
		calls  int
		hook   = encoderTestEncodee{encode: func(w Writer) (err error) {
			calls++
			return w.EncodeBool(true)
		}}
		err error
	)

	if err = e.Encode(map[string]holder{"k": {Value: hook}}); err != nil || calls != 0 {
		t.Fatalf("map value hook = %v, calls %d, want (nil, 0)", err, calls)
	}

	output.Reset()
	if err = e.Encode(map[string]*holder{"k": {Value: hook}}); err != nil || calls != 1 {
		t.Fatalf("map pointer hook = %v, calls %d, want (nil, 1)", err, calls)
	}

	output.Reset()
	if err = e.Encode(map[string][]holder{"k": {{Value: hook}}}); err != nil || calls != 2 {
		t.Fatalf("map slice hook = %v, calls %d, want (nil, 2)", err, calls)
	}
}

func TestEncoderReflectionInterfaceDepthParity(t *testing.T) {
	type myAny any

	var (
		buildAnySlice = func(levels int, leaf any) (out any) {
			out = leaf
			for index := 0; index < levels; index++ {
				out = []any{out}
			}

			return out
		}
		buildMyAnySlice = func(levels int, leaf any) (out any) {
			var current myAny = leaf
			for index := 0; index < levels; index++ {
				current = []myAny{current}
			}

			return current
		}
		buildMapStringAny = func(levels int, leaf any) (out any) {
			out = leaf
			for index := 0; index < levels; index++ {
				out = map[string]any{"k": out}
			}

			return out
		}
		buildMapStringMyAny = func(levels int, leaf any) (out any) {
			var current myAny = leaf
			for index := 0; index < levels; index++ {
				current = map[string]myAny{"k": current}
			}

			return current
		}
		buildMapAnyAny = func(levels int, leaf any) (out any) {
			out = leaf
			for index := 0; index < levels; index++ {
				var key any = "k"
				if index == 0 && leaf == nil {
					key = nil
				}

				out = map[any]any{key: out}
			}

			return out
		}
		buildMapMyAnyMyAny = func(levels int, leaf any) (out any) {
			var current myAny = leaf
			for index := 0; index < levels; index++ {
				var key myAny = "k"
				if index == 0 && leaf == nil {
					key = nil
				}

				current = map[myAny]myAny{key: current}
			}

			return current
		}
		maxLevels = maximumReflectionDepth / 2
		tests     = []struct {
			name    string
			fast    any
			generic any
			wantErr error
		}{
			{name: "[]any max non-nil", fast: buildAnySlice(maxLevels-1, 1), generic: buildMyAnySlice(maxLevels-1, 1)},
			{name: "[]any over non-nil", fast: buildAnySlice(maxLevels, 1), generic: buildMyAnySlice(maxLevels, 1), wantErr: ErrLimitExceeded},
			{name: "[]any max nil", fast: buildAnySlice(maxLevels, nil), generic: buildMyAnySlice(maxLevels, nil)},
			{name: "[]any over nil", fast: buildAnySlice(maxLevels+1, nil), generic: buildMyAnySlice(maxLevels+1, nil), wantErr: ErrLimitExceeded},
			{name: "map[string]any max non-nil", fast: buildMapStringAny(maxLevels-1, 1), generic: buildMapStringMyAny(maxLevels-1, 1)},
			{name: "map[string]any over non-nil", fast: buildMapStringAny(maxLevels, 1), generic: buildMapStringMyAny(maxLevels, 1), wantErr: ErrLimitExceeded},
			{name: "map[string]any max nil", fast: buildMapStringAny(maxLevels, nil), generic: buildMapStringMyAny(maxLevels, nil)},
			{name: "map[any]any max non-nil", fast: buildMapAnyAny(maxLevels-1, 1), generic: buildMapMyAnyMyAny(maxLevels-1, 1)},
			{name: "map[any]any over non-nil", fast: buildMapAnyAny(maxLevels, 1), generic: buildMapMyAnyMyAny(maxLevels, 1), wantErr: ErrLimitExceeded},
			{name: "map[any]any max nil key and value", fast: buildMapAnyAny(maxLevels, nil), generic: buildMapMyAnyMyAny(maxLevels, nil)},
			{name: "map[any]any over nil", fast: buildMapAnyAny(maxLevels+1, nil), generic: buildMapMyAnyMyAny(maxLevels+1, nil), wantErr: ErrLimitExceeded},
		}
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				fastBuf    bytes.Buffer
				genericBuf bytes.Buffer
				fastErr    = NewEncoder(&fastBuf).Encode(tt.fast)
				genericErr = NewEncoder(&genericBuf).Encode(tt.generic)
			)

			if fastErr != tt.wantErr || genericErr != tt.wantErr {
				t.Fatalf("Encode fast=%v generic=%v, want %v", fastErr, genericErr, tt.wantErr)
			}

			if tt.wantErr == nil && !bytes.Equal(fastBuf.Bytes(), genericBuf.Bytes()) {
				t.Fatalf("wire mismatch between fast and generic interface paths")
			}
		})
	}
}

func TestEncoderCloseReleasesBufferWriter(t *testing.T) {
	var (
		output bytes.Buffer
		e      = NewEncoder(&output)
		err    error
	)

	if err = e.Encode("hello"); err != nil {
		t.Fatal(err)
	}

	if e.reflected.writer.state.bufferWriter != &output {
		t.Fatal("expected bufferWriter to reference attached buffer before Close")
	}

	if err = e.Close(); err != nil {
		t.Fatal(err)
	}

	if e.reflected.writer.state.writer != nil || e.reflected.writer.state.bufferWriter != nil {
		t.Fatal("Close retained writer or bufferWriter reference")
	}
}

func TestEncoderPublicMethods(t *testing.T) {
	var (
		typ  = reflect.TypeOf(&Encoder{})
		want = []string{"Close", "Encode"}
	)

	if typ.NumMethod() != len(want) {
		t.Fatalf("Encoder exposes %d methods, want %v", typ.NumMethod(), want)
	}

	for index, name := range want {
		if typ.Method(index).Name != name {
			t.Fatalf("Encoder method %d = %s, want %s", index, typ.Method(index).Name, name)
		}
	}
}
