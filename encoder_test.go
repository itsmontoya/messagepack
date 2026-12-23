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
