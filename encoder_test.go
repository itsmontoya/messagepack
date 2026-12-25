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

type (
	ptrBoolEncodee    bool
	ptrIntEncodee     int
	ptrUintEncodee    uint
	ptrFloat32Encodee float32
	ptrFloat64Encodee float64
	ptrStringEncodee  string
	ptrBytesEncodee   []byte
)

func (p *ptrBoolEncodee) EncodeMessagePack(w Writer) error    { return w.EncodeBool(bool(*p)) }
func (p *ptrIntEncodee) EncodeMessagePack(w Writer) error     { return w.EncodeInt64(int64(*p)) }
func (p *ptrUintEncodee) EncodeMessagePack(w Writer) error    { return w.EncodeUint64(uint64(*p)) }
func (p *ptrFloat32Encodee) EncodeMessagePack(w Writer) error { return w.EncodeFloat32(float32(*p)) }
func (p *ptrFloat64Encodee) EncodeMessagePack(w Writer) error { return w.EncodeFloat64(float64(*p)) }
func (p *ptrStringEncodee) EncodeMessagePack(w Writer) error  { return w.EncodeString(string(*p)) }
func (p *ptrBytesEncodee) EncodeMessagePack(w Writer) error   { return w.EncodeBytes(*p) }

type largeStageEncodee struct {
	size    int
	failErr error
}

func (l largeStageEncodee) EncodeMessagePack(w Writer) error {
	var data = bytes.Repeat([]byte{0x41}, l.size)
	if w.state.bufferWriter != nil {
		_, _ = w.state.bufferWriter.Write(data)
		if l.failErr != nil {
			w.state.err = l.failErr
		}

		return l.failErr
	}

	if err := w.EncodeBytes(data); err != nil {
		return err
	}

	return l.failErr
}

func TestEncoderCoverageEdges(t *testing.T) {
	t.Run("zero encoder close and unsupported types", func(t *testing.T) {
		var zero Encoder
		if err := zero.Close(); err != nil {
			t.Fatalf("zero Close = %v", err)
		}

		var (
			buf bytes.Buffer
			enc = NewEncoder(&buf)
		)

		for _, bad := range []any{make(chan int), func() {}, complex(1, 2)} {
			if err := enc.Encode(bad); !errors.Is(err, ErrUnsupportedType) {
				t.Fatalf("Encode(%T) = %v, want ErrUnsupportedType", bad, err)
			}
		}

		// Unsupported on generic writer clears staged bufferWriter.
		var genc = NewEncoder(&coverageStringWriter{})
		if err := genc.Encode(make(chan int)); !errors.Is(err, ErrUnsupportedType) {
			t.Fatalf("generic Encode(chan) = %v, want ErrUnsupportedType", err)
		}
	})

	t.Run("large staged flush and saved error", func(t *testing.T) {
		var (
			boom  = errors.New("stage flush failed")
			hook  = errors.New("hook failed")
			dst   = &coverageStringWriter{}
			enc   = NewEncoder(dst)
			value = largeStageEncodee{size: payloadBufferSize + 512}
		)

		if err := enc.Encode(value); err != nil {
			t.Fatalf("large stage ok = %v", err)
		}

		dst = &coverageStringWriter{failCall: 1, err: boom}
		enc = NewEncoder(dst)
		if err := enc.Encode(value); !errors.Is(err, boom) {
			t.Fatalf("large stage err = %v, want %v", err, boom)
		}

		dst = &coverageStringWriter{failCall: 1, accept: 2}
		enc = NewEncoder(dst)
		if err := enc.Encode(value); !errors.Is(err, io.ErrShortWrite) {
			t.Fatalf("large stage short = %v, want io.ErrShortWrite", err)
		}

		dst = &coverageStringWriter{failCall: 1, err: boom}
		enc = NewEncoder(dst)
		if err := enc.Encode(largeStageEncodee{size: payloadBufferSize + 512, failErr: hook}); !errors.Is(err, hook) {
			t.Fatalf("large stage savedErr = %v, want %v", err, hook)
		}
	})

	t.Run("non-addressable pointer-receiver scalar encodees", func(t *testing.T) {
		var (
			buf bytes.Buffer
			enc = NewEncoder(&buf)
		)

		for _, v := range []any{
			ptrBoolEncodee(true),
			ptrIntEncodee(-42),
			ptrUintEncodee(99),
			ptrFloat32Encodee(1.5),
			ptrFloat64Encodee(2.25),
			ptrStringEncodee("ok"),
			ptrBytesEncodee([]byte("bin")),
		} {
			buf.Reset()
			if err := enc.Encode(v); err != nil {
				t.Fatalf("Encode(%T) = %v", v, err)
			}
		}
	})

	t.Run("encodeAny all scalar and composite branches", func(t *testing.T) {
		var (
			buf    bytes.Buffer
			enc    = NewEncoder(&buf)
			anyMap = map[string]any{
				"nil":    nil,
				"bool":   true,
				"int":    int(-1),
				"int8":   int8(-2),
				"int16":  int16(-300),
				"int32":  int32(-40000),
				"int64":  int64(-1 << 40),
				"uint":   uint(1),
				"uint8":  uint8(200),
				"uint16": uint16(40000),
				"uint32": uint32(1 << 24),
				"uint64": uint64(1 << 40),
				"uptr":   uintptr(7),
				"f32":    float32(1.5),
				"f64":    float64(2.5),
				"str":    "hello",
				"bytes":  []byte("abc"),
				"sstr":   []string{"a", "b"},
				"sint":   []int{1, 2},
				"si64":   []int64{3, 4},
				"su64":   []uint64{5, 6},
				"sf64":   []float64{1.25},
				"sbool":  []bool{true, false},
				"sany":   []any{1, "two"},
				"mstr":   map[string]string{"a": "b"},
				"mint":   map[string]int{"a": 1},
				"mi64":   map[string]int64{"a": 2},
				"mu64":   map[string]uint64{"a": 3},
				"mf64":   map[string]float64{"a": 4.5},
				"mbool":  map[string]bool{"a": true},
				"many":   map[string]any{"a": "z"},
				"maa":    map[any]any{1: "one"},
			}
		)

		if err := enc.Encode(&anyMap); err != nil {
			t.Fatalf("Encode(anyMap) = %v", err)
		}

		// Also encode as []any to exercise encodeAny via slice elements.
		var sliceAny = make([]any, 0, len(anyMap))
		for _, v := range anyMap {
			sliceAny = append(sliceAny, v)
		}

		buf.Reset()
		if err := enc.Encode(&sliceAny); err != nil {
			t.Fatalf("Encode(sliceAny) = %v", err)
		}
	})

	t.Run("struct concrete slice fields and failing writer", func(t *testing.T) {
		type allSlices struct {
			S  []string
			I  []int
			I6 []int64
			U6 []uint64
			F6 []float64
			B  []bool
			A  []any
			By []byte
			M  map[string]int64
			F3 float32
		}

		var (
			value = allSlices{
				S:  []string{"a", strings.Repeat("b", 40), strings.Repeat("c", 300)},
				I:  []int{0, 1, -17, -100, -1000, -100000, 100000, math.MaxInt},
				I6: []int64{0, 1, -17, -100, -1000, -100000, 100000, -1 << 40},
				U6: []uint64{0, 42, 200, 40000, 1 << 24, 1 << 40},
				F6: []float64{1.25, -2.5, 3.75},
				B:  []bool{true, false, true},
				A:  []any{1, "x", nil},
				By: []byte("payload"),
				M:  map[string]int64{"k": 1},
				F3: 1.5,
			}
			buf bytes.Buffer
			enc = NewEncoder(&buf)
		)

		if err := enc.Encode(&value); err != nil {
			t.Fatalf("Encode(allSlices) = %v", err)
		}

		var (
			empty = allSlices{}
			dst   = &coverageStringWriter{}
		)

		enc = NewEncoder(dst)
		if err := enc.Encode(&empty); err != nil {
			t.Fatalf("Encode(empty allSlices) = %v", err)
		}

		if err := enc.Encode(&value); err != nil {
			t.Fatalf("staged Encode(allSlices) = %v", err)
		}

		// Force nil/fixed-array/map encoder paths and nested unsupported errors.
		type withArrayAndMap struct {
			Arr [2]int
			Map map[int]string
			Bad chan int
		}

		buf.Reset()
		enc = NewEncoder(&buf)
		if err := enc.Encode(&withArrayAndMap{Arr: [2]int{1, 2}, Map: map[int]string{1: "a"}}); !errors.Is(err, ErrUnsupportedType) {
			t.Fatalf("Encode(withArrayAndMap) = %v, want ErrUnsupportedType", err)
		}

		// Generic io.Writer error on concrete slice/map encode paths.
		var boom = errors.New("encode fail")
		for _, item := range []any{
			&value.S, &value.I, &value.I6, &value.U6, &value.F6, &value.B, &value.A,
			map[string]string{"a": "b"},
			map[string]int{"a": 1},
			map[string]int64{"a": 1},
			map[string]uint64{"a": 1},
			map[string]float64{"a": 1},
			map[string]bool{"a": true},
			map[string]any{"a": make(chan int)},
			map[any]any{1: 2},
		} {
			var gdst = &coverageStringWriter{failCall: 1, err: boom}
			if err := NewEncoder(gdst).Encode(item); err == nil {
				t.Fatalf("expected error encoding %T to failing writer", item)
			}
		}
	})

	t.Run("large concrete slice struct fields and staged flushes", func(t *testing.T) {
		type bigSlices struct {
			S  []string
			I  []int
			I6 []int64
			U6 []uint64
			F6 []float64
			B  []bool
		}

		var (
			bigS  = make([]string, 80)
			bigI  = make([]int, 80)
			bigI6 = make([]int64, 80)
			bigU6 = make([]uint64, 80)
			bigF6 = make([]float64, 80)
			bigB  = make([]bool, 80)
		)

		for index := 0; index < 80; index++ {
			switch index % 4 {
			case 0:
				bigS[index] = ""
			case 1:
				bigS[index] = "short"
			case 2:
				bigS[index] = strings.Repeat("m", 60)
			default:
				bigS[index] = strings.Repeat("L", 300)
			}

			bigI[index] = (index - 40) * 10000
			bigI6[index] = int64(index-40) * 10000000
			bigU6[index] = uint64(index) * 1000000
			bigF6[index] = float64(index)*0.25 - 5.0
			bigB[index] = index%2 == 0
		}

		bigI[0] = math.MinInt
		bigI[1] = math.MaxInt
		bigI6[0] = math.MinInt64
		bigI6[1] = math.MaxInt64
		bigU6[0] = 0
		bigU6[1] = 200
		bigU6[2] = 40000
		bigU6[3] = 1 << 24
		bigU6[4] = 1 << 40

		var value = bigSlices{S: bigS, I: bigI, I6: bigI6, U6: bigU6, F6: bigF6, B: bigB}
		var (
			buf bytes.Buffer
			enc = NewEncoder(&buf)
		)

		if err := enc.Encode(&value); err != nil {
			t.Fatalf("buffer bigSlices = %v", err)
		}

		// Non-pointer value triggers encodePlanned non-addressable slice paths.
		buf.Reset()
		if err := enc.Encode(value); err != nil {
			t.Fatalf("value bigSlices = %v", err)
		}

		// Generic writer forces repeated stage flushes across all slice helpers.
		var dst = &coverageStringWriter{}
		if err := NewEncoder(dst).Encode(&value); err != nil {
			t.Fatalf("generic bigSlices = %v", err)
		}

		// Failing generic writer at multiple write calls covers flush error branches.
		var boom = errors.New("stage fail")
		for failCall := 1; failCall <= 5; failCall++ {
			var fdst = &coverageStringWriter{failCall: failCall, err: boom}
			_ = NewEncoder(fdst).Encode(&value)
		}

		// Large map[string]any with varied keys/values on both buffer and generic writer.
		var bigAny = make(map[string]any, 40)
		for index := 0; index < 40; index++ {
			var k = fmt.Sprintf("k%02d-%s", index, strings.Repeat("x", (index%3)*20))
			switch index % 10 {
			case 0:
				bigAny[k] = nil
			case 1:
				bigAny[k] = index%2 == 0
			case 2:
				bigAny[k] = int64(index - 20)
			case 3:
				bigAny[k] = int64(-100000 * index)
			case 4:
				bigAny[k] = uint64(index * 40000)
			case 5:
				bigAny[k] = uint64(1 << 40)
			case 6:
				bigAny[k] = float32(1.5)
			case 7:
				bigAny[k] = float64(index) + 0.5
			case 8:
				bigAny[k] = strings.Repeat("s", (index%4)*100)
			default:
				bigAny[k] = []byte("bin")
			}
		}

		buf.Reset()
		if err := enc.Encode(&bigAny); err != nil {
			t.Fatalf("buffer bigAny = %v", err)
		}

		dst = &coverageStringWriter{}
		if err := NewEncoder(dst).Encode(&bigAny); err != nil {
			t.Fatalf("generic bigAny = %v", err)
		}

		// Named map types and non-addressable struct with concrete slices.
		type (
			namedMapSS map[string]string
			namedMapSI map[string]int
			namedMapAA map[any]any
		)

		for _, v := range []any{
			namedMapSS{"a": "b"},
			namedMapSI{"a": 1},
			namedMapAA{"a": 1},
			&bigS, &bigI, &bigI6, &bigU6, &bigF6, &bigB,
		} {
			buf.Reset()
			if err := enc.Encode(v); err != nil {
				t.Fatalf("Encode(%T) = %v", v, err)
			}

			var sdst = &coverageStringWriter{}
			if err := NewEncoder(sdst).Encode(v); err != nil {
				t.Fatalf("staged Encode(%T) = %v", v, err)
			}
		}

		// Encode map[string]any with failing generic writer to hit flush error paths.
		for failCall := 1; failCall <= 3; failCall++ {
			var fdst = &coverageStringWriter{failCall: failCall, err: boom}
			_ = NewEncoder(fdst).Encode(&bigAny)
		}

		// Encode struct containing every scalar kind passed by value (encodeStruct).
		type allScalars struct {
			B   bool
			I   int
			I8  int8
			I16 int16
			I32 int32
			I64 int64
			U   uint
			U8  uint8
			U16 uint16
			U32 uint32
			U64 uint64
			UP  uintptr
			F32 float32
			F64 float64
			S   string
			By  []byte
		}

		var sc = allScalars{
			B: true, I: -100, I8: -10, I16: -1000, I32: -100000, I64: -1 << 40,
			U: 100, U8: 200, U16: 40000, U32: 1 << 24, U64: 1 << 40, UP: 7,
			F32: 1.5, F64: 2.5, S: "hello", By: []byte("world"),
		}
		buf.Reset()
		if err := enc.Encode(sc); err != nil {
			t.Fatalf("Encode(allScalars value) = %v", err)
		}

		if err := enc.Encode(&sc); err != nil {
			t.Fatalf("Encode(&allScalars) = %v", err)
		}

		// Non-buffer generic writer triggers encodeAny non-buffer branches.
		var sliceAny = []any{
			nil, true, false, int(-1), int8(-2), int16(-300), int32(-40000), int64(-1 << 40),
			uint(1), uint8(200), uint16(40000), uint32(1 << 24), uint64(1 << 40), uintptr(7),
			float32(1.5), float64(2.5), "str", []byte("bin"), &sc,
		}
		var gdst = &coverageStringWriter{}
		if err := NewEncoder(gdst).Encode(&sliceAny); err != nil {
			t.Fatalf("generic sliceAny = %v", err)
		}

		// Unsupported element inside encodeAny returns ErrUnsupportedType.
		if err := NewEncoder(&buf).Encode(&[]any{make(chan int)}); !errors.Is(err, ErrUnsupportedType) {
			t.Fatalf("sliceAny unsupported err = %v", err)
		}
	})

	t.Run("encodeAny pointer-to-container cases and nested struct buffer growth", func(t *testing.T) {
		var (
			ss   = []string{"a", "b"}
			si   = []int{1, 2}
			si6  = []int64{3, 4}
			su6  = []uint64{5, 6}
			sf6  = []float64{1.25}
			sb   = []bool{true, false}
			sa   = []any{1, "x"}
			mss  = map[string]string{"a": "b"}
			msi  = map[string]int{"a": 1}
			msi6 = map[string]int64{"a": 2}
			msu6 = map[string]uint64{"a": 3}
			msf6 = map[string]float64{"a": 1.5}
			msb  = map[string]bool{"a": true}
			msa  = map[string]any{"a": "z"}
			maa  = map[any]any{1: "one"}
			all  = []any{
				&ss, (*[]string)(nil),
				&si, (*[]int)(nil),
				&si6, (*[]int64)(nil),
				&su6, (*[]uint64)(nil),
				&sf6, (*[]float64)(nil),
				&sb, (*[]bool)(nil),
				&sa, (*[]any)(nil),
				&mss, (*map[string]string)(nil),
				&msi, (*map[string]int)(nil),
				&msi6, (*map[string]int64)(nil),
				&msu6, (*map[string]uint64)(nil),
				&msf6, (*map[string]float64)(nil),
				&msb, (*map[string]bool)(nil),
				&msa, (*map[string]any)(nil),
				&maa, (*map[any]any)(nil),
			}
			buf bytes.Buffer
			enc = NewEncoder(&buf)
		)

		if err := enc.Encode(&all); err != nil {
			t.Fatalf("encodeAny pointer containers = %v", err)
		}

		// Force depth limit on nested container pointers in encodeAny.
		type depthNode struct {
			Next *depthNode
			Leaf any
		}

		for _, leaf := range []any{&ss, &si, &si6, &su6, &sf6, &sb, &mss, &msi, &msi6, &msu6, &msf6, &msb, &msa, &maa} {
			var root = &depthNode{Leaf: leaf}
			var cur = root
			for d := 0; d < maximumReflectionDepth-2; d++ {
				cur.Next = &depthNode{}
				cur = cur.Next
			}
			cur.Leaf = leaf
			buf.Reset()
			if err := NewEncoder(&buf).Encode(root); !errors.Is(err, ErrLimitExceeded) {
				t.Fatalf("depth limit %T err = %v", leaf, err)
			}
		}

		// Nested struct with empty struct and large concrete slices forces encodeStructBufferInto growth.
		type inner struct{}
		type outer struct {
			E   inner
			Pad string
			U   uint64
			I   int64
			B   bool
			F32 float32
			F64 float64
			SS  []string
			SI  []int
			SI6 []int64
			SU6 []uint64
			SF6 []float64
			SB  []bool
			By  []byte
		}

		var big = outer{
			Pad: strings.Repeat("p", stageMaxSize),
			U:   1 << 40,
			I:   -1 << 40,
			B:   true,
			F32: 1.5,
			F64: 2.5,
			SS:  []string{"a", strings.Repeat("b", 50)},
			SI:  []int{1, -100000},
			SI6: []int64{1, -1 << 40},
			SU6: []uint64{1, 1 << 40},
			SF6: []float64{1.25, -2.5},
			SB:  []bool{true, false},
			By:  bytes.Repeat([]byte{0x11}, 64),
		}

		var tiny bytes.Buffer
		if err := NewEncoder(&tiny).Encode(&big); err != nil {
			t.Fatalf("tiny buffer nested outer = %v", err)
		}

		var dst = &coverageStringWriter{}
		if err := NewEncoder(dst).Encode(&big); err != nil {
			t.Fatalf("generic nested outer = %v", err)
		}

		// Empty struct inside buffer and generic writer.
		buf.Reset()
		if err := NewEncoder(&buf).Encode(&inner{}); err != nil {
			t.Fatalf("empty struct buffer = %v", err)
		}

		if err := NewEncoder(&coverageStringWriter{}).Encode(&inner{}); err != nil {
			t.Fatalf("empty struct generic = %v", err)
		}
	})
}

type resetDuringEncodeHook struct {
	fn func(w Writer) error
}

func (h resetDuringEncodeHook) EncodeMessagePack(w Writer) error {
	return h.fn(w)
}

func TestEncoderCoverageEdgesSweep(t *testing.T) {
	var boom = errors.New("sweep encode boom")

	t.Run("depth limits and invalid indirect", func(t *testing.T) {
		var (
			ss   = []string{"a"}
			si   = []int{1}
			si6  = []int64{1}
			su6  = []uint64{1}
			sf6  = []float64{1.0}
			sb   = []bool{true}
			mss  = map[string]string{"a": "b"}
			msi  = map[string]int{"a": 1}
			msi6 = map[string]int64{"a": 1}
			msu6 = map[string]uint64{"a": 1}
			msf6 = map[string]float64{"a": 1}
			msb  = map[string]bool{"a": true}
			msa  = map[string]any{"a": 1}
			maa  = map[any]any{"a": 1}
			buf  bytes.Buffer
		)

		// Direct reflectedEncoder call hits exact depth == maximumReflectionDepth guards.
		var re = reflectedEncoder{writer: *NewWriter(&buf)}
		if err := re.encodeAny("x", maximumReflectionDepth); !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("encodeAny at max depth = %v", err)
		}

		if err := re.encode(reflect.ValueOf("x"), maximumReflectionDepth); !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("encode at max depth = %v", err)
		}

		buf.Reset()
		re = reflectedEncoder{writer: *NewWriter(&buf)}
		if err := re.encodePlanned(reflect.ValueOf("x"), loadReflectionPlan(reflect.TypeFor[string]()), maximumReflectionDepth); !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("encodePlanned at max depth = %v", err)
		}

		buf.Reset()
		re = reflectedEncoder{writer: *NewWriter(&buf)}
		if err := re.encode(reflect.Value{}, 0); err != nil {
			t.Fatalf("encode invalid = %v", err)
		}

		// Failing staged flush before Encodee at depth+1 == maximumReflectionDepth and normal depth.
		var makeStaged = func() reflectedEncoder {
			var (
				dst = &coverageStringWriter{failCall: 1, err: boom}
				e   = reflectedEncoder{writer: *NewWriter(dst)}
				sb  = bytes.NewBuffer(make([]byte, 0, stageMaxSize))
			)

			sb.Write(make([]byte, 16))
			e.writer.state.bufferWriter = sb
			return e
		}

		re = makeStaged()
		var hook = resetDuringEncodeHook{fn: func(w Writer) error { return w.EncodeNil() }}
		if err := re.encodeAny(hook, maximumReflectionDepth-1); !errors.Is(err, boom) {
			t.Fatalf("encodeAny hook at max-1 flush err = %v", err)
		}

		re = makeStaged()
		if err := re.encodeAny(hook, 0); !errors.Is(err, boom) {
			t.Fatalf("encodeAny hook flush err = %v", err)
		}

		// Pointer-to-container arms at depth == maximumReflectionDepth-2 (after depth++ hits depth+1 == max).
		for _, leaf := range []any{
			&ss, &si, &si6, &su6, &sf6, &sb,
			&mss, &msi, &msi6, &msu6, &msf6, &msb, &msa,
		} {
			buf.Reset()
			re = reflectedEncoder{writer: *NewWriter(&buf)}
			if err := re.encodeAny(leaf, maximumReflectionDepth-2); !errors.Is(err, ErrLimitExceeded) {
				t.Fatalf("encodeAny(%T) at max-2 = %v", leaf, err)
			}
		}

		// encodeStruct & encodeStructBufferInto at depth+1 == maximumReflectionDepth.
		type oneField struct{ A int }
		buf.Reset()
		re = reflectedEncoder{writer: *NewWriter(&buf)}
		var val = oneField{A: 1}
		if err := re.encodeStruct(reflect.ValueOf(val), loadReflectionPlan(reflect.TypeOf(val)).fields, []byte{0x81}, maximumReflectionDepth-1); !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("encodeStruct at max-1 = %v", err)
		}

		buf.Reset()
		re = reflectedEncoder{writer: *NewWriter(&buf)}
		if err := re.encodeStructBuffer(&buf, loadReflectionPlan(reflect.TypeOf(val)), reflect.ValueOf(val), maximumReflectionDepth-1); !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("encodeStructBuffer at max-1 = %v", err)
		}

		// Nested struct hitting depth+1 == maximumReflectionDepth with pos > 0.
		type nestedLimit struct {
			A int
			B oneField
		}

		var nl = nestedLimit{A: 1, B: oneField{A: 2}}
		buf.Reset()
		re = reflectedEncoder{writer: *NewWriter(&buf)}
		if _, _, _, err := re.encodeStructBufferInto(&buf, buf.AvailableBuffer()[:cap(buf.AvailableBuffer())], 0, loadReflectionPlan(reflect.TypeOf(nl)), reflect.ValueOf(nl), maximumReflectionDepth-2); !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("nested encodeStructBufferInto depth err = %v", err)
		}

		// encodeStructPlan with synthetic encodeErr.
		var errPlan = &reflectionPlan{encodeErr: boom}
		buf.Reset()
		re = reflectedEncoder{writer: *NewWriter(&buf)}
		if err := re.encodeStructPlan(errPlan, reflect.ValueOf(val), 0); !errors.Is(err, boom) {
			t.Fatalf("encodeStructPlan encodeErr = %v", err)
		}

		buf.Reset()
		re = reflectedEncoder{writer: *NewWriter(&buf)}
		var initialDst = make([]byte, 16)
		if _, _, _, err := re.encodeStructBufferInto(&buf, initialDst, 2, errPlan, reflect.ValueOf(val), 0); !errors.Is(err, boom) {
			t.Fatalf("encodeStructBufferInto encodeErr = %v", err)
		}

		// encodeStructPlan with empty struct.
		type emptyStruct struct{}
		buf.Reset()
		re = reflectedEncoder{writer: *NewWriter(&buf)}
		if err := re.encodeStruct(reflect.ValueOf(emptyStruct{}), nil, []byte{0x80}, 0); err != nil {
			t.Fatalf("encodeStruct empty = %v", err)
		}

		// encodePlanned non-addressable slices hit encodeArray fallback.
		buf.Reset()
		re = reflectedEncoder{writer: *NewWriter(&buf)}
		if err := re.encodePlanned(reflect.ValueOf(sb), loadReflectionPlan(reflect.TypeOf(sb)), 0); err != nil {
			t.Fatalf("encodePlanned non-addr []bool = %v", err)
		}

		buf.Reset()
		re = reflectedEncoder{writer: *NewWriter(&buf)}
		if err := re.encodePlanned(reflect.ValueOf([]any{1}), loadReflectionPlan(reflect.TypeFor[[]any]()), 0); err != nil {
			t.Fatalf("encodePlanned non-addr []any = %v", err)
		}

		// Non-addressable float32 through encodeFloat32.
		buf.Reset()
		re = reflectedEncoder{writer: *NewWriter(&buf)}
		if err := re.encodeFloat32(nil, reflect.ValueOf(float32(1.5)), 0); err != nil {
			t.Fatalf("encodeFloat32 non-addr = %v", err)
		}

		// Addressable pointer-receiver hook flush error on staged writer.
		re = makeStaged()
		var addrHook = ptrBoolEncodee(true)
		if err := re.encodePlanned(reflect.ValueOf(&addrHook).Elem(), loadReflectionPlan(reflect.TypeOf(addrHook)), 0); !errors.Is(err, boom) {
			t.Fatalf("encodePlanned addr hook flush err = %v", err)
		}

		// Nil map via encodeMap and empty map via encodeMap.
		var nilMap map[int]string
		buf.Reset()
		if err := NewEncoder(&buf).Encode(nilMap); err != nil {
			t.Fatalf("Encode(nil map) = %v", err)
		}

		buf.Reset()
		if err := NewEncoder(&buf).Encode(map[int]string{}); err != nil {
			t.Fatalf("Encode(empty map) = %v", err)
		}

		// Failing header/item writes for encode{Slice,Map}Header and concrete slice/map encoders.
		for _, v := range []any{
			[]string{"a", "b"},
			[]int{1, 2},
			[]int64{1, 2},
			[]uint64{1, 2},
			[]float64{1.5, 2.5},
			[]bool{true, false},
			[]any{1, 2},
			[2]int{1, 2},
			map[int]string{1: "a"},
			map[string]string{"a": "b"},
			map[string]int{"a": 1},
			map[string]int64{"a": 1},
			map[string]uint64{"a": 1},
			map[string]float64{"a": 1.5},
			map[string]bool{"a": true},
			map[any]any{1: 2},
		} {
			for failCall := 1; failCall <= 5; failCall++ {
				var dst = &coverageStringWriter{failCall: failCall, err: boom}
				var enc = NewEncoder(dst)
				_ = enc.Encode(v)
				// Call non-buffered helpers directly to guarantee header/item error paths fire.
				var re2 = reflectedEncoder{writer: *NewWriter(&coverageStringWriter{failCall: failCall, err: boom})}
				switch tv := v.(type) {
				case []string:
					_ = re2.encodeStringSlice(tv, 0)
				case []int:
					_ = re2.encodeIntSlice(tv, 0)
				case []int64:
					_ = re2.encodeInt64Slice(tv, 0)
				case []uint64:
					_ = re2.encodeUint64Slice(tv, 0)
				case []float64:
					_ = re2.encodeFloat64Slice(tv, 0)
				case []bool:
					_ = re2.encodeBoolSlice(tv, 0)
				case []any:
					_ = re2.encodeAnySlice(tv, 0)
				case [2]int:
					_ = re2.encodeArray(loadReflectionPlan(reflect.TypeOf(tv)), reflect.ValueOf(tv), 0)
				case map[int]string:
					_ = re2.encodeMap(loadReflectionPlan(reflect.TypeOf(tv)), reflect.ValueOf(tv), 0)
				case map[string]string:
					_ = re2.encodeMapStringString(tv, 0)
				case map[string]int:
					_ = re2.encodeMapStringInt(tv, 0)
				case map[string]int64:
					_ = re2.encodeMapStringInt64(tv, 0)
				case map[string]uint64:
					_ = re2.encodeMapStringUint64(tv, 0)
				case map[string]float64:
					_ = re2.encodeMapStringFloat64(tv, 0)
				case map[string]bool:
					_ = re2.encodeMapStringBool(tv, 0)
				case map[any]any:
					_ = re2.encodeMapAnyAny(tv, 0)
				}
			}
		}

		// Force encodeStringSlice/encodeIntSlice/etc. header error via max depth.
		for _, fn := range []func(*reflectedEncoder) error{
			func(e *reflectedEncoder) error { return e.encodeStringSlice([]string{"a"}, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeIntSlice([]int{1}, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeInt64Slice([]int64{1}, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeUint64Slice([]uint64{1}, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeFloat64Slice([]float64{1}, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeBoolSlice([]bool{true}, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeAnySlice([]any{1}, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeMapStringString(mss, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeMapStringInt(msi, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeMapStringInt64(msi6, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeMapStringUint64(msu6, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeMapStringFloat64(msf6, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeMapStringBool(msb, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeMapStringAny(msa, maximumReflectionDepth-1) },
			func(e *reflectedEncoder) error { return e.encodeMapAnyAny(maa, maximumReflectionDepth-1) },
		} {
			buf.Reset()
			re = reflectedEncoder{writer: *NewWriter(&buf)}
			if err := fn(&re); !errors.Is(err, ErrLimitExceeded) {
				t.Fatalf("expected ErrLimitExceeded, got %v", err)
			}
		}

		// Direct encodeSliceHeader / encodeMapHeader error on failing writer.
		for _, failFn := range []func(*reflectedEncoder) error{
			func(e *reflectedEncoder) error { return e.encodeSliceHeader(1, 0, true) },
			func(e *reflectedEncoder) error { return e.encodeMapHeader(1, 0, true) },
		} {
			var dst = &coverageStringWriter{failCall: 1, err: boom}
			var re2 = reflectedEncoder{writer: *NewWriter(dst)}
			if err := failFn(&re2); !errors.Is(err, boom) {
				t.Fatalf("expected %v, got %v", boom, err)
			}
		}

		// Direct encodeBufferMapStringAny error on non-leaf and hook resetting/failing writer.
		var badAny = map[string]any{"bad": make(chan int)}
		buf.Reset()
		if err := NewEncoder(&buf).Encode(&badAny); !errors.Is(err, ErrUnsupportedType) {
			t.Fatalf("encodeBufferMapStringAny unsupported = %v", err)
		}

		var closeHook = map[string]any{"a": resetDuringEncodeHook{fn: func(w Writer) error {
			w.state.writer = nil
			return nil
		}}}
		buf.Reset()
		if err := NewEncoder(&buf).Encode(&closeHook); err != nil {
			t.Fatalf("encodeBufferMapStringAny nil-writer hook = %v", err)
		}

		var failHook = map[string]any{"a": resetDuringEncodeHook{fn: func(w Writer) error {
			w.state.err = boom
			return nil
		}}}
		buf.Reset()
		if err := NewEncoder(&buf).Encode(&failHook); !errors.Is(err, boom) {
			t.Fatalf("encodeBufferMapStringAny fail hook = %v", err)
		}

		// encodeBufferMapStringAny with > batchMapGrowElems and tight buffer boundary flushes.
		var growAny = make(map[string]any, batchMapGrowElems+16)
		for index := 0; index < batchMapGrowElems+16; index++ {
			var k = fmt.Sprintf("key-%03d-%s", index, strings.Repeat("x", (index%5)*11))
			switch index % 5 {
			case 0:
				growAny[k] = nil
			case 1:
				growAny[k] = true
			case 2:
				growAny[k] = int64(-100000 * index)
			case 3:
				growAny[k] = uint64(1 << 40)
			default:
				growAny[k] = float64(index) + 0.5
			}
		}

		buf.Reset()
		if err := NewEncoder(&buf).Encode(&growAny); err != nil {
			t.Fatalf("encodeBufferMapStringAny growAny = %v", err)
		}

		// Direct encodeBufferMapStringAny error on non-leaf after writer detached (buf == nil).
		var badAfterDetach = map[string]any{
			"a": resetDuringEncodeHook{fn: func(w Writer) error {
				w.state.writer = nil
				return nil
			}},
			"b": make(chan int),
		}
		buf.Reset()
		_ = NewEncoder(&buf).Encode(&badAfterDetach)

		// Force exact tight buffer remaining space before bool/int64/uint64 values in map[string]any.
		for _, val := range []any{nil, true, int64(-1 << 40), uint64(1 << 40), float64(1.5)} {
			for keyLen := 0; keyLen <= 96; keyLen++ {
				var (
					tbf = bytes.NewBuffer(make([]byte, 0, 64))
					m   = map[string]any{strings.Repeat("k", keyLen): val}
				)

				if err := NewEncoder(tbf).Encode(&m); err != nil {
					t.Fatalf("tight map[string]any keyLen=%d val=%T: %v", keyLen, val, err)
				}
			}
		}

		// Multi-entry map[string]any guarantees tight dst right before an int64 value.
		for keyLen := 1; keyLen <= 64; keyLen++ {
			var (
				tbf = bytes.NewBuffer(make([]byte, 0, 96))
				m   = map[string]any{
					strings.Repeat("a", 40):       int64(-1 << 40),
					strings.Repeat("b", keyLen):   int64(-1 << 40),
					strings.Repeat("c", keyLen+1): uint64(1 << 40),
				}
			)

			if err := NewEncoder(tbf).Encode(&m); err != nil {
				t.Fatalf("tight multi map[string]any keyLen=%d: %v", keyLen, err)
			}
		}
	})

	t.Run("long field name encodeStruct and reentrant encodeStructRemaining", func(t *testing.T) {
		type innerS struct{ X int }
		var longName = "F" + strings.Repeat("L", stageMaxSize+8)
		var dynType = reflect.StructOf([]reflect.StructField{
			{Name: longName, Type: reflect.TypeFor[int]()},
			{Name: "U", Type: reflect.TypeFor[uint64]()},
			{Name: "I", Type: reflect.TypeFor[int64]()},
			{Name: "S", Type: reflect.TypeFor[string]()},
			{Name: "B", Type: reflect.TypeFor[bool]()},
			{Name: "F", Type: reflect.TypeFor[float64]()},
			{Name: "By", Type: reflect.TypeFor[[]byte]()},
			{Name: "N", Type: reflect.TypeFor[innerS]()},
			{Name: "D", Type: reflect.TypeFor[[]int]()},
		})
		var dynVal = reflect.New(dynType).Elem()
		dynVal.Field(0).SetInt(1)
		dynVal.Field(1).SetUint(2)
		dynVal.Field(2).SetInt(-3)
		dynVal.Field(3).SetString("hi")
		dynVal.Field(4).SetBool(true)
		dynVal.Field(5).SetFloat(1.5)
		dynVal.Field(6).SetBytes([]byte("bin"))
		dynVal.Field(7).Field(0).SetInt(9)
		dynVal.Field(8).Set(reflect.ValueOf([]int{4, 5}))

		var buf bytes.Buffer
		if err := NewEncoder(&buf).Encode(dynVal.Addr().Interface()); err != nil {
			t.Fatalf("dynType long field name encode = %v", err)
		}

		// Failing generic writer hits encodeStruct prefix and field errors.
		for failCall := 1; failCall <= 20; failCall++ {
			var dst = &coverageStringWriter{failCall: failCall, err: boom}
			_ = NewEncoder(dst).Encode(dynVal.Addr().Interface())
		}

		// Failing field value inside encodeStruct with a failing hook field.
		var hookFailStruct = reflect.StructOf([]reflect.StructField{
			{Name: "F" + strings.Repeat("H", stageMaxSize+8), Type: reflect.TypeFor[int]()},
			{Name: "H", Type: reflect.TypeFor[resetDuringEncodeHook]()},
		})
		var hookFailVal = reflect.New(hookFailStruct).Elem()
		hookFailVal.Field(1).Set(reflect.ValueOf(resetDuringEncodeHook{fn: func(w Writer) error { return boom }}))
		var reHook bytes.Buffer
		if err := NewEncoder(&reHook).Encode(hookFailVal.Addr().Interface()); !errors.Is(err, boom) {
			t.Fatalf("hookFailStruct err = %v, want %v", err, boom)
		}

		// Nested struct whose child plan has !fastPrefixes triggers encodeStructBufferInto !fastPrefixes branch.
		var outerLong = reflect.StructOf([]reflect.StructField{
			{Name: "A", Type: reflect.TypeFor[int]()},
			{Name: "Child", Type: dynType},
		})
		var outerLongVal = reflect.New(outerLong).Elem()
		outerLongVal.Field(0).SetInt(1)
		outerLongVal.Field(1).Field(6).SetBytes([]byte("bin"))
		buf.Reset()
		if err := NewEncoder(&buf).Encode(outerLongVal.Addr().Interface()); err != nil {
			t.Fatalf("outerLong encode = %v", err)
		}

		for failCall := 1; failCall <= 4; failCall++ {
			var fdst = &coverageStringWriter{failCall: failCall, err: boom}
			_ = NewEncoder(fdst).Encode(outerLongVal.Addr().Interface())
		}

		// Reentrant hook switches writer to generic dst so encodeStructRemaining handles every kind.
		type reentrantAll struct {
			H   resetDuringEncodeHook
			U   uint64
			I   int64
			S   string
			B   bool
			F   float64
			By  []byte
			N   innerS
			SI  []int
			SU6 []uint64
			SF6 []float64
		}

		var dst = &coverageStringWriter{}
		var ra = reentrantAll{
			H: resetDuringEncodeHook{fn: func(w Writer) error {
				w.Reset(dst)
				return w.EncodeNil()
			}},
			U: 7, I: -8, S: "ok", B: true, F: 2.5, By: []byte("ab"),
			N: innerS{X: 3}, SI: []int{1}, SU6: []uint64{2}, SF6: []float64{3.5},
		}

		buf.Reset()
		if err := NewEncoder(&buf).Encode(&ra); err != nil {
			t.Fatalf("reentrantAll = %v", err)
		}

		// Failing hook inside struct hits encodeStructFieldFallback error propagation.
		ra.H = resetDuringEncodeHook{fn: func(w Writer) error { return boom }}
		buf.Reset()
		if err := NewEncoder(&buf).Encode(&ra); !errors.Is(err, boom) {
			t.Fatalf("reentrantAll hook err = %v", err)
		}

		// Failing generic writer during encodeStructRemaining hits prefix/field errors.
		for failCall := 1; failCall <= 5; failCall++ {
			var fdst = &coverageStringWriter{failCall: failCall, err: boom}
			ra.H = resetDuringEncodeHook{fn: func(w Writer) error {
				w.Reset(fdst)
				return w.EncodeNil()
			}}
			buf.Reset()
			_ = NewEncoder(&buf).Encode(&ra)
		}
	})

	t.Run("struct buffer boundary sweep for all field kinds and slice helpers", func(t *testing.T) {
		type innerTiny struct{ Z int }
		type boundaryStruct struct {
			Pad string
			U   uint64
			I   int64
			S   string
			B   bool
			F64 float64
			F32 float32
			By  []byte
			N   innerTiny
			SS  []string
			SI  []int
			SI6 []int64
			SU6 []uint64
			SF6 []float64
			SB  []bool
		}

		// Exercise exact dst exhaustion boundaries before every field kind on staged writer.
		for padLen := stageMaxSize - 80; padLen <= stageMaxSize-10; padLen++ {
			var v = boundaryStruct{
				Pad: strings.Repeat("p", padLen),
				U:   1 << 40,
				I:   -1 << 40,
				S:   "hello-world",
				B:   true,
				F64: 1.25,
				F32: 2.5,
				By:  []byte("bytes-data"),
				N:   innerTiny{Z: 1},
				SS:  []string{"a", "b"},
				SI:  []int{1, 2},
				SI6: []int64{3, 4},
				SU6: []uint64{5, 6},
				SF6: []float64{1.5, 2.5},
				SB:  []bool{true, false},
			}

			var dst = &coverageStringWriter{}
			if err := NewEncoder(dst).Encode(&v); err != nil {
				t.Fatalf("boundary pad=%d = %v", padLen, err)
			}
		}

		// Exercise nil, empty, and >batchIntChunkElems slices + exact tight dst buffer growth.
		var (
			bigSS  = make([]string, 20)
			bigSI  = make([]int, batchIntChunkElems+10)
			bigSI6 = make([]int64, batchIntChunkElems+10)
			bigSU6 = make([]uint64, batchIntChunkElems+10)
			bigSF6 = make([]float64, batchIntChunkElems+10)
			bigSB  = make([]bool, stageMaxSize+64)
		)

		for index := range bigSS {
			bigSS[index] = "item"
		}

		for index := range bigSI {
			bigSI[index] = index - 30
			bigSI6[index] = int64(index) - 30
			bigSU6[index] = uint64(index)
			bigSF6[index] = float64(index) * 0.5
		}

		for index := range bigSB {
			bigSB[index] = index%2 == 0
		}

		type sliceCases struct {
			name string
			val  boundaryStruct
		}

		var cases = []sliceCases{
			{name: "nil-slices", val: boundaryStruct{}},
			{name: "empty-slices", val: boundaryStruct{
				SS: []string{}, SI: []int{}, SI6: []int64{}, SU6: []uint64{}, SF6: []float64{}, SB: []bool{},
			}},
			{name: "large-slices", val: boundaryStruct{
				SS: bigSS, SI: bigSI, SI6: bigSI6, SU6: bigSU6, SF6: bigSF6, SB: bigSB,
			}},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var dst = &coverageStringWriter{}
				if err := NewEncoder(dst).Encode(&tc.val); err != nil {
					t.Fatalf("generic %s = %v", tc.name, err)
				}

				// Failing generic writer across early flush calls covers every flush error return.
				for failCall := 1; failCall <= 6; failCall++ {
					var fdst = &coverageStringWriter{failCall: failCall, err: boom}
					_ = NewEncoder(fdst).Encode(&tc.val)
				}
			})
		}

		// Force direct appendBufferPrefixAnd*Slice with fresh failing writer for every call.
		var field = reflectionField{prefix: []byte{0xa4, 't', 'e', 's', 't'}}
		var newFail = func(fill int) (reflectedEncoder, *bytes.Buffer) {
			var (
				fd  = &coverageStringWriter{failCall: 1, err: boom}
				e   = reflectedEncoder{writer: *NewWriter(fd)}
				sb2 = bytes.NewBuffer(make([]byte, 0, stageMaxSize))
			)

			sb2.Write(make([]byte, fill))
			e.writer.state.bufferWriter = sb2
			return e, sb2
		}

		var bigStr = []string{strings.Repeat("L", stageMaxSize)}
		for _, avail := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8} {
			for _, run := range []func(*reflectedEncoder, *bytes.Buffer, []byte){
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndStringSlice(s, t, 0, &field, nil)
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndStringSlice(s, t, 0, &field, []string{})
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndStringSlice(s, t, 0, &field, bigSS)
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndStringSlice(s, t, 0, &field, bigStr)
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndInt64Slice(s, t, 0, field.prefix, nil)
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndInt64Slice(s, t, 0, field.prefix, []int64{})
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndInt64Slice(s, t, 0, field.prefix, bigSI6)
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndIntSlice(s, t, 0, field.prefix, nil)
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndIntSlice(s, t, 0, field.prefix, []int{})
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndIntSlice(s, t, 0, field.prefix, bigSI)
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndUint64Slice(s, t, 0, field.prefix, nil)
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndUint64Slice(s, t, 0, field.prefix, []uint64{})
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndUint64Slice(s, t, 0, field.prefix, bigSU6)
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndFloat64Slice(s, t, 0, field.prefix, nil)
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndFloat64Slice(s, t, 0, field.prefix, []float64{})
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndFloat64Slice(s, t, 0, field.prefix, bigSF6)
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndBoolSlice(s, t, 0, field.prefix, nil)
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndBoolSlice(s, t, 0, field.prefix, []bool{})
				},
				func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
					_, _, _ = e.appendBufferPrefixAndBoolSlice(s, t, 0, field.prefix, bigSB)
				},
			} {
				var e, sb2 = newFail(stageMaxSize)
				run(&e, sb2, make([]byte, avail))
			}
		}

		// Force mid-loop chunk==0 flush error inside appendBufferPrefixAnd{Int,Uint64,Float64}Slice.
		for _, run := range []func(*reflectedEncoder, *bytes.Buffer, []byte){
			func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
				_, _, _ = e.appendBufferPrefixAndIntSlice(s, t, 0, field.prefix, bigSI)
			},
			func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
				_, _, _ = e.appendBufferPrefixAndUint64Slice(s, t, 0, field.prefix, bigSU6)
			},
			func(e *reflectedEncoder, s *bytes.Buffer, t []byte) {
				_, _, _ = e.appendBufferPrefixAndFloat64Slice(s, t, 0, field.prefix, bigSF6)
			},
		} {
			var e, sb2 = newFail(stageMaxSize - 100)
			run(&e, sb2, make([]byte, 16))
		}

		// Force big-string EncodeString failure (after flushStaged succeeds) and big-bytes pos>0 + writeEncoded fail.
		for _, run := range []func(*reflectedEncoder, *bytes.Buffer) error{
			func(e *reflectedEncoder, s *bytes.Buffer) error {
				type ss struct{ S string }
				var _, _, _, err = e.encodeStructBufferInto(s, make([]byte, 16), 1, loadReflectionPlan(reflect.TypeFor[ss]()), reflect.ValueOf(ss{S: strings.Repeat("x", stageMaxSize)}), 0)
				return err
			},
			func(e *reflectedEncoder, s *bytes.Buffer) error {
				type sb struct{ By []byte }
				var _, _, _, err = e.encodeStructBufferInto(s, make([]byte, 16), 1, loadReflectionPlan(reflect.TypeFor[sb]()), reflect.ValueOf(sb{By: bytes.Repeat([]byte{1}, stageMaxSize)}), 0)
				return err
			},
			func(e *reflectedEncoder, s *bytes.Buffer) error {
				var _, _, err = e.appendBufferPrefixAndStringSlice(s, make([]byte, 16), 0, &field, bigStr)
				return err
			},
		} {
			for failCall := 1; failCall <= 4; failCall++ {
				var (
					fd  = &coverageStringWriter{failCall: failCall, err: boom}
					e   = reflectedEncoder{writer: *NewWriter(fd)}
					sb2 = bytes.NewBuffer(make([]byte, 0, stageMaxSize))
				)

				sb2.Write(make([]byte, 64))
				e.writer.state.bufferWriter = sb2
				_ = run(&e, sb2)
			}
		}

		// Force encodeStructBuffer empty struct staged flush error.
		type emptyS struct{}
		var eEmpty, sbEmpty = newFail(stageMaxSize)
		if err := eEmpty.encodeStructBuffer(sbEmpty, loadReflectionPlan(reflect.TypeFor[emptyS]()), reflect.ValueOf(emptyS{}), 0); !errors.Is(err, boom) {
			t.Fatalf("empty struct flush err = %v", err)
		}

		// Nested struct prefix growth failure (pos > 0 so header check runs) and non-addressable []string fallback error.
		var eNested, sbNested = newFail(stageMaxSize)
		type innerNested struct{ A int }
		_, _, _, _ = eNested.encodeStructBufferInto(sbNested, make([]byte, 1), 1, loadReflectionPlan(reflect.TypeFor[innerNested]()), reflect.ValueOf(innerNested{A: 1}), 0)

		var eNonAddr, sbNonAddr = newFail(stageMaxSize)
		type sNonAddr struct{ S []string }
		_, _, _, _ = eNonAddr.encodeStructBufferInto(sbNonAddr, make([]byte, 16), 0, loadReflectionPlan(reflect.TypeFor[sNonAddr]()), reflect.ValueOf(sNonAddr{S: []string{"a"}}), maximumReflectionDepth-2)

		// Force mid-loop chunk==0 flush success inside appendBufferPrefixAnd{Int,Uint64,Float64}Slice.
		for _, run := range []func(*reflectedEncoder, *bytes.Buffer, []byte) error{
			func(e *reflectedEncoder, s *bytes.Buffer, t []byte) error {
				var _, _, err = e.appendBufferPrefixAndIntSlice(s, t, 0, field.prefix, bigSI)
				return err
			},
			func(e *reflectedEncoder, s *bytes.Buffer, t []byte) error {
				var _, _, err = e.appendBufferPrefixAndUint64Slice(s, t, 0, field.prefix, bigSU6)
				return err
			},
			func(e *reflectedEncoder, s *bytes.Buffer, t []byte) error {
				var _, _, err = e.appendBufferPrefixAndFloat64Slice(s, t, 0, field.prefix, bigSF6)
				return err
			},
		} {
			var (
				okD = &coverageStringWriter{}
				e   = reflectedEncoder{writer: *NewWriter(okD)}
				sb2 = bytes.NewBuffer(make([]byte, 0, 128))
			)

			e.writer.state.bufferWriter = sb2
			if err := run(&e, sb2, make([]byte, 16)); err != nil {
				t.Fatalf("mid-loop chunk ok = %v", err)
			}
		}

		// Force encodeStructFieldExtra error returns on every concrete slice field kind.
		var sliceFields = []struct {
			name string
			run  func(e *reflectedEncoder, sb *bytes.Buffer) error
		}{
			{name: "si64", run: func(e *reflectedEncoder, sb *bytes.Buffer) error {
				type s struct{ X []int64 }
				var v = s{X: bigSI6}
				var _, _, _, err = e.encodeStructFieldExtra(sb, make([]byte, 1), 0, reflect.ValueOf(&v).Elem(), &loadReflectionPlan(reflect.TypeFor[s]()).fields[0], 0)
				return err
			}},
			{name: "si", run: func(e *reflectedEncoder, sb *bytes.Buffer) error {
				type s struct{ X []int }
				var v = s{X: bigSI}
				var _, _, _, err = e.encodeStructFieldExtra(sb, make([]byte, 1), 0, reflect.ValueOf(&v).Elem(), &loadReflectionPlan(reflect.TypeFor[s]()).fields[0], 0)
				return err
			}},
			{name: "su64", run: func(e *reflectedEncoder, sb *bytes.Buffer) error {
				type s struct{ X []uint64 }
				var v = s{X: bigSU6}
				var _, _, _, err = e.encodeStructFieldExtra(sb, make([]byte, 1), 0, reflect.ValueOf(&v).Elem(), &loadReflectionPlan(reflect.TypeFor[s]()).fields[0], 0)
				return err
			}},
			{name: "sf64", run: func(e *reflectedEncoder, sb *bytes.Buffer) error {
				type s struct{ X []float64 }
				var v = s{X: bigSF6}
				var _, _, _, err = e.encodeStructFieldExtra(sb, make([]byte, 1), 0, reflect.ValueOf(&v).Elem(), &loadReflectionPlan(reflect.TypeFor[s]()).fields[0], 0)
				return err
			}},
			{name: "sb", run: func(e *reflectedEncoder, sb *bytes.Buffer) error {
				type s struct{ X []bool }
				var v = s{X: []bool{true, false}}
				var _, _, _, err = e.encodeStructFieldExtra(sb, make([]byte, 1), 0, reflect.ValueOf(&v).Elem(), &loadReflectionPlan(reflect.TypeFor[s]()).fields[0], 0)
				return err
			}},
		}

		for _, sf := range sliceFields {
			var e, sb2 = newFail(stageMaxSize)
			if err := sf.run(&e, sb2); !errors.Is(err, boom) {
				t.Fatalf("encodeStructFieldExtra(%s) err = %v", sf.name, err)
			}
		}

		// Force encodeStructFieldFallback with len(prefix) > len(dst)-pos on ok staged writer.
		var okE = reflectedEncoder{writer: *NewWriter(&coverageStringWriter{})}
		var okSB = bytes.NewBuffer(make([]byte, 0, stageMaxSize))
		okE.writer.state.bufferWriter = okSB
		type sAny struct{ X any }
		var pAny = loadReflectionPlan(reflect.TypeFor[sAny]())
		if _, _, _, err := okE.encodeStructFieldFallback(okSB, make([]byte, 1), 1, reflect.ValueOf(sAny{X: 1}), &pAny.fields[0], 0); err != nil {
			t.Fatalf("encodeStructFieldFallback ok = %v", err)
		}

		// Force encodeStructFieldExtra error inside encodeStructBufferInto and reentrant hook buf==nil.
		var eInto, sbInto = newFail(stageMaxSize)
		type sFails struct {
			X []int64
			Y int
		}

		var vFails = sFails{X: bigSI6}
		_, _, _, _ = eInto.encodeStructBufferInto(sbInto, make([]byte, 1), 0, loadReflectionPlan(reflect.TypeFor[sFails]()), reflect.ValueOf(&vFails).Elem(), 0)

		var okDst2 = &coverageStringWriter{}
		var eDet = reflectedEncoder{writer: *NewWriter(okDst2)}
		var sbDet = bytes.NewBuffer(make([]byte, 0, stageMaxSize))
		eDet.writer.state.bufferWriter = sbDet
		type sHook struct {
			H resetDuringEncodeHook
			Y int
		}

		var vHook = sHook{H: resetDuringEncodeHook{fn: func(w Writer) error {
			w.Reset(okDst2)
			return w.EncodeNil()
		}}, Y: 7}
		_, _, _, _ = eDet.encodeStructBufferInto(sbDet, make([]byte, 32), 0, loadReflectionPlan(reflect.TypeFor[sHook]()), reflect.ValueOf(&vHook).Elem(), 0)

		// Force encodeStructBuffer with growHint > stageMaxSize (200 []string fields => 200*32 > 4096).
		var bigHintFields = make([]reflect.StructField, 200)
		for index := range bigHintFields {
			bigHintFields[index] = reflect.StructField{Name: fmt.Sprintf("F%03d", index), Type: reflect.TypeFor[[]string]()}
		}

		var bigHint = reflect.StructOf(bigHintFields)
		var bigHintVal = reflect.New(bigHint).Elem()
		var re = reflectedEncoder{}

		// Force appendBufferPrefixAnd*Slice with pos == 0 and len(prefix) > len(dst) when staging succeeds.
		var okDst = &coverageStringWriter{}
		re = reflectedEncoder{writer: *NewWriter(okDst)}
		var sbuf = bytes.NewBuffer(make([]byte, 0, stageMaxSize))
		re.writer.state.bufferWriter = sbuf
		var prefix = field.prefix
		for _, slice := range []struct {
			name string
			run  func(dst []byte, pos int) ([]byte, int, error)
		}{
			{name: "str-nil", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndStringSlice(sbuf, d, p, &field, nil)
			}},
			{name: "str-empty", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndStringSlice(sbuf, d, p, &field, []string{})
			}},
			{name: "str-big", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndStringSlice(sbuf, d, p, &field, bigSS)
			}},
			{name: "i64-nil", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndInt64Slice(sbuf, d, p, prefix, nil)
			}},
			{name: "i64-empty", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndInt64Slice(sbuf, d, p, prefix, []int64{})
			}},
			{name: "i64-big", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndInt64Slice(sbuf, d, p, prefix, bigSI6)
			}},
			{name: "int-nil", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndIntSlice(sbuf, d, p, prefix, nil)
			}},
			{name: "int-empty", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndIntSlice(sbuf, d, p, prefix, []int{})
			}},
			{name: "int-big", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndIntSlice(sbuf, d, p, prefix, bigSI)
			}},
			{name: "u64-nil", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndUint64Slice(sbuf, d, p, prefix, nil)
			}},
			{name: "u64-empty", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndUint64Slice(sbuf, d, p, prefix, []uint64{})
			}},
			{name: "u64-big", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndUint64Slice(sbuf, d, p, prefix, bigSU6)
			}},
			{name: "f64-nil", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndFloat64Slice(sbuf, d, p, prefix, nil)
			}},
			{name: "f64-empty", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndFloat64Slice(sbuf, d, p, prefix, []float64{})
			}},
			{name: "f64-big", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndFloat64Slice(sbuf, d, p, prefix, bigSF6)
			}},
			{name: "bool-nil", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndBoolSlice(sbuf, d, p, prefix, nil)
			}},
			{name: "bool-empty", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndBoolSlice(sbuf, d, p, prefix, []bool{})
			}},
			{name: "bool-big", run: func(d []byte, p int) ([]byte, int, error) {
				return re.appendBufferPrefixAndBoolSlice(sbuf, d, p, prefix, bigSB)
			}},
		} {
			for _, capSize := range []int{0, 5, 6} {
				sbuf.Reset()
				var d = make([]byte, capSize)
				if _, _, err := slice.run(d, 0); err != nil {
					t.Fatalf("%s cap=%d: %v", slice.name, capSize, err)
				}
			}
		}

		// Force encodeStructBufferInto flush/encode errors on every scalar field kind and large string/bytes.
		var scalarFields = []struct {
			name string
			run  func(re *reflectedEncoder, buf *bytes.Buffer, dst []byte) error
		}{
			{name: "nested-prefix", run: func(re *reflectedEncoder, buf *bytes.Buffer, dst []byte) error {
				type inner struct{ A int }
				var _, _, _, err = re.encodeStructBufferInto(buf, dst, 0, loadReflectionPlan(reflect.TypeFor[inner]()), reflect.ValueOf(inner{A: 1}), 0)
				return err
			}},
			{name: "uint", run: func(re *reflectedEncoder, buf *bytes.Buffer, dst []byte) error {
				type s struct{ U uint64 }
				var _, _, _, err = re.encodeStructBufferInto(buf, dst, 0, loadReflectionPlan(reflect.TypeFor[s]()), reflect.ValueOf(s{U: 1 << 40}), 0)
				return err
			}},
			{name: "int", run: func(re *reflectedEncoder, buf *bytes.Buffer, dst []byte) error {
				type s struct{ I int64 }
				var _, _, _, err = re.encodeStructBufferInto(buf, dst, 0, loadReflectionPlan(reflect.TypeFor[s]()), reflect.ValueOf(s{I: -1 << 40}), 0)
				return err
			}},
			{name: "bool", run: func(re *reflectedEncoder, buf *bytes.Buffer, dst []byte) error {
				type s struct{ B bool }
				var _, _, _, err = re.encodeStructBufferInto(buf, dst, 0, loadReflectionPlan(reflect.TypeFor[s]()), reflect.ValueOf(s{B: true}), 0)
				return err
			}},
			{name: "float64", run: func(re *reflectedEncoder, buf *bytes.Buffer, dst []byte) error {
				type s struct{ F float64 }
				var _, _, _, err = re.encodeStructBufferInto(buf, dst, 0, loadReflectionPlan(reflect.TypeFor[s]()), reflect.ValueOf(s{F: 1.5}), 0)
				return err
			}},
			{name: "float32", run: func(re *reflectedEncoder, buf *bytes.Buffer, dst []byte) error {
				type s struct{ F float32 }
				var _, _, _, err = re.encodeStructBufferInto(buf, dst, 0, loadReflectionPlan(reflect.TypeFor[s]()), reflect.ValueOf(s{F: 1.5}), 0)
				return err
			}},
			{name: "string", run: func(re *reflectedEncoder, buf *bytes.Buffer, dst []byte) error {
				type s struct{ S string }
				var _, _, _, err = re.encodeStructBufferInto(buf, dst, 0, loadReflectionPlan(reflect.TypeFor[s]()), reflect.ValueOf(s{S: "abc"}), 0)
				return err
			}},
			{name: "big-string", run: func(re *reflectedEncoder, buf *bytes.Buffer, dst []byte) error {
				type s struct{ S string }
				var _, _, _, err = re.encodeStructBufferInto(buf, dst, 0, loadReflectionPlan(reflect.TypeFor[s]()), reflect.ValueOf(s{S: strings.Repeat("x", stageMaxSize)}), 0)
				return err
			}},
			{name: "bytes", run: func(re *reflectedEncoder, buf *bytes.Buffer, dst []byte) error {
				type s struct{ By []byte }
				var _, _, _, err = re.encodeStructBufferInto(buf, dst, 0, loadReflectionPlan(reflect.TypeFor[s]()), reflect.ValueOf(s{By: []byte("abc")}), 0)
				return err
			}},
			{name: "big-bytes", run: func(re *reflectedEncoder, buf *bytes.Buffer, dst []byte) error {
				type s struct{ By []byte }
				var _, _, _, err = re.encodeStructBufferInto(buf, dst, 0, loadReflectionPlan(reflect.TypeFor[s]()), reflect.ValueOf(s{By: bytes.Repeat([]byte{1}, stageMaxSize)}), 0)
				return err
			}},
			{name: "struct-field", run: func(re *reflectedEncoder, buf *bytes.Buffer, dst []byte) error {
				type inner struct{ A int }
				type s struct{ N inner }
				var _, _, _, err = re.encodeStructBufferInto(buf, dst, 0, loadReflectionPlan(reflect.TypeFor[s]()), reflect.ValueOf(s{N: inner{A: 1}}), 0)
				return err
			}},
		}

		for _, sf := range scalarFields {
			for failCall := 1; failCall <= 5; failCall++ {
				var dstW = &coverageStringWriter{failCall: failCall, err: boom}
				var e = reflectedEncoder{writer: *NewWriter(dstW)}
				var sb2 = bytes.NewBuffer(make([]byte, 0, stageMaxSize))
				sb2.Write(make([]byte, stageMaxSize))
				e.writer.state.bufferWriter = sb2
				_ = sf.run(&e, sb2, make([]byte, 2))
			}
		}

		// Force encodeStructBuffer with growHint > stageMaxSize and stage flush error (reuses bigHint from above).
		var e2 = reflectedEncoder{writer: *NewWriter(&coverageStringWriter{failCall: 1, err: boom})}
		var sb2 = bytes.NewBuffer(make([]byte, 0, stageMaxSize))
		sb2.Write(make([]byte, stageMaxSize))
		e2.writer.state.bufferWriter = sb2
		_ = e2.encodeStructBuffer(sb2, loadReflectionPlan(bigHint), bigHintVal, 0)

		// Force encodeStructBuffer staged flush on large plan.prefix.
		var bigPrefix = reflect.StructOf([]reflect.StructField{
			{Name: "F" + strings.Repeat("p", 32), Type: reflect.TypeFor[int]()},
		})
		var e3 = reflectedEncoder{writer: *NewWriter(&coverageStringWriter{failCall: 1, err: boom})}
		var sb3 = bytes.NewBuffer(make([]byte, 0, stageMaxSize))
		sb3.Write(make([]byte, stageMaxSize))
		e3.writer.state.bufferWriter = sb3
		_ = e3.encodeStructBuffer(sb3, loadReflectionPlan(bigPrefix), reflect.New(bigPrefix).Elem(), 0)

		// Force flushPrefixAndOverflow branches directly (no 4 GiB alloc).
		var fbuf bytes.Buffer
		var e4 = reflectedEncoder{}
		if _, _, _, err := e4.flushPrefixAndOverflow(&fbuf, make([]byte, 8), 2, []byte{1, 2, 3}); !errors.Is(err, ErrOverflow) {
			t.Fatalf("flushPrefixAndOverflow fit = %v", err)
		}

		if _, _, _, err := e4.flushPrefixAndOverflow(&fbuf, make([]byte, 2), 1, []byte{1, 2, 3}); !errors.Is(err, ErrOverflow) {
			t.Fatalf("flushPrefixAndOverflow spill = %v", err)
		}

		// Force encodeStructFieldFallback flush error when prefix doesn't fit in dst and stage is near full.
		var e5 = reflectedEncoder{writer: *NewWriter(&coverageStringWriter{failCall: 1, err: boom})}
		var sb5 = bytes.NewBuffer(make([]byte, 0, stageMaxSize))
		sb5.Write(make([]byte, stageMaxSize))
		e5.writer.state.bufferWriter = sb5
		type sBad struct{ Bad chan int }
		var pBad = loadReflectionPlan(reflect.TypeFor[sBad]())
		if _, _, _, err := e5.encodeStructFieldFallback(sb5, make([]byte, 1), 1, reflect.ValueOf(sBad{}), &pBad.fields[0], 0); !errors.Is(err, boom) {
			t.Fatalf("encodeStructFieldFallback flush err = %v", err)
		}
	})
}

func TestEncoderCachedPointerDispatch(t *testing.T) {
	type sample struct {
		ID   int64
		Name string
	}

	var (
		buf  bytes.Buffer
		enc  = NewEncoder(&buf)
		v    = 7
		s    = sample{ID: 1, Name: "ok"}
		nilS *sample
		ch   = make(chan int)
	)

	if err := enc.Encode(&v); err != nil {
		t.Fatalf("first *int = %v", err)
	}

	if err := enc.Encode(&v); err != nil {
		t.Fatalf("cached *int = %v", err)
	}

	if err := enc.Encode(&s); err != nil {
		t.Fatalf("first *sample = %v", err)
	}

	if err := enc.Encode(&s); err != nil {
		t.Fatalf("cached *sample = %v", err)
	}

	if err := enc.Encode(nilS); err != nil {
		t.Fatalf("nil *sample = %v", err)
	}

	if err := enc.Encode(ch); !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("unsupported after cached *sample = %v, want %v", err, ErrUnsupportedType)
	}
}
