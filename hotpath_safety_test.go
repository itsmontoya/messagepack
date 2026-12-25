package messagepack

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"
	"testing"
)

type safetyMyAny any

type safetyNamedInt64Slice []int64

type safetyNamedStringInt64Map map[string]int64

type safetyNamedFloat32 float32

type safetyValSliceHook []int64

func (v safetyValSliceHook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("val-slice-hook")
}

type safetyPtrSliceHook []int64

func (v *safetyPtrSliceHook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("ptr-slice-hook")
}

func (v *safetyPtrSliceHook) DecodeMessagePack(r Reader) (err error) {
	var text string
	if text, err = r.DecodeString(); err != nil {
		return err
	}

	if text != "ptr-slice-hook" {
		return ErrInvalidFormat
	}

	*v = safetyPtrSliceHook{99}
	return nil
}

type safetyValMapHook map[string]int64

func (v safetyValMapHook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("val-map-hook")
}

type safetyPtrMapHook map[string]int64

func (v *safetyPtrMapHook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("ptr-map-hook")
}

func (v *safetyPtrMapHook) DecodeMessagePack(r Reader) (err error) {
	var text string
	if text, err = r.DecodeString(); err != nil {
		return err
	}

	if text != "ptr-map-hook" {
		return ErrInvalidFormat
	}

	*v = safetyPtrMapHook{"hook": 7}
	return nil
}

type safetyValFloat32Hook float32

func (v safetyValFloat32Hook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("val-f32-hook")
}

type safetyPtrFloat32Hook float32

func (v *safetyPtrFloat32Hook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("ptr-f32-hook")
}

func (v *safetyPtrFloat32Hook) DecodeMessagePack(r Reader) (err error) {
	var text string
	if text, err = r.DecodeString(); err != nil {
		return err
	}

	if text != "ptr-f32-hook" {
		return ErrInvalidFormat
	}

	*v = safetyPtrFloat32Hook(12.5)
	return nil
}

type safetyFuncWriter func(p []byte) (n int, err error)

func (w safetyFuncWriter) Write(p []byte) (n int, err error) {
	return w(p)
}

func buildSafetyAnySlice(levels int, leaf any) (out any) {
	out = leaf
	for index := 0; index < levels; index++ {
		out = []any{out}
	}

	return out
}

func buildSafetyMyAnySlice(levels int, leaf any) (out any) {
	var current safetyMyAny = leaf
	for index := 0; index < levels; index++ {
		current = []safetyMyAny{current}
	}

	return current
}

func buildSafetyMapStringAny(levels int, leaf any) (out any) {
	out = leaf
	for index := 0; index < levels; index++ {
		out = map[string]any{"k": out}
	}

	return out
}

func buildSafetyMapStringMyAny(levels int, leaf any) (out any) {
	var current safetyMyAny = leaf
	for index := 0; index < levels; index++ {
		current = map[string]safetyMyAny{"k": current}
	}

	return current
}

func buildSafetyMapAnyAny(levels int, leaf any) (out any) {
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

func buildSafetyMapMyAnyMyAny(levels int, leaf any) (out any) {
	var current safetyMyAny = leaf
	for index := 0; index < levels; index++ {
		var key safetyMyAny = "k"
		if index == 0 && leaf == nil {
			key = nil
		}

		current = map[safetyMyAny]safetyMyAny{key: current}
	}

	return current
}

func buildSafetyNestedArrayWire(levels int, leaf byte) (out []byte) {
	out = make([]byte, levels+1)
	for index := 0; index < levels; index++ {
		out[index] = 0x91
	}

	out[levels] = leaf
	return out
}

func buildSafetyNestedMapWire(levels int, leaf byte) (out []byte) {
	out = make([]byte, levels*3+1)
	for index := 0; index < levels; index++ {
		out[index*3] = 0x81
		out[index*3+1] = 0xa1
		out[index*3+2] = 'k'
	}

	out[levels*3] = leaf
	return out
}

func TestHotPathDepthParity(t *testing.T) {
	var (
		encodeAndCheck = func(t *testing.T, fast any, generic any, wantErr error) []byte {
			t.Helper()

			var (
				fastBuf    bytes.Buffer
				genericBuf bytes.Buffer
				fastErr    = NewEncoder(&fastBuf).Encode(fast)
				genericErr = NewEncoder(&genericBuf).Encode(generic)
			)

			if fastErr != wantErr || genericErr != wantErr {
				t.Fatalf("Encode fast=%v generic=%v, want %v", fastErr, genericErr, wantErr)
			}

			if wantErr == nil && !bytes.Equal(fastBuf.Bytes(), genericBuf.Bytes()) {
				t.Fatalf("encoded wire mismatch: fast=%x generic=%x", fastBuf.Bytes(), genericBuf.Bytes())
			}

			return fastBuf.Bytes()
		}
		tests = []struct {
			name          string
			fast          any
			generic       any
			wantEncodeErr error
			wantDecodeErr error
		}{
			{name: "[]any 127 non-nil", fast: buildSafetyAnySlice(127, 1), generic: buildSafetyMyAnySlice(127, 1)},
			{name: "[]any 128 non-nil", fast: buildSafetyAnySlice(128, 1), generic: buildSafetyMyAnySlice(128, 1), wantEncodeErr: ErrLimitExceeded},
			{name: "[]any 129 non-nil", fast: buildSafetyAnySlice(129, 1), generic: buildSafetyMyAnySlice(129, 1), wantEncodeErr: ErrLimitExceeded},
			{name: "[]any 127 nil", fast: buildSafetyAnySlice(127, nil), generic: buildSafetyMyAnySlice(127, nil)},
			{name: "[]any 128 nil", fast: buildSafetyAnySlice(128, nil), generic: buildSafetyMyAnySlice(128, nil), wantDecodeErr: ErrLimitExceeded},
			{name: "[]any 129 nil", fast: buildSafetyAnySlice(129, nil), generic: buildSafetyMyAnySlice(129, nil), wantEncodeErr: ErrLimitExceeded},
			{name: "map[string]any 127 non-nil", fast: buildSafetyMapStringAny(127, 1), generic: buildSafetyMapStringMyAny(127, 1)},
			{name: "map[string]any 128 non-nil", fast: buildSafetyMapStringAny(128, 1), generic: buildSafetyMapStringMyAny(128, 1), wantEncodeErr: ErrLimitExceeded},
			{name: "map[string]any 129 non-nil", fast: buildSafetyMapStringAny(129, 1), generic: buildSafetyMapStringMyAny(129, 1), wantEncodeErr: ErrLimitExceeded},
			{name: "map[string]any 127 nil", fast: buildSafetyMapStringAny(127, nil), generic: buildSafetyMapStringMyAny(127, nil)},
			{name: "map[string]any 128 nil", fast: buildSafetyMapStringAny(128, nil), generic: buildSafetyMapStringMyAny(128, nil), wantDecodeErr: ErrLimitExceeded},
			{name: "map[string]any 129 nil", fast: buildSafetyMapStringAny(129, nil), generic: buildSafetyMapStringMyAny(129, nil), wantEncodeErr: ErrLimitExceeded},
			{name: "map[any]any 127 non-nil", fast: buildSafetyMapAnyAny(127, 1), generic: buildSafetyMapMyAnyMyAny(127, 1)},
			{name: "map[any]any 128 non-nil", fast: buildSafetyMapAnyAny(128, 1), generic: buildSafetyMapMyAnyMyAny(128, 1), wantEncodeErr: ErrLimitExceeded},
			{name: "map[any]any 129 non-nil", fast: buildSafetyMapAnyAny(129, 1), generic: buildSafetyMapMyAnyMyAny(129, 1), wantEncodeErr: ErrLimitExceeded},
			{name: "map[any]any 127 nil", fast: buildSafetyMapAnyAny(127, nil), generic: buildSafetyMapMyAnyMyAny(127, nil)},
			{name: "map[any]any 128 nil", fast: buildSafetyMapAnyAny(128, nil), generic: buildSafetyMapMyAnyMyAny(128, nil), wantDecodeErr: ErrLimitExceeded},
			{name: "map[any]any 129 nil", fast: buildSafetyMapAnyAny(129, nil), generic: buildSafetyMapMyAnyMyAny(129, nil), wantEncodeErr: ErrLimitExceeded},
		}
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var wire = encodeAndCheck(t, tt.fast, tt.generic, tt.wantEncodeErr)
			if tt.wantEncodeErr != nil {
				return
			}

			var (
				anyVal   any
				myAnyVal safetyMyAny
				anyErr   = NewDecoder(bytes.NewReader(wire)).Decode(&anyVal)
				myAnyErr = NewDecoder(bytes.NewReader(wire)).Decode(&myAnyVal)
			)

			if anyErr != tt.wantDecodeErr || myAnyErr != tt.wantDecodeErr {
				t.Fatalf("Decode parity error: any=%v myAny=%v, want %v", anyErr, myAnyErr, tt.wantDecodeErr)
			}
		})
	}

	t.Run("depth 254 nil vs non-nil decode parity", func(t *testing.T) {
		var cases = []struct {
			name         string
			wire         []byte
			wantAnyErr   error
			wantMyAnyErr error
		}{
			{name: "array 127 nil", wire: buildSafetyNestedArrayWire(127, 0xc0)},
			{name: "array 127 int", wire: buildSafetyNestedArrayWire(127, 0x01)},
			// Outer *any adds one interface visit level compared to *[]safetyMyAny.
			{name: "array 128 nil", wire: buildSafetyNestedArrayWire(128, 0xc0), wantAnyErr: ErrLimitExceeded, wantMyAnyErr: nil},
			{name: "array 128 int", wire: buildSafetyNestedArrayWire(128, 0x01), wantAnyErr: ErrLimitExceeded, wantMyAnyErr: ErrLimitExceeded},
			{name: "array 129 nil", wire: buildSafetyNestedArrayWire(129, 0xc0), wantAnyErr: ErrLimitExceeded, wantMyAnyErr: ErrLimitExceeded},
			{name: "map 127 nil", wire: buildSafetyNestedMapWire(127, 0xc0)},
			{name: "map 127 int", wire: buildSafetyNestedMapWire(127, 0x01)},
			{name: "map 128 nil", wire: buildSafetyNestedMapWire(128, 0xc0), wantAnyErr: ErrLimitExceeded},
			{name: "map 128 int", wire: buildSafetyNestedMapWire(128, 0x01), wantAnyErr: ErrLimitExceeded},
			{name: "map 129 nil", wire: buildSafetyNestedMapWire(129, 0xc0), wantAnyErr: ErrLimitExceeded},
		}

		for _, tt := range cases {
			t.Run(tt.name, func(t *testing.T) {
				var (
					anyTarget   any
					myAnyTarget []safetyMyAny
					anyErr      = NewDecoder(bytes.NewReader(tt.wire)).Decode(&anyTarget)
					myAnyErr    error
				)

				if anyErr != tt.wantAnyErr {
					t.Fatalf("Decode any = %v, want %v", anyErr, tt.wantAnyErr)
				}

				if tt.wire[0] == 0x91 {
					myAnyErr = NewDecoder(bytes.NewReader(tt.wire)).Decode(&myAnyTarget)
					if myAnyErr != tt.wantMyAnyErr {
						t.Fatalf("Decode []safetyMyAny = %v, want %v", myAnyErr, tt.wantMyAnyErr)
					}
				}
			})
		}
	})
}

func TestHotPathTruncated4GiBOOMGuard(t *testing.T) {
	var (
		sources = []struct {
			name  string
			build func(wire []byte) io.Reader
		}{
			{name: "streamingReader", build: func(wire []byte) io.Reader { return &decoderTestReader{data: wire, maxRead: 2} }},
			{name: "bytesReader", build: func(wire []byte) io.Reader { return bytes.NewReader(wire) }},
			{name: "bytesBuffer", build: func(wire []byte) io.Reader { return bytes.NewBuffer(wire) }},
		}
		cases = []struct {
			name    string
			wire    []byte
			wantErr error
		}{
			{name: "str32 0xffffffff", wire: []byte{0xdb, 0xff, 0xff, 0xff, 0xff}, wantErr: io.ErrUnexpectedEOF},
			{name: "bin32 0xffffffff", wire: []byte{0xc6, 0xff, 0xff, 0xff, 0xff}, wantErr: io.ErrUnexpectedEOF},
			{name: "array32 0xffffffff", wire: []byte{0xdd, 0xff, 0xff, 0xff, 0xff}, wantErr: ErrLimitExceeded},
			{name: "map32 0xffffffff", wire: []byte{0xdf, 0xff, 0xff, 0xff, 0xff}, wantErr: ErrLimitExceeded},
		}
	)

	for _, source := range sources {
		for _, tt := range cases {
			t.Run(source.name+"/"+tt.name, func(t *testing.T) {
				var (
					d   = NewDecoder(source.build(tt.wire))
					err error
				)

				if err = d.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: math.MaxUint32}); err != nil {
					t.Fatal(err)
				}

				var target any
				err = d.Decode(&target)

				var want = tt.wantErr
				if (tt.wire[0] == 0xdb || tt.wire[0] == 0xc6) && uint64(^uint(0)>>1) < math.MaxUint32 {
					want = ErrOverflow
				}

				if !errors.Is(err, want) {
					t.Fatalf("Decode %s via %s = %v, want %v", tt.name, source.name, err, want)
				}

				if want == io.ErrUnexpectedEOF && errors.Is(err, io.EOF) {
					t.Fatalf("Decode %s via %s matched clean io.EOF", tt.name, source.name)
				}
			})
		}
	}
}

func TestHotPathLifecycleAndNoAliasing(t *testing.T) {
	t.Run("Encoder.Close clears bufferWriter", func(t *testing.T) {
		var (
			output bytes.Buffer
			enc    = NewEncoder(&output)
			err    error
		)

		if err = enc.Encode("hello"); err != nil {
			t.Fatal(err)
		}

		if enc.reflected.writer.state.bufferWriter == nil {
			t.Fatal("expected bufferWriter to be attached before Close")
		}

		if err = enc.Close(); err != nil {
			t.Fatal(err)
		}

		if enc.reflected.writer.state.writer != nil {
			t.Fatal("expected writer to be nil after Close")
		}

		if enc.reflected.writer.state.bufferWriter != nil {
			t.Fatal("expected bufferWriter to be nil after Close")
		}
	})

	t.Run("DecodeString and DecodeBytes do not alias backing slice", func(t *testing.T) {
		var (
			strBuf bytes.Buffer
			binBuf bytes.Buffer
			err    error
		)

		if err = NewWriter(&strBuf).EncodeString("immutable-string-value"); err != nil {
			t.Fatal(err)
		}

		if err = NewWriter(&binBuf).EncodeBytes([]byte("immutable-binary-value")); err != nil {
			t.Fatal(err)
		}

		var (
			strBacking = append([]byte(nil), strBuf.Bytes()...)
			binBacking = append([]byte(nil), binBuf.Bytes()...)
			gotStr     string
			gotBin     []byte
		)

		if gotStr, err = NewReader(bytes.NewReader(strBacking)).DecodeString(); err != nil {
			t.Fatal(err)
		}

		if gotBin, err = NewReader(bytes.NewReader(binBacking)).DecodeBytes(); err != nil {
			t.Fatal(err)
		}

		for index := range strBacking {
			strBacking[index] = 'X'
		}

		for index := range binBacking {
			binBacking[index] = 'Y'
		}

		if gotStr != "immutable-string-value" {
			t.Fatalf("DecodeString aliased backing slice: got %q", gotStr)
		}

		if string(gotBin) != "immutable-binary-value" {
			t.Fatalf("DecodeBytes aliased backing slice: got %q", gotBin)
		}

		if err = NewReader(bytes.NewBuffer(strBuf.Bytes())).Skip(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("Decoder.Decode struct/slice/string/map do not alias backing slice", func(t *testing.T) {
		type record struct {
			Text    string
			Payload []byte
			Meta    map[string]string
		}

		var (
			input = record{
				Text:    "hello-world",
				Payload: []byte{1, 2, 3, 4, 5},
				Meta:    map[string]string{"k1": "v1", "k2": "v2"},
			}
			encoded bytes.Buffer
			err     error
		)

		if err = NewEncoder(&encoded).Encode(&input); err != nil {
			t.Fatal(err)
		}

		var (
			backingBuf    = append([]byte(nil), encoded.Bytes()...)
			backingReader = append([]byte(nil), encoded.Bytes()...)
			fromBuffer    record
			fromReader    record
		)

		if err = NewDecoder(bytes.NewBuffer(backingBuf)).Decode(&fromBuffer); err != nil {
			t.Fatal(err)
		}

		if err = NewDecoder(bytes.NewReader(backingReader)).Decode(&fromReader); err != nil {
			t.Fatal(err)
		}

		for index := range backingBuf {
			backingBuf[index] = 0xAA
		}

		for index := range backingReader {
			backingReader[index] = 0xBB
		}

		if !reflect.DeepEqual(fromBuffer, input) {
			t.Fatalf("bytes.Buffer Decode aliased backing slice: got %+v want %+v", fromBuffer, input)
		}

		if !reflect.DeepEqual(fromReader, input) {
			t.Fatalf("bytes.Reader Decode aliased backing slice: got %+v want %+v", fromReader, input)
		}
	})
}

func TestHotPathHooksAndTypes(t *testing.T) {
	t.Run("named slice map and float32 without hooks", func(t *testing.T) {
		var (
			inSlice  = safetyNamedInt64Slice{-1, 0, 42}
			inMap    = safetyNamedStringInt64Map{"a": 1, "b": -2}
			inFloat  = safetyNamedFloat32(3.25)
			buf      bytes.Buffer
			enc      = NewEncoder(&buf)
			outSlice safetyNamedInt64Slice
			outMap   safetyNamedStringInt64Map
			outFloat safetyNamedFloat32
			err      error
		)

		if err = enc.Encode(inSlice); err != nil {
			t.Fatal(err)
		}

		if err = enc.Encode(inMap); err != nil {
			t.Fatal(err)
		}

		if err = enc.Encode(inFloat); err != nil {
			t.Fatal(err)
		}

		var dec = NewDecoder(&buf)
		if err = dec.Decode(&outSlice); err != nil || !reflect.DeepEqual(outSlice, inSlice) {
			t.Fatalf("named slice roundtrip = (%v, %v), want %v", outSlice, err, inSlice)
		}

		if err = dec.Decode(&outMap); err != nil || !reflect.DeepEqual(outMap, inMap) {
			t.Fatalf("named map roundtrip = (%v, %v), want %v", outMap, err, inMap)
		}

		if err = dec.Decode(&outFloat); err != nil || outFloat != inFloat {
			t.Fatalf("named float32 roundtrip = (%v, %v), want %v", outFloat, err, inFloat)
		}
	})

	t.Run("value and pointer hooks on named slice map and float32", func(t *testing.T) {
		var (
			valSlice = safetyValSliceHook{1, 2}
			ptrSlice = safetyPtrSliceHook{1, 2}
			valMap   = safetyValMapHook{"x": 1}
			ptrMap   = safetyPtrMapHook{"x": 1}
			valF32   = safetyValFloat32Hook(1.5)
			ptrF32   = safetyPtrFloat32Hook(1.5)
			tests    = []struct {
				name string
				in   any
				want string
			}{
				{name: "val slice hook", in: valSlice, want: "val-slice-hook"},
				{name: "ptr slice hook", in: &ptrSlice, want: "ptr-slice-hook"},
				{name: "val map hook", in: valMap, want: "val-map-hook"},
				{name: "ptr map hook", in: &ptrMap, want: "ptr-map-hook"},
				{name: "val float32 hook", in: valF32, want: "val-f32-hook"},
				{name: "ptr float32 hook", in: &ptrF32, want: "ptr-f32-hook"},
			}
		)

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var (
					buf bytes.Buffer
					got string
					err error
				)

				if err = NewEncoder(&buf).Encode(tt.in); err != nil {
					t.Fatal(err)
				}

				if got, err = NewReader(&buf).DecodeString(); err != nil || got != tt.want {
					t.Fatalf("Encode hook %s = (%q, %v), want %q", tt.name, got, err, tt.want)
				}
			})
		}

		var (
			wire   bytes.Buffer
			outS   safetyPtrSliceHook
			outM   safetyPtrMapHook
			outF32 safetyPtrFloat32Hook
			err    error
		)

		if err = NewWriter(&wire).EncodeString("ptr-slice-hook"); err != nil {
			t.Fatal(err)
		}

		if err = NewDecoder(&wire).Decode(&outS); err != nil || len(outS) != 1 || outS[0] != 99 {
			t.Fatalf("Decode ptr slice hook = (%v, %v)", outS, err)
		}

		if err = NewWriter(&wire).EncodeString("ptr-map-hook"); err != nil {
			t.Fatal(err)
		}

		if err = NewDecoder(&wire).Decode(&outM); err != nil || outM["hook"] != 7 {
			t.Fatalf("Decode ptr map hook = (%v, %v)", outM, err)
		}

		if err = NewWriter(&wire).EncodeString("ptr-f32-hook"); err != nil {
			t.Fatal(err)
		}

		if err = NewDecoder(&wire).Decode(&outF32); err != nil || outF32 != 12.5 {
			t.Fatalf("Decode ptr float32 hook = (%v, %v)", outF32, err)
		}
	})

	t.Run("map[any]any unhashable keys and nil key", func(t *testing.T) {
		var (
			unhashableCases = []struct {
				name string
				wire []byte
			}{
				{name: "binary key", wire: []byte{0x81, 0xc4, 0x01, 0x02, 0xc0}},
				{name: "array key", wire: []byte{0x81, 0x90, 0xc0}},
				{name: "map key", wire: []byte{0x81, 0x80, 0xc0}},
			}
		)

		for _, tt := range unhashableCases {
			t.Run(tt.name, func(t *testing.T) {
				var (
					target map[any]any
					err    = NewDecoder(bytes.NewReader(tt.wire)).Decode(&target)
				)

				if err != ErrTypeMismatch {
					t.Fatalf("Decode %s = %v, want ErrTypeMismatch", tt.name, err)
				}
			})
		}

		var (
			input  = map[any]any{nil: "null-key", "ok": int64(42)}
			buf    bytes.Buffer
			output map[any]any
			err    error
		)

		if err = NewEncoder(&buf).Encode(input); err != nil {
			t.Fatal(err)
		}

		if err = NewDecoder(&buf).Decode(&output); err != nil {
			t.Fatal(err)
		}

		if output[nil] != "null-key" || output["ok"] != uint64(42) {
			t.Fatalf("map[any]any nil key roundtrip = %#v, want %#v", output, input)
		}
	})

	t.Run("float32 signaling NaN bit-exact roundtrip", func(t *testing.T) {
		const signalingNaNBits uint32 = 0x7f812345

		var (
			input = math.Float32frombits(signalingNaNBits)
			buf   bytes.Buffer
			got   float32
			err   error
		)

		if err = NewEncoder(&buf).Encode(input); err != nil {
			t.Fatal(err)
		}

		if err = NewDecoder(&buf).Decode(&got); err != nil {
			t.Fatal(err)
		}

		if math.Float32bits(got) != signalingNaNBits {
			t.Fatalf("float32 sNaN bits = %08x, want %08x", math.Float32bits(got), signalingNaNBits)
		}
	})
}

func TestBatchConcreteSliceEncodeParity(t *testing.T) {
	var (
		nilInt64      []int64
		emptyInt64    = []int64{}
		boundaryInt64 = []int64{
			math.MinInt64, math.MinInt32 - 1, math.MinInt32, math.MinInt16 - 1, math.MinInt16,
			math.MinInt8 - 1, math.MinInt8, -33, -32, -1, 0, 127, 128,
			math.MaxUint8, math.MaxUint8 + 1, math.MaxUint16, math.MaxUint16 + 1,
			math.MaxUint32, math.MaxUint32 + 1, math.MaxInt64,
		}
		multiChunkInt64 = make([]int64, 200)
		nilInt          []int
		emptyInt        = []int{}
		boundaryInt     = []int{
			math.MinInt32, math.MinInt16 - 1, math.MinInt16, math.MinInt8 - 1, math.MinInt8,
			-33, -32, -1, 0, 127, 128, math.MaxUint8, math.MaxUint8 + 1,
			math.MaxUint16, math.MaxUint16 + 1, math.MaxInt32,
		}
		multiChunkInt  = make([]int, 200)
		nilUint64      []uint64
		emptyUint64    = []uint64{}
		boundaryUint64 = []uint64{
			0, 127, 128, math.MaxUint8, math.MaxUint8 + 1,
			math.MaxUint16, math.MaxUint16 + 1, math.MaxUint32, math.MaxUint32 + 1, math.MaxUint64,
		}
		multiChunkU64   = make([]uint64, 200)
		nilFloat64      []float64
		emptyFloat64    = []float64{}
		boundaryFloat64 = []float64{
			0, math.Copysign(0, -1), 1.5, -1.5, math.Inf(1), math.Inf(-1),
			math.Float64frombits(0x7ff0000000000001),
			math.Float64frombits(0x7ff8000000000005),
			math.SmallestNonzeroFloat64,
			math.MaxFloat64,
		}
		nilBool     []bool
		emptyBool   = []bool{}
		largeBool   = make([]bool, 65536)
		nilString   []string
		emptyString = []string{}
		boundaryStr = []string{
			"",
			"a",
			strings.Repeat("x", 31),
			strings.Repeat("y", 32),
			strings.Repeat("z", 255),
			strings.Repeat("w", 256),
			strings.Repeat("v", 65535),
			strings.Repeat("u", 65536),
			"\xff\xfe\x00\x80",
		}
		nilPtrInt64   *[]int64
		nilPtrInt     *[]int
		nilPtrUint64  *[]uint64
		nilPtrFloat64 *[]float64
		nilPtrBool    *[]bool
		nilPtrString  *[]string
	)

	for index := range multiChunkInt64 {
		if index%2 == 0 {
			multiChunkInt64[index] = math.MaxInt64 - int64(index)
			multiChunkInt[index] = math.MaxInt32 - index
			multiChunkU64[index] = math.MaxUint64 - uint64(index)
		} else {
			multiChunkInt64[index] = math.MinInt64 + int64(index)
			multiChunkInt[index] = math.MinInt32 + index
			multiChunkU64[index] = uint64(index % 128)
		}
	}

	for index := range largeBool {
		largeBool[index] = index%3 == 0
	}

	var cases = []struct {
		name  string
		value any
	}{
		{name: "[]int64 nil", value: nilInt64},
		{name: "[]int64 empty", value: emptyInt64},
		{name: "[]int64 boundaries", value: boundaryInt64},
		{name: "[]int64 multi-chunk", value: multiChunkInt64},
		{name: "*[]int64 nil ptr", value: nilPtrInt64},
		{name: "*[]int64 ptr to nil", value: &nilInt64},
		{name: "*[]int64 ptr to empty", value: &emptyInt64},
		{name: "*[]int64 ptr to boundaries", value: &boundaryInt64},
		{name: "[]int nil", value: nilInt},
		{name: "[]int empty", value: emptyInt},
		{name: "[]int boundaries", value: boundaryInt},
		{name: "[]int multi-chunk", value: multiChunkInt},
		{name: "*[]int nil ptr", value: nilPtrInt},
		{name: "*[]int ptr to boundaries", value: &boundaryInt},
		{name: "[]uint64 nil", value: nilUint64},
		{name: "[]uint64 empty", value: emptyUint64},
		{name: "[]uint64 boundaries", value: boundaryUint64},
		{name: "[]uint64 multi-chunk", value: multiChunkU64},
		{name: "*[]uint64 nil ptr", value: nilPtrUint64},
		{name: "*[]uint64 ptr to boundaries", value: &boundaryUint64},
		{name: "[]float64 nil", value: nilFloat64},
		{name: "[]float64 empty", value: emptyFloat64},
		{name: "[]float64 boundaries", value: boundaryFloat64},
		{name: "*[]float64 nil ptr", value: nilPtrFloat64},
		{name: "*[]float64 ptr to boundaries", value: &boundaryFloat64},
		{name: "[]bool nil", value: nilBool},
		{name: "[]bool empty", value: emptyBool},
		{name: "[]bool array32", value: largeBool},
		{name: "*[]bool nil ptr", value: nilPtrBool},
		{name: "*[]bool ptr to array32", value: &largeBool},
		{name: "[]string nil", value: nilString},
		{name: "[]string empty", value: emptyString},
		{name: "[]string boundaries", value: boundaryStr},
		{name: "*[]string nil ptr", value: nilPtrString},
		{name: "*[]string ptr to boundaries", value: &boundaryStr},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var (
				fastBuf   bytes.Buffer
				streamBuf bytes.Buffer
				streamDst = &hotPathStreamWriter{buffer: &streamBuf}
				fastErr   = NewEncoder(&fastBuf).Encode(tt.value)
				streamErr = NewEncoder(streamDst).Encode(tt.value)
			)

			if fastErr != nil || streamErr != nil {
				t.Fatalf("Encode fast=%v stream=%v", fastErr, streamErr)
			}

			if !bytes.Equal(fastBuf.Bytes(), streamBuf.Bytes()) {
				t.Fatalf("wire mismatch: fast len=%d stream len=%d", fastBuf.Len(), streamBuf.Len())
			}
		})
	}

	t.Run("preserves existing buffer prefix and unread offset", func(t *testing.T) {
		var (
			buf bytes.Buffer
			enc = NewEncoder(&buf)
			err error
		)

		buf.WriteString("discard-me")
		_ = buf.Next(len("discard-me"))
		buf.WriteString("prefix:")
		if err = enc.Encode(&boundaryInt64); err != nil {
			t.Fatal(err)
		}

		var (
			streamBuf bytes.Buffer
			streamDst = &hotPathStreamWriter{buffer: &streamBuf}
		)

		streamBuf.WriteString("prefix:")
		if err = NewEncoder(streamDst).Encode(&boundaryInt64); err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(buf.Bytes(), streamBuf.Bytes()) {
			t.Fatalf("prefixed buffer wire mismatch: got %x want %x", buf.Bytes(), streamBuf.Bytes())
		}
	})

	t.Run("pointer slice depth parity inside []any", func(t *testing.T) {
		var (
			nonEmpty = []int64{1}
			empty    = []int64{}
			nilPtr   *[]int64
			cases    = []struct {
				name    string
				fast    any
				generic any
				wantErr error
			}{
				{
					name:    "levels 126 non-empty *[]int64",
					fast:    buildSafetyAnySlice(126, &nonEmpty),
					generic: buildSafetyMyAnySlice(126, &nonEmpty),
				},
				{
					name:    "levels 127 non-empty *[]int64",
					fast:    buildSafetyAnySlice(127, &nonEmpty),
					generic: buildSafetyMyAnySlice(127, &nonEmpty),
					wantErr: ErrLimitExceeded,
				},
				{
					name:    "levels 127 empty *[]int64",
					fast:    buildSafetyAnySlice(127, &empty),
					generic: buildSafetyMyAnySlice(127, &empty),
				},
				{
					name:    "levels 127 nil *[]int64",
					fast:    buildSafetyAnySlice(127, nilPtr),
					generic: buildSafetyMyAnySlice(127, nilPtr),
				},
				{
					name:    "levels 128 empty *[]int64",
					fast:    buildSafetyAnySlice(128, &empty),
					generic: buildSafetyMyAnySlice(128, &empty),
					wantErr: ErrLimitExceeded,
				},
			}
		)

		for _, tt := range cases {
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
					t.Fatalf("wire mismatch: fast=%x generic=%x", fastBuf.Bytes(), genericBuf.Bytes())
				}
			})
		}
	})

	t.Run("struct size ceilings", func(t *testing.T) {
		var (
			writerSize      = reflect.TypeFor[Writer]().Size()
			writerStateSize = reflect.TypeFor[writerState]().Size()
			readerSize      = reflect.TypeFor[Reader]().Size()
			readerStateSize = reflect.TypeFor[readerState]().Size()
		)

		if writerSize > 8 {
			t.Fatalf("Writer size = %d, want <= 8", writerSize)
		}

		if writerStateSize > 80 {
			t.Fatalf("writerState size = %d, want <= 80", writerStateSize)
		}

		if readerSize > 8 {
			t.Fatalf("Reader size = %d, want <= 8", readerSize)
		}

		if readerStateSize > 112 {
			t.Fatalf("readerState size = %d, want <= 112", readerStateSize)
		}
	})
}

func appendSafetyString(dst []byte, s string) (out []byte) {
	var n = len(s)
	switch {
	case n <= 31:
		dst = append(dst, byte(0xa0|n))
	case n <= math.MaxUint8:
		dst = append(dst, 0xd9, byte(n))
	case n <= math.MaxUint16:
		dst = append(dst, 0xda, byte(n>>8), byte(n))
	default:
		dst = append(dst, 0xdb, byte(n>>24), byte(n>>16), byte(n>>8), byte(n))
	}

	return append(dst, s...)
}

func appendSafetyMapHeader(dst []byte, count uint32) (out []byte) {
	switch {
	case count <= 15:
		return append(dst, byte(0x80|count))
	case count <= math.MaxUint16:
		return append(dst, 0xde, byte(count>>8), byte(count))
	default:
		return append(dst, 0xdf, byte(count>>24), byte(count>>16), byte(count>>8), byte(count))
	}
}

func assertSafetyMapErrorParity(t *testing.T, label string, gotErr error, wantErr error, gotRem int, wantRem int) {
	t.Helper()

	if (gotErr == nil) != (wantErr == nil) {
		t.Fatalf("%s error mismatch: got=%v want=%v", label, gotErr, wantErr)
	}

	if gotErr != nil && gotErr.Error() != wantErr.Error() {
		t.Fatalf("%s error text mismatch: got=%q want=%q", label, gotErr.Error(), wantErr.Error())
	}

	if gotErr != nil {
		var sentinels = []error{
			ErrInvalidFormat,
			ErrUnsupportedType,
			ErrTypeMismatch,
			ErrOverflow,
			ErrLimitExceeded,
			io.EOF,
			io.ErrUnexpectedEOF,
		}

		for _, sentinel := range sentinels {
			if errors.Is(gotErr, sentinel) != errors.Is(wantErr, sentinel) {
				t.Fatalf("%s sentinel %v mismatch: got=%v want=%v", label, sentinel, gotErr, wantErr)
			}
		}
	}

	if gotRem != wantRem {
		t.Fatalf("%s cursor remaining mismatch: got=%d want=%d (err=%v)", label, gotRem, wantRem, gotErr)
	}
}

func compareConcreteMapFloat64(t *testing.T, label string, got map[string]float64, want map[string]float64) {
	t.Helper()

	if (got == nil) != (want == nil) {
		t.Fatalf("%s nilness mismatch: got=%v want=%v", label, got == nil, want == nil)
	}

	if len(got) != len(want) {
		t.Fatalf("%s len mismatch: got=%d want=%d", label, len(got), len(want))
	}

	for key, wantVal := range want {
		var (
			gotVal float64
			ok     bool
		)

		if gotVal, ok = got[key]; !ok {
			t.Fatalf("%s missing key %q", label, key)
		}

		if math.Float64bits(gotVal) != math.Float64bits(wantVal) {
			t.Fatalf("%s key %q bits=%016x want=%016x", label, key, math.Float64bits(gotVal), math.Float64bits(wantVal))
		}
	}
}

func parseSafetyMapWireEntries(t *testing.T, wire []byte) (header []byte, entries map[string][]byte) {
	t.Helper()

	var (
		src   = bytes.NewReader(wire)
		r     = NewReader(src)
		count uint32
		err   error
	)

	if count, err = r.DecodeMapHeader(); err != nil {
		t.Fatalf("DecodeMapHeader failed: %v (wire=%x)", err, wire)
	}

	var headerEnd = len(wire) - src.Len()
	header = wire[:headerEnd]
	entries = make(map[string][]byte, count)
	for index := uint32(0); index < count; index++ {
		var (
			keyStart = len(wire) - src.Len()
			key      string
		)

		if key, err = r.DecodeString(); err != nil {
			t.Fatalf("DecodeString key #%d failed: %v", index, err)
		}

		var keyEnd = len(wire) - src.Len()
		if err = r.Skip(); err != nil {
			t.Fatalf("Skip value for key %q failed: %v", key, err)
		}

		var valEnd = len(wire) - src.Len()
		entries[key] = wire[keyStart:valEnd]
		if keyEnd > valEnd {
			t.Fatalf("invalid key/value slice bounds for key %q", key)
		}
	}

	if src.Len() != 0 {
		t.Fatalf("trailing wire bytes: %d remaining", src.Len())
	}

	return header, entries
}

func TestBatchConcreteMapEncodeParity(t *testing.T) {
	var (
		keyFix31 = strings.Repeat("a", 31)
		keyStr8  = strings.Repeat("b", 32)
		keyStr8M = strings.Repeat("c", 255)
		keyStr16 = strings.Repeat("d", 256)
		keyStr32 = strings.Repeat("e", 65536)
		keyRaw   = "\xff\xfe\x00\x80"

		nilMapInt64      map[string]int64
		emptyMapInt64    = map[string]int64{}
		boundaryMapInt64 = map[string]int64{
			"":         math.MinInt64,
			"min32-1":  math.MinInt32 - 1,
			"min32":    math.MinInt32,
			"min16-1":  math.MinInt16 - 1,
			"min16":    math.MinInt16,
			"min8-1":   math.MinInt8 - 1,
			"min8":     math.MinInt8,
			"-33":      -33,
			"-32":      -32,
			"-1":       -1,
			"0":        0,
			"127":      127,
			"128":      128,
			"maxu8":    math.MaxUint8,
			"maxu8+1":  math.MaxUint8 + 1,
			"maxu16":   math.MaxUint16,
			"maxu16+1": math.MaxUint16 + 1,
			"maxu32":   math.MaxUint32,
			"maxu32+1": math.MaxUint32 + 1,
			"max64":    math.MaxInt64,
			keyFix31:   -1000,
			keyStr8:    42,
			keyStr8M:   65536,
			keyStr16:   -70000,
			keyStr32:   1 << 40,
			keyRaw:     -1,
		}
		largeMapInt64 = make(map[string]int64, 140)

		nilMapInt      map[string]int
		emptyMapInt    = map[string]int{}
		boundaryMapInt = map[string]int{
			"":         math.MinInt32,
			"min16-1":  math.MinInt16 - 1,
			"min16":    math.MinInt16,
			"min8-1":   math.MinInt8 - 1,
			"min8":     math.MinInt8,
			"-33":      -33,
			"-32":      -32,
			"-1":       -1,
			"0":        0,
			"127":      127,
			"128":      128,
			"maxu8":    math.MaxUint8,
			"maxu8+1":  math.MaxUint8 + 1,
			"maxu16":   math.MaxUint16,
			"maxu16+1": math.MaxUint16 + 1,
			"max32":    math.MaxInt32,
			keyStr16:   -999,
		}

		nilMapUint64      map[string]uint64
		emptyMapUint64    = map[string]uint64{}
		boundaryMapUint64 = map[string]uint64{
			"":         0,
			"127":      127,
			"128":      128,
			"maxu8":    math.MaxUint8,
			"maxu8+1":  math.MaxUint8 + 1,
			"maxu16":   math.MaxUint16,
			"maxu16+1": math.MaxUint16 + 1,
			"maxu32":   math.MaxUint32,
			"maxu32+1": math.MaxUint32 + 1,
			"maxu64":   math.MaxUint64,
			keyStr8:    40000,
			keyStr16:   1 << 50,
		}

		nilMapFloat64      map[string]float64
		emptyMapFloat64    = map[string]float64{}
		boundaryMapFloat64 = map[string]float64{
			"zero":     0,
			"negzero":  math.Copysign(0, -1),
			"pos":      1.5,
			"neg":      -1.5,
			"posinf":   math.Inf(1),
			"neginf":   math.Inf(-1),
			"nan1":     math.Float64frombits(0x7ff0000000000001),
			"nan2":     math.Float64frombits(0x7ff8000000000005),
			"smallest": math.SmallestNonzeroFloat64,
			"max":      math.MaxFloat64,
			keyStr16:   3.25,
		}

		nilMapBool      map[string]bool
		emptyMapBool    = map[string]bool{}
		boundaryMapBool = make(map[string]bool, 100)

		nilMapString      map[string]string
		emptyMapString    = map[string]string{}
		boundaryMapString = map[string]string{
			"":       "",
			"a":      "b",
			keyFix31: strings.Repeat("x", 31),
			keyStr8:  strings.Repeat("y", 32),
			keyStr8M: strings.Repeat("z", 255),
			keyStr16: strings.Repeat("w", 256),
			keyStr32: strings.Repeat("u", 65536),
			keyRaw:   "\xff\xfe\x00\x80",
		}

		ptrHookVal     = safetyPtrMapHook{"x": 1}
		nilValHook     safetyValMapHook
		nestedIntMap   = map[string]int{"inner": 99}
		nestedSlice    = []int64{-5, 0, 50000}
		nilMapAny      map[string]any
		emptyMapAny    = map[string]any{}
		boundaryMapAny = map[string]any{
			"nil":          nil,
			"true":         true,
			"false":        false,
			"str-empty":    "",
			"str-fix":      "hello",
			"str-str8":     strings.Repeat("s", 40),
			"str-str16":    strings.Repeat("t", 300),
			"str-str32":    strings.Repeat("u", 65536),
			"str-raw":      "\xff\x00\x80",
			"int-neg":      -42,
			"int-pos":      100000,
			"int64-min":    int64(math.MinInt64),
			"int64-max":    int64(math.MaxInt64),
			"uint64-zero":  uint64(0),
			"uint64-max":   uint64(math.MaxUint64),
			"float64-nan":  math.Float64frombits(0x7ff8000000000005),
			"float64-neg0": math.Copysign(0, -1),
			"float32":      float32(1.25),
			"int32":        int32(-7),
			"bytes":        []byte{0x01, 0x02, 0x03},
			"nested-slice": nestedSlice,
			"ptr-slice":    &nestedSlice,
			"nested-map":   nestedIntMap,
			"ptr-map":      &nestedIntMap,
			"nested-any":   map[string]any{"k": "v", "n": int64(7)},
			"named-map":    safetyNamedStringInt64Map{"n": 3},
			"named-slice":  safetyNamedInt64Slice{1, 2},
			"named-f32":    safetyNamedFloat32(2.5),
			"val-hook":     safetyValMapHook{"a": 1},
			"nil-val-hook": nilValHook,
			"ptr-hook":     &ptrHookVal,
			keyStr16:       "long-key-value",
		}

		nilPtrMapInt64   *map[string]int64
		nilPtrMapInt     *map[string]int
		nilPtrMapUint64  *map[string]uint64
		nilPtrMapFloat64 *map[string]float64
		nilPtrMapBool    *map[string]bool
		nilPtrMapString  *map[string]string
		nilPtrMapAny     *map[string]any
	)

	for index := 0; index < 140; index++ {
		if index%2 == 0 {
			largeMapInt64[fmt.Sprintf("k-%03d", index)] = math.MaxInt64 - int64(index)
		} else {
			largeMapInt64[fmt.Sprintf("k-%03d", index)] = math.MinInt64 + int64(index)
		}
	}

	for index := 0; index < 100; index++ {
		boundaryMapBool[fmt.Sprintf("flag-%03d", index)] = index%3 == 0
	}

	var exactWireCases = []struct {
		name  string
		value any
	}{
		{name: "map[string]int64 nil", value: nilMapInt64},
		{name: "map[string]int64 empty", value: emptyMapInt64},
		{name: "*map[string]int64 nil ptr", value: nilPtrMapInt64},
		{name: "*map[string]int64 ptr to nil", value: &nilMapInt64},
		{name: "*map[string]int64 ptr to empty", value: &emptyMapInt64},
		{name: "map[string]int nil", value: nilMapInt},
		{name: "map[string]int empty", value: emptyMapInt},
		{name: "*map[string]int nil ptr", value: nilPtrMapInt},
		{name: "*map[string]int ptr to nil", value: &nilMapInt},
		{name: "*map[string]int ptr to empty", value: &emptyMapInt},
		{name: "map[string]uint64 nil", value: nilMapUint64},
		{name: "map[string]uint64 empty", value: emptyMapUint64},
		{name: "*map[string]uint64 nil ptr", value: nilPtrMapUint64},
		{name: "*map[string]uint64 ptr to nil", value: &nilMapUint64},
		{name: "*map[string]uint64 ptr to empty", value: &emptyMapUint64},
		{name: "map[string]float64 nil", value: nilMapFloat64},
		{name: "map[string]float64 empty", value: emptyMapFloat64},
		{name: "*map[string]float64 nil ptr", value: nilPtrMapFloat64},
		{name: "*map[string]float64 ptr to nil", value: &nilMapFloat64},
		{name: "*map[string]float64 ptr to empty", value: &emptyMapFloat64},
		{name: "map[string]bool nil", value: nilMapBool},
		{name: "map[string]bool empty", value: emptyMapBool},
		{name: "*map[string]bool nil ptr", value: nilPtrMapBool},
		{name: "*map[string]bool ptr to nil", value: &nilMapBool},
		{name: "*map[string]bool ptr to empty", value: &emptyMapBool},
		{name: "map[string]string nil", value: nilMapString},
		{name: "map[string]string empty", value: emptyMapString},
		{name: "*map[string]string nil ptr", value: nilPtrMapString},
		{name: "*map[string]string ptr to nil", value: &nilMapString},
		{name: "*map[string]string ptr to empty", value: &emptyMapString},
		{name: "map[string]any nil", value: nilMapAny},
		{name: "map[string]any empty", value: emptyMapAny},
		{name: "*map[string]any nil ptr", value: nilPtrMapAny},
		{name: "*map[string]any ptr to nil", value: &nilMapAny},
		{name: "*map[string]any ptr to empty", value: &emptyMapAny},
	}

	for _, tt := range exactWireCases {
		t.Run(tt.name, func(t *testing.T) {
			var (
				fastBuf   bytes.Buffer
				streamBuf bytes.Buffer
				streamDst = &hotPathStreamWriter{buffer: &streamBuf}
				fastErr   = NewEncoder(&fastBuf).Encode(tt.value)
				streamErr = NewEncoder(streamDst).Encode(tt.value)
			)

			if fastErr != nil || streamErr != nil {
				t.Fatalf("Encode fast=%v stream=%v", fastErr, streamErr)
			}

			if !bytes.Equal(fastBuf.Bytes(), streamBuf.Bytes()) {
				t.Fatalf("wire mismatch: fast=%x stream=%x", fastBuf.Bytes(), streamBuf.Bytes())
			}
		})
	}

	var mapWireCases = []struct {
		name  string
		value any
	}{
		{name: "map[string]int64 boundaries", value: boundaryMapInt64},
		{name: "*map[string]int64 boundaries", value: &boundaryMapInt64},
		{name: "map[string]int64 large", value: largeMapInt64},
		{name: "map[string]int boundaries", value: boundaryMapInt},
		{name: "*map[string]int boundaries", value: &boundaryMapInt},
		{name: "map[string]uint64 boundaries", value: boundaryMapUint64},
		{name: "*map[string]uint64 boundaries", value: &boundaryMapUint64},
		{name: "map[string]float64 boundaries", value: boundaryMapFloat64},
		{name: "*map[string]float64 boundaries", value: &boundaryMapFloat64},
		{name: "map[string]bool boundaries", value: boundaryMapBool},
		{name: "*map[string]bool boundaries", value: &boundaryMapBool},
		{name: "map[string]string boundaries", value: boundaryMapString},
		{name: "*map[string]string boundaries", value: &boundaryMapString},
		{name: "map[string]any mixed", value: boundaryMapAny},
		{name: "*map[string]any mixed", value: &boundaryMapAny},
	}

	for _, tt := range mapWireCases {
		t.Run(tt.name, func(t *testing.T) {
			var (
				fastBuf   bytes.Buffer
				streamBuf bytes.Buffer
				streamDst = &hotPathStreamWriter{buffer: &streamBuf}
				fastErr   = NewEncoder(&fastBuf).Encode(tt.value)
				streamErr = NewEncoder(streamDst).Encode(tt.value)
			)

			if fastErr != nil || streamErr != nil {
				t.Fatalf("Encode fast=%v stream=%v", fastErr, streamErr)
			}

			var (
				fastHeader, fastEntries     = parseSafetyMapWireEntries(t, fastBuf.Bytes())
				streamHeader, streamEntries = parseSafetyMapWireEntries(t, streamBuf.Bytes())
			)

			if !bytes.Equal(fastHeader, streamHeader) {
				t.Fatalf("map header mismatch: fast=%x stream=%x", fastHeader, streamHeader)
			}

			if len(fastEntries) != len(streamEntries) {
				t.Fatalf("entry count mismatch: fast=%d stream=%d", len(fastEntries), len(streamEntries))
			}

			for key, wantEntry := range streamEntries {
				var (
					gotEntry []byte
					ok       bool
				)

				if gotEntry, ok = fastEntries[key]; !ok {
					t.Fatalf("missing key %q in fast output", key)
				}

				if key == "nested-any" {
					var (
						gotSubHeader, gotSubEntries   = parseSafetyMapWireEntries(t, gotEntry[stringHeaderLen(len(key))+len(key):])
						wantSubHeader, wantSubEntries = parseSafetyMapWireEntries(t, wantEntry[stringHeaderLen(len(key))+len(key):])
					)

					if !bytes.Equal(gotSubHeader, wantSubHeader) || !reflect.DeepEqual(gotSubEntries, wantSubEntries) {
						t.Fatalf("nested-any wire mismatch")
					}

					continue
				}

				if !bytes.Equal(gotEntry, wantEntry) {
					t.Fatalf("entry %q wire mismatch: fast=%x stream=%x", key, gotEntry, wantEntry)
				}
			}
		})
	}

	t.Run("exact capacity buffer avoids extra growth", func(t *testing.T) {
		var (
			sample = newConcreteMapStringInt64(16)
			refBuf bytes.Buffer
			err    error
		)

		if err = NewEncoder(&refBuf).Encode(&sample); err != nil {
			t.Fatal(err)
		}

		var (
			exactBuf bytes.Buffer
			enc      = NewEncoder(&exactBuf)
		)

		exactBuf.Grow(refBuf.Len())
		var beforeCap = exactBuf.Cap()
		if err = enc.Encode(&sample); err != nil {
			t.Fatal(err)
		}

		if exactBuf.Cap() != beforeCap {
			t.Fatalf("exact-capacity buffer grew from %d to %d", beforeCap, exactBuf.Cap())
		}

		if exactBuf.Len() != refBuf.Len() {
			t.Fatalf("encoded length = %d, want %d", exactBuf.Len(), refBuf.Len())
		}
	})

	t.Run("preserves existing buffer prefix and unread offset", func(t *testing.T) {
		var (
			sample = map[string]int64{"only": -123456}
			buf    bytes.Buffer
			enc    = NewEncoder(&buf)
			err    error
		)

		buf.WriteString("discard-me")
		_ = buf.Next(len("discard-me"))
		buf.WriteString("prefix:")
		if err = enc.Encode(&sample); err != nil {
			t.Fatal(err)
		}

		var (
			streamBuf bytes.Buffer
			streamDst = &hotPathStreamWriter{buffer: &streamBuf}
		)

		streamBuf.WriteString("prefix:")
		if err = NewEncoder(streamDst).Encode(&sample); err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(buf.Bytes(), streamBuf.Bytes()) {
			t.Fatalf("prefixed buffer wire mismatch: got %x want %x", buf.Bytes(), streamBuf.Bytes())
		}
	})

	t.Run("pointer and leaf map depth parity inside []any", func(t *testing.T) {
		var (
			nonEmptyInt64 = map[string]int64{"k": 1}
			emptyInt64    = map[string]int64{}
			nilInt64Map   map[string]int64
			nilPtrInt64   *map[string]int64
			nonEmptyAny   = map[string]any{"k": 1}
			nilValAny     = map[string]any{"k": nil}
			hookValAny    = map[string]any{"k": safetyValMapHook{"a": 1}}
			emptyAny      = map[string]any{}
			nilPtrAny     *map[string]any
			cases         = []struct {
				name    string
				fast    any
				generic any
				wantErr error
			}{
				{
					name:    "levels 126 non-empty *map[string]int64",
					fast:    buildSafetyAnySlice(126, &nonEmptyInt64),
					generic: buildSafetyMyAnySlice(126, &nonEmptyInt64),
				},
				{
					name:    "levels 127 non-empty *map[string]int64",
					fast:    buildSafetyAnySlice(127, &nonEmptyInt64),
					generic: buildSafetyMyAnySlice(127, &nonEmptyInt64),
					wantErr: ErrLimitExceeded,
				},
				{
					name:    "levels 127 empty *map[string]int64",
					fast:    buildSafetyAnySlice(127, &emptyInt64),
					generic: buildSafetyMyAnySlice(127, &emptyInt64),
				},
				{
					name:    "levels 127 ptr-to-nil *map[string]int64",
					fast:    buildSafetyAnySlice(127, &nilInt64Map),
					generic: buildSafetyMyAnySlice(127, &nilInt64Map),
				},
				{
					name:    "levels 127 nil *map[string]int64",
					fast:    buildSafetyAnySlice(127, nilPtrInt64),
					generic: buildSafetyMyAnySlice(127, nilPtrInt64),
				},
				{
					name:    "levels 128 empty *map[string]int64",
					fast:    buildSafetyAnySlice(128, &emptyInt64),
					generic: buildSafetyMyAnySlice(128, &emptyInt64),
					wantErr: ErrLimitExceeded,
				},
				{
					name:    "levels 126 non-empty *map[string]any",
					fast:    buildSafetyAnySlice(126, &nonEmptyAny),
					generic: buildSafetyMyAnySlice(126, &nonEmptyAny),
				},
				{
					name:    "levels 127 non-empty *map[string]any",
					fast:    buildSafetyAnySlice(127, &nonEmptyAny),
					generic: buildSafetyMyAnySlice(127, &nonEmptyAny),
					wantErr: ErrLimitExceeded,
				},
				{
					name:    "levels 127 empty *map[string]any",
					fast:    buildSafetyAnySlice(127, &emptyAny),
					generic: buildSafetyMyAnySlice(127, &emptyAny),
				},
				{
					name:    "levels 127 nil *map[string]any",
					fast:    buildSafetyAnySlice(127, nilPtrAny),
					generic: buildSafetyMyAnySlice(127, nilPtrAny),
				},
				{
					name:    "levels 127 map[string]any with nil value",
					fast:    buildSafetyAnySlice(127, nilValAny),
					generic: buildSafetyMyAnySlice(127, nilValAny),
				},
				{
					name:    "levels 127 map[string]any with Encodee value",
					fast:    buildSafetyAnySlice(127, hookValAny),
					generic: buildSafetyMyAnySlice(127, hookValAny),
				},
				{
					name:    "levels 127 map[string]any with non-nil scalar value",
					fast:    buildSafetyAnySlice(127, nonEmptyAny),
					generic: buildSafetyMyAnySlice(127, nonEmptyAny),
					wantErr: ErrLimitExceeded,
				},
			}
		)

		for _, tt := range cases {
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
					t.Fatalf("wire mismatch: fast=%x generic=%x", fastBuf.Bytes(), genericBuf.Bytes())
				}
			})
		}
	})

	t.Run("map[string]any unsupported value and terminal failure parity", func(t *testing.T) {
		var (
			badMap    = map[string]any{"bad": func() {}}
			fastBuf   bytes.Buffer
			streamBuf bytes.Buffer
			fastEnc   = NewEncoder(&fastBuf)
			streamEnc = NewEncoder(&hotPathStreamWriter{buffer: &streamBuf})
			fastErr   = fastEnc.Encode(&badMap)
			streamErr = streamEnc.Encode(&badMap)
		)

		if fastErr != ErrUnsupportedType || streamErr != ErrUnsupportedType {
			t.Fatalf("Encode bad map fast=%v stream=%v, want %v", fastErr, streamErr, ErrUnsupportedType)
		}

		if !bytes.Equal(fastBuf.Bytes(), streamBuf.Bytes()) {
			t.Fatalf("partial wire mismatch: fast=%x stream=%x", fastBuf.Bytes(), streamBuf.Bytes())
		}

		var (
			beforeLen = fastBuf.Len()
			followUp  = map[string]int64{"a": 1}
		)

		if err := fastEnc.Encode(&followUp); err != ErrUnsupportedType {
			t.Fatalf("follow-up Encode = %v, want %v", err, ErrUnsupportedType)
		}

		if fastBuf.Len() != beforeLen {
			t.Fatalf("follow-up Encode wrote %d bytes after terminal error", fastBuf.Len()-beforeLen)
		}
	})
}

func TestBatchConcreteMapDecodeParity(t *testing.T) {
	var (
		longKey  = strings.Repeat("k", 300)
		str8Key  = strings.Repeat("a", 40)
		str16Key = strings.Repeat("b", 260)
		trailer  = appendSafetyString(nil, "after")
	)

	t.Run("map[string]int wire and tag parity", func(t *testing.T) {
		var (
			wire   = appendSafetyMapHeader(nil, 15)
			buf64  [8]byte
			buf32  [4]byte
			buf16  [2]byte
			u32val uint32 = 0x7fffffff
			u64val uint64 = 0x000000007fffffff
			i32val int32  = math.MinInt32
			i64val int64  = -100000
		)

		wire = appendSafetyString(wire, "")
		wire = append(wire, 0x00)
		wire = appendSafetyString(wire, "posfix")
		wire = append(wire, 0x7f)
		wire = appendSafetyString(wire, "negfix-min")
		wire = append(wire, 0xe0)
		wire = appendSafetyString(wire, "negfix-one")
		wire = append(wire, 0xff)
		wire = appendSafetyString(wire, "u8")
		wire = append(wire, 0xcc, 0xff)
		binary.BigEndian.PutUint16(buf16[:], 0x1234)
		wire = appendSafetyString(wire, "u16")
		wire = append(wire, 0xcd)
		wire = append(wire, buf16[:]...)
		binary.BigEndian.PutUint32(buf32[:], u32val)
		wire = appendSafetyString(wire, "u32")
		wire = append(wire, 0xce)
		wire = append(wire, buf32[:]...)
		binary.BigEndian.PutUint64(buf64[:], u64val)
		wire = appendSafetyString(wire, "u64")
		wire = append(wire, 0xcf)
		wire = append(wire, buf64[:]...)
		wire = appendSafetyString(wire, "i8")
		wire = append(wire, 0xd0, 0x80)
		binary.BigEndian.PutUint16(buf16[:], 0x8000)
		wire = appendSafetyString(wire, "i16")
		wire = append(wire, 0xd1)
		wire = append(wire, buf16[:]...)
		binary.BigEndian.PutUint32(buf32[:], uint32(i32val))
		wire = appendSafetyString(wire, "i32")
		wire = append(wire, 0xd2)
		wire = append(wire, buf32[:]...)
		binary.BigEndian.PutUint64(buf64[:], uint64(i64val))
		wire = appendSafetyString(wire, "i64")
		wire = append(wire, 0xd3)
		wire = append(wire, buf64[:]...)
		wire = appendSafetyString(wire, str8Key)
		wire = append(wire, 0x2a)
		wire = appendSafetyString(wire, str16Key)
		wire = append(wire, 0xfb)
		wire = append(wire, 0xdb, 0x00, 0x00, 0x01, 0x2c)
		wire = append(wire, longKey...)
		wire = append(wire, 0x07)

		var (
			withTrailer = append(append([]byte(nil), wire...), trailer...)
			streamSrc   = &decoderTestReader{data: withTrailer, maxRead: 2}
			brSrc       = bytes.NewReader(withTrailer)
			bbSrc       = bytes.NewBuffer(append([]byte(nil), withTrailer...))
			streamDec   = NewDecoder(streamSrc)
			brDec       = NewDecoder(brSrc)
			bbDec       = NewDecoder(bbSrc)
			streamOut   map[string]int
			brOut       map[string]int
			bbOut       map[string]int
			streamAfter string
			brAfter     string
			bbAfter     string
			err         error
		)

		if err = streamDec.Decode(&streamOut); err != nil {
			t.Fatalf("stream Decode = %v", err)
		}

		if err = brDec.Decode(&brOut); err != nil {
			t.Fatalf("bytes.Reader Decode = %v", err)
		}

		if err = bbDec.Decode(&bbOut); err != nil {
			t.Fatalf("bytes.Buffer Decode = %v", err)
		}

		if !reflect.DeepEqual(brOut, streamOut) || !reflect.DeepEqual(bbOut, streamOut) {
			t.Fatalf("map[string]int mismatch: br=%v bb=%v stream=%v", brOut, bbOut, streamOut)
		}

		if err = streamDec.Decode(&streamAfter); err != nil || streamAfter != "after" {
			t.Fatalf("stream trailing = (%q, %v)", streamAfter, err)
		}

		if err = brDec.Decode(&brAfter); err != nil || brAfter != "after" {
			t.Fatalf("bytes.Reader trailing = (%q, %v)", brAfter, err)
		}

		if err = bbDec.Decode(&bbAfter); err != nil || bbAfter != "after" {
			t.Fatalf("bytes.Buffer trailing = (%q, %v)", bbAfter, err)
		}

		var multi = make(map[string]int, 48)
		for index := 0; index < 48; index++ {
			multi[fmt.Sprintf("entry-%02d", index)] = index*300 - 5000
		}

		var multiBuf bytes.Buffer
		if err = NewEncoder(&multiBuf).Encode(multi); err != nil {
			t.Fatal(err)
		}

		var (
			multiWire = multiBuf.Bytes()
			multiBR   map[string]int
			multiBB   map[string]int
		)

		if err = NewDecoder(bytes.NewReader(multiWire)).Decode(&multiBR); err != nil || !reflect.DeepEqual(multiBR, multi) {
			t.Fatalf("multi-refill bytes.Reader = (%d, %v)", len(multiBR), err)
		}

		if err = NewDecoder(bytes.NewBuffer(append([]byte(nil), multiWire...))).Decode(&multiBB); err != nil || !reflect.DeepEqual(multiBB, multi) {
			t.Fatalf("multi-refill bytes.Buffer = (%d, %v)", len(multiBB), err)
		}

		var errorCases = []struct {
			name string
			wire []byte
		}{
			{name: "uint64 overflow MaxInt64+1", wire: []byte{0x81, 0xa1, 'k', 0xcf, 0x80, 0, 0, 0, 0, 0, 0, 0, 0x01}},
			{name: "uint64 overflow MaxUint64", wire: []byte{0x81, 0xa1, 'k', 0xcf, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}},
			{name: "uint32 0x80000000 platform int", wire: []byte{0x81, 0xa1, 'k', 0xce, 0x80, 0, 0, 0, 0x01}},
			{name: "int64 MaxInt64 platform int", wire: []byte{0x81, 0xa1, 'k', 0xd3, 0x7f, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}},
			{name: "int64 MinInt64 platform int", wire: []byte{0x81, 0xa1, 'k', 0xd3, 0x80, 0, 0, 0, 0, 0, 0, 0, 0x01}},
			{name: "0xc1 header", wire: []byte{0xc1, 0x01}},
			{name: "0xc1 key", wire: []byte{0x81, 0xc1, 0x01}},
			{name: "0xc1 value", wire: []byte{0x81, 0xa1, 'k', 0xc1, 0x01}},
			{name: "int key", wire: []byte{0x81, 0x01, 0x02}},
			{name: "nil key", wire: []byte{0x81, 0xc0, 0x02}},
			{name: "ext key", wire: []byte{0x81, 0xd4, 0x01, 0x02}},
			{name: "nil value", wire: []byte{0x81, 0xa1, 'k', 0xc0, 0x01}},
			{name: "bool value", wire: []byte{0x81, 0xa1, 'k', 0xc3, 0x01}},
			{name: "float64 value", wire: []byte{0x81, 0xa1, 'k', 0xcb, 0, 0, 0, 0, 0, 0, 0, 0}},
			{name: "string value", wire: []byte{0x81, 0xa1, 'k', 0xa1, 'v'}},
			{name: "ext value", wire: []byte{0x81, 0xa1, 'k', 0xd4, 0x01, 0x02}},
		}

		for _, tc := range errorCases {
			t.Run(tc.name, func(t *testing.T) {
				var (
					sSrc = &decoderTestReader{data: tc.wire, maxRead: 2}
					rSrc = bytes.NewReader(tc.wire)
					bSrc = bytes.NewBuffer(append([]byte(nil), tc.wire...))
					sOut map[string]int
					rOut map[string]int
					bOut map[string]int
					sErr = NewDecoder(sSrc).Decode(&sOut)
					rErr = NewDecoder(rSrc).Decode(&rOut)
					bErr = NewDecoder(bSrc).Decode(&bOut)
				)

				assertSafetyMapErrorParity(t, "bytes.Reader/"+tc.name, rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
				assertSafetyMapErrorParity(t, "bytes.Buffer/"+tc.name, bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
				if sErr == nil && (!reflect.DeepEqual(rOut, sOut) || !reflect.DeepEqual(bOut, sOut)) {
					t.Fatalf("%s value mismatch: br=%v bb=%v stream=%v", tc.name, rOut, bOut, sOut)
				}
			})
		}

		t.Run("key MaxPayloadBytes limit", func(t *testing.T) {
			var (
				limitWire = []byte{0x81, 0xa5, 'h', 'e', 'l', 'l', 'o', 0x01}
				sSrc      = &decoderTestReader{data: limitWire, maxRead: 2}
				rSrc      = bytes.NewReader(limitWire)
				bSrc      = bytes.NewBuffer(append([]byte(nil), limitWire...))
				sDec      = NewDecoder(sSrc)
				rDec      = NewDecoder(rSrc)
				bDec      = NewDecoder(bSrc)
				sOut      map[string]int
				rOut      map[string]int
				bOut      map[string]int
			)

			_ = sDec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 4})
			_ = rDec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 4})
			_ = bDec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 4})

			var (
				sErr = sDec.Decode(&sOut)
				rErr = rDec.Decode(&rOut)
				bErr = bDec.Decode(&bOut)
			)

			if !errors.Is(sErr, ErrLimitExceeded) {
				t.Fatalf("expected ErrLimitExceeded, got %v", sErr)
			}

			assertSafetyMapErrorParity(t, "bytes.Reader/limit", rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
			assertSafetyMapErrorParity(t, "bytes.Buffer/limit", bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
		})

		t.Run("truncation at every byte offset", func(t *testing.T) {
			var sample = []byte{0x82, 0xd9, 0x03, 'k', 'e', 'y', 0xd3, 0, 0, 0, 0, 0, 0, 0, 0x05, 0xa1, 'b', 0x01}
			for cut := 0; cut < len(sample); cut++ {
				var (
					prefix = sample[:cut]
					sSrc   = &decoderTestReader{data: prefix, maxRead: 2}
					rSrc   = bytes.NewReader(prefix)
					bSrc   = bytes.NewBuffer(append([]byte(nil), prefix...))
					sOut   map[string]int
					rOut   map[string]int
					bOut   map[string]int
					sErr   = NewDecoder(sSrc).Decode(&sOut)
					rErr   = NewDecoder(rSrc).Decode(&rOut)
					bErr   = NewDecoder(bSrc).Decode(&bOut)
				)

				assertSafetyMapErrorParity(t, fmt.Sprintf("bytes.Reader/cut=%d", cut), rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
				assertSafetyMapErrorParity(t, fmt.Sprintf("bytes.Buffer/cut=%d", cut), bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
			}
		})
	})

	t.Run("map[string]uint64 wire and tag parity", func(t *testing.T) {
		var (
			wire  = appendSafetyMapHeader(nil, 12)
			buf64 [8]byte
			buf32 [4]byte
			buf16 [2]byte
		)

		wire = appendSafetyString(wire, "")
		wire = append(wire, 0x00)
		wire = appendSafetyString(wire, "posfix")
		wire = append(wire, 0x7f)
		wire = appendSafetyString(wire, "u8")
		wire = append(wire, 0xcc, 0xff)
		binary.BigEndian.PutUint16(buf16[:], 0xffff)
		wire = appendSafetyString(wire, "u16")
		wire = append(wire, 0xcd)
		wire = append(wire, buf16[:]...)
		binary.BigEndian.PutUint32(buf32[:], math.MaxUint32)
		wire = appendSafetyString(wire, "u32")
		wire = append(wire, 0xce)
		wire = append(wire, buf32[:]...)
		binary.BigEndian.PutUint64(buf64[:], math.MaxUint64)
		wire = appendSafetyString(wire, "u64")
		wire = append(wire, 0xcf)
		wire = append(wire, buf64[:]...)
		wire = appendSafetyString(wire, "i8")
		wire = append(wire, 0xd0, 0x7f)
		binary.BigEndian.PutUint16(buf16[:], 0x7fff)
		wire = appendSafetyString(wire, "i16")
		wire = append(wire, 0xd1)
		wire = append(wire, buf16[:]...)
		binary.BigEndian.PutUint32(buf32[:], math.MaxInt32)
		wire = appendSafetyString(wire, "i32")
		wire = append(wire, 0xd2)
		wire = append(wire, buf32[:]...)
		binary.BigEndian.PutUint64(buf64[:], math.MaxInt64)
		wire = appendSafetyString(wire, "i64")
		wire = append(wire, 0xd3)
		wire = append(wire, buf64[:]...)
		wire = appendSafetyString(wire, str8Key)
		wire = append(wire, 0x09)
		wire = appendSafetyString(wire, longKey)
		wire = append(wire, 0x2a)

		var (
			withTrailer = append(append([]byte(nil), wire...), trailer...)
			streamSrc   = &decoderTestReader{data: withTrailer, maxRead: 2}
			brSrc       = bytes.NewReader(withTrailer)
			bbSrc       = bytes.NewBuffer(append([]byte(nil), withTrailer...))
			streamDec   = NewDecoder(streamSrc)
			brDec       = NewDecoder(brSrc)
			bbDec       = NewDecoder(bbSrc)
			streamOut   map[string]uint64
			brOut       map[string]uint64
			bbOut       map[string]uint64
			streamAfter string
			brAfter     string
			bbAfter     string
			err         error
		)

		if err = streamDec.Decode(&streamOut); err != nil {
			t.Fatalf("stream Decode = %v", err)
		}

		if err = brDec.Decode(&brOut); err != nil {
			t.Fatalf("bytes.Reader Decode = %v", err)
		}

		if err = bbDec.Decode(&bbOut); err != nil {
			t.Fatalf("bytes.Buffer Decode = %v", err)
		}

		if !reflect.DeepEqual(brOut, streamOut) || !reflect.DeepEqual(bbOut, streamOut) {
			t.Fatalf("map[string]uint64 mismatch: br=%v bb=%v stream=%v", brOut, bbOut, streamOut)
		}

		if err = streamDec.Decode(&streamAfter); err != nil || streamAfter != "after" {
			t.Fatalf("stream trailing = (%q, %v)", streamAfter, err)
		}

		if err = brDec.Decode(&brAfter); err != nil || brAfter != "after" {
			t.Fatalf("bytes.Reader trailing = (%q, %v)", brAfter, err)
		}

		if err = bbDec.Decode(&bbAfter); err != nil || bbAfter != "after" {
			t.Fatalf("bytes.Buffer trailing = (%q, %v)", bbAfter, err)
		}

		var errorCases = []struct {
			name string
			wire []byte
		}{
			{name: "negfix -1", wire: []byte{0x81, 0xa1, 'k', 0xff, 0x01}},
			{name: "negfix -32", wire: []byte{0x81, 0xa1, 'k', 0xe0, 0x01}},
			{name: "int8 -1", wire: []byte{0x81, 0xa1, 'k', 0xd0, 0xff, 0x01}},
			{name: "int16 -1", wire: []byte{0x81, 0xa1, 'k', 0xd1, 0xff, 0xff, 0x01}},
			{name: "int32 -1", wire: []byte{0x81, 0xa1, 'k', 0xd2, 0xff, 0xff, 0xff, 0xff, 0x01}},
			{name: "int64 MinInt64", wire: []byte{0x81, 0xa1, 'k', 0xd3, 0x80, 0, 0, 0, 0, 0, 0, 0, 0x01}},
			{name: "0xc1 header", wire: []byte{0xc1, 0x01}},
			{name: "0xc1 key", wire: []byte{0x81, 0xc1, 0x01}},
			{name: "0xc1 value", wire: []byte{0x81, 0xa1, 'k', 0xc1, 0x01}},
			{name: "int key", wire: []byte{0x81, 0x01, 0x02}},
			{name: "nil value", wire: []byte{0x81, 0xa1, 'k', 0xc0, 0x01}},
			{name: "bool value", wire: []byte{0x81, 0xa1, 'k', 0xc2, 0x01}},
			{name: "float64 value", wire: []byte{0x81, 0xa1, 'k', 0xcb, 0, 0, 0, 0, 0, 0, 0, 0}},
			{name: "ext value", wire: []byte{0x81, 0xa1, 'k', 0xd4, 0x01, 0x02}},
		}

		for _, tc := range errorCases {
			t.Run(tc.name, func(t *testing.T) {
				var (
					sSrc = &decoderTestReader{data: tc.wire, maxRead: 2}
					rSrc = bytes.NewReader(tc.wire)
					bSrc = bytes.NewBuffer(append([]byte(nil), tc.wire...))
					sOut map[string]uint64
					rOut map[string]uint64
					bOut map[string]uint64
					sErr = NewDecoder(sSrc).Decode(&sOut)
					rErr = NewDecoder(rSrc).Decode(&rOut)
					bErr = NewDecoder(bSrc).Decode(&bOut)
				)

				assertSafetyMapErrorParity(t, "bytes.Reader/"+tc.name, rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
				assertSafetyMapErrorParity(t, "bytes.Buffer/"+tc.name, bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
			})
		}

		t.Run("truncation at every byte offset", func(t *testing.T) {
			var sample = []byte{0x82, 0xd9, 0x03, 'k', 'e', 'y', 0xcf, 0, 0, 0, 0, 0, 0, 0, 0x05, 0xa1, 'b', 0x01}
			for cut := 0; cut < len(sample); cut++ {
				var (
					prefix = sample[:cut]
					sSrc   = &decoderTestReader{data: prefix, maxRead: 2}
					rSrc   = bytes.NewReader(prefix)
					bSrc   = bytes.NewBuffer(append([]byte(nil), prefix...))
					sOut   map[string]uint64
					rOut   map[string]uint64
					bOut   map[string]uint64
					sErr   = NewDecoder(sSrc).Decode(&sOut)
					rErr   = NewDecoder(rSrc).Decode(&rOut)
					bErr   = NewDecoder(bSrc).Decode(&bOut)
				)

				assertSafetyMapErrorParity(t, fmt.Sprintf("bytes.Reader/cut=%d", cut), rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
				assertSafetyMapErrorParity(t, fmt.Sprintf("bytes.Buffer/cut=%d", cut), bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
			}
		})
	})

	t.Run("map[string]float64 wire and tag parity", func(t *testing.T) {
		var (
			wire          = appendSafetyMapHeader(nil, 17)
			buf64         [8]byte
			buf32         [4]byte
			appendF64Bits = func(k string, bits uint64) {
				binary.BigEndian.PutUint64(buf64[:], bits)
				wire = appendSafetyString(wire, k)
				wire = append(wire, 0xcb)
				wire = append(wire, buf64[:]...)
			}
			appendF32Bits = func(k string, bits uint32) {
				binary.BigEndian.PutUint32(buf32[:], bits)
				wire = appendSafetyString(wire, k)
				wire = append(wire, 0xca)
				wire = append(wire, buf32[:]...)
			}
		)

		appendF64Bits("f64-poszero", math.Float64bits(0))
		appendF64Bits("f64-negzero", math.Float64bits(math.Copysign(0, -1)))
		appendF64Bits("f64-val", math.Float64bits(-3.25))
		appendF64Bits("f64-posinf", math.Float64bits(math.Inf(1)))
		appendF64Bits("f64-neginf", math.Float64bits(math.Inf(-1)))
		appendF64Bits("f64-max", math.Float64bits(math.MaxFloat64))
		appendF64Bits("f64-subnormal", math.Float64bits(math.SmallestNonzeroFloat64))
		appendF64Bits("f64-qnan", 0x7ff8000000000005)
		appendF64Bits("f64-snan", 0x7ff0000000000001)
		appendF32Bits("f32-poszero", math.Float32bits(0))
		appendF32Bits("f32-negzero", math.Float32bits(float32(math.Copysign(0, -1))))
		appendF32Bits("f32-val", math.Float32bits(1.5))
		appendF32Bits("f32-posinf", math.Float32bits(float32(math.Inf(1))))
		appendF32Bits("f32-neginf", math.Float32bits(float32(math.Inf(-1))))
		appendF32Bits("f32-nan", 0x7fc00003)
		appendF64Bits(str8Key, math.Float64bits(42.5))
		appendF32Bits(longKey, math.Float32bits(-0.5))

		var (
			withTrailer = append(append([]byte(nil), wire...), trailer...)
			streamSrc   = &decoderTestReader{data: withTrailer, maxRead: 2}
			brSrc       = bytes.NewReader(withTrailer)
			bbSrc       = bytes.NewBuffer(append([]byte(nil), withTrailer...))
			streamDec   = NewDecoder(streamSrc)
			brDec       = NewDecoder(brSrc)
			bbDec       = NewDecoder(bbSrc)
			streamOut   map[string]float64
			brOut       map[string]float64
			bbOut       map[string]float64
			streamAfter string
			brAfter     string
			bbAfter     string
			err         error
		)

		if err = streamDec.Decode(&streamOut); err != nil {
			t.Fatalf("stream Decode = %v", err)
		}

		if err = brDec.Decode(&brOut); err != nil {
			t.Fatalf("bytes.Reader Decode = %v", err)
		}

		if err = bbDec.Decode(&bbOut); err != nil {
			t.Fatalf("bytes.Buffer Decode = %v", err)
		}

		compareConcreteMapFloat64(t, "bytes.Reader", brOut, streamOut)
		compareConcreteMapFloat64(t, "bytes.Buffer", bbOut, streamOut)
		if !math.Signbit(brOut["f64-negzero"]) || !math.Signbit(brOut["f32-negzero"]) {
			t.Fatal("negative zero sign bit not preserved")
		}

		if math.Float64bits(brOut["f64-qnan"]) != 0x7ff8000000000005 {
			t.Fatalf("f64 qNaN bits = %016x", math.Float64bits(brOut["f64-qnan"]))
		}

		if math.Float64bits(brOut["f64-snan"]) != 0x7ff0000000000001 {
			t.Fatalf("f64 sNaN bits = %016x", math.Float64bits(brOut["f64-snan"]))
		}

		if !math.IsNaN(brOut["f32-nan"]) {
			t.Fatalf("f32 NaN did not widen to NaN: %v", brOut["f32-nan"])
		}

		if err = streamDec.Decode(&streamAfter); err != nil || streamAfter != "after" {
			t.Fatalf("stream trailing = (%q, %v)", streamAfter, err)
		}

		if err = brDec.Decode(&brAfter); err != nil || brAfter != "after" {
			t.Fatalf("bytes.Reader trailing = (%q, %v)", brAfter, err)
		}

		if err = bbDec.Decode(&bbAfter); err != nil || bbAfter != "after" {
			t.Fatalf("bytes.Buffer trailing = (%q, %v)", bbAfter, err)
		}

		var errorCases = []struct {
			name string
			wire []byte
		}{
			{name: "int fixint value", wire: []byte{0x81, 0xa1, 'k', 0x01, 0x02}},
			{name: "int64 value", wire: []byte{0x81, 0xa1, 'k', 0xd3, 0, 0, 0, 0, 0, 0, 0, 0x01}},
			{name: "0xc1 header", wire: []byte{0xc1, 0x01}},
			{name: "0xc1 key", wire: []byte{0x81, 0xc1, 0x01}},
			{name: "0xc1 value", wire: []byte{0x81, 0xa1, 'k', 0xc1, 0x01}},
			{name: "int key", wire: []byte{0x81, 0x01, 0xcb, 0, 0, 0, 0, 0, 0, 0, 0}},
			{name: "nil value", wire: []byte{0x81, 0xa1, 'k', 0xc0, 0x01}},
			{name: "bool value", wire: []byte{0x81, 0xa1, 'k', 0xc3, 0x01}},
			{name: "ext value", wire: []byte{0x81, 0xa1, 'k', 0xd4, 0x01, 0x02}},
		}

		for _, tc := range errorCases {
			t.Run(tc.name, func(t *testing.T) {
				var (
					sSrc = &decoderTestReader{data: tc.wire, maxRead: 2}
					rSrc = bytes.NewReader(tc.wire)
					bSrc = bytes.NewBuffer(append([]byte(nil), tc.wire...))
					sOut map[string]float64
					rOut map[string]float64
					bOut map[string]float64
					sErr = NewDecoder(sSrc).Decode(&sOut)
					rErr = NewDecoder(rSrc).Decode(&rOut)
					bErr = NewDecoder(bSrc).Decode(&bOut)
				)

				assertSafetyMapErrorParity(t, "bytes.Reader/"+tc.name, rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
				assertSafetyMapErrorParity(t, "bytes.Buffer/"+tc.name, bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
			})
		}

		t.Run("truncation at every byte offset", func(t *testing.T) {
			var sample = []byte{0x82, 0xa1, 'a', 0xca, 0x3f, 0x80, 0, 0, 0xa1, 'b', 0xcb, 0x40, 0, 0, 0, 0, 0, 0, 0}
			for cut := 0; cut < len(sample); cut++ {
				var (
					prefix = sample[:cut]
					sSrc   = &decoderTestReader{data: prefix, maxRead: 2}
					rSrc   = bytes.NewReader(prefix)
					bSrc   = bytes.NewBuffer(append([]byte(nil), prefix...))
					sOut   map[string]float64
					rOut   map[string]float64
					bOut   map[string]float64
					sErr   = NewDecoder(sSrc).Decode(&sOut)
					rErr   = NewDecoder(rSrc).Decode(&rOut)
					bErr   = NewDecoder(bSrc).Decode(&bOut)
				)

				assertSafetyMapErrorParity(t, fmt.Sprintf("bytes.Reader/cut=%d", cut), rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
				assertSafetyMapErrorParity(t, fmt.Sprintf("bytes.Buffer/cut=%d", cut), bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
			}
		})
	})

	t.Run("map[string]bool wire and tag parity", func(t *testing.T) {
		var wire = appendSafetyMapHeader(nil, 5)
		wire = appendSafetyString(wire, "")
		wire = append(wire, 0xc2)
		wire = appendSafetyString(wire, "yes")
		wire = append(wire, 0xc3)
		wire = appendSafetyString(wire, "no")
		wire = append(wire, 0xc2)
		wire = appendSafetyString(wire, str8Key)
		wire = append(wire, 0xc3)
		wire = appendSafetyString(wire, longKey)
		wire = append(wire, 0xc2)

		var (
			withTrailer = append(append([]byte(nil), wire...), trailer...)
			streamSrc   = &decoderTestReader{data: withTrailer, maxRead: 2}
			brSrc       = bytes.NewReader(withTrailer)
			bbSrc       = bytes.NewBuffer(append([]byte(nil), withTrailer...))
			streamDec   = NewDecoder(streamSrc)
			brDec       = NewDecoder(brSrc)
			bbDec       = NewDecoder(bbSrc)
			streamOut   map[string]bool
			brOut       map[string]bool
			bbOut       map[string]bool
			streamAfter string
			brAfter     string
			bbAfter     string
			err         error
		)

		if err = streamDec.Decode(&streamOut); err != nil {
			t.Fatalf("stream Decode = %v", err)
		}

		if err = brDec.Decode(&brOut); err != nil {
			t.Fatalf("bytes.Reader Decode = %v", err)
		}

		if err = bbDec.Decode(&bbOut); err != nil {
			t.Fatalf("bytes.Buffer Decode = %v", err)
		}

		if !reflect.DeepEqual(brOut, streamOut) || !reflect.DeepEqual(bbOut, streamOut) {
			t.Fatalf("map[string]bool mismatch: br=%v bb=%v stream=%v", brOut, bbOut, streamOut)
		}

		if err = streamDec.Decode(&streamAfter); err != nil || streamAfter != "after" {
			t.Fatalf("stream trailing = (%q, %v)", streamAfter, err)
		}

		if err = brDec.Decode(&brAfter); err != nil || brAfter != "after" {
			t.Fatalf("bytes.Reader trailing = (%q, %v)", brAfter, err)
		}

		if err = bbDec.Decode(&bbAfter); err != nil || bbAfter != "after" {
			t.Fatalf("bytes.Buffer trailing = (%q, %v)", bbAfter, err)
		}

		var errorCases = []struct {
			name string
			wire []byte
		}{
			{name: "int 0 value", wire: []byte{0x81, 0xa1, 'k', 0x00, 0x01}},
			{name: "int 1 value", wire: []byte{0x81, 0xa1, 'k', 0x01, 0x01}},
			{name: "0xc1 header", wire: []byte{0xc1, 0x01}},
			{name: "0xc1 key", wire: []byte{0x81, 0xc1, 0xc2}},
			{name: "0xc1 value", wire: []byte{0x81, 0xa1, 'k', 0xc1, 0x01}},
			{name: "int key", wire: []byte{0x81, 0x01, 0xc2}},
			{name: "nil value", wire: []byte{0x81, 0xa1, 'k', 0xc0, 0x01}},
			{name: "string value", wire: []byte{0x81, 0xa1, 'k', 0xa1, 't'}},
			{name: "ext value", wire: []byte{0x81, 0xa1, 'k', 0xd4, 0x01, 0x02}},
		}

		for _, tc := range errorCases {
			t.Run(tc.name, func(t *testing.T) {
				var (
					sSrc = &decoderTestReader{data: tc.wire, maxRead: 2}
					rSrc = bytes.NewReader(tc.wire)
					bSrc = bytes.NewBuffer(append([]byte(nil), tc.wire...))
					sOut map[string]bool
					rOut map[string]bool
					bOut map[string]bool
					sErr = NewDecoder(sSrc).Decode(&sOut)
					rErr = NewDecoder(rSrc).Decode(&rOut)
					bErr = NewDecoder(bSrc).Decode(&bOut)
				)

				assertSafetyMapErrorParity(t, "bytes.Reader/"+tc.name, rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
				assertSafetyMapErrorParity(t, "bytes.Buffer/"+tc.name, bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
			})
		}

		t.Run("truncation at every byte offset", func(t *testing.T) {
			var sample = []byte{0x82, 0xd9, 0x02, 'k', '1', 0xc3, 0xa2, 'k', '2', 0xc2}
			for cut := 0; cut < len(sample); cut++ {
				var (
					prefix = sample[:cut]
					sSrc   = &decoderTestReader{data: prefix, maxRead: 2}
					rSrc   = bytes.NewReader(prefix)
					bSrc   = bytes.NewBuffer(append([]byte(nil), prefix...))
					sOut   map[string]bool
					rOut   map[string]bool
					bOut   map[string]bool
					sErr   = NewDecoder(sSrc).Decode(&sOut)
					rErr   = NewDecoder(rSrc).Decode(&rOut)
					bErr   = NewDecoder(bSrc).Decode(&bOut)
				)

				assertSafetyMapErrorParity(t, fmt.Sprintf("bytes.Reader/cut=%d", cut), rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
				assertSafetyMapErrorParity(t, fmt.Sprintf("bytes.Buffer/cut=%d", cut), bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
			}
		})
	})

	t.Run("map[string]int64 wire and tag parity", func(t *testing.T) {
		var (
			wire   = appendSafetyMapHeader(nil, 15)
			buf64  [8]byte
			buf32  [4]byte
			buf16  [2]byte
			u32val uint32 = math.MaxUint32
			u64val uint64 = math.MaxInt64
			i32val int32  = math.MinInt32
			i64val int64  = math.MinInt64
		)

		wire = appendSafetyString(wire, "")
		wire = append(wire, 0x00)
		wire = appendSafetyString(wire, "posfix")
		wire = append(wire, 0x7f)
		wire = appendSafetyString(wire, "negfix-min")
		wire = append(wire, 0xe0)
		wire = appendSafetyString(wire, "negfix-one")
		wire = append(wire, 0xff)
		wire = appendSafetyString(wire, "u8")
		wire = append(wire, 0xcc, 0xff)
		binary.BigEndian.PutUint16(buf16[:], 0xffff)
		wire = appendSafetyString(wire, "u16")
		wire = append(wire, 0xcd)
		wire = append(wire, buf16[:]...)
		binary.BigEndian.PutUint32(buf32[:], u32val)
		wire = appendSafetyString(wire, "u32")
		wire = append(wire, 0xce)
		wire = append(wire, buf32[:]...)
		binary.BigEndian.PutUint64(buf64[:], u64val)
		wire = appendSafetyString(wire, "u64")
		wire = append(wire, 0xcf)
		wire = append(wire, buf64[:]...)
		wire = appendSafetyString(wire, "i8")
		wire = append(wire, 0xd0, 0x80)
		binary.BigEndian.PutUint16(buf16[:], 0x8000)
		wire = appendSafetyString(wire, "i16")
		wire = append(wire, 0xd1)
		wire = append(wire, buf16[:]...)
		binary.BigEndian.PutUint32(buf32[:], uint32(i32val))
		wire = appendSafetyString(wire, "i32")
		wire = append(wire, 0xd2)
		wire = append(wire, buf32[:]...)
		binary.BigEndian.PutUint64(buf64[:], uint64(i64val))
		wire = appendSafetyString(wire, "i64")
		wire = append(wire, 0xd3)
		wire = append(wire, buf64[:]...)
		wire = appendSafetyString(wire, str8Key)
		wire = append(wire, 0x2a)
		wire = appendSafetyString(wire, str16Key)
		wire = append(wire, 0xfb)
		wire = append(wire, 0xdb, 0x00, 0x00, 0x01, 0x2c)
		wire = append(wire, longKey...)
		wire = append(wire, 0x07)

		var (
			withTrailer = append(append([]byte(nil), wire...), trailer...)
			streamSrc   = &decoderTestReader{data: withTrailer, maxRead: 2}
			brSrc       = bytes.NewReader(withTrailer)
			bbSrc       = bytes.NewBuffer(append([]byte(nil), withTrailer...))
			streamDec   = NewDecoder(streamSrc)
			brDec       = NewDecoder(brSrc)
			bbDec       = NewDecoder(bbSrc)
			streamOut   map[string]int64
			brOut       map[string]int64
			bbOut       map[string]int64
			streamAfter string
			brAfter     string
			bbAfter     string
			err         error
		)

		if err = streamDec.Decode(&streamOut); err != nil {
			t.Fatalf("stream Decode = %v", err)
		}

		if err = brDec.Decode(&brOut); err != nil {
			t.Fatalf("bytes.Reader Decode = %v", err)
		}

		if err = bbDec.Decode(&bbOut); err != nil {
			t.Fatalf("bytes.Buffer Decode = %v", err)
		}

		if !reflect.DeepEqual(brOut, streamOut) || !reflect.DeepEqual(bbOut, streamOut) {
			t.Fatalf("map[string]int64 mismatch: br=%v bb=%v stream=%v", brOut, bbOut, streamOut)
		}

		if err = streamDec.Decode(&streamAfter); err != nil || streamAfter != "after" {
			t.Fatalf("stream trailing = (%q, %v)", streamAfter, err)
		}

		if err = brDec.Decode(&brAfter); err != nil || brAfter != "after" {
			t.Fatalf("bytes.Reader trailing = (%q, %v)", brAfter, err)
		}

		if err = bbDec.Decode(&bbAfter); err != nil || bbAfter != "after" {
			t.Fatalf("bytes.Buffer trailing = (%q, %v)", bbAfter, err)
		}

		var multi = make(map[string]int64, 48)
		for index := 0; index < 48; index++ {
			multi[fmt.Sprintf("entry-%02d", index)] = int64(index)*300 - 5000
		}

		var multiBuf bytes.Buffer
		if err = NewEncoder(&multiBuf).Encode(multi); err != nil {
			t.Fatal(err)
		}

		var (
			multiWire = multiBuf.Bytes()
			multiBR   map[string]int64
			multiBB   map[string]int64
			multiSR   map[string]int64
		)

		if err = NewDecoder(&decoderTestReader{data: multiWire, maxRead: 2}).Decode(&multiSR); err != nil || !reflect.DeepEqual(multiSR, multi) {
			t.Fatalf("multi-refill stream = (%d, %v)", len(multiSR), err)
		}

		if err = NewDecoder(bytes.NewReader(multiWire)).Decode(&multiBR); err != nil || !reflect.DeepEqual(multiBR, multi) {
			t.Fatalf("multi-refill bytes.Reader = (%d, %v)", len(multiBR), err)
		}

		if err = NewDecoder(bytes.NewBuffer(append([]byte(nil), multiWire...))).Decode(&multiBB); err != nil || !reflect.DeepEqual(multiBB, multi) {
			t.Fatalf("multi-refill bytes.Buffer = (%d, %v)", len(multiBB), err)
		}

		var refillOverflow = appendSafetyMapHeader(nil, 10)
		for index := 0; index < 9; index++ {
			refillOverflow = appendSafetyString(refillOverflow, fmt.Sprintf("pad-%02d-%s", index, strings.Repeat("x", 24)))
			refillOverflow = append(refillOverflow, byte(index))
		}

		refillOverflow = appendSafetyString(refillOverflow, "overflow")
		refillOverflow = append(refillOverflow, 0xcf, 0x80, 0, 0, 0, 0, 0, 0, 0, 0x01)

		var errorCases = []struct {
			name string
			wire []byte
		}{
			{name: "uint64 overflow MaxInt64+1", wire: []byte{0x81, 0xa1, 'k', 0xcf, 0x80, 0, 0, 0, 0, 0, 0, 0, 0x01}},
			{name: "uint64 overflow MaxUint64", wire: []byte{0x81, 0xa1, 'k', 0xcf, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}},
			{name: "refill boundary uint64 overflow", wire: refillOverflow},
			{name: "0xc1 header", wire: []byte{0xc1, 0x01}},
			{name: "0xc1 key", wire: []byte{0x81, 0xc1, 0x01}},
			{name: "0xc1 value", wire: []byte{0x81, 0xa1, 'k', 0xc1, 0x01}},
			{name: "int key", wire: []byte{0x81, 0x01, 0x02}},
			{name: "nil key", wire: []byte{0x81, 0xc0, 0x02}},
			{name: "ext key", wire: []byte{0x81, 0xd4, 0x01, 0x02}},
			{name: "nil value", wire: []byte{0x81, 0xa1, 'k', 0xc0, 0x01}},
			{name: "bool value", wire: []byte{0x81, 0xa1, 'k', 0xc3, 0x01}},
			{name: "float64 value", wire: []byte{0x81, 0xa1, 'k', 0xcb, 0, 0, 0, 0, 0, 0, 0, 0}},
			{name: "string value", wire: []byte{0x81, 0xa1, 'k', 0xa1, 'v'}},
			{name: "ext value", wire: []byte{0x81, 0xa1, 'k', 0xd4, 0x01, 0x02}},
		}

		for _, tc := range errorCases {
			t.Run(tc.name, func(t *testing.T) {
				var (
					sSrc = &decoderTestReader{data: tc.wire, maxRead: 2}
					rSrc = bytes.NewReader(tc.wire)
					bSrc = bytes.NewBuffer(append([]byte(nil), tc.wire...))
					sOut map[string]int64
					rOut map[string]int64
					bOut map[string]int64
					sErr = NewDecoder(sSrc).Decode(&sOut)
					rErr = NewDecoder(rSrc).Decode(&rOut)
					bErr = NewDecoder(bSrc).Decode(&bOut)
				)

				assertSafetyMapErrorParity(t, "bytes.Reader/"+tc.name, rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
				assertSafetyMapErrorParity(t, "bytes.Buffer/"+tc.name, bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
			})
		}

		t.Run("key MaxPayloadBytes limit", func(t *testing.T) {
			var (
				limitWire = []byte{0x81, 0xa5, 'h', 'e', 'l', 'l', 'o', 0x01}
				sSrc      = &decoderTestReader{data: limitWire, maxRead: 2}
				rSrc      = bytes.NewReader(limitWire)
				bSrc      = bytes.NewBuffer(append([]byte(nil), limitWire...))
				sDec      = NewDecoder(sSrc)
				rDec      = NewDecoder(rSrc)
				bDec      = NewDecoder(bSrc)
				sOut      map[string]int64
				rOut      map[string]int64
				bOut      map[string]int64
			)

			_ = sDec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 4})
			_ = rDec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 4})
			_ = bDec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 4})

			var (
				sErr = sDec.Decode(&sOut)
				rErr = rDec.Decode(&rOut)
				bErr = bDec.Decode(&bOut)
			)

			if !errors.Is(sErr, ErrLimitExceeded) {
				t.Fatalf("expected ErrLimitExceeded, got %v", sErr)
			}

			assertSafetyMapErrorParity(t, "bytes.Reader/limit", rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
			assertSafetyMapErrorParity(t, "bytes.Buffer/limit", bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
		})

		t.Run("truncation at every byte offset", func(t *testing.T) {
			var sample = []byte{0x82, 0xd9, 0x03, 'k', 'e', 'y', 0xcf, 0, 0, 0, 0, 0, 0, 0, 0x05, 0xa1, 'b', 0x01}
			for cut := 0; cut < len(sample); cut++ {
				var (
					prefix = sample[:cut]
					sSrc   = &decoderTestReader{data: prefix, maxRead: 2}
					rSrc   = bytes.NewReader(prefix)
					bSrc   = bytes.NewBuffer(append([]byte(nil), prefix...))
					sOut   map[string]int64
					rOut   map[string]int64
					bOut   map[string]int64
					sErr   = NewDecoder(sSrc).Decode(&sOut)
					rErr   = NewDecoder(rSrc).Decode(&rOut)
					bErr   = NewDecoder(bSrc).Decode(&bOut)
				)

				assertSafetyMapErrorParity(t, fmt.Sprintf("bytes.Reader/cut=%d", cut), rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
				assertSafetyMapErrorParity(t, fmt.Sprintf("bytes.Buffer/cut=%d", cut), bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
			}
		})
	})

	t.Run("map[string]string wire and tag parity", func(t *testing.T) {
		var (
			wire   = appendSafetyMapHeader(nil, 7)
			str8V  = strings.Repeat("v", 40)
			str16V = strings.Repeat("w", 260)
			str32V = strings.Repeat("z", 300)
		)

		wire = appendSafetyString(wire, "")
		wire = appendSafetyString(wire, "")
		wire = appendSafetyString(wire, "fix")
		wire = appendSafetyString(wire, "hello")
		wire = appendSafetyString(wire, "raw-bytes")
		wire = appendSafetyString(wire, "\xff\xfe\x00\x80")
		wire = appendSafetyString(wire, str8Key)
		wire = appendSafetyString(wire, str8V)
		wire = appendSafetyString(wire, str16Key)
		wire = appendSafetyString(wire, str16V)
		wire = append(wire, 0xdb, 0x00, 0x00, 0x01, 0x2c)
		wire = append(wire, longKey...)
		wire = append(wire, 0xdb, 0x00, 0x00, 0x01, 0x2c)
		wire = append(wire, str32V...)
		wire = appendSafetyString(wire, "tail")
		wire = appendSafetyString(wire, "end")

		var (
			withTrailer = append(append([]byte(nil), wire...), trailer...)
			streamSrc   = &decoderTestReader{data: withTrailer, maxRead: 2}
			brSrc       = bytes.NewReader(withTrailer)
			bbSrc       = bytes.NewBuffer(append([]byte(nil), withTrailer...))
			streamDec   = NewDecoder(streamSrc)
			brDec       = NewDecoder(brSrc)
			bbDec       = NewDecoder(bbSrc)
			streamOut   map[string]string
			brOut       map[string]string
			bbOut       map[string]string
			streamAfter string
			brAfter     string
			bbAfter     string
			err         error
		)

		if err = streamDec.Decode(&streamOut); err != nil {
			t.Fatalf("stream Decode = %v", err)
		}

		if err = brDec.Decode(&brOut); err != nil {
			t.Fatalf("bytes.Reader Decode = %v", err)
		}

		if err = bbDec.Decode(&bbOut); err != nil {
			t.Fatalf("bytes.Buffer Decode = %v", err)
		}

		if !reflect.DeepEqual(brOut, streamOut) || !reflect.DeepEqual(bbOut, streamOut) {
			t.Fatalf("map[string]string mismatch: br=%v bb=%v stream=%v", brOut, bbOut, streamOut)
		}

		if err = streamDec.Decode(&streamAfter); err != nil || streamAfter != "after" {
			t.Fatalf("stream trailing = (%q, %v)", streamAfter, err)
		}

		if err = brDec.Decode(&brAfter); err != nil || brAfter != "after" {
			t.Fatalf("bytes.Reader trailing = (%q, %v)", brAfter, err)
		}

		if err = bbDec.Decode(&bbAfter); err != nil || bbAfter != "after" {
			t.Fatalf("bytes.Buffer trailing = (%q, %v)", bbAfter, err)
		}

		var multi = make(map[string]string, 48)
		for index := 0; index < 48; index++ {
			multi[fmt.Sprintf("entry-%02d", index)] = fmt.Sprintf("value-%02d-%s", index, strings.Repeat("s", index%19))
		}

		var multiBuf bytes.Buffer
		if err = NewEncoder(&multiBuf).Encode(multi); err != nil {
			t.Fatal(err)
		}

		var (
			multiWire = multiBuf.Bytes()
			multiBR   map[string]string
			multiBB   map[string]string
			multiSR   map[string]string
		)

		if err = NewDecoder(&decoderTestReader{data: multiWire, maxRead: 2}).Decode(&multiSR); err != nil || !reflect.DeepEqual(multiSR, multi) {
			t.Fatalf("multi-refill stream = (%d, %v)", len(multiSR), err)
		}

		if err = NewDecoder(bytes.NewReader(multiWire)).Decode(&multiBR); err != nil || !reflect.DeepEqual(multiBR, multi) {
			t.Fatalf("multi-refill bytes.Reader = (%d, %v)", len(multiBR), err)
		}

		if err = NewDecoder(bytes.NewBuffer(append([]byte(nil), multiWire...))).Decode(&multiBB); err != nil || !reflect.DeepEqual(multiBB, multi) {
			t.Fatalf("multi-refill bytes.Buffer = (%d, %v)", len(multiBB), err)
		}

		var errorCases = []struct {
			name string
			wire []byte
		}{
			{name: "0xc1 header", wire: []byte{0xc1, 0x01}},
			{name: "0xc1 key", wire: []byte{0x81, 0xc1, 0xa1, 'v'}},
			{name: "0xc1 value", wire: []byte{0x81, 0xa1, 'k', 0xc1, 0x01}},
			{name: "int key", wire: []byte{0x81, 0x01, 0xa1, 'v'}},
			{name: "nil key", wire: []byte{0x81, 0xc0, 0xa1, 'v'}},
			{name: "ext key", wire: []byte{0x81, 0xd4, 0x01, 0x02}},
			{name: "nil value", wire: []byte{0x81, 0xa1, 'k', 0xc0, 0x01}},
			{name: "int value", wire: []byte{0x81, 0xa1, 'k', 0x01, 0x02}},
			{name: "bool value", wire: []byte{0x81, 0xa1, 'k', 0xc3, 0x01}},
			{name: "float64 value", wire: []byte{0x81, 0xa1, 'k', 0xcb, 0, 0, 0, 0, 0, 0, 0, 0}},
			{name: "binary value", wire: []byte{0x81, 0xa1, 'k', 0xc4, 0x01, 0xaa}},
			{name: "ext value", wire: []byte{0x81, 0xa1, 'k', 0xd4, 0x01, 0x02}},
		}

		for _, tc := range errorCases {
			t.Run(tc.name, func(t *testing.T) {
				var (
					sSrc = &decoderTestReader{data: tc.wire, maxRead: 2}
					rSrc = bytes.NewReader(tc.wire)
					bSrc = bytes.NewBuffer(append([]byte(nil), tc.wire...))
					sOut map[string]string
					rOut map[string]string
					bOut map[string]string
					sErr = NewDecoder(sSrc).Decode(&sOut)
					rErr = NewDecoder(rSrc).Decode(&rOut)
					bErr = NewDecoder(bSrc).Decode(&bOut)
				)

				assertSafetyMapErrorParity(t, "bytes.Reader/"+tc.name, rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
				assertSafetyMapErrorParity(t, "bytes.Buffer/"+tc.name, bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
			})
		}

		var limitCases = []struct {
			name string
			wire []byte
		}{
			{name: "key MaxPayloadBytes limit", wire: []byte{0x81, 0xa5, 'h', 'e', 'l', 'l', 'o', 0xa2, 'o', 'k'}},
			{name: "value MaxPayloadBytes limit", wire: []byte{0x81, 0xa2, 'o', 'k', 0xa5, 'h', 'e', 'l', 'l', 'o'}},
		}

		for _, tc := range limitCases {
			t.Run(tc.name, func(t *testing.T) {
				var (
					sSrc = &decoderTestReader{data: tc.wire, maxRead: 2}
					rSrc = bytes.NewReader(tc.wire)
					bSrc = bytes.NewBuffer(append([]byte(nil), tc.wire...))
					sDec = NewDecoder(sSrc)
					rDec = NewDecoder(rSrc)
					bDec = NewDecoder(bSrc)
					sOut map[string]string
					rOut map[string]string
					bOut map[string]string
				)

				_ = sDec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 4})
				_ = rDec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 4})
				_ = bDec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 4})

				var (
					sErr = sDec.Decode(&sOut)
					rErr = rDec.Decode(&rOut)
					bErr = bDec.Decode(&bOut)
				)

				if !errors.Is(sErr, ErrLimitExceeded) {
					t.Fatalf("expected ErrLimitExceeded, got %v", sErr)
				}

				assertSafetyMapErrorParity(t, "bytes.Reader/"+tc.name, rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
				assertSafetyMapErrorParity(t, "bytes.Buffer/"+tc.name, bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
			})
		}

		t.Run("truncation at every byte offset", func(t *testing.T) {
			var sample = []byte{0x82, 0xd9, 0x03, 'k', 'e', 'y', 0xd9, 0x03, 'v', 'a', 'l', 0xa1, 'b', 0xa2, 'o', 'k'}
			for cut := 0; cut < len(sample); cut++ {
				var (
					prefix = sample[:cut]
					sSrc   = &decoderTestReader{data: prefix, maxRead: 2}
					rSrc   = bytes.NewReader(prefix)
					bSrc   = bytes.NewBuffer(append([]byte(nil), prefix...))
					sOut   map[string]string
					rOut   map[string]string
					bOut   map[string]string
					sErr   = NewDecoder(sSrc).Decode(&sOut)
					rErr   = NewDecoder(rSrc).Decode(&rOut)
					bErr   = NewDecoder(bSrc).Decode(&bOut)
				)

				assertSafetyMapErrorParity(t, fmt.Sprintf("bytes.Reader/cut=%d", cut), rErr, sErr, rSrc.Len(), len(sSrc.data)-sSrc.position)
				assertSafetyMapErrorParity(t, fmt.Sprintf("bytes.Buffer/cut=%d", cut), bErr, sErr, bSrc.Len(), len(sSrc.data)-sSrc.position)
			}
		})
	})

	t.Run("nil empty and clear(*dst) reuse", func(t *testing.T) {
		var sources = []struct {
			name  string
			build func(wire []byte) io.Reader
		}{
			{name: "streaming", build: func(wire []byte) io.Reader { return &decoderTestReader{data: wire, maxRead: 2} }},
			{name: "bytesReader", build: func(wire []byte) io.Reader { return bytes.NewReader(wire) }},
			{name: "bytesBuffer", build: func(wire []byte) io.Reader { return bytes.NewBuffer(append([]byte(nil), wire...)) }},
		}

		for _, src := range sources {
			t.Run(src.name, func(t *testing.T) {
				var (
					intMap    = map[string]int{"stale": 1}
					intPtr    = reflect.ValueOf(intMap).Pointer()
					uintMap   = map[string]uint64{"stale": 1}
					uintPtr   = reflect.ValueOf(uintMap).Pointer()
					floatMap  = map[string]float64{"stale": 1.5}
					floatPtr  = reflect.ValueOf(floatMap).Pointer()
					boolMap   = map[string]bool{"stale": true}
					boolPtr   = reflect.ValueOf(boolMap).Pointer()
					intWire   = []byte{0x81, 0xa1, 'a', 0x07}
					uintWire  = []byte{0x81, 0xa1, 'a', 0x09}
					floatWire = []byte{0x81, 0xa1, 'a', 0xca, 0x3f, 0x80, 0, 0}
					boolWire  = []byte{0x81, 0xa1, 'a', 0xc3}
					emptyWire = []byte{0x80}
					nilWire   = []byte{0xc0}
					nilInt    map[string]int
					nilUint   map[string]uint64
					nilFloat  map[string]float64
					nilBool   map[string]bool
					err       error
				)

				if err = NewDecoder(src.build(intWire)).Decode(&intMap); err != nil {
					t.Fatal(err)
				}

				if reflect.ValueOf(intMap).Pointer() != intPtr || len(intMap) != 1 || intMap["a"] != 7 {
					t.Fatalf("map[string]int reuse failed: %v", intMap)
				}

				if err = NewDecoder(src.build(emptyWire)).Decode(&intMap); err != nil || intMap == nil || len(intMap) != 0 || reflect.ValueOf(intMap).Pointer() != intPtr {
					t.Fatalf("map[string]int empty reuse failed: %v %v", intMap, err)
				}

				if err = NewDecoder(src.build(nilWire)).Decode(&intMap); err != nil || intMap != nil {
					t.Fatalf("map[string]int nil decode failed: %v %v", intMap, err)
				}

				if err = NewDecoder(src.build(emptyWire)).Decode(&nilInt); err != nil || nilInt == nil || len(nilInt) != 0 {
					t.Fatalf("map[string]int empty into nil failed: %v %v", nilInt, err)
				}

				if err = NewDecoder(src.build(uintWire)).Decode(&uintMap); err != nil {
					t.Fatal(err)
				}

				if reflect.ValueOf(uintMap).Pointer() != uintPtr || len(uintMap) != 1 || uintMap["a"] != 9 {
					t.Fatalf("map[string]uint64 reuse failed: %v", uintMap)
				}

				if err = NewDecoder(src.build(emptyWire)).Decode(&uintMap); err != nil || uintMap == nil || len(uintMap) != 0 || reflect.ValueOf(uintMap).Pointer() != uintPtr {
					t.Fatalf("map[string]uint64 empty reuse failed: %v %v", uintMap, err)
				}

				if err = NewDecoder(src.build(nilWire)).Decode(&uintMap); err != nil || uintMap != nil {
					t.Fatalf("map[string]uint64 nil decode failed: %v %v", uintMap, err)
				}

				if err = NewDecoder(src.build(emptyWire)).Decode(&nilUint); err != nil || nilUint == nil || len(nilUint) != 0 {
					t.Fatalf("map[string]uint64 empty into nil failed: %v %v", nilUint, err)
				}

				if err = NewDecoder(src.build(floatWire)).Decode(&floatMap); err != nil {
					t.Fatal(err)
				}

				if reflect.ValueOf(floatMap).Pointer() != floatPtr || len(floatMap) != 1 || floatMap["a"] != 1.0 {
					t.Fatalf("map[string]float64 reuse failed: %v", floatMap)
				}

				if err = NewDecoder(src.build(emptyWire)).Decode(&floatMap); err != nil || floatMap == nil || len(floatMap) != 0 || reflect.ValueOf(floatMap).Pointer() != floatPtr {
					t.Fatalf("map[string]float64 empty reuse failed: %v %v", floatMap, err)
				}

				if err = NewDecoder(src.build(nilWire)).Decode(&floatMap); err != nil || floatMap != nil {
					t.Fatalf("map[string]float64 nil decode failed: %v %v", floatMap, err)
				}

				if err = NewDecoder(src.build(emptyWire)).Decode(&nilFloat); err != nil || nilFloat == nil || len(nilFloat) != 0 {
					t.Fatalf("map[string]float64 empty into nil failed: %v %v", nilFloat, err)
				}

				if err = NewDecoder(src.build(boolWire)).Decode(&boolMap); err != nil {
					t.Fatal(err)
				}

				if reflect.ValueOf(boolMap).Pointer() != boolPtr || len(boolMap) != 1 || !boolMap["a"] {
					t.Fatalf("map[string]bool reuse failed: %v", boolMap)
				}

				if err = NewDecoder(src.build(emptyWire)).Decode(&boolMap); err != nil || boolMap == nil || len(boolMap) != 0 || reflect.ValueOf(boolMap).Pointer() != boolPtr {
					t.Fatalf("map[string]bool empty reuse failed: %v %v", boolMap, err)
				}

				if err = NewDecoder(src.build(nilWire)).Decode(&boolMap); err != nil || boolMap != nil {
					t.Fatalf("map[string]bool nil decode failed: %v %v", boolMap, err)
				}

				if err = NewDecoder(src.build(emptyWire)).Decode(&nilBool); err != nil || nilBool == nil || len(nilBool) != 0 {
					t.Fatalf("map[string]bool empty into nil failed: %v %v", nilBool, err)
				}
			})
		}
	})

	t.Run("truncated map32 OOM guard", func(t *testing.T) {
		var (
			sources = []struct {
				name  string
				build func(wire []byte) io.Reader
			}{
				{name: "streaming", build: func(wire []byte) io.Reader { return &decoderTestReader{data: wire, maxRead: 2} }},
				{name: "bytesReader", build: func(wire []byte) io.Reader { return bytes.NewReader(wire) }},
				{name: "bytesBuffer", build: func(wire []byte) io.Reader { return bytes.NewBuffer(append([]byte(nil), wire...)) }},
			}
			cases = []struct {
				name    string
				wire    []byte
				wantErr error
			}{
				{name: "map32 0xffffffff", wire: []byte{0xdf, 0xff, 0xff, 0xff, 0xff}, wantErr: ErrLimitExceeded},
				{name: "map32 65536 truncated", wire: []byte{0xdf, 0x00, 0x01, 0x00, 0x00}, wantErr: io.ErrUnexpectedEOF},
			}
		)

		for _, src := range sources {
			for _, tc := range cases {
				t.Run(src.name+"/"+tc.name, func(t *testing.T) {
					var (
						intMap   map[string]int
						uintMap  map[string]uint64
						floatMap map[string]float64
						boolMap  map[string]bool
						err      error
					)

					if err = NewDecoder(src.build(tc.wire)).Decode(&intMap); !errors.Is(err, tc.wantErr) {
						t.Fatalf("map[string]int = %v, want %v", err, tc.wantErr)
					}

					if err = NewDecoder(src.build(tc.wire)).Decode(&uintMap); !errors.Is(err, tc.wantErr) {
						t.Fatalf("map[string]uint64 = %v, want %v", err, tc.wantErr)
					}

					if err = NewDecoder(src.build(tc.wire)).Decode(&floatMap); !errors.Is(err, tc.wantErr) {
						t.Fatalf("map[string]float64 = %v, want %v", err, tc.wantErr)
					}

					if err = NewDecoder(src.build(tc.wire)).Decode(&boolMap); !errors.Is(err, tc.wantErr) {
						t.Fatalf("map[string]bool = %v, want %v", err, tc.wantErr)
					}
				})
			}
		}
	})
}

func TestCloseBufferReleaseAndResetReuse(t *testing.T) {
	type payloadRecord struct {
		Body string
	}

	var (
		over32KiB  = strings.Repeat("a", payloadBufferSize+1024)
		exact32KiB = strings.Repeat("b", payloadBufferSize)
	)

	t.Run("struct size ceilings", func(t *testing.T) {
		var (
			writerSize      = reflect.TypeOf(Writer{}).Size()
			writerStateSize = reflect.TypeOf(writerState{}).Size()
			readerSize      = reflect.TypeOf(Reader{}).Size()
			readerStateSize = reflect.TypeOf(readerState{}).Size()
		)

		if writerSize > 8 {
			t.Fatalf("Writer size = %d, want <= 8", writerSize)
		}

		if writerStateSize > 80 {
			t.Fatalf("writerState size = %d, want <= 80", writerStateSize)
		}

		if readerSize > 8 {
			t.Fatalf("Reader size = %d, want <= 8", readerSize)
		}

		if readerStateSize > 112 {
			t.Fatalf("readerState size = %d, want <= 112", readerStateSize)
		}
	})

	t.Run("Writer.Reset retains state.buffer capacity", func(t *testing.T) {
		var (
			first  = &encoderTestWriter{}
			second = &encoderTestWriter{}
			w      = NewWriter(first)
			err    error
		)

		if err = w.EncodeString(over32KiB); err != nil {
			t.Fatal(err)
		}

		if cap(w.state.buffer) < payloadBufferSize {
			t.Fatalf("state.buffer cap = %d, want >= %d", cap(w.state.buffer), payloadBufferSize)
		}

		var (
			beforeCap = cap(w.state.buffer)
			beforePtr = &w.state.buffer[0]
		)

		w.Reset(second)
		if w.state.buffer == nil || cap(w.state.buffer) != beforeCap || &w.state.buffer[0] != beforePtr {
			t.Fatalf("Writer.Reset did not retain state.buffer (cap %d, want %d)", cap(w.state.buffer), beforeCap)
		}

		if err = w.EncodeString(over32KiB); err != nil {
			t.Fatal(err)
		}

		if &w.state.buffer[0] != beforePtr {
			t.Fatal("Writer reallocated state.buffer after Reset")
		}
	})

	t.Run("Reader.Reset retains state.buffer capacity", func(t *testing.T) {
		var (
			wireBuf bytes.Buffer
			err     error
		)

		if err = NewWriter(&wireBuf).EncodeString(exact32KiB); err != nil {
			t.Fatal(err)
		}

		if err = NewWriter(&wireBuf).EncodeBytes([]byte(over32KiB)); err != nil {
			t.Fatal(err)
		}

		var (
			wire = wireBuf.Bytes()
			r    = NewReader(&decoderTestReader{data: wire})
			got  string
		)

		if got, err = r.DecodeString(); err != nil || got != exact32KiB {
			t.Fatalf("DecodeString = (len %d, %v), want (len %d, nil)", len(got), err, len(exact32KiB))
		}

		if err = r.Skip(); err != nil {
			t.Fatal(err)
		}

		if cap(r.state.buffer) < payloadBufferSize {
			t.Fatalf("state.buffer cap = %d, want >= %d", cap(r.state.buffer), payloadBufferSize)
		}

		var (
			beforeCap = cap(r.state.buffer)
			beforePtr = &r.state.buffer[0]
		)

		r.Reset(&decoderTestReader{data: wire})
		if r.state.buffer == nil || cap(r.state.buffer) != beforeCap || &r.state.buffer[0] != beforePtr {
			t.Fatalf("Reader.Reset did not retain state.buffer (cap %d, want %d)", cap(r.state.buffer), beforeCap)
		}

		if got, err = r.DecodeString(); err != nil || got != exact32KiB {
			t.Fatalf("DecodeString after Reset = (len %d, %v)", len(got), err)
		}

		if &r.state.buffer[0] != beforePtr {
			t.Fatal("Reader reallocated state.buffer after Reset")
		}
	})

	t.Run("Encoder.Close releases state.buffer and is idempotent", func(t *testing.T) {
		var (
			output  = &encoderTestWriter{}
			enc     = NewEncoder(output)
			stashed Writer
			capture = &encoderTestEncodee{encode: func(w Writer) (err error) { stashed = w; return w.EncodeString(over32KiB) }}
			record  = payloadRecord{Body: over32KiB}
			err     error
		)

		if err = enc.Encode(capture); err != nil {
			t.Fatal(err)
		}

		if err = enc.Encode(&record); err != nil {
			t.Fatal(err)
		}

		if cap(enc.reflected.writer.state.buffer) < payloadBufferSize {
			t.Fatalf("state.buffer cap = %d, want >= %d", cap(enc.reflected.writer.state.buffer), payloadBufferSize)
		}

		if enc.reflected.lastType == nil || enc.reflected.lastPlan == nil {
			t.Fatal("expected reflected plan cache to be populated before Close")
		}

		for count := 0; count < 2; count++ {
			if err = enc.Close(); err != nil {
				t.Fatalf("Close #%d = %v, want nil", count+1, err)
			}
		}

		if enc.reflected.writer.state.buffer != nil {
			t.Fatalf("Encoder.Close retained state.buffer (cap %d)", cap(enc.reflected.writer.state.buffer))
		}

		if enc.reflected.writer.state.writer != nil || enc.reflected.writer.state.bufferWriter != nil {
			t.Fatal("Encoder.Close retained writer or bufferWriter")
		}

		if enc.reflected.lastType != nil || enc.reflected.lastPlan != nil {
			t.Fatal("Encoder.Close retained reflected plan cache")
		}

		if err = enc.Encode(over32KiB); err != ErrClosed {
			t.Fatalf("Encode after Close = %v, want ErrClosed", err)
		}

		if err = stashed.EncodeString("after-close"); err != ErrUninitialized {
			t.Fatalf("stashed Writer.EncodeString after Close = %v, want ErrUninitialized", err)
		}

		if err = stashed.EncodeNil(); err != ErrUninitialized {
			t.Fatalf("stashed Writer.EncodeNil after Close = %v, want ErrUninitialized", err)
		}
	})

	t.Run("Encoder.Close releases state.buffer on stored failure and zero value", func(t *testing.T) {
		var (
			failErr = errors.New("write boom")
			output  = &encoderTestWriter{}
			enc     = NewEncoder(output)
			err     error
		)

		if err = enc.Encode(over32KiB); err != nil {
			t.Fatal(err)
		}

		if cap(enc.reflected.writer.state.buffer) < payloadBufferSize {
			t.Fatalf("expected state.buffer allocated before failure, got cap %d", cap(enc.reflected.writer.state.buffer))
		}

		output.err = failErr
		var first = enc.Encode(over32KiB)
		if !errors.Is(first, failErr) {
			t.Fatalf("Encode = %v, want %v", first, failErr)
		}

		for count := 0; count < 2; count++ {
			if err = enc.Close(); err != first {
				t.Fatalf("Close #%d = %v, want %v", count+1, err, first)
			}
		}

		if enc.reflected.writer.state.buffer != nil {
			t.Fatal("Encoder.Close after failure retained state.buffer")
		}

		var zero Encoder
		for count := 0; count < 2; count++ {
			if err = zero.Close(); err != nil {
				t.Fatalf("zero Encoder.Close #%d = %v, want nil", count+1, err)
			}
		}

		if err = zero.Encode("x"); err != ErrClosed {
			t.Fatalf("zero Encoder.Encode after Close = %v, want ErrClosed", err)
		}
	})

	t.Run("Decoder.Close releases state.buffer and is idempotent", func(t *testing.T) {
		var (
			wireBuf bytes.Buffer
			enc     = NewEncoder(&wireBuf)
			err     error
		)

		if err = enc.Encode(exact32KiB); err != nil {
			t.Fatal(err)
		}

		if err = enc.Encode(&payloadRecord{Body: exact32KiB}); err != nil {
			t.Fatal(err)
		}

		var (
			wire    = wireBuf.Bytes()
			sources = []struct {
				name  string
				build func() io.Reader
			}{
				{name: "generic io.Reader", build: func() io.Reader { return &decoderTestReader{data: wire} }},
				{name: "bytes.Reader", build: func() io.Reader { return bytes.NewReader(wire) }},
			}
		)

		for _, src := range sources {
			t.Run(src.name, func(t *testing.T) {
				var (
					dec     = NewDecoder(src.build())
					stashed Reader
					capture = &decoderTestDecodee{decode: func(r Reader) (err error) {
						stashed = r
						var text string
						text, err = r.DecodeString()
						if err == nil && text != exact32KiB {
							return ErrInvalidFormat
						}

						return err
					}}
					record payloadRecord
				)

				if err = dec.Decode(capture); err != nil {
					t.Fatal(err)
				}

				if err = dec.Decode(&record); err != nil || record.Body != exact32KiB {
					t.Fatalf("Decode record = (%d bytes, %v)", len(record.Body), err)
				}

				if cap(dec.reflected.reader.state.buffer) < payloadBufferSize {
					t.Fatalf("state.buffer cap = %d, want >= %d", cap(dec.reflected.reader.state.buffer), payloadBufferSize)
				}

				if dec.reflected.lastType == nil || dec.reflected.lastPlan == nil {
					t.Fatal("expected reflected plan cache to be populated before Close")
				}

				for count := 0; count < 2; count++ {
					if err = dec.Close(); err != nil {
						t.Fatalf("Close #%d = %v, want nil", count+1, err)
					}
				}

				if dec.reflected.reader.state.buffer != nil {
					t.Fatalf("Decoder.Close retained state.buffer (cap %d)", cap(dec.reflected.reader.state.buffer))
				}

				if dec.reflected.reader.state.reader != nil || dec.reflected.reader.state.kind != readerKindGeneric {
					t.Fatal("Decoder.Close retained reader or reader kind")
				}

				if dec.reflected.lastType != nil || dec.reflected.lastPlan != nil {
					t.Fatal("Decoder.Close retained reflected plan cache")
				}

				if err = dec.Decode(&record); err != ErrClosed {
					t.Fatalf("Decode after Close = %v, want ErrClosed", err)
				}

				if _, err = stashed.DecodeString(); err != ErrUninitialized {
					t.Fatalf("stashed Reader.DecodeString after Close = %v, want ErrUninitialized", err)
				}

				if err = stashed.Skip(); err != ErrUninitialized {
					t.Fatalf("stashed Reader.Skip after Close = %v, want ErrUninitialized", err)
				}
			})
		}
	})

	t.Run("Decoder.Close releases state.buffer on stored failure and zero value", func(t *testing.T) {
		var (
			wireBuf bytes.Buffer
			err     error
		)

		if err = NewWriter(&wireBuf).EncodeString(exact32KiB); err != nil {
			t.Fatal(err)
		}

		var (
			truncated = wireBuf.Bytes()[:64]
			dec       = NewDecoder(&decoderTestReader{data: truncated})
			got       string
			first     = dec.Decode(&got)
		)

		if !errors.Is(first, io.ErrUnexpectedEOF) {
			t.Fatalf("Decode truncated = %v, want io.ErrUnexpectedEOF", first)
		}

		if cap(dec.reflected.reader.state.buffer) < payloadBufferSize {
			t.Fatalf("expected state.buffer allocated before failure, got cap %d", cap(dec.reflected.reader.state.buffer))
		}

		for count := 0; count < 2; count++ {
			if err = dec.Close(); err != first {
				t.Fatalf("Close #%d = %v, want %v", count+1, err, first)
			}
		}

		if dec.reflected.reader.state.buffer != nil {
			t.Fatal("Decoder.Close after failure retained state.buffer")
		}

		var zero Decoder
		for count := 0; count < 2; count++ {
			if err = zero.Close(); err != nil {
				t.Fatalf("zero Decoder.Close #%d = %v, want nil", count+1, err)
			}
		}

		if err = zero.Decode(&got); err != ErrClosed {
			t.Fatalf("zero Decoder.Decode after Close = %v, want ErrClosed", err)
		}
	})
}

func TestStructCursorDifferentialParity(t *testing.T) {
	type inner struct {
		Source  string
		Version int32
		Retry   bool
	}

	type payload struct {
		ID      uint64
		UserID  int64
		SmallU  uint8
		SmallI  int32
		Score   float64
		Ratio   float32
		Active  bool
		Name    string
		Note    string
		Tags    []string
		Raw     []byte
		Samples [2]int64
		Meta    inner
	}

	var buildWire = func(encode func(*Writer)) []byte {
		var (
			buf bytes.Buffer
			w   = NewWriter(&buf)
		)

		encode(w)
		return buf.Bytes()
	}

	var (
		longStr8  = strings.Repeat("a", 80)
		longStr16 = strings.Repeat("b", 300)
	)

	var validCases = []struct {
		name    string
		wire    []byte
		initial payload
	}{
		{
			name: "in_order_all_kinds_and_nested",
			wire: buildWire(func(w *Writer) {
				var sample = payload{
					ID:      1048576991234,
					UserID:  -900123456,
					SmallU:  200,
					SmallI:  -42,
					Score:   149.95,
					Ratio:   2.25,
					Active:  true,
					Name:    "widget-alpha-9000",
					Note:    longStr8,
					Tags:    []string{"priority", "express", "insured"},
					Raw:     []byte{1, 2, 3},
					Samples: [2]int64{-5, 99999},
					Meta:    inner{Source: "checkout-service", Version: 42, Retry: true},
				}

				if err := NewEncoder(&bytes.Buffer{}).Encode(&sample); err != nil {
					t.Fatal(err)
				}

				var encoded bytes.Buffer
				if err := NewEncoder(&encoded).Encode(&sample); err != nil {
					t.Fatal(err)
				}

				_, _ = w.state.writer.Write(encoded.Bytes())
			}),
			initial: payload{
				Tags: []string{"old1", "old2", "old3", "old4", "old5"},
				Raw:  make([]byte, 1, 8),
			},
		},
		{
			name: "out_of_order_duplicates_unknown_and_nil_slices",
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(11)
				_ = w.EncodeString("UnknownNested")
				_ = w.EncodeMapHeader(1)
				_ = w.EncodeString("k")
				_ = w.EncodeArrayHeader(2)
				_ = w.EncodeInt64(1)
				_ = w.EncodeString("skip")
				_ = w.EncodeString("Meta")
				_ = w.EncodeMapHeader(3)
				_ = w.EncodeString("Retry")
				_ = w.EncodeBool(true)
				_ = w.EncodeString("Version")
				_ = w.EncodeInt64(-7)
				_ = w.EncodeString("Source")
				_ = w.EncodeString("svc")
				_ = w.EncodeString("ID")
				_ = w.EncodeUint64(10)
				_ = w.EncodeString("ID")
				_ = w.EncodeUint64(99)
				_ = w.EncodeString("Tags")
				_ = w.EncodeNil()
				_ = w.EncodeString("Raw")
				_ = w.EncodeNil()
				_ = w.EncodeString("Note")
				_ = w.EncodeString(longStr16)
				_ = w.EncodeString("Name")
				_ = w.EncodeString(longStr8)
				_ = w.EncodeString("UserID")
				_ = w.EncodeUint64(500)
				_ = w.EncodeString("Score")
				_ = w.EncodeFloat32(1.5)
				_ = w.EncodeString("Active")
				_ = w.EncodeBool(false)
			}),
			initial: payload{
				Tags: []string{"existing"},
				Raw:  []byte{9, 9},
			},
		},
		{
			name: "empty_tags_and_map16_header",
			wire: func() []byte {
				var buf bytes.Buffer
				buf.Write([]byte{0xde, 0x00, 0x03})
				var w = NewWriter(&buf)
				_ = w.EncodeString("Tags")
				_ = w.EncodeArrayHeader(0)
				_ = w.EncodeString("SmallU")
				_ = w.EncodeUint64(255)
				_ = w.EncodeString("SmallI")
				_ = w.EncodeInt64(math.MinInt32)
				return buf.Bytes()
			}(),
			initial: payload{Tags: []string{"drop-me"}},
		},
	}

	var decodeWith = func(kind string, src []byte, init payload) (got payload, trailing byte, err error) {
		got = init
		if init.Tags != nil {
			got.Tags = append([]string(nil), init.Tags...)
		}

		if init.Raw != nil {
			got.Raw = make([]byte, len(init.Raw), cap(init.Raw))
			copy(got.Raw, init.Raw)
		}

		var reader io.Reader
		switch kind {
		case "buffer":
			reader = bytes.NewBuffer(append([]byte(nil), src...))
		case "bytes_reader":
			reader = bytes.NewReader(src)
		case "generic":
			reader = &decoderTestReader{data: src, maxRead: 1}
		}

		var dec = NewDecoder(reader)
		if err = dec.Decode(&got); err != nil {
			return got, 0, err
		}

		var next byte
		var nextBuf [1]byte
		if n, readErr := reader.Read(nextBuf[:]); n == 1 && readErr == nil {
			next = nextBuf[0]
		}

		return got, next, nil
	}

	for _, tt := range validCases {
		t.Run(tt.name, func(t *testing.T) {
			var (
				wireWithSentinel        = append(append([]byte(nil), tt.wire...), 0x7a)
				want, wantNext, wantErr = decodeWith("generic", wireWithSentinel, tt.initial)
			)

			if wantErr != nil || wantNext != 0x7a {
				t.Fatalf("generic decode = (%v, sentinel=%#x), want nil and 0x7a", wantErr, wantNext)
			}

			for _, kind := range []string{"buffer", "bytes_reader"} {
				var got, gotNext, gotErr = decodeWith(kind, wireWithSentinel, tt.initial)
				if gotErr != nil || gotNext != 0x7a {
					t.Fatalf("%s decode = (%v, sentinel=%#x), want nil and 0x7a", kind, gotErr, gotNext)
				}

				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s decoded %#v, want %#v", kind, got, want)
				}
			}

			// Truncation parity at every byte prefix.
			for prefix := 0; prefix < len(tt.wire); prefix++ {
				var (
					cut        = tt.wire[:prefix]
					_, _, gErr = decodeWith("generic", cut, tt.initial)
				)

				for _, kind := range []string{"buffer", "bytes_reader"} {
					var _, _, kErr = decodeWith(kind, cut, tt.initial)
					if (gErr == nil) != (kErr == nil) {
						t.Fatalf("%s prefix %d err = %v, generic = %v", kind, prefix, kErr, gErr)
					}

					if errors.Is(gErr, io.EOF) != errors.Is(kErr, io.EOF) ||
						errors.Is(gErr, io.ErrUnexpectedEOF) != errors.Is(kErr, io.ErrUnexpectedEOF) {
						t.Fatalf("%s prefix %d err = %v, generic = %v", kind, prefix, kErr, gErr)
					}
				}
			}
		})
	}

	var errorCases = []struct {
		name    string
		wire    []byte
		wantErr error
	}{
		{
			name:    "c1_header",
			wire:    []byte{0xc1},
			wantErr: ErrInvalidFormat,
		},
		{
			name: "c1_unknown_value",
			wire: func() []byte {
				var buf bytes.Buffer
				var w = NewWriter(&buf)
				_ = w.EncodeMapHeader(1)
				_ = w.EncodeString("Unknown")
				buf.WriteByte(0xc1)
				return buf.Bytes()
			}(),
			wantErr: ErrInvalidFormat,
		},
		{
			name: "nil_scalar",
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(1)
				_ = w.EncodeString("ID")
				_ = w.EncodeNil()
			}),
			wantErr: ErrTypeMismatch,
		},
		{
			name: "uint8_overflow",
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(1)
				_ = w.EncodeString("SmallU")
				_ = w.EncodeUint64(300)
			}),
			wantErr: ErrOverflow,
		},
		{
			name: "int32_overflow",
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(1)
				_ = w.EncodeString("SmallI")
				_ = w.EncodeInt64(math.MaxInt32 + 1)
			}),
			wantErr: ErrOverflow,
		},
		{
			name: "int64_from_max_uint64_overflow",
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(1)
				_ = w.EncodeString("UserID")
				_ = w.EncodeUint64(math.MaxUint64)
			}),
			wantErr: ErrOverflow,
		},
		{
			name: "uint64_from_negative_overflow",
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(1)
				_ = w.EncodeString("ID")
				_ = w.EncodeInt64(-1)
			}),
			wantErr: ErrOverflow,
		},
	}

	for _, tt := range errorCases {
		t.Run(tt.name, func(t *testing.T) {
			for _, kind := range []string{"generic", "buffer", "bytes_reader"} {
				var _, _, err = decodeWith(kind, tt.wire, payload{})
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("%s error = %v, want %v", kind, err, tt.wantErr)
				}
			}
		})
	}
}

func TestMapStringAnyResetReentrancy(t *testing.T) {
	t.Run("reset to other buffer and generic writer", func(t *testing.T) {
		var cases = []struct {
			name        string
			makeDest    func(dst *bytes.Buffer) io.Writer
			makeInitial func(dst *bytes.Buffer) io.Writer
		}{
			{
				name:        "buffer_to_other_buffer",
				makeDest:    func(dst *bytes.Buffer) io.Writer { return dst },
				makeInitial: func(dst *bytes.Buffer) io.Writer { return dst },
			},
			{
				name:        "buffer_to_generic_writer",
				makeDest:    func(dst *bytes.Buffer) io.Writer { return &hotPathStreamWriter{buffer: dst} },
				makeInitial: func(dst *bytes.Buffer) io.Writer { return dst },
			},
			{
				name:        "generic_to_other_buffer_parity",
				makeDest:    func(dst *bytes.Buffer) io.Writer { return dst },
				makeInitial: func(dst *bytes.Buffer) io.Writer { return &hotPathStreamWriter{buffer: dst} },
			},
		}

		var want = map[string]any{
			"hook":   "switched",
			"str":    "value",
			"int":    uint64(42),
			"neg":    int64(-7),
			"uint":   uint64(99),
			"float":  1.5,
			"bool":   true,
			"nilval": nil,
		}

		for _, tt := range cases {
			t.Run(tt.name, func(t *testing.T) {
				var sawSubsequent bool
				for attempt := 0; attempt < 64; attempt++ {
					var (
						firstBuf  bytes.Buffer
						secondBuf bytes.Buffer
						hook      = &encoderTestEncodee{encode: func(w Writer) (err error) {
							w.Reset(tt.makeDest(&secondBuf))
							return w.EncodeString("switched")
						}}
						input = map[string]any{
							"hook":   hook,
							"str":    "value",
							"int":    int(42),
							"neg":    int64(-7),
							"uint":   uint64(99),
							"float":  float64(1.5),
							"bool":   true,
							"nilval": nil,
						}
						err error
					)

					if err = NewEncoder(tt.makeInitial(&firstBuf)).Encode(input); err != nil {
						t.Fatalf("attempt %d: Encode = %v, want nil", attempt, err)
					}

					if secondBuf.Len() > len("switched")+1 {
						sawSubsequent = true
					}

					var (
						combined = append(append([]byte(nil), firstBuf.Bytes()...), secondBuf.Bytes()...)
						decoded  map[string]any
					)

					if err = NewDecoder(bytes.NewReader(combined)).Decode(&decoded); err != nil {
						t.Fatalf("attempt %d: Decode combined = %v", attempt, err)
					}

					if !reflect.DeepEqual(decoded, want) {
						t.Fatalf("attempt %d: decoded = %#v, want %#v", attempt, decoded, want)
					}
				}

				if !sawSubsequent {
					t.Fatal("never observed map entries encoded after w.Reset")
				}
			})
		}
	})

	t.Run("reset to nil matches generic encoder", func(t *testing.T) {
		var (
			makeHook = func() *encoderTestEncodee {
				return &encoderTestEncodee{encode: func(w Writer) (err error) {
					if err = w.EncodeInt64(1); err != nil {
						return err
					}

					w.Reset(nil)
					return nil
				}}
			}
			singleFast    bytes.Buffer
			singleGeneric bytes.Buffer
			singleFastErr = NewEncoder(&singleFast).Encode(map[string]any{"only": makeHook()})
			singleGenErr  = NewEncoder(&hotPathStreamWriter{buffer: &singleGeneric}).Encode(map[string]any{"only": makeHook()})
		)

		if singleFastErr != nil || singleGenErr != nil {
			t.Fatalf("single entry reset(nil): fast=%v generic=%v, want nil", singleFastErr, singleGenErr)
		}

		if !bytes.Equal(singleFast.Bytes(), singleGeneric.Bytes()) {
			t.Fatalf("single entry wire mismatch: fast=%x generic=%x", singleFast.Bytes(), singleGeneric.Bytes())
		}

		var (
			multiFast    bytes.Buffer
			multiGeneric bytes.Buffer
			multiFastErr = NewEncoder(&multiFast).Encode(map[string]any{"a": makeHook(), "b": makeHook()})
			multiGenErr  = NewEncoder(&hotPathStreamWriter{buffer: &multiGeneric}).Encode(map[string]any{"a": makeHook(), "b": makeHook()})
		)

		if !errors.Is(multiFastErr, ErrUninitialized) || !errors.Is(multiGenErr, ErrUninitialized) {
			t.Fatalf("multi hook reset(nil): fast=%v generic=%v, want ErrUninitialized", multiFastErr, multiGenErr)
		}

		var sawLeafErr bool
		for attempt := 0; attempt < 64; attempt++ {
			var (
				leafBuf bytes.Buffer
				leafErr = NewEncoder(&leafBuf).Encode(map[string]any{
					"hook": makeHook(),
					"k1":   "v1",
					"k2":   int64(2),
					"k3":   true,
					"k4":   nil,
				})
			)

			if leafErr != nil {
				if !errors.Is(leafErr, ErrUninitialized) {
					t.Fatalf("leaf after reset(nil) = %v, want ErrUninitialized", leafErr)
				}

				sawLeafErr = true
				break
			}
		}

		if !sawLeafErr {
			t.Fatal("never observed ErrUninitialized for leaf entries after w.Reset(nil)")
		}
	})
}

func TestStructCursorNestedResetReentrancy(t *testing.T) {
	type innerWithTrailing struct {
		Before string
		Hook   decoderTestDecodee
		After  int64
	}

	type outerWithTrailing struct {
		Head  string
		Inner innerWithTrailing
		Tail  string
		Tags  []string
		Count int64
	}

	type innerHookLast struct {
		Before string
		Hook   decoderTestDecodee
	}

	type outerHookLast struct {
		Head  string
		Inner innerHookLast
		Tail  string
		Tags  []string
		Count int64
	}

	var buildWire = func(encode func(w *Writer)) []byte {
		var (
			buf bytes.Buffer
			w   = NewWriter(&buf)
		)

		encode(w)
		return buf.Bytes()
	}

	var makeReader = func(kind string, data []byte) io.Reader {
		switch kind {
		case "buffer":
			return bytes.NewBuffer(append([]byte(nil), data...))
		case "bytes_reader":
			return bytes.NewReader(data)
		default:
			return &decoderTestReader{data: data, maxRead: 1}
		}
	}

	t.Run("nested hook resets to second reader with remaining inner and outer fields", func(t *testing.T) {
		var (
			src1 = buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(5)
				_ = w.EncodeString("Head")
				_ = w.EncodeString("head-1")
				_ = w.EncodeString("Inner")
				_ = w.EncodeMapHeader(3)
				_ = w.EncodeString("Before")
				_ = w.EncodeString("before-1")
				_ = w.EncodeString("Hook")
				_ = w.EncodeString("trigger")
				// Stale data that must not be read after Reset.
				_ = w.EncodeString("After")
				_ = w.EncodeInt64(999)
				_ = w.EncodeString("Tail")
				_ = w.EncodeString("stale-tail")
				_ = w.EncodeString("Tags")
				_ = w.EncodeArrayHeader(1)
				_ = w.EncodeString("stale")
				_ = w.EncodeString("Count")
				_ = w.EncodeInt64(-1)
			})
			src2 = buildWire(func(w *Writer) {
				_ = w.EncodeString("After")
				_ = w.EncodeInt64(42)
				_ = w.EncodeString("Tail")
				_ = w.EncodeString("tail-2")
				_ = w.EncodeString("Tags")
				_ = w.EncodeArrayHeader(2)
				_ = w.EncodeString("a")
				_ = w.EncodeString("b")
				_ = w.EncodeString("Count")
				_ = w.EncodeInt64(77)
			})
		)

		for _, firstKind := range []string{"generic", "buffer", "bytes_reader"} {
			for _, secondKind := range []string{"generic", "buffer", "bytes_reader"} {
				t.Run(firstKind+"_to_"+secondKind, func(t *testing.T) {
					var (
						got outerWithTrailing
						err error
					)

					got.Inner.Hook.decode = func(r Reader) (hookErr error) {
						var token string
						if token, hookErr = r.DecodeString(); hookErr != nil {
							return hookErr
						}

						if token != "trigger" {
							return ErrInvalidFormat
						}

						r.Reset(makeReader(secondKind, src2))
						return nil
					}

					if err = NewDecoder(makeReader(firstKind, src1)).Decode(&got); err != nil {
						t.Fatalf("Decode = %v, want nil", err)
					}

					if got.Head != "head-1" || got.Inner.Before != "before-1" || got.Inner.After != 42 ||
						got.Tail != "tail-2" || !reflect.DeepEqual(got.Tags, []string{"a", "b"}) || got.Count != 77 {
						t.Fatalf("unexpected decoded struct: %+v", got)
					}
				})
			}
		}
	})

	t.Run("nested hook as last inner field resets to second reader for outer fields", func(t *testing.T) {
		var (
			src1 = buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(5)
				_ = w.EncodeString("Head")
				_ = w.EncodeString("head-1")
				_ = w.EncodeString("Inner")
				_ = w.EncodeMapHeader(2)
				_ = w.EncodeString("Before")
				_ = w.EncodeString("before-1")
				_ = w.EncodeString("Hook")
				_ = w.EncodeString("trigger")
				// Stale outer fields that must not be read after Reset.
				_ = w.EncodeString("Tail")
				_ = w.EncodeString("stale-tail")
				_ = w.EncodeString("Tags")
				_ = w.EncodeArrayHeader(1)
				_ = w.EncodeString("stale")
				_ = w.EncodeString("Count")
				_ = w.EncodeInt64(-1)
			})
			src2 = buildWire(func(w *Writer) {
				_ = w.EncodeString("Tail")
				_ = w.EncodeString("tail-2")
				_ = w.EncodeString("Tags")
				_ = w.EncodeArrayHeader(2)
				_ = w.EncodeString("x")
				_ = w.EncodeString("y")
				_ = w.EncodeString("Count")
				_ = w.EncodeInt64(88)
			})
		)

		for _, firstKind := range []string{"generic", "buffer", "bytes_reader"} {
			for _, secondKind := range []string{"generic", "buffer", "bytes_reader"} {
				t.Run(firstKind+"_to_"+secondKind, func(t *testing.T) {
					var (
						got outerHookLast
						err error
					)

					got.Inner.Hook.decode = func(r Reader) (hookErr error) {
						var token string
						if token, hookErr = r.DecodeString(); hookErr != nil {
							return hookErr
						}

						if token != "trigger" {
							return ErrInvalidFormat
						}

						r.Reset(makeReader(secondKind, src2))
						return nil
					}

					if err = NewDecoder(makeReader(firstKind, src1)).Decode(&got); err != nil {
						t.Fatalf("Decode = %v, want nil", err)
					}

					if got.Head != "head-1" || got.Inner.Before != "before-1" ||
						got.Tail != "tail-2" || !reflect.DeepEqual(got.Tags, []string{"x", "y"}) || got.Count != 88 {
						t.Fatalf("unexpected decoded struct: %+v", got)
					}
				})
			}
		}
	})

	t.Run("nested hook resets to nil before remaining outer fields", func(t *testing.T) {
		var wire = buildWire(func(w *Writer) {
			_ = w.EncodeMapHeader(3)
			_ = w.EncodeString("Head")
			_ = w.EncodeString("head-1")
			_ = w.EncodeString("Inner")
			_ = w.EncodeMapHeader(2)
			_ = w.EncodeString("Before")
			_ = w.EncodeString("before-1")
			_ = w.EncodeString("Hook")
			_ = w.EncodeString("trigger")
			_ = w.EncodeString("Tail")
			_ = w.EncodeString("unreachable")
		})

		for _, kind := range []string{"generic", "buffer", "bytes_reader"} {
			t.Run(kind, func(t *testing.T) {
				var (
					got outerHookLast
					err error
				)

				got.Inner.Hook.decode = func(r Reader) (hookErr error) {
					if _, hookErr = r.DecodeString(); hookErr != nil {
						return hookErr
					}

					r.Reset(nil)
					return nil
				}

				err = NewDecoder(makeReader(kind, wire)).Decode(&got)
				if !errors.Is(err, ErrUninitialized) {
					t.Fatalf("%s Decode = %v, want ErrUninitialized", kind, err)
				}
			})
		}
	})
}

func TestStructCursorSetLimitsReentrancy(t *testing.T) {
	type nestedLimiter struct {
		H decoderTestDecodee
	}

	type directRecord struct {
		H           decoderTestDecodee
		LongKeyName int64
		S           string
		T           []string
	}

	type nestedRecord struct {
		N           nestedLimiter
		LongKeyName int64
		S           string
		T           []string
	}

	var buildWire = func(encode func(w *Writer)) []byte {
		var (
			buf bytes.Buffer
			w   = NewWriter(&buf)
		)

		encode(w)
		return buf.Bytes()
	}

	var makeReader = func(kind string, data []byte) io.Reader {
		switch kind {
		case "buffer":
			return bytes.NewBuffer(append([]byte(nil), data...))
		case "bytes_reader":
			return bytes.NewReader(data)
		default:
			return &decoderTestReader{data: data, maxRead: 1}
		}
	}

	var limitHook = func(newLimit uint64) func(r Reader) (err error) {
		return func(r Reader) (err error) {
			if err = r.DecodeNil(); err != nil {
				return err
			}

			return r.SetLimits(ReaderLimits{MaxPayloadBytes: newLimit})
		}
	}

	var str8Value = strings.Repeat("z", 40)

	var lowerCases = []struct {
		name   string
		nested bool
		wire   []byte
	}{
		{
			name: "direct_fixstr_key",
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(2)
				_ = w.EncodeString("H")
				_ = w.EncodeNil()
				_ = w.EncodeString("LongKeyName")
				_ = w.EncodeInt64(1)
			}),
		},
		{
			name: "direct_fixstr_string_field",
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(2)
				_ = w.EncodeString("H")
				_ = w.EncodeNil()
				_ = w.EncodeString("S")
				_ = w.EncodeString("too-long")
			}),
		},
		{
			name: "direct_str8_string_field",
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(2)
				_ = w.EncodeString("H")
				_ = w.EncodeNil()
				_ = w.EncodeString("S")
				_ = w.EncodeString(str8Value)
			}),
		},
		{
			name: "direct_string_slice_field",
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(2)
				_ = w.EncodeString("H")
				_ = w.EncodeNil()
				_ = w.EncodeString("T")
				_ = w.EncodeArrayHeader(2)
				_ = w.EncodeString("ok")
				_ = w.EncodeString("too-long")
			}),
		},
		{
			name:   "nested_fixstr_key",
			nested: true,
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(2)
				_ = w.EncodeString("N")
				_ = w.EncodeMapHeader(1)
				_ = w.EncodeString("H")
				_ = w.EncodeNil()
				_ = w.EncodeString("LongKeyName")
				_ = w.EncodeInt64(1)
			}),
		},
		{
			name:   "nested_fixstr_string_field",
			nested: true,
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(2)
				_ = w.EncodeString("N")
				_ = w.EncodeMapHeader(1)
				_ = w.EncodeString("H")
				_ = w.EncodeNil()
				_ = w.EncodeString("S")
				_ = w.EncodeString("too-long")
			}),
		},
		{
			name:   "nested_str8_string_field",
			nested: true,
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(2)
				_ = w.EncodeString("N")
				_ = w.EncodeMapHeader(1)
				_ = w.EncodeString("H")
				_ = w.EncodeNil()
				_ = w.EncodeString("S")
				_ = w.EncodeString(str8Value)
			}),
		},
		{
			name:   "nested_string_slice_field",
			nested: true,
			wire: buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(2)
				_ = w.EncodeString("N")
				_ = w.EncodeMapHeader(1)
				_ = w.EncodeString("H")
				_ = w.EncodeNil()
				_ = w.EncodeString("T")
				_ = w.EncodeArrayHeader(2)
				_ = w.EncodeString("ok")
				_ = w.EncodeString("too-long")
			}),
		},
	}

	for _, tt := range lowerCases {
		t.Run("lower/"+tt.name, func(t *testing.T) {
			for _, kind := range []string{"generic", "buffer", "bytes_reader"} {
				t.Run(kind, func(t *testing.T) {
					var (
						dec = NewDecoder(makeReader(kind, tt.wire))
						err error
					)

					if tt.nested {
						var dst nestedRecord
						dst.N.H.decode = limitHook(4)
						err = dec.Decode(&dst)
					} else {
						var dst directRecord
						dst.H.decode = limitHook(4)
						err = dec.Decode(&dst)
					}

					if !errors.Is(err, ErrLimitExceeded) {
						t.Fatalf("%s Decode = %v, want ErrLimitExceeded", kind, err)
					}
				})
			}
		})
	}

	t.Run("relax_limit_direct_and_nested", func(t *testing.T) {
		var (
			directWire = buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(4)
				_ = w.EncodeString("H")
				_ = w.EncodeNil()
				_ = w.EncodeString("LongKeyName")
				_ = w.EncodeInt64(9)
				_ = w.EncodeString("S")
				_ = w.EncodeString("longer-value")
				_ = w.EncodeString("T")
				_ = w.EncodeArrayHeader(1)
				_ = w.EncodeString("longer-item")
			})
			nestedWire = buildWire(func(w *Writer) {
				_ = w.EncodeMapHeader(4)
				_ = w.EncodeString("N")
				_ = w.EncodeMapHeader(1)
				_ = w.EncodeString("H")
				_ = w.EncodeNil()
				_ = w.EncodeString("LongKeyName")
				_ = w.EncodeInt64(9)
				_ = w.EncodeString("S")
				_ = w.EncodeString("longer-value")
				_ = w.EncodeString("T")
				_ = w.EncodeArrayHeader(1)
				_ = w.EncodeString("longer-item")
			})
		)

		for _, kind := range []string{"generic", "buffer", "bytes_reader"} {
			t.Run("direct/"+kind, func(t *testing.T) {
				var (
					dec = NewDecoder(makeReader(kind, directWire))
					dst directRecord
					err error
				)

				if err = dec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 4}); err != nil {
					t.Fatal(err)
				}

				dst.H.decode = limitHook(64)
				if err = dec.Decode(&dst); err != nil {
					t.Fatalf("%s Decode = %v, want nil", kind, err)
				}

				if dst.LongKeyName != 9 || dst.S != "longer-value" || !reflect.DeepEqual(dst.T, []string{"longer-item"}) {
					t.Fatalf("%s unexpected decoded struct: %+v", kind, dst)
				}
			})

			t.Run("nested/"+kind, func(t *testing.T) {
				var (
					dec = NewDecoder(makeReader(kind, nestedWire))
					dst nestedRecord
					err error
				)

				if err = dec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 4}); err != nil {
					t.Fatal(err)
				}

				dst.N.H.decode = limitHook(64)
				if err = dec.Decode(&dst); err != nil {
					t.Fatalf("%s Decode = %v, want nil", kind, err)
				}

				if dst.LongKeyName != 9 || dst.S != "longer-value" || !reflect.DeepEqual(dst.T, []string{"longer-item"}) {
					t.Fatalf("%s unexpected decoded struct: %+v", kind, dst)
				}
			})
		}
	})
}

func TestStructEncodeCursorParityAndReentrancy(t *testing.T) {
	t.Run("field name length boundaries fixstr str8 str16 str32", func(t *testing.T) {
		var lengths = []int{1, 7, 8, 9, 31, 32, 255, 256, 65535, 65536}
		for _, length := range lengths {
			var (
				fieldName  = "F" + strings.Repeat("a", length-1)
				structType = reflect.StructOf([]reflect.StructField{
					{Name: fieldName, Type: reflect.TypeFor[uint64]()},
					{Name: "Tail", Type: reflect.TypeFor[string]()},
				})
				instance = reflect.New(structType)
				fastBuf  bytes.Buffer
				genBuf   bytes.Buffer
				err      error
			)

			instance.Elem().Field(0).SetUint(42)
			instance.Elem().Field(1).SetString("ok")

			if err = NewEncoder(&fastBuf).Encode(instance.Interface()); err != nil {
				t.Fatalf("len=%d fast Encode = %v", length, err)
			}

			if err = NewEncoder(&hotPathStreamWriter{buffer: &genBuf}).Encode(instance.Interface()); err != nil {
				t.Fatalf("len=%d generic Encode = %v", length, err)
			}

			if !bytes.Equal(fastBuf.Bytes(), genBuf.Bytes()) {
				t.Fatalf("len=%d wire mismatch: fast=%d bytes generic=%d bytes", length, fastBuf.Len(), genBuf.Len())
			}
		}
	})

	t.Run("all field kinds addressable and non-addressable", func(t *testing.T) {
		type emptyNested struct{}
		type innerRecord struct {
			Source  string
			Version uint64
			Empty   emptyNested
		}
		type fullRecord struct {
			U       uint64
			U8      uint8
			I       int64
			I32     int32
			F64     float64
			F32     float32
			NamedF  safetyNamedFloat32
			Flag    bool
			Off     bool
			Text    string
			LongTxt string
			Raw     []byte
			NilRaw  []byte
			Strs    []string
			NilStrs []string
			EmpStrs []string
			I64s    []int64
			Ints    []int
			U64s    []uint64
			F64s    []float64
			Bools   []bool
			Inner   innerRecord
			Empty   emptyNested
		}

		var sample = fullRecord{
			U:       1<<50 | 9,
			U8:      200,
			I:       -100000,
			I32:     -17,
			F64:     math.Float64frombits(0x7ff8000000001234),
			F32:     math.Float32frombits(0x7fc01234),
			NamedF:  safetyNamedFloat32(math.Float32frombits(0x7fc04321)),
			Flag:    true,
			Off:     false,
			Text:    "short",
			LongTxt: strings.Repeat("x", 300),
			Raw:     bytes.Repeat([]byte{0xab}, 70),
			NilRaw:  nil,
			Strs:    []string{"prod", "us-west", strings.Repeat("z", 40)},
			NilStrs: nil,
			EmpStrs: []string{},
			I64s:    []int64{-1 << 40, -100, -5, 0, 42, 300, 1 << 40},
			Ints:    []int{-33, -1, 0, 127, 128, 70000},
			U64s:    []uint64{0, 127, 255, 65535, 1 << 32},
			F64s:    []float64{-1.5, 0, 3.25},
			Bools:   []bool{true, false, true},
			Inner:   innerRecord{Source: "svc", Version: 7},
		}

		for _, tc := range []struct {
			name  string
			value any
		}{
			{name: "pointer", value: &sample},
			{name: "value", value: sample},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var (
					fastBuf bytes.Buffer
					genBuf  bytes.Buffer
					err     error
				)

				if err = NewEncoder(&fastBuf).Encode(tc.value); err != nil {
					t.Fatalf("fast Encode = %v", err)
				}

				if err = NewEncoder(&hotPathStreamWriter{buffer: &genBuf}).Encode(tc.value); err != nil {
					t.Fatalf("generic Encode = %v", err)
				}

				if !bytes.Equal(fastBuf.Bytes(), genBuf.Bytes()) {
					t.Fatalf("wire mismatch:\nfast=%x\ngen =%x", fastBuf.Bytes(), genBuf.Bytes())
				}
			})
		}
	})

	t.Run("nested hook reset reentrancy parity", func(t *testing.T) {
		type innerMiddle struct {
			Before string
			Hook   *encoderTestEncodee
			After  int64
		}
		type outerMiddle struct {
			Head  string
			Inner innerMiddle
			Tail  string
			Tags  []string
			Count uint64
		}
		type innerLast struct {
			Before string
			Hook   *encoderTestEncodee
		}
		type outerLast struct {
			Head  string
			Inner innerLast
		}

		var makeDest = func(kind string, dst *bytes.Buffer) io.Writer {
			switch kind {
			case "buffer":
				return dst
			case "generic":
				return &hotPathStreamWriter{buffer: dst}
			default:
				return nil
			}
		}

		for _, targetKind := range []string{"buffer", "generic", "nil"} {
			t.Run("middle_to_"+targetKind, func(t *testing.T) {
				var (
					fastFirst  bytes.Buffer
					fastSecond bytes.Buffer
					genFirst   bytes.Buffer
					genSecond  bytes.Buffer
					makeRecord = func(second *bytes.Buffer) *outerMiddle {
						return &outerMiddle{
							Head: "head",
							Inner: innerMiddle{
								Before: "before",
								Hook: &encoderTestEncodee{encode: func(w Writer) (err error) {
									if err = w.EncodeString("before-reset"); err != nil {
										return err
									}

									w.Reset(makeDest(targetKind, second))
									return nil
								}},
								After: 99,
							},
							Tail:  "tail",
							Tags:  []string{"a", "b"},
							Count: 7,
						}
					}
					fastErr = NewEncoder(&fastFirst).Encode(makeRecord(&fastSecond))
					genErr  = NewEncoder(&hotPathStreamWriter{buffer: &genFirst}).Encode(makeRecord(&genSecond))
				)

				if targetKind == "nil" {
					if !errors.Is(fastErr, ErrUninitialized) || !errors.Is(genErr, ErrUninitialized) {
						t.Fatalf("reset(nil) err: fast=%v gen=%v, want ErrUninitialized", fastErr, genErr)
					}
				} else if fastErr != nil || genErr != nil {
					t.Fatalf("Encode err: fast=%v gen=%v, want nil", fastErr, genErr)
				}

				if !bytes.Equal(fastFirst.Bytes(), genFirst.Bytes()) {
					t.Fatalf("first buffer mismatch:\nfast=%x\ngen =%x", fastFirst.Bytes(), genFirst.Bytes())
				}

				if !bytes.Equal(fastSecond.Bytes(), genSecond.Bytes()) {
					t.Fatalf("second buffer mismatch:\nfast=%x\ngen =%x", fastSecond.Bytes(), genSecond.Bytes())
				}
			})

			t.Run("last_to_"+targetKind, func(t *testing.T) {
				var (
					fastFirst  bytes.Buffer
					fastSecond bytes.Buffer
					genFirst   bytes.Buffer
					genSecond  bytes.Buffer
					makeRecord = func(second *bytes.Buffer) *outerLast {
						return &outerLast{
							Head: "head",
							Inner: innerLast{
								Before: "before",
								Hook: &encoderTestEncodee{encode: func(w Writer) (err error) {
									if err = w.EncodeInt64(123); err != nil {
										return err
									}

									w.Reset(makeDest(targetKind, second))
									return nil
								}},
							},
						}
					}
					fastErr = NewEncoder(&fastFirst).Encode(makeRecord(&fastSecond))
					genErr  = NewEncoder(&hotPathStreamWriter{buffer: &genFirst}).Encode(makeRecord(&genSecond))
				)

				if fastErr != nil || genErr != nil {
					t.Fatalf("last field reset(%s) err: fast=%v gen=%v, want nil", targetKind, fastErr, genErr)
				}

				if !bytes.Equal(fastFirst.Bytes(), genFirst.Bytes()) {
					t.Fatalf("first buffer mismatch:\nfast=%x\ngen =%x", fastFirst.Bytes(), genFirst.Bytes())
				}

				if !bytes.Equal(fastSecond.Bytes(), genSecond.Bytes()) {
					t.Fatalf("second buffer mismatch:\nfast=%x\ngen =%x", fastSecond.Bytes(), genSecond.Bytes())
				}
			})
		}
	})

	t.Run("depth limit parity on nested struct and slice fields", func(t *testing.T) {
		type leafStruct struct {
			ID uint64
		}
		type sliceStruct struct {
			Tags []string
		}

		var checkDepth = func(name string, leaf any, wrapDepth int) {
			t.Helper()

			var root any = leaf
			for step := 0; step < wrapDepth; step++ {
				root = []any{root}
			}

			var (
				fastBuf bytes.Buffer
				genBuf  bytes.Buffer
				fastErr = NewEncoder(&fastBuf).Encode(root)
				genErr  = NewEncoder(&hotPathStreamWriter{buffer: &genBuf}).Encode(root)
			)

			if (fastErr == nil) != (genErr == nil) {
				t.Fatalf("%s err presence mismatch: fast=%v gen=%v", name, fastErr, genErr)
			}

			if fastErr != nil && !errors.Is(fastErr, ErrLimitExceeded) {
				t.Fatalf("%s fast err = %v, want ErrLimitExceeded", name, fastErr)
			}

			if !bytes.Equal(fastBuf.Bytes(), genBuf.Bytes()) {
				t.Fatalf("%s partial wire mismatch: fast=%d bytes gen=%d bytes", name, fastBuf.Len(), genBuf.Len())
			}
		}

		checkDepth("nested_struct_exceed", &leafStruct{ID: 1}, maximumReflectionDepth-2)
		checkDepth("slice_field_exceed", &sliceStruct{Tags: []string{"x"}}, maximumReflectionDepth-3)
		checkDepth("slice_field_empty_ok", &sliceStruct{Tags: []string{}}, maximumReflectionDepth-3)
		checkDepth("slice_field_nil_ok", &sliceStruct{Tags: nil}, maximumReflectionDepth-3)
	})
}

func assertDynamicValueEqual(t *testing.T, path string, got any, want any) {
	t.Helper()

	if got == nil || want == nil {
		if got != nil || want != nil {
			t.Fatalf("%s: got %#v (%T), want %#v (%T)", path, got, got, want, want)
		}

		return
	}

	if reflect.TypeOf(got) != reflect.TypeOf(want) {
		t.Fatalf("%s: type mismatch got %T (%#v), want %T (%#v)", path, got, got, want, want)
	}

	switch w := want.(type) {
	case float32:
		var g = got.(float32)
		if math.Float32bits(g) != math.Float32bits(w) {
			t.Fatalf("%s: float32 bits got %#x, want %#x", path, math.Float32bits(g), math.Float32bits(w))
		}
	case float64:
		var g = got.(float64)
		if math.Float64bits(g) != math.Float64bits(w) {
			t.Fatalf("%s: float64 bits got %#x, want %#x", path, math.Float64bits(g), math.Float64bits(w))
		}
	case []byte:
		var g = got.([]byte)
		if (g == nil) != (w == nil) || !bytes.Equal(g, w) {
			t.Fatalf("%s: []byte got %#v (nil=%v), want %#v (nil=%v)", path, g, g == nil, w, w == nil)
		}
	case []any:
		var g = got.([]any)
		if (g == nil) != (w == nil) || len(g) != len(w) {
			t.Fatalf("%s: []any got len=%d nil=%v, want len=%d nil=%v", path, len(g), g == nil, len(w), w == nil)
		}

		for index := range w {
			assertDynamicValueEqual(t, fmt.Sprintf("%s[%d]", path, index), g[index], w[index])
		}
	case map[string]any:
		var g = got.(map[string]any)
		if (g == nil) != (w == nil) || len(g) != len(w) {
			t.Fatalf("%s: map[string]any got len=%d nil=%v, want len=%d nil=%v", path, len(g), g == nil, len(w), w == nil)
		}

		for key, wVal := range w {
			var (
				gVal any
				ok   bool
			)

			if gVal, ok = g[key]; !ok {
				t.Fatalf("%s: missing key %q", path, key)
			}

			assertDynamicValueEqual(t, fmt.Sprintf("%s[%q]", path, key), gVal, wVal)
		}
	case map[any]any:
		var g = got.(map[any]any)
		if (g == nil) != (w == nil) || len(g) != len(w) {
			t.Fatalf("%s: map[any]any got len=%d nil=%v, want len=%d nil=%v", path, len(g), g == nil, len(w), w == nil)
		}

		for key, wVal := range w {
			var (
				gVal any
				ok   bool
			)

			if gVal, ok = g[key]; !ok {
				t.Fatalf("%s: missing key %#v", path, key)
			}

			assertDynamicValueEqual(t, fmt.Sprintf("%s[%#v]", path, key), gVal, wVal)
		}
	default:
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: got %#v (%T), want %#v (%T)", path, got, got, want, want)
		}
	}
}

func TestDynamicMapAndSliceAnyParity(t *testing.T) {
	type wireItem struct {
		key  []byte
		val  []byte
		name string
	}

	var (
		encodeFixstr = func(s string) []byte {
			var out = make([]byte, 1+len(s))
			out[0] = byte(0xa0 | len(s))
			copy(out[1:], s)
			return out
		}
		encodeStr8 = func(s string) []byte {
			var out = make([]byte, 2+len(s))
			out[0] = 0xd9
			out[1] = byte(len(s))
			copy(out[2:], s)
			return out
		}
		encodeStr16 = func(s string) []byte {
			var out = make([]byte, 3+len(s))
			out[0] = 0xda
			binary.BigEndian.PutUint16(out[1:3], uint16(len(s)))
			copy(out[3:], s)
			return out
		}
		encodeStr32 = func(s string) []byte {
			var out = make([]byte, 5+len(s))
			out[0] = 0xdb
			binary.BigEndian.PutUint32(out[1:5], uint32(len(s)))
			copy(out[5:], s)
			return out
		}
		encodeBin8 = func(b []byte) []byte {
			var out = make([]byte, 2+len(b))
			out[0] = 0xc4
			out[1] = byte(len(b))
			copy(out[2:], b)
			return out
		}
		encodeBin16 = func(b []byte) []byte {
			var out = make([]byte, 3+len(b))
			out[0] = 0xc5
			binary.BigEndian.PutUint16(out[1:3], uint16(len(b)))
			copy(out[3:], b)
			return out
		}
		encodeBin32 = func(b []byte) []byte {
			var out = make([]byte, 5+len(b))
			out[0] = 0xc6
			binary.BigEndian.PutUint32(out[1:5], uint32(len(b)))
			copy(out[5:], b)
			return out
		}
		encodeFloat32Bits = func(bits uint32) []byte {
			var out = make([]byte, 5)
			out[0] = 0xca
			binary.BigEndian.PutUint32(out[1:5], bits)
			return out
		}
		encodeFloat64Bits = func(bits uint64) []byte {
			var out = make([]byte, 9)
			out[0] = 0xcb
			binary.BigEndian.PutUint64(out[1:9], bits)
			return out
		}
		allTagItems = []wireItem{
			{name: "posfix_0", key: encodeFixstr("pf0"), val: []byte{0x00}},
			{name: "posfix_42", key: encodeFixstr("pf42"), val: []byte{0x2a}},
			{name: "posfix_127", key: encodeFixstr("pf127"), val: []byte{0x7f}},
			{name: "negfix_m32", key: encodeFixstr("nfm32"), val: []byte{0xe0}},
			{name: "negfix_m17", key: encodeFixstr("nfm17"), val: []byte{0xef}},
			{name: "negfix_m1", key: encodeFixstr("nfm1"), val: []byte{0xff}},
			{name: "uint8_0", key: encodeFixstr("u8_0"), val: []byte{0xcc, 0x00}},
			{name: "uint8_200", key: encodeFixstr("u8_200"), val: []byte{0xcc, 0xc8}},
			{name: "uint8_255", key: encodeFixstr("u8_255"), val: []byte{0xcc, 0xff}},
			{name: "uint16_small", key: encodeFixstr("u16_s"), val: []byte{0xcd, 0x00, 0x2a}},
			{name: "uint16_40000", key: encodeFixstr("u16_b"), val: []byte{0xcd, 0x9c, 0x40}},
			{name: "uint32_big", key: encodeFixstr("u32"), val: []byte{0xce, 0x01, 0x00, 0x00, 0x01}},
			{name: "uint64_max", key: encodeFixstr("u64"), val: []byte{0xcf, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}},
			{name: "int8_m128", key: encodeFixstr("i8_min"), val: []byte{0xd0, 0x80}},
			{name: "int8_m33", key: encodeFixstr("i8_m33"), val: []byte{0xd0, 0xdf}},
			{name: "int8_127", key: encodeFixstr("i8_max"), val: []byte{0xd0, 0x7f}},
			{name: "int16_m1000", key: encodeFixstr("i16"), val: []byte{0xd1, 0xfc, 0x18}},
			{name: "int32_m100000", key: encodeFixstr("i32"), val: []byte{0xd2, 0xff, 0xfe, 0x79, 0x60}},
			{name: "int64_min", key: encodeFixstr("i64"), val: []byte{0xd3, 0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}},
			{name: "float32_val", key: encodeFixstr("f32"), val: encodeFloat32Bits(math.Float32bits(-1.25))},
			{name: "float32_nan", key: encodeFixstr("f32nan"), val: encodeFloat32Bits(0x7fc01234)},
			{name: "float64_val", key: encodeFixstr("f64"), val: encodeFloat64Bits(math.Float64bits(3.141592653589793))},
			{name: "float64_nan", key: encodeFixstr("f64nan"), val: encodeFloat64Bits(0x7ff8000000001234)},
			{name: "bool_false", key: encodeFixstr("bf"), val: []byte{0xc2}},
			{name: "bool_true", key: encodeFixstr("bt"), val: []byte{0xc3}},
			{name: "nil_val", key: encodeFixstr("nil"), val: []byte{0xc0}},
			{name: "fixstr_empty", key: encodeFixstr(""), val: []byte{0xa0}},
			{name: "fixstr_31", key: encodeFixstr(strings.Repeat("k", 31)), val: encodeFixstr(strings.Repeat("v", 31))},
			{name: "str8_empty", key: encodeStr8("s8e"), val: []byte{0xd9, 0x00}},
			{name: "str8_40", key: encodeStr8(strings.Repeat("q", 40)), val: encodeStr8(strings.Repeat("a", 40))},
			{name: "str16_300", key: encodeStr16(strings.Repeat("m", 300)), val: encodeStr16(strings.Repeat("b", 300))},
			{name: "str32_300", key: encodeFixstr("s32"), val: encodeStr32(strings.Repeat("c", 300))},
			{name: "bin8_empty", key: encodeFixstr("b8e"), val: []byte{0xc4, 0x00}},
			{name: "bin8_data", key: encodeFixstr("b8d"), val: encodeBin8([]byte{0x01, 0x02, 0xfe, 0xff})},
			{name: "bin8_200", key: encodeFixstr("b8_200"), val: encodeBin8(bytes.Repeat([]byte{0x5a}, 200))},
			{name: "bin16_empty", key: encodeFixstr("b16e"), val: []byte{0xc5, 0x00, 0x00}},
			{name: "bin16_300", key: encodeFixstr("b16_300"), val: encodeBin16(bytes.Repeat([]byte{0xa5}, 300))},
			{name: "bin32_8", key: encodeFixstr("b32"), val: encodeBin32([]byte{1, 2, 3, 4, 5, 6, 7, 8})},
			{name: "nested_arr_empty", key: encodeFixstr("nae"), val: []byte{0x90}},
			{name: "nested_arr_mixed", key: encodeFixstr("nam"), val: []byte{0x95, 0x2a, 0xff, 0xc3, 0xc0, 0xa2, 'o', 'k'}},
			{name: "nested_map_empty", key: encodeFixstr("nme"), val: []byte{0x80}},
			{name: "nested_map_mixed", key: encodeFixstr("nmm"), val: []byte{0x82, 0xa1, 'a', 0x07, 0x01, 0xc2}},
		}
		makeReader = func(kind string, src []byte) io.Reader {
			switch kind {
			case "buffer":
				return bytes.NewBuffer(append([]byte(nil), src...))
			case "bytes_reader":
				return bytes.NewReader(append([]byte(nil), src...))
			default:
				return &decoderTestReader{data: append([]byte(nil), src...), maxRead: 1}
			}
		}
		readSentinel = func(r io.Reader) (b byte) {
			var one [1]byte
			if n, err := r.Read(one[:]); n == 1 && err == nil {
				return one[0]
			}

			return 0
		}
	)

	t.Run("all wire tags in map[string]any and []any", func(t *testing.T) {
		var (
			mapBuf bytes.Buffer
			arrBuf bytes.Buffer
		)

		mapBuf.Write([]byte{0xde, byte(len(allTagItems) >> 8), byte(len(allTagItems))})
		arrBuf.Write([]byte{0xdc, byte(len(allTagItems) >> 8), byte(len(allTagItems))})
		for _, item := range allTagItems {
			mapBuf.Write(item.key)
			mapBuf.Write(item.val)
			arrBuf.Write(item.val)
		}

		var (
			mapWireWithSentinel = append(append([]byte(nil), mapBuf.Bytes()...), 0x7a)
			arrWireWithSentinel = append(append([]byte(nil), arrBuf.Bytes()...), 0x7a)
			wantMap             map[string]any
			wantArr             []any
			genMapReader        = makeReader("generic", mapWireWithSentinel)
			genArrReader        = makeReader("generic", arrWireWithSentinel)
		)

		if err := NewDecoder(genMapReader).Decode(&wantMap); err != nil {
			t.Fatalf("generic map decode = %v", err)
		}

		if next := readSentinel(genMapReader); next != 0x7a {
			t.Fatalf("generic map sentinel = %#x, want 0x7a", next)
		}

		if err := NewDecoder(genArrReader).Decode(&wantArr); err != nil {
			t.Fatalf("generic slice decode = %v", err)
		}

		if next := readSentinel(genArrReader); next != 0x7a {
			t.Fatalf("generic slice sentinel = %#x, want 0x7a", next)
		}

		// Verify key dynamic Go types explicitly on wantMap.
		if _, ok := wantMap["pf42"].(uint64); !ok {
			t.Fatalf("pf42 type = %T, want uint64", wantMap["pf42"])
		}

		if _, ok := wantMap["nfm17"].(int64); !ok {
			t.Fatalf("nfm17 type = %T, want int64", wantMap["nfm17"])
		}

		if _, ok := wantMap["f32"].(float32); !ok {
			t.Fatalf("f32 type = %T, want float32", wantMap["f32"])
		}

		if _, ok := wantMap["f64"].(float64); !ok {
			t.Fatalf("f64 type = %T, want float64", wantMap["f64"])
		}

		if b, ok := wantMap["b8e"].([]byte); !ok || b == nil || len(b) != 0 {
			t.Fatalf("b8e = %#v (nil=%v), want non-nil empty []byte", wantMap["b8e"], b == nil)
		}

		for _, kind := range []string{"buffer", "bytes_reader"} {
			var (
				gotMap    map[string]any
				gotArr    []any
				mapReader = makeReader(kind, mapWireWithSentinel)
				arrReader = makeReader(kind, arrWireWithSentinel)
			)

			if err := NewDecoder(mapReader).Decode(&gotMap); err != nil {
				t.Fatalf("%s map decode = %v", kind, err)
			}

			if next := readSentinel(mapReader); next != 0x7a {
				t.Fatalf("%s map sentinel = %#x, want 0x7a", kind, next)
			}

			assertDynamicValueEqual(t, kind+":map", gotMap, wantMap)

			if err := NewDecoder(arrReader).Decode(&gotArr); err != nil {
				t.Fatalf("%s slice decode = %v", kind, err)
			}

			if next := readSentinel(arrReader); next != 0x7a {
				t.Fatalf("%s slice sentinel = %#x, want 0x7a", kind, next)
			}

			assertDynamicValueEqual(t, kind+":slice", gotArr, wantArr)

			// Verify bin8 slices are owned copies and do not alias reader backing bytes.
			if bin, ok := gotMap["b8d"].([]byte); ok && len(bin) > 0 {
				bin[0] ^= 0xff
				if !bytes.Equal(mapWireWithSentinel[len(mapWireWithSentinel)-1:], []byte{0x7a}) {
					t.Fatalf("%s sentinel corrupted", kind)
				}
			}
		}
	})

	t.Run("header forms nil empty and reuse parity", func(t *testing.T) {
		var (
			mapCases = []struct {
				name string
				wire []byte
			}{
				{name: "nil", wire: []byte{0xc0}},
				{name: "empty_fixmap", wire: []byte{0x80}},
				{name: "empty_map16", wire: []byte{0xde, 0x00, 0x00}},
				{name: "empty_map32", wire: []byte{0xdf, 0x00, 0x00, 0x00, 0x00}},
				{name: "map32_one", wire: []byte{0xdf, 0x00, 0x00, 0x00, 0x01, 0xa1, 'k', 0x2a}},
			}
			sliceCases = []struct {
				name string
				wire []byte
			}{
				{name: "nil", wire: []byte{0xc0}},
				{name: "empty_fixarray", wire: []byte{0x90}},
				{name: "empty_array16", wire: []byte{0xdc, 0x00, 0x00}},
				{name: "empty_array32", wire: []byte{0xdd, 0x00, 0x00, 0x00, 0x00}},
				{name: "array32_two", wire: []byte{0xdd, 0x00, 0x00, 0x00, 0x02, 0xc0, 0xef}},
			}
		)

		for _, tc := range mapCases {
			t.Run("map/"+tc.name, func(t *testing.T) {
				var (
					wire = append(append([]byte(nil), tc.wire...), 0x7a)
					want = map[string]any{"stale": "old"}
					genR = makeReader("generic", wire)
				)

				if err := NewDecoder(genR).Decode(&want); err != nil {
					t.Fatalf("generic = %v", err)
				}

				for _, kind := range []string{"buffer", "bytes_reader"} {
					var (
						got = map[string]any{"stale": "old"}
						r   = makeReader(kind, wire)
					)

					if err := NewDecoder(r).Decode(&got); err != nil {
						t.Fatalf("%s = %v", kind, err)
					}

					if next := readSentinel(r); next != 0x7a {
						t.Fatalf("%s sentinel = %#x, want 0x7a", kind, next)
					}

					assertDynamicValueEqual(t, kind, got, want)
				}
			})
		}

		for _, tc := range sliceCases {
			t.Run("slice/"+tc.name, func(t *testing.T) {
				var (
					wire = append(append([]byte(nil), tc.wire...), 0x7a)
					want = []any{"stale0", "stale1", "stale2", "stale3"}
					genR = makeReader("generic", wire)
				)

				if err := NewDecoder(genR).Decode(&want); err != nil {
					t.Fatalf("generic = %v", err)
				}

				for _, kind := range []string{"buffer", "bytes_reader"} {
					var (
						backing = []any{"stale0", "stale1", "stale2", "stale3"}
						got     = backing
						r       = makeReader(kind, wire)
					)

					if err := NewDecoder(r).Decode(&got); err != nil {
						t.Fatalf("%s = %v", kind, err)
					}

					if next := readSentinel(r); next != 0x7a {
						t.Fatalf("%s sentinel = %#x, want 0x7a", kind, next)
					}

					assertDynamicValueEqual(t, kind, got, want)
					if tc.name != "nil" {
						if cap(got) != cap(backing) {
							t.Fatalf("%s cap = %d, want reused %d", kind, cap(got), cap(backing))
						}

						for tail := len(got); tail < len(backing); tail++ {
							if backing[tail] != nil {
								t.Fatalf("%s backing[%d] = %#v, want cleared nil", kind, tail, backing[tail])
							}
						}
					}
				}
			})
		}
	})

	t.Run("truncation parity at every prefix", func(t *testing.T) {
		var (
			mapWire = func() []byte {
				var buf bytes.Buffer
				buf.WriteByte(0x88)
				buf.Write(encodeFixstr("s"))
				buf.Write(encodeFixstr("hello"))
				buf.Write(encodeStr8("long-key-1"))
				buf.Write(encodeStr8("long-value-1"))
				buf.Write(encodeFixstr("b"))
				buf.Write(encodeBin8([]byte{1, 2, 3}))
				buf.Write(encodeFixstr("f32"))
				buf.Write(encodeFloat32Bits(math.Float32bits(1.5)))
				buf.Write(encodeFixstr("f64"))
				buf.Write(encodeFloat64Bits(math.Float64bits(-2.5)))
				buf.Write(encodeFixstr("u64"))
				buf.Write([]byte{0xcf, 0, 0, 0, 1, 0, 0, 0, 2})
				buf.Write(encodeFixstr("arr"))
				buf.Write([]byte{0x92, 0x2a, 0xc0})
				buf.Write(encodeFixstr("n"))
				buf.WriteByte(0xc0)
				return buf.Bytes()
			}()
			arrWire = func() []byte {
				var buf bytes.Buffer
				buf.WriteByte(0x97)
				buf.Write(encodeFixstr("hello"))
				buf.Write(encodeStr8("long-value-1"))
				buf.Write(encodeBin8([]byte{1, 2, 3}))
				buf.Write(encodeFloat32Bits(math.Float32bits(1.5)))
				buf.Write(encodeFloat64Bits(math.Float64bits(-2.5)))
				buf.Write([]byte{0x81, 0xa1, 'k', 0xef})
				buf.WriteByte(0xc0)
				return buf.Bytes()
			}()
		)

		for prefix := 0; prefix < len(mapWire); prefix++ {
			var (
				cut     = mapWire[:prefix]
				genMap  map[string]any
				genErr  = NewDecoder(makeReader("generic", cut)).Decode(&genMap)
				wantEOF = prefix == 0
			)

			if wantEOF && !errors.Is(genErr, io.EOF) {
				t.Fatalf("map prefix 0 generic = %v, want io.EOF", genErr)
			}

			if !wantEOF && !errors.Is(genErr, io.ErrUnexpectedEOF) {
				t.Fatalf("map prefix %d generic = %v, want io.ErrUnexpectedEOF", prefix, genErr)
			}

			for _, kind := range []string{"buffer", "bytes_reader"} {
				var (
					dst map[string]any
					dec = NewDecoder(makeReader(kind, cut))
					err = dec.Decode(&dst)
				)

				if errors.Is(err, io.EOF) != errors.Is(genErr, io.EOF) ||
					errors.Is(err, io.ErrUnexpectedEOF) != errors.Is(genErr, io.ErrUnexpectedEOF) {
					t.Fatalf("map %s prefix %d = %v, generic = %v", kind, prefix, err, genErr)
				}

				if retryErr := dec.Decode(&dst); retryErr != err {
					t.Fatalf("map %s prefix %d terminal error = %v, want %v", kind, prefix, retryErr, err)
				}
			}
		}

		for prefix := 0; prefix < len(arrWire); prefix++ {
			var (
				cut     = arrWire[:prefix]
				genArr  []any
				genErr  = NewDecoder(makeReader("generic", cut)).Decode(&genArr)
				wantEOF = prefix == 0
			)

			if wantEOF && !errors.Is(genErr, io.EOF) {
				t.Fatalf("slice prefix 0 generic = %v, want io.EOF", genErr)
			}

			if !wantEOF && !errors.Is(genErr, io.ErrUnexpectedEOF) {
				t.Fatalf("slice prefix %d generic = %v, want io.ErrUnexpectedEOF", prefix, genErr)
			}

			for _, kind := range []string{"buffer", "bytes_reader"} {
				var (
					dst []any
					dec = NewDecoder(makeReader(kind, cut))
					err = dec.Decode(&dst)
				)

				if errors.Is(err, io.EOF) != errors.Is(genErr, io.EOF) ||
					errors.Is(err, io.ErrUnexpectedEOF) != errors.Is(genErr, io.ErrUnexpectedEOF) {
					t.Fatalf("slice %s prefix %d = %v, generic = %v", kind, prefix, err, genErr)
				}

				if retryErr := dec.Decode(&dst); retryErr != err {
					t.Fatalf("slice %s prefix %d terminal error = %v, want %v", kind, prefix, retryErr, err)
				}
			}
		}
	})

	t.Run("invalid tags extensions and oversized headers", func(t *testing.T) {
		var (
			badTags = []struct {
				name    string
				tagWire []byte
				wantErr error
			}{
				{name: "c1", tagWire: []byte{0xc1}, wantErr: ErrInvalidFormat},
				{name: "ext8", tagWire: []byte{0xc7, 0x01, 0x01, 0x02}, wantErr: ErrUnsupportedType},
				{name: "ext16", tagWire: []byte{0xc8, 0x00, 0x01, 0x01, 0x02}, wantErr: ErrUnsupportedType},
				{name: "ext32", tagWire: []byte{0xc9, 0x00, 0x00, 0x00, 0x01, 0x01, 0x02}, wantErr: ErrUnsupportedType},
				{name: "fixext1", tagWire: []byte{0xd4, 0x01, 0x02}, wantErr: ErrUnsupportedType},
				{name: "fixext2", tagWire: []byte{0xd5, 0x01, 0x02, 0x03}, wantErr: ErrUnsupportedType},
				{name: "fixext4", tagWire: []byte{0xd6, 0x01, 1, 2, 3, 4}, wantErr: ErrUnsupportedType},
				{name: "fixext8", tagWire: []byte{0xd7, 0x01, 1, 2, 3, 4, 5, 6, 7, 8}, wantErr: ErrUnsupportedType},
				{name: "fixext16", tagWire: []byte{0xd8, 0x01, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}, wantErr: ErrUnsupportedType},
			}
		)

		for _, tc := range badTags {
			t.Run("map_value/"+tc.name, func(t *testing.T) {
				var wire = append([]byte{0x81, 0xa1, 'k'}, tc.tagWire...)
				for _, kind := range []string{"generic", "buffer", "bytes_reader"} {
					var dst map[string]any
					if err := NewDecoder(makeReader(kind, wire)).Decode(&dst); !errors.Is(err, tc.wantErr) {
						t.Fatalf("%s = %v, want %v", kind, err, tc.wantErr)
					}
				}
			})

			t.Run("slice_elem/"+tc.name, func(t *testing.T) {
				var wire = append([]byte{0x91}, tc.tagWire...)
				for _, kind := range []string{"generic", "buffer", "bytes_reader"} {
					var dst []any
					if err := NewDecoder(makeReader(kind, wire)).Decode(&dst); !errors.Is(err, tc.wantErr) {
						t.Fatalf("%s = %v, want %v", kind, err, tc.wantErr)
					}
				}
			})
		}

		// Header c1 and oversized untrusted container counts.
		var headerErrorCases = []struct {
			name    string
			wire    []byte
			isMap   bool
			wantErr error
		}{
			{name: "map_c1_header", wire: []byte{0xc1}, isMap: true, wantErr: ErrInvalidFormat},
			{name: "slice_c1_header", wire: []byte{0xc1}, isMap: false, wantErr: ErrInvalidFormat},
			{name: "map_c1_key", wire: []byte{0x81, 0xc1, 0x01}, isMap: true, wantErr: ErrInvalidFormat},
			{name: "map_count_over_visits", wire: []byte{0xdf, 0xff, 0xff, 0xff, 0xff}, isMap: true, wantErr: ErrLimitExceeded},
			{name: "slice_count_over_visits", wire: []byte{0xdd, 0xff, 0xff, 0xff, 0xff}, isMap: false, wantErr: ErrLimitExceeded},
			{name: "map_count_over_remaining", wire: []byte{0xdf, 0x00, 0x01, 0x00, 0x00}, isMap: true, wantErr: io.ErrUnexpectedEOF},
			{name: "slice_count_over_remaining", wire: []byte{0xdd, 0x00, 0x01, 0x00, 0x00}, isMap: false, wantErr: io.ErrUnexpectedEOF},
		}

		for _, tc := range headerErrorCases {
			t.Run(tc.name, func(t *testing.T) {
				for _, kind := range []string{"generic", "buffer", "bytes_reader"} {
					var err error
					if tc.isMap {
						var dst map[string]any
						err = NewDecoder(makeReader(kind, tc.wire)).Decode(&dst)
					} else {
						var dst []any
						err = NewDecoder(makeReader(kind, tc.wire)).Decode(&dst)
					}

					if !errors.Is(err, tc.wantErr) {
						t.Fatalf("%s = %v, want %v", kind, err, tc.wantErr)
					}
				}
			})
		}
	})

	t.Run("MaxDepth and c1-before-visit boundary parity", func(t *testing.T) {
		var depthCases = []struct {
			name    string
			depth   int
			wire    []byte
			isMap   bool
			wantErr error
		}{
			{name: "map_depth254_nil_ok", depth: maximumReflectionDepth - 2, wire: []byte{0x81, 0xa1, 'k', 0xc0}, isMap: true, wantErr: nil},
			{name: "map_depth254_nonnil_limit", depth: maximumReflectionDepth - 2, wire: []byte{0x81, 0xa1, 'k', 0x2a}, isMap: true, wantErr: ErrLimitExceeded},
			{name: "map_depth254_c1_before_visit", depth: maximumReflectionDepth - 2, wire: []byte{0x81, 0xa1, 'k', 0xc1}, isMap: true, wantErr: ErrInvalidFormat},
			{name: "map_depth254_ext_before_visit", depth: maximumReflectionDepth - 2, wire: []byte{0x81, 0xa1, 'k', 0xd4, 0x01, 0x02}, isMap: true, wantErr: ErrUnsupportedType},
			{name: "map_depth255_nil_limit", depth: maximumReflectionDepth - 1, wire: []byte{0x81, 0xa1, 'k', 0xc0}, isMap: true, wantErr: ErrLimitExceeded},
			{name: "map_depth255_empty_ok", depth: maximumReflectionDepth - 1, wire: []byte{0x80}, isMap: true, wantErr: nil},
			{name: "slice_depth254_nil_ok", depth: maximumReflectionDepth - 2, wire: []byte{0x91, 0xc0}, isMap: false, wantErr: nil},
			{name: "slice_depth254_nonnil_limit", depth: maximumReflectionDepth - 2, wire: []byte{0x91, 0x2a}, isMap: false, wantErr: ErrLimitExceeded},
			{name: "slice_depth254_c1_before_visit", depth: maximumReflectionDepth - 2, wire: []byte{0x91, 0xc1}, isMap: false, wantErr: ErrInvalidFormat},
			{name: "slice_depth254_ext_before_visit", depth: maximumReflectionDepth - 2, wire: []byte{0x91, 0xd4, 0x01, 0x02}, isMap: false, wantErr: ErrUnsupportedType},
			{name: "slice_depth255_nil_limit", depth: maximumReflectionDepth - 1, wire: []byte{0x91, 0xc0}, isMap: false, wantErr: ErrLimitExceeded},
			{name: "slice_depth255_empty_ok", depth: maximumReflectionDepth - 1, wire: []byte{0x90}, isMap: false, wantErr: nil},
		}

		for _, tc := range depthCases {
			t.Run(tc.name, func(t *testing.T) {
				for _, kind := range []string{"generic", "buffer", "bytes_reader"} {
					var (
						dec = NewDecoder(makeReader(kind, tc.wire))
						err error
					)

					dec.reflected.remainingVisits = maximumReflectionVisits - 1
					dec.reflected.started = false
					if tc.isMap {
						var dst map[string]any
						err = dec.reflected.decodeMapStringAny(&dst, tc.depth)
					} else {
						var dst []any
						err = dec.reflected.decodeAnySlice(&dst, tc.depth)
					}

					if !errors.Is(err, tc.wantErr) {
						t.Fatalf("%s = %v, want %v", kind, err, tc.wantErr)
					}
				}
			})
		}
	})

	t.Run("MaxPayloadBytes limit parity", func(t *testing.T) {
		var limitCases = []struct {
			name  string
			wire  []byte
			isMap bool
		}{
			{name: "map_fixstr_key", wire: []byte{0x81, 0xa5, 'h', 'e', 'l', 'l', 'o', 0x01}, isMap: true},
			{name: "map_str8_key", wire: append(append([]byte{0x81}, encodeStr8("hello")...), 0x01), isMap: true},
			{name: "map_fixstr_val", wire: []byte{0x81, 0xa1, 'k', 0xa5, 'h', 'e', 'l', 'l', 'o'}, isMap: true},
			{name: "map_str8_val", wire: append([]byte{0x81, 0xa1, 'k'}, encodeStr8("hello")...), isMap: true},
			{name: "map_bin8_val", wire: append([]byte{0x81, 0xa1, 'k'}, encodeBin8([]byte("hello"))...), isMap: true},
			{name: "slice_fixstr", wire: []byte{0x91, 0xa5, 'h', 'e', 'l', 'l', 'o'}, isMap: false},
			{name: "slice_str8", wire: append([]byte{0x91}, encodeStr8("hello")...), isMap: false},
			{name: "slice_bin8", wire: append([]byte{0x91}, encodeBin8([]byte("hello"))...), isMap: false},
		}

		for _, tc := range limitCases {
			t.Run(tc.name, func(t *testing.T) {
				for _, kind := range []string{"generic", "buffer", "bytes_reader"} {
					var (
						dec = NewDecoder(makeReader(kind, tc.wire))
						err error
					)

					if err = dec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 4}); err != nil {
						t.Fatalf("SetLimits = %v", err)
					}

					if tc.isMap {
						var dst map[string]any
						err = dec.Decode(&dst)
					} else {
						var dst []any
						err = dec.Decode(&dst)
					}

					if !errors.Is(err, ErrLimitExceeded) {
						t.Fatalf("%s = %v, want ErrLimitExceeded", kind, err)
					}
				}
			})
		}
	})
}

func TestStringSlabBoundariesAndSafety(t *testing.T) {
	var makeReader = func(kind string, wire []byte) (r io.Reader) {
		switch kind {
		case "buffer":
			return bytes.NewBuffer(append([]byte(nil), wire...))
		case "bytes_reader":
			return bytes.NewReader(wire)
		default:
			return &hotPathStreamReader{data: wire}
		}
	}

	var makeSizedString = func(prefix string, size int) (out string) {
		if size == 0 {
			return ""
		}

		if len(prefix) >= size {
			return prefix[:size]
		}

		return prefix + strings.Repeat("a", size-len(prefix))
	}

	var sizes = []int{0, 1, 511, 512, 513, 1023, 1024, 2048, 2500}

	t.Run("slice_string_boundaries", func(t *testing.T) {
		var cases = []struct {
			name  string
			items []string
		}{
			{name: "single_empty", items: []string{""}},
			{name: "single_1B", items: []string{"x"}},
			{name: "single_512B", items: []string{makeSizedString("s512:", 512)}},
			{name: "single_513B", items: []string{makeSizedString("s513:", 513)}},
			{name: "all_empty", items: []string{"", "", "", ""}},
			{
				name: "exact_slab_2048B",
				items: []string{
					makeSizedString("a:", 512),
					makeSizedString("b:", 512),
					makeSizedString("c:", 512),
					makeSizedString("d:", 512),
				},
			},
			{
				name: "multi_flush_over_2048B",
				items: []string{
					"",
					makeSizedString("s0:", 1),
					makeSizedString("s1:", 511),
					makeSizedString("s2:", 512),
					makeSizedString("s3:", 513),
					makeSizedString("s4:", 512),
					makeSizedString("s5:", 512),
					makeSizedString("s6:", 512),
					makeSizedString("s7:", 1023),
					makeSizedString("s8:", 1024),
					makeSizedString("s9:", 2048),
					makeSizedString("s10:", 2500),
					"",
					makeSizedString("s11:", 512),
				},
			},
		}

		var batchOverflow = make([]string, stringSlabBatch+17)
		for index := range batchOverflow {
			if index%9 == 0 {
				batchOverflow[index] = ""
			} else if index%13 == 0 {
				batchOverflow[index] = makeSizedString(fmt.Sprintf("out-%02d:", index), 513)
			} else {
				batchOverflow[index] = fmt.Sprintf("item-%03d-payload", index)
			}
		}

		cases = append(cases, struct {
			name  string
			items []string
		}{name: "batch_count_wraparound", items: batchOverflow})

		for _, size := range sizes {
			cases = append(cases, struct {
				name  string
				items []string
			}{
				name: fmt.Sprintf("pair_%dB", size),
				items: []string{
					makeSizedString("first:", size),
					makeSizedString("second:", size),
				},
			})
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var wireBuf bytes.Buffer
				if err := NewEncoder(&wireBuf).Encode(tc.items); err != nil {
					t.Fatalf("Encode = %v", err)
				}

				var wire = wireBuf.Bytes()
				for _, kind := range []string{"generic", "buffer", "bytes_reader"} {
					var decoded []string
					if err := NewDecoder(makeReader(kind, wire)).Decode(&decoded); err != nil {
						t.Fatalf("%s Decode = %v", kind, err)
					}

					if !reflect.DeepEqual(decoded, tc.items) {
						t.Fatalf("%s mismatch: got len=%d, want len=%d", kind, len(decoded), len(tc.items))
					}

					var reused = make([]string, len(tc.items)+4)
					for idx := range reused {
						reused[idx] = "stale"
					}

					if err := NewDecoder(makeReader(kind, wire)).Decode(&reused); err != nil {
						t.Fatalf("%s Decode(reused) = %v", kind, err)
					}

					if !reflect.DeepEqual(reused, tc.items) {
						t.Fatalf("%s reused mismatch", kind)
					}
				}
			})
		}
	})

	t.Run("map_string_string_boundaries", func(t *testing.T) {
		var input = make(map[string]string)
		for index, size := range sizes {
			input[makeSizedString(fmt.Sprintf("k%d:", index), size)] = makeSizedString(fmt.Sprintf("v%d:", index), size)
		}

		for index := 0; index < stringMapSlabBatch+12; index++ {
			input[fmt.Sprintf("small-k-%02d", index)] = fmt.Sprintf("small-v-%02d-payload", index)
		}

		input["empty-val"] = ""
		input[""] = "empty-key-val"
		input[makeSizedString("k512a:", 512)] = makeSizedString("v512a:", 512)
		input[makeSizedString("k512b:", 512)] = makeSizedString("v512b:", 512)
		input[makeSizedString("k513:", 513)] = "short-after-outlier-key"
		input["short-before-outlier-val"] = makeSizedString("v513:", 513)

		var wireBuf bytes.Buffer
		if err := NewEncoder(&wireBuf).Encode(input); err != nil {
			t.Fatalf("Encode = %v", err)
		}

		var wire = wireBuf.Bytes()
		for _, kind := range []string{"generic", "buffer", "bytes_reader"} {
			var decoded map[string]string
			if err := NewDecoder(makeReader(kind, wire)).Decode(&decoded); err != nil {
				t.Fatalf("%s Decode = %v", kind, err)
			}

			if !reflect.DeepEqual(decoded, input) {
				t.Fatalf("%s mismatch: got %d entries, want %d", kind, len(decoded), len(input))
			}
		}
	})

	t.Run("map_string_int64_boundaries", func(t *testing.T) {
		var input = make(map[string]int64)
		for index, size := range sizes {
			input[makeSizedString(fmt.Sprintf("k%d:", index), size)] = int64(index)*10000 - 500
		}

		for index := 0; index < stringMapSlabBatch+12; index++ {
			input[fmt.Sprintf("m-k-%02d", index)] = int64(index) - 16
		}

		input[makeSizedString("k512x:", 512)] = 1 << 50
		input[makeSizedString("k512y:", 512)] = -(1 << 50)
		input[makeSizedString("k512z:", 512)] = 0

		var wireBuf bytes.Buffer
		if err := NewEncoder(&wireBuf).Encode(input); err != nil {
			t.Fatalf("Encode = %v", err)
		}

		var wire = wireBuf.Bytes()
		for _, kind := range []string{"generic", "buffer", "bytes_reader"} {
			var decoded map[string]int64
			if err := NewDecoder(makeReader(kind, wire)).Decode(&decoded); err != nil {
				t.Fatalf("%s Decode = %v", kind, err)
			}

			if !reflect.DeepEqual(decoded, input) {
				t.Fatalf("%s mismatch: got %d entries, want %d", kind, len(decoded), len(input))
			}
		}
	})

	t.Run("map_string_any_and_slice_any_boundaries", func(t *testing.T) {
		var (
			mapInput   = make(map[string]any)
			sliceInput = make([]any, 0, len(sizes)+stringSlabBatch+8)
		)

		for index, size := range sizes {
			var key = makeSizedString(fmt.Sprintf("ak%d:", index), size)
			var val = makeSizedString(fmt.Sprintf("av%d:", index), size)
			mapInput[key] = val
			sliceInput = append(sliceInput, val)
		}

		for index := 0; index < stringMapSlabBatch+10; index++ {
			var key = fmt.Sprintf("any-%02d", index)
			switch index % 6 {
			case 0:
				mapInput[key] = fmt.Sprintf("str-%02d", index)
			case 1:
				mapInput[key] = int64(-100 - index)
			case 2:
				mapInput[key] = uint64(index)
			case 3:
				mapInput[key] = float64(index) * 0.5
			case 4:
				mapInput[key] = index%2 == 0
			default:
				mapInput[key] = nil
			}
		}

		mapInput["nested_slice"] = []any{"n0", "", makeSizedString("ns:", 512), makeSizedString("no:", 513), uint64(7)}
		mapInput["nested_map"] = map[any]any{"inner": "ok", uint64(1): true}
		mapInput["empty_str"] = ""
		mapInput["bytes"] = []byte{0x01, 0x02, 0x03}
		mapInput[makeSizedString("ok513:", 513)] = makeSizedString("ov512:", 512)
		mapInput[makeSizedString("ok512:", 512)] = makeSizedString("ov513:", 513)

		for index := 0; index < stringSlabBatch+5; index++ {
			if index%5 == 0 {
				sliceInput = append(sliceInput, "")
			} else if index%7 == 0 {
				sliceInput = append(sliceInput, int64(-index))
			} else {
				sliceInput = append(sliceInput, fmt.Sprintf("elem-%02d", index))
			}
		}

		var (
			mapWireBuf   bytes.Buffer
			sliceWireBuf bytes.Buffer
		)

		if err := NewEncoder(&mapWireBuf).Encode(mapInput); err != nil {
			t.Fatalf("Encode map = %v", err)
		}

		if err := NewEncoder(&sliceWireBuf).Encode(sliceInput); err != nil {
			t.Fatalf("Encode slice = %v", err)
		}

		var (
			mapWire   = mapWireBuf.Bytes()
			sliceWire = sliceWireBuf.Bytes()
		)

		var (
			wantMap   map[string]any
			wantSlice []any
		)

		if err := NewDecoder(makeReader("generic", mapWire)).Decode(&wantMap); err != nil {
			t.Fatalf("generic map Decode = %v", err)
		}

		if err := NewDecoder(makeReader("generic", sliceWire)).Decode(&wantSlice); err != nil {
			t.Fatalf("generic slice Decode = %v", err)
		}

		for _, kind := range []string{"buffer", "bytes_reader"} {
			var (
				gotMap   map[string]any
				gotSlice []any
			)

			if err := NewDecoder(makeReader(kind, mapWire)).Decode(&gotMap); err != nil {
				t.Fatalf("%s map Decode = %v", kind, err)
			}

			if !reflect.DeepEqual(gotMap, wantMap) {
				t.Fatalf("%s map mismatch", kind)
			}

			if err := NewDecoder(makeReader(kind, sliceWire)).Decode(&gotSlice); err != nil {
				t.Fatalf("%s slice Decode = %v", kind, err)
			}

			if !reflect.DeepEqual(gotSlice, wantSlice) {
				t.Fatalf("%s slice mismatch", kind)
			}
		}
	})

	t.Run("duplicate_map_keys_across_flushes_and_fallbacks", func(t *testing.T) {
		type kvInt64 struct {
			key string
			val int64
		}
		type kvString struct {
			key string
			val string
		}
		type kvAny struct {
			key string
			val any
		}

		var (
			outlierKey  = makeSizedString("dup-outlier-key:", 513)
			outlierVal  = makeSizedString("dup-outlier-val:", 513)
			slabKey512A = makeSizedString("pad-a:", 512)
			slabKey512B = makeSizedString("pad-b:", 512)
			slabKey512C = makeSizedString("pad-c:", 512)
		)

		t.Run("map_string_int64", func(t *testing.T) {
			var entries = []kvInt64{
				{key: "dup-same-batch", val: 1},
				{key: "", val: 10},
				{key: "dup-across-slab", val: 100},
				{key: "dup-same-batch", val: 2},
				{key: outlierKey, val: 500},
				{key: "", val: 11},
				{key: slabKey512A, val: 201},
				{key: slabKey512B, val: 202},
				{key: slabKey512C, val: 203},
				{key: "dup-across-slab", val: 101},
				{key: outlierKey, val: 501},
			}

			for index := 0; index < stringMapSlabBatch+4; index++ {
				entries = append(entries, kvInt64{key: fmt.Sprintf("fill-%02d", index), val: int64(index)})
			}

			entries = append(entries,
				kvInt64{key: "dup-across-slab", val: 102},
				kvInt64{key: "", val: 12},
				kvInt64{key: "dup-same-batch", val: 3},
			)

			var wireBuf bytes.Buffer
			var w = NewWriter(&wireBuf)
			if err := w.EncodeMapHeader(uint32(len(entries))); err != nil {
				t.Fatalf("EncodeMapHeader = %v", err)
			}

			for _, entry := range entries {
				if err := w.EncodeString(entry.key); err != nil {
					t.Fatalf("EncodeString = %v", err)
				}

				if err := w.EncodeInt64(entry.val); err != nil {
					t.Fatalf("EncodeInt64 = %v", err)
				}
			}

			var (
				wire = wireBuf.Bytes()
				want map[string]int64
			)

			if err := NewDecoder(makeReader("generic", wire)).Decode(&want); err != nil {
				t.Fatalf("generic Decode = %v", err)
			}

			if want["dup-same-batch"] != 3 || want["dup-across-slab"] != 102 || want[""] != 12 || want[outlierKey] != 501 {
				t.Fatalf("unexpected generic last-write-wins: %#v", want)
			}

			for _, kind := range []string{"buffer", "bytes_reader"} {
				var got map[string]int64
				if err := NewDecoder(makeReader(kind, wire)).Decode(&got); err != nil {
					t.Fatalf("%s Decode = %v", kind, err)
				}

				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s duplicate key mismatch", kind)
				}
			}
		})

		t.Run("map_string_string", func(t *testing.T) {
			var entries = []kvString{
				{key: "dup", val: "v1"},
				{key: "", val: ""},
				{key: "dup", val: "v2"},
				{key: outlierKey, val: "ov1"},
				{key: "dup", val: outlierVal},
				{key: slabKey512A, val: slabKey512B},
				{key: slabKey512C, val: "after-flush"},
				{key: "", val: "empty-final"},
				{key: outlierKey, val: "ov2"},
				{key: "dup", val: "v-final"},
			}

			var wireBuf bytes.Buffer
			var w = NewWriter(&wireBuf)
			if err := w.EncodeMapHeader(uint32(len(entries))); err != nil {
				t.Fatalf("EncodeMapHeader = %v", err)
			}

			for _, entry := range entries {
				if err := w.EncodeString(entry.key); err != nil {
					t.Fatalf("EncodeString(key) = %v", err)
				}

				if err := w.EncodeString(entry.val); err != nil {
					t.Fatalf("EncodeString(val) = %v", err)
				}
			}

			var (
				wire = wireBuf.Bytes()
				want map[string]string
			)

			if err := NewDecoder(makeReader("generic", wire)).Decode(&want); err != nil {
				t.Fatalf("generic Decode = %v", err)
			}

			if want["dup"] != "v-final" || want[""] != "empty-final" || want[outlierKey] != "ov2" {
				t.Fatalf("unexpected generic last-write-wins: %#v", want)
			}

			for _, kind := range []string{"buffer", "bytes_reader"} {
				var got map[string]string
				if err := NewDecoder(makeReader(kind, wire)).Decode(&got); err != nil {
					t.Fatalf("%s Decode = %v", kind, err)
				}

				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s duplicate key mismatch", kind)
				}
			}
		})

		t.Run("map_string_any", func(t *testing.T) {
			var entries = []kvAny{
				{key: "dup", val: "first-str"},
				{key: "", val: ""},
				{key: "nested-dup", val: int64(1)},
				{key: "dup", val: []any{"fallback-list", uint64(2)}},
				{key: outlierKey, val: "outlier-v1"},
				{key: slabKey512A, val: slabKey512B},
				{key: "nested-dup", val: map[any]any{"k": "v"}},
				{key: "dup", val: outlierVal},
				{key: "", val: nil},
				{key: outlierKey, val: int64(-42)},
				{key: "dup", val: "last-str"},
				{key: "nested-dup", val: true},
			}

			var wireBuf bytes.Buffer
			var w = NewWriter(&wireBuf)
			var enc = NewEncoder(&wireBuf)
			if err := w.EncodeMapHeader(uint32(len(entries))); err != nil {
				t.Fatalf("EncodeMapHeader = %v", err)
			}

			for _, entry := range entries {
				if err := w.EncodeString(entry.key); err != nil {
					t.Fatalf("EncodeString(key) = %v", err)
				}

				if err := enc.Encode(entry.val); err != nil {
					t.Fatalf("Encode(val) = %v", err)
				}
			}

			var (
				wire = wireBuf.Bytes()
				want map[string]any
			)

			if err := NewDecoder(makeReader("generic", wire)).Decode(&want); err != nil {
				t.Fatalf("generic Decode = %v", err)
			}

			if want["dup"] != "last-str" || want["nested-dup"] != true || want[""] != nil || want[outlierKey] != int64(-42) {
				t.Fatalf("unexpected generic last-write-wins: %#v", want)
			}

			for _, kind := range []string{"buffer", "bytes_reader"} {
				var got map[string]any
				if err := NewDecoder(makeReader(kind, wire)).Decode(&got); err != nil {
					t.Fatalf("%s Decode = %v", kind, err)
				}

				if !reflect.DeepEqual(got, want) {
					t.Fatalf("%s duplicate key mismatch: got=%#v want=%#v", kind, got, want)
				}
			}
		})
	})

	t.Run("immutability_and_zero_aliasing", func(t *testing.T) {
		var (
			wantSlice = []string{
				"",
				"short",
				makeSizedString("mid:", 128),
				makeSizedString("edge:", 512),
				makeSizedString("out:", 513),
				makeSizedString("tail:", 40),
			}
			wantMapStr = map[string]string{
				"k1":                        "v1",
				makeSizedString("k2:", 512): makeSizedString("v2:", 512),
				makeSizedString("k3:", 513): makeSizedString("v3:", 513),
				"":                          "empty-key",
			}
			wantMapInt = map[string]int64{
				"alpha":                       1,
				makeSizedString("k512:", 512): 2,
				makeSizedString("k513:", 513): 3,
				"":                            4,
			}
			wantMapAny = map[string]any{
				"s1":                          "val-one",
				"s2":                          makeSizedString("str8:", 120),
				makeSizedString("k512:", 512): makeSizedString("v512:", 512),
				makeSizedString("k513:", 513): makeSizedString("v513:", 513),
				"num":                         uint64(42),
				"empty":                       "",
			}
		)

		var poison = func(data []byte) {
			for index := range data {
				data[index] = 'X'
			}
		}

		var encodeCopy = func(value any) (wire []byte) {
			var buf bytes.Buffer
			if err := NewEncoder(&buf).Encode(value); err != nil {
				t.Fatalf("Encode = %v", err)
			}

			return append([]byte(nil), buf.Bytes()...)
		}

		for _, mode := range []string{"buffer", "bytes_reader"} {
			t.Run(mode, func(t *testing.T) {
				var makePoisonable = func(wire []byte) (backing []byte, src io.Reader) {
					backing = append([]byte(nil), wire...)
					if mode == "buffer" {
						return backing, bytes.NewBuffer(backing)
					}

					return backing, bytes.NewReader(backing)
				}

				var (
					sliceBacking, sliceSrc = makePoisonable(encodeCopy(wantSlice))
					gotSlice               []string
				)

				if err := NewDecoder(sliceSrc).Decode(&gotSlice); err != nil {
					t.Fatalf("Decode slice = %v", err)
				}

				poison(sliceBacking)
				if !reflect.DeepEqual(gotSlice, wantSlice) {
					t.Fatalf("slice aliased source buffer")
				}

				var (
					mapStrBacking, mapStrSrc = makePoisonable(encodeCopy(wantMapStr))
					gotMapStr                map[string]string
				)

				if err := NewDecoder(mapStrSrc).Decode(&gotMapStr); err != nil {
					t.Fatalf("Decode map[string]string = %v", err)
				}

				poison(mapStrBacking)
				if !reflect.DeepEqual(gotMapStr, wantMapStr) {
					t.Fatalf("map[string]string aliased source buffer")
				}

				var (
					mapIntBacking, mapIntSrc = makePoisonable(encodeCopy(wantMapInt))
					gotMapInt                map[string]int64
				)

				if err := NewDecoder(mapIntSrc).Decode(&gotMapInt); err != nil {
					t.Fatalf("Decode map[string]int64 = %v", err)
				}

				poison(mapIntBacking)
				if !reflect.DeepEqual(gotMapInt, wantMapInt) {
					t.Fatalf("map[string]int64 aliased source buffer")
				}

				var (
					mapAnyBacking, mapAnySrc = makePoisonable(encodeCopy(wantMapAny))
					gotMapAny                map[string]any
				)

				if err := NewDecoder(mapAnySrc).Decode(&gotMapAny); err != nil {
					t.Fatalf("Decode map[string]any = %v", err)
				}

				poison(mapAnyBacking)
				if !reflect.DeepEqual(gotMapAny, wantMapAny) {
					t.Fatalf("map[string]any aliased source buffer")
				}
			})
		}
	})
}

func TestHotPathStreamingEncoderCoalescing(t *testing.T) {
	t.Run("wire parity and single write coalescing", func(t *testing.T) {
		type mixedLargeRecord struct {
			ID      uint64
			Label   string
			BigText string
			BigBin  []byte
			Counts  []int64
			Tags    []string
			Active  bool
		}

		var (
			domain  = newHotPathDomainRecord()
			message = applicationMessage{
				ID:      7,
				Name:    "Ada",
				Active:  true,
				Score:   1.5,
				Payload: []byte{1, 2},
				Samples: [2]int64{-1, 2},
			}
			largeInts = make([]int64, 512)
			largeTags = []string{"a", strings.Repeat("t", stageMaxSize+64), "z"}
		)

		for index := range largeInts {
			largeInts[index] = int64(index)*1000 - 250000
		}

		var (
			mixed = mixedLargeRecord{
				ID:      99,
				Label:   "header",
				BigText: strings.Repeat("s", stageMaxSize+128),
				BigBin:  bytes.Repeat([]byte{0x5a}, payloadBufferSize+77),
				Counts:  largeInts,
				Tags:    largeTags,
				Active:  true,
			}
			tests = []struct {
				name            string
				value           any
				wantSingleWrite bool
				unorderedMap    bool
			}{
				{name: "domain struct reflect", value: &domain, wantSingleWrite: true},
				{name: "typed encodee message", value: &message, wantSingleWrite: true},
				{name: "empty struct", value: &struct{}{}, wantSingleWrite: true},
				{name: "small slice int64", value: []int64{-32, -1, 0, 127, 1 << 40}, wantSingleWrite: true},
				{name: "large slice int64", value: largeInts},
				{name: "single-key map", value: map[string]int64{"k": -12345}, wantSingleWrite: true},
				{name: "map string int64", value: newHotPathMapStringInt64(16), wantSingleWrite: true, unorderedMap: true},
				{name: "map string any", value: newHotPathMapStringAny(), wantSingleWrite: true, unorderedMap: true},
				{name: "mixed large struct", value: &mixed},
			}
		)

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var (
					wantBuf bytes.Buffer
					stream  = &encoderTestWriter{}
					enc     = NewEncoder(stream)
					err     error
				)

				if err = NewEncoder(&wantBuf).Encode(tt.value); err != nil {
					t.Fatalf("buffer Encode = %v", err)
				}

				if err = enc.Encode(tt.value); err != nil {
					t.Fatalf("stream Encode = %v", err)
				}

				if tt.unorderedMap {
					if len(stream.data) != wantBuf.Len() {
						t.Fatalf("stream wire len %d != buffer wire len %d", len(stream.data), wantBuf.Len())
					}

					var (
						got  any
						want any
					)

					if err = NewDecoder(bytes.NewReader(stream.data)).Decode(&got); err != nil {
						t.Fatalf("decode stream map = %v", err)
					}

					if err = NewDecoder(bytes.NewReader(wantBuf.Bytes())).Decode(&want); err != nil {
						t.Fatalf("decode buffer map = %v", err)
					}

					if !reflect.DeepEqual(got, want) {
						t.Fatalf("decoded stream map differs from buffer map")
					}
				} else if !bytes.Equal(stream.data, wantBuf.Bytes()) {
					t.Fatalf("stream wire len %d differs from buffer wire len %d", len(stream.data), wantBuf.Len())
				}

				if tt.wantSingleWrite && stream.writes != 1 {
					t.Fatalf("stream writes = %d, want 1", stream.writes)
				}

				if stream.maxRequest > payloadBufferSize {
					t.Fatalf("maxRequest = %d, exceeds %d", stream.maxRequest, payloadBufferSize)
				}

				if stream.flushes != 0 || stream.closes != 0 {
					t.Fatalf("stream flushed (%d) or closed (%d)", stream.flushes, stream.closes)
				}

				if enc.reflected.writer.state.bufferWriter != nil {
					t.Fatal("staging bufferWriter remained attached after Encode")
				}

				if err = enc.Close(); err != nil {
					t.Fatalf("Close = %v", err)
				}

				if enc.stage != nil || enc.reflected.writer.state.buffer != nil {
					t.Fatal("Close retained stage or payload buffer")
				}
			})
		}
	})

	t.Run("direct Writer remains immediate and unbuffered", func(t *testing.T) {
		var (
			stream = &encoderTestWriter{}
			w      = NewWriter(stream)
			err    error
		)

		if err = w.EncodeMapHeader(1); err != nil || stream.writes != 1 || !bytes.Equal(stream.data, []byte{0x81}) {
			t.Fatalf("EncodeMapHeader = (%v, %d writes, %x)", err, stream.writes, stream.data)
		}

		if err = w.EncodeString("k"); err != nil || stream.writes != 3 || !bytes.Equal(stream.data, []byte{0x81, 0xa1, 'k'}) {
			t.Fatalf("EncodeString = (%v, %d writes, %x)", err, stream.writes, stream.data)
		}

		if err = w.EncodeInt64(42); err != nil || stream.writes != 4 || !bytes.Equal(stream.data, []byte{0x81, 0xa1, 'k', 0x2a}) {
			t.Fatalf("EncodeInt64 = (%v, %d writes, %x)", err, stream.writes, stream.data)
		}
	})

	t.Run("short write and failing writer", func(t *testing.T) {
		var (
			writeErr  = errors.New("test: stream coalesced write failure")
			customErr = errors.New("test: custom hook failure")
			domain    = newHotPathDomainRecord()
			message   = applicationMessage{
				ID:      7,
				Name:    "Ada",
				Active:  true,
				Score:   1.5,
				Payload: []byte{1, 2},
				Samples: [2]int64{-1, 2},
			}
			tests = []struct {
				name    string
				value   any
				limit   int
				limited bool
				err     error
				wantErr error
			}{
				{name: "reflect short write 1B", value: &domain, limit: 1, limited: true, wantErr: io.ErrShortWrite},
				{name: "reflect short write 32B", value: &domain, limit: 32, limited: true, wantErr: io.ErrShortWrite},
				{name: "reflect partial error", value: &domain, limit: 11, limited: true, err: writeErr, wantErr: writeErr},
				{name: "reflect zero write error", value: &domain, limited: true, err: writeErr, wantErr: writeErr},
				{name: "encodee short write", value: &message, limit: 5, limited: true, wantErr: io.ErrShortWrite},
				{name: "encodee partial error", value: &message, limit: 5, limited: true, err: writeErr, wantErr: writeErr},
			}
		)

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				var (
					output = &encoderTestWriter{limit: tt.limit, limited: tt.limited, err: tt.err}
					enc    = NewEncoder(output)
					first  = enc.Encode(tt.value)
					writes = output.writes
					err    error
				)

				if !errors.Is(first, tt.wantErr) || first == tt.wantErr {
					t.Fatalf("Encode = %v, want wrapped %v", first, tt.wantErr)
				}

				if writes != 1 || len(output.data) != tt.limit {
					t.Fatalf("writes = %d, accepted = %d, want (1, %d)", writes, len(output.data), tt.limit)
				}

				if enc.reflected.writer.state.bufferWriter != nil {
					t.Fatal("staging bufferWriter remained attached after failed Encode")
				}

				if err = enc.Encode(true); err != first || output.writes != writes {
					t.Fatalf("terminal Encode = %v, writes %d, want (%v, %d)", err, output.writes, first, writes)
				}

				if err = enc.Close(); err != first {
					t.Fatalf("Close = %v, want %v", err, first)
				}
			})
		}

		t.Run("mid-encode flush failure stops huge encodee loop", func(t *testing.T) {
			var (
				output = &encoderPayloadWriter{failCall: 2, accept: 4, err: writeErr}
				enc    = NewEncoder(output)
				hook   = &encoderTestEncodee{encode: func(w Writer) (err error) {
					for index := 0; index < 10000; index++ {
						if err = w.EncodeInt64(int64(index) + 100000); err != nil {
							return err
						}
					}
					return nil
				}}
				first = enc.Encode(hook)
			)

			if !errors.Is(first, writeErr) || output.writes != 2 {
				t.Fatalf("mid-encode flush = %v, writes %d, want wrapped %v after 2 writes", first, output.writes, writeErr)
			}

			if err := enc.Encode(true); err != first || output.writes != 2 {
				t.Fatalf("post-failure Encode = %v, writes %d", err, output.writes)
			}
		})

		t.Run("destination failure takes precedence over hook custom error", func(t *testing.T) {
			var (
				output = &encoderTestWriter{limit: 1, limited: true, err: writeErr}
				enc    = NewEncoder(output)
				hook   = &encoderTestEncodee{encode: func(w Writer) (err error) {
					_ = w.EncodeString("staged")
					return customErr
				}}
				first = enc.Encode(hook)
			)

			if !errors.Is(first, writeErr) || errors.Is(first, customErr) || output.writes != 1 {
				t.Fatalf("Encode = %v, writes %d, want destination error", first, output.writes)
			}
		})
	})

	t.Run("Encodee hook calling Writer.Reset mid-encode", func(t *testing.T) {
		t.Run("reset to another streaming io.Writer", func(t *testing.T) {
			var (
				firstDst  = &encoderTestWriter{}
				secondDst = &encoderTestWriter{}
				enc       = NewEncoder(firstDst)
				hook      = &encoderTestEncodee{encode: func(w Writer) (err error) {
					if err = w.EncodeUint64(1); err != nil {
						return err
					}

					w.Reset(secondDst)
					return w.EncodeUint64(2)
				}}
				err error
			)

			if err = enc.Encode(hook); err != nil {
				t.Fatalf("Encode = %v", err)
			}

			if !bytes.Equal(firstDst.data, []byte{0x01}) || !bytes.Equal(secondDst.data, []byte{0x02}) {
				t.Fatalf("first=%x second=%x, want (01, 02)", firstDst.data, secondDst.data)
			}

			if err = enc.Encode(uint64(3)); err != nil {
				t.Fatalf("follow-up Encode = %v", err)
			}

			if !bytes.Equal(firstDst.data, []byte{0x01}) || !bytes.Equal(secondDst.data, []byte{0x02, 0x03}) {
				t.Fatalf("after follow-up first=%x second=%x, want (01, 0203)", firstDst.data, secondDst.data)
			}
		})

		t.Run("reset to bytes.Buffer", func(t *testing.T) {
			var (
				firstDst  = &encoderTestWriter{}
				secondDst bytes.Buffer
				enc       = NewEncoder(firstDst)
				hook      = &encoderTestEncodee{encode: func(w Writer) (err error) {
					if err = w.EncodeUint64(10); err != nil {
						return err
					}

					w.Reset(&secondDst)
					return w.EncodeUint64(20)
				}}
				err error
			)

			if err = enc.Encode(hook); err != nil {
				t.Fatalf("Encode = %v", err)
			}

			if !bytes.Equal(firstDst.data, []byte{10}) || !bytes.Equal(secondDst.Bytes(), []byte{20}) {
				t.Fatalf("first=%x second=%x, want (0a, 14)", firstDst.data, secondDst.Bytes())
			}

			if enc.reflected.writer.state.bufferWriter != &secondDst {
				t.Fatal("expected bufferWriter to remain attached to reset bytes.Buffer")
			}

			if err = enc.Encode(uint64(30)); err != nil {
				t.Fatalf("follow-up Encode = %v", err)
			}

			if !bytes.Equal(secondDst.Bytes(), []byte{20, 30}) {
				t.Fatalf("second=%x, want 141e", secondDst.Bytes())
			}
		})

		t.Run("reset to nil", func(t *testing.T) {
			var (
				firstDst = &encoderTestWriter{}
				enc      = NewEncoder(firstDst)
				hook     = &encoderTestEncodee{encode: func(w Writer) (err error) {
					if err = w.EncodeUint64(7); err != nil {
						return err
					}

					w.Reset(nil)
					return w.EncodeUint64(8)
				}}
				err = enc.Encode(hook)
			)

			if !errors.Is(err, ErrUninitialized) {
				t.Fatalf("Encode = %v, want ErrUninitialized", err)
			}

			if !bytes.Equal(firstDst.data, []byte{7}) {
				t.Fatalf("first=%x, want 07", firstDst.data)
			}
		})

		t.Run("reset to same streaming writer", func(t *testing.T) {
			var (
				dst  = &encoderTestWriter{}
				enc  = NewEncoder(dst)
				hook = &encoderTestEncodee{encode: func(w Writer) (err error) {
					if err = w.EncodeUint64(1); err != nil {
						return err
					}

					w.Reset(dst)
					return w.EncodeUint64(2)
				}}
				err = enc.Encode(hook)
			)

			if err != nil || !bytes.Equal(dst.data, []byte{1, 2}) {
				t.Fatalf("Encode = (%v, %x), want (nil, 0102)", err, dst.data)
			}
		})

		t.Run("nested struct Encodee hook calling Reset", func(t *testing.T) {
			type container struct {
				Before uint64
				Mid    *encoderTestEncodee
				After  uint64
			}

			var (
				firstDst  = &encoderTestWriter{}
				secondDst = &encoderTestWriter{}
				enc       = NewEncoder(firstDst)
				value     = container{
					Before: 1,
					Mid: &encoderTestEncodee{encode: func(w Writer) (err error) {
						if err = w.EncodeUint64(2); err != nil {
							return err
						}

						w.Reset(secondDst)
						return nil
					}},
					After: 3,
				}
				err = enc.Encode(&value)
			)

			if err != nil {
				t.Fatalf("Encode = %v", err)
			}

			var (
				combined = append(append([]byte(nil), firstDst.data...), secondDst.data...)
				wantBuf  bytes.Buffer
			)

			value.Mid = &encoderTestEncodee{encode: func(w Writer) (err error) { return w.EncodeUint64(2) }}
			if err = NewEncoder(&wantBuf).Encode(&value); err != nil {
				t.Fatalf("reference Encode = %v", err)
			}

			if !bytes.Equal(combined, wantBuf.Bytes()) {
				t.Fatalf("combined wire %x differs from reference %x", combined, wantBuf.Bytes())
			}

			if len(firstDst.data) == 0 || len(secondDst.data) == 0 {
				t.Fatalf("expected split across destinations, got first=%d second=%d", len(firstDst.data), len(secondDst.data))
			}
		})
	})

	t.Run("bounded stage memory on huge streams and zero warmed allocations", func(t *testing.T) {
		var (
			stream  = &encoderTestWriter{}
			enc     = NewEncoder(stream)
			wantBuf bytes.Buffer
			hook    = &encoderTestEncodee{encode: func(w Writer) (err error) {
				if err = w.EncodeArrayHeader(5000); err != nil {
					return err
				}

				for index := 0; index < 5000; index++ {
					if err = w.EncodeInt64(int64(index) + 100000); err != nil {
						return err
					}
				}
				return nil
			}}
			err error
		)

		if err = NewEncoder(&wantBuf).Encode(hook); err != nil {
			t.Fatalf("reference Encode = %v", err)
		}

		if err = enc.Encode(hook); err != nil {
			t.Fatalf("stream Encode = %v", err)
		}

		if !bytes.Equal(stream.data, wantBuf.Bytes()) {
			t.Fatal("huge stream wire mismatch")
		}

		if stream.maxRequest > payloadBufferSize {
			t.Fatalf("maxRequest = %d, exceeds %d", stream.maxRequest, payloadBufferSize)
		}

		if enc.stage == nil || enc.stage.Cap() > stageMaxSize*2 {
			t.Fatalf("stage buffer cap = %d, want bounded <= %d", enc.stage.Cap(), stageMaxSize*2)
		}

		var (
			domain  = newHotPathDomainRecord()
			message = applicationMessage{
				ID:      7,
				Name:    "Ada",
				Active:  true,
				Score:   1.5,
				Payload: []byte{1, 2},
				Samples: [2]int64{-1, 2},
			}
			discardEnc = NewEncoder(io.Discard)
		)

		if err = discardEnc.Encode(&domain); err != nil {
			t.Fatal(err)
		}

		if err = discardEnc.Encode(&message); err != nil {
			t.Fatal(err)
		}

		var reflectAllocs = testing.AllocsPerRun(100, func() {
			err = discardEnc.Encode(&domain)
		})
		if err != nil || reflectAllocs != 0 {
			t.Fatalf("warmed streaming reflect Encode = %v, %.0f allocs, want 0", err, reflectAllocs)
		}

		var typedAllocs = testing.AllocsPerRun(100, func() {
			err = discardEnc.Encode(&message)
		})
		if err != nil || typedAllocs != 0 {
			t.Fatalf("warmed streaming typed Encode = %v, %.0f allocs, want 0", err, typedAllocs)
		}
	})
}

func TestStreamingReaderNoOverRead(t *testing.T) {
	type frameStruct struct {
		ID   int64
		Name string
		Tags []string
	}

	var cases = []struct {
		name      string
		frame1    any
		frame2    any
		newTarget func() any
		equal     func(got any, want any) bool
	}{
		{
			name:   "struct",
			frame1: frameStruct{ID: 1, Name: "alpha", Tags: []string{"a", "b"}},
			frame2: frameStruct{ID: 2, Name: "beta", Tags: []string{"c"}},
			newTarget: func() any {
				return new(frameStruct)
			},
			equal: func(got any, want any) bool {
				return reflect.DeepEqual(*got.(*frameStruct), want.(frameStruct))
			},
		},
		{
			name:   "map[string]any",
			frame1: map[string]any{"k": "v", "n": uint64(42)},
			frame2: map[string]any{"other": true},
			newTarget: func() any {
				return new(map[string]any)
			},
			equal: func(got any, want any) bool {
				return reflect.DeepEqual(*got.(*map[string]any), want.(map[string]any))
			},
		},
		{
			name:   "[]any",
			frame1: []any{uint64(1), "two", true, nil},
			frame2: []any{"three", uint64(4)},
			newTarget: func() any {
				return new([]any)
			},
			equal: func(got any, want any) bool {
				return reflect.DeepEqual(*got.(*[]any), want.([]any))
			},
		},
		{
			name:   "[]string",
			frame1: []string{"one", "two", "three"},
			frame2: []string{"four", "five"},
			newTarget: func() any {
				return new([]string)
			},
			equal: func(got any, want any) bool {
				return reflect.DeepEqual(*got.(*[]string), want.([]string))
			},
		},
		{
			name:   "[]int64",
			frame1: []int64{-5, 0, 127, 100000},
			frame2: []int64{-999999, 42},
			newTarget: func() any {
				return new([]int64)
			},
			equal: func(got any, want any) bool {
				return reflect.DeepEqual(*got.(*[]int64), want.([]int64))
			},
		},
		{
			name:   "map[string]int64",
			frame1: map[string]int64{"a": -1, "b": 2},
			frame2: map[string]int64{"c": 3},
			newTarget: func() any {
				return new(map[string]int64)
			},
			equal: func(got any, want any) bool {
				return reflect.DeepEqual(*got.(*map[string]int64), want.(map[string]int64))
			},
		},
		{
			name:   "map[string]string",
			frame1: map[string]string{"x": "foo", "y": "bar"},
			frame2: map[string]string{"z": "baz"},
			newTarget: func() any {
				return new(map[string]string)
			},
			equal: func(got any, want any) bool {
				return reflect.DeepEqual(*got.(*map[string]string), want.(map[string]string))
			},
		},
		{
			name:   "map[string]int",
			frame1: map[string]int{"a": -100, "b": 42, "c": 100000},
			frame2: map[string]int{"d": 7, "e": -9},
			newTarget: func() any {
				return new(map[string]int)
			},
			equal: func(got any, want any) bool {
				return reflect.DeepEqual(*got.(*map[string]int), want.(map[string]int))
			},
		},
		{
			name:   "map[string]uint64",
			frame1: map[string]uint64{"u1": 1, "u2": 200, "u3": 1 << 40},
			frame2: map[string]uint64{"u4": 40000, "u5": 0},
			newTarget: func() any {
				return new(map[string]uint64)
			},
			equal: func(got any, want any) bool {
				return reflect.DeepEqual(*got.(*map[string]uint64), want.(map[string]uint64))
			},
		},
		{
			name:   "map[string]float64",
			frame1: map[string]float64{"f1": 1.5, "f2": -2.25},
			frame2: map[string]float64{"f3": 0.125, "f4": 3.5},
			newTarget: func() any {
				return new(map[string]float64)
			},
			equal: func(got any, want any) bool {
				return reflect.DeepEqual(*got.(*map[string]float64), want.(map[string]float64))
			},
		},
		{
			name:   "map[string]bool",
			frame1: map[string]bool{"t": true, "f": false},
			frame2: map[string]bool{"x": false, "y": true},
			newTarget: func() any {
				return new(map[string]bool)
			},
			equal: func(got any, want any) bool {
				return reflect.DeepEqual(*got.(*map[string]bool), want.(map[string]bool))
			},
		},
		{
			name: "map[string]any-nested",
			frame1: map[string]any{
				"s":      "hello",
				"empty":  "",
				"i":      int64(-100000),
				"u":      uint64(200),
				"f":      float64(3.25),
				"b":      true,
				"n":      nil,
				"nested": map[string]any{"a": "b", "c": uint64(3)},
				"list":   []any{uint64(1), "two"},
				"after":  "tail",
			},
			frame2: map[string]any{"k": "v", "ok": false},
			newTarget: func() any {
				return new(map[string]any)
			},
			equal: func(got any, want any) bool {
				if reflect.DeepEqual(*got.(*map[string]any), want.(map[string]any)) {
					return true
				}

				var expected = map[string]any{
					"s":      "hello",
					"empty":  "",
					"i":      int64(-100000),
					"u":      uint64(200),
					"f":      float64(3.25),
					"b":      true,
					"n":      nil,
					"nested": map[any]any{"a": "b", "c": uint64(3)},
					"list":   []any{uint64(1), "two"},
					"after":  "tail",
				}
				return reflect.DeepEqual(*got.(*map[string]any), expected)
			},
		},
	}

	for _, maxRead := range []int{0, 1} {
		for _, tt := range cases {
			var label = fmt.Sprintf("%s/maxRead=%d", tt.name, maxRead)
			t.Run(label, func(t *testing.T) {
				var (
					buf1 bytes.Buffer
					buf2 bytes.Buffer
					err  error
				)

				if err = NewEncoder(&buf1).Encode(tt.frame1); err != nil {
					t.Fatalf("Encode frame1 = %v", err)
				}

				if err = NewEncoder(&buf2).Encode(tt.frame2); err != nil {
					t.Fatalf("Encode frame2 = %v", err)
				}

				var (
					combined = append(append([]byte(nil), buf1.Bytes()...), buf2.Bytes()...)
					src      = &decoderTestReader{data: combined, maxRead: maxRead}
					dec      = NewDecoder(src)
					got1     = tt.newTarget()
					got2     = tt.newTarget()
				)

				if err = dec.Decode(got1); err != nil {
					t.Fatalf("Decode frame1 = %v", err)
				}

				if src.position != buf1.Len() {
					t.Fatalf("over-read/under-read after frame1: position=%d, want %d", src.position, buf1.Len())
				}

				if !tt.equal(got1, tt.frame1) {
					t.Fatalf("frame1 mismatch: got %#v, want %#v", got1, tt.frame1)
				}

				if err = dec.Decode(got2); err != nil {
					t.Fatalf("Decode frame2 = %v", err)
				}

				if src.position != len(combined) {
					t.Fatalf("position after frame2 = %d, want %d", src.position, len(combined))
				}

				if !tt.equal(got2, tt.frame2) {
					t.Fatalf("frame2 mismatch: got %#v, want %#v", got2, tt.frame2)
				}
			})
		}
	}
}

func TestPinnedStructSizeClasses(t *testing.T) {
	if reflect.TypeOf(uintptr(0)).Size() != 8 {
		t.Skip("64-bit size class check")
	}

	var checks = []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{name: "Writer", got: reflect.TypeOf(Writer{}).Size(), want: 8},
		{name: "writerState", got: reflect.TypeOf(writerState{}).Size(), want: 80},
		{name: "Reader", got: reflect.TypeOf(Reader{}).Size(), want: 8},
		{name: "readerState", got: reflect.TypeOf(readerState{}).Size(), want: 112},
	}

	for _, tt := range checks {
		if tt.got != tt.want {
			t.Errorf("%s size = %d bytes, want %d", tt.name, tt.got, tt.want)
		}
	}
}

func TestTier4ExtraAdversarialCases(t *testing.T) {
	t.Run("multi-element depth-254 invalid tag and extension rejection", func(t *testing.T) {
		var (
			mapInvalid = []byte{0x82, 0xa1, 'a', 0x01, 0xa1, 'b', 0xc1}
			mapExt     = []byte{0x82, 0xa1, 'a', 0x01, 0xa1, 'b', 0xd4, 0x01, 0x02}
			arrInvalid = []byte{0x92, 0x01, 0xc1}
			arrExt     = []byte{0x92, 0x01, 0xd4, 0x01, 0x02}
			cases      = []struct {
				name      string
				wire      []byte
				newTarget func() any
				wantErr   error
			}{
				{
					name:      "map[string]any multi-element 0xc1",
					wire:      mapInvalid,
					newTarget: func() any { return new(map[string]any) },
					wantErr:   ErrInvalidFormat,
				},
				{
					name:      "map[string]any multi-element fixext1",
					wire:      mapExt,
					newTarget: func() any { return new(map[string]any) },
					wantErr:   ErrUnsupportedType,
				},
				{
					name:      "[]any multi-element 0xc1",
					wire:      arrInvalid,
					newTarget: func() any { return new([]any) },
					wantErr:   ErrInvalidFormat,
				},
				{
					name:      "[]any multi-element fixext1",
					wire:      arrExt,
					newTarget: func() any { return new([]any) },
					wantErr:   ErrUnsupportedType,
				},
				{
					name:      "depth-254 array multi-element 0xc1",
					wire:      append(buildSafetyNestedArrayWire(126, 0x92), 0x01, 0xc1),
					newTarget: func() any { return new(any) },
					wantErr:   ErrInvalidFormat,
				},
				{
					name:      "depth-254 array multi-element fixext1",
					wire:      append(buildSafetyNestedArrayWire(126, 0x92), 0x01, 0xd4, 0x01, 0x02),
					newTarget: func() any { return new(any) },
					wantErr:   ErrUnsupportedType,
				},
				{
					name:      "depth-254 map multi-element 0xc1",
					wire:      append(buildSafetyNestedMapWire(126, 0x82), 0xa1, 'a', 0x01, 0xa1, 'b', 0xc1),
					newTarget: func() any { return new(any) },
					wantErr:   ErrInvalidFormat,
				},
				{
					name:      "depth-254 map multi-element fixext1",
					wire:      append(buildSafetyNestedMapWire(126, 0x82), 0xa1, 'a', 0x01, 0xa1, 'b', 0xd4, 0x01, 0x02),
					newTarget: func() any { return new(any) },
					wantErr:   ErrUnsupportedType,
				},
			}
		)

		for _, tt := range cases {
			t.Run(tt.name, func(t *testing.T) {
				var (
					bufSrc    = bytes.NewBuffer(append([]byte(nil), tt.wire...))
					readerSrc = bytes.NewReader(append([]byte(nil), tt.wire...))
					streamSrc = &decoderTestReader{data: append([]byte(nil), tt.wire...), maxRead: 1}
					errBuf    = NewDecoder(bufSrc).Decode(tt.newTarget())
					errReader = NewDecoder(readerSrc).Decode(tt.newTarget())
					errStream = NewDecoder(streamSrc).Decode(tt.newTarget())
					remBuf    = bufSrc.Len()
					remReader = readerSrc.Len()
					remStream = len(streamSrc.data) - streamSrc.position
				)

				if !errors.Is(errBuf, tt.wantErr) || !errors.Is(errReader, tt.wantErr) || !errors.Is(errStream, tt.wantErr) {
					t.Fatalf("Decode errors: buf=%v reader=%v stream=%v, want %v", errBuf, errReader, errStream, tt.wantErr)
				}

				if remBuf != remReader || remBuf != remStream {
					t.Fatalf("remaining bytes mismatch: buf=%d reader=%d stream=%d", remBuf, remReader, remStream)
				}
			})
		}
	})

	t.Run("numeric slice bytes.Reader 256B refill boundary", func(t *testing.T) {
		var buildStraddle = func(tag byte, count int, tail []byte) (wire []byte) {
			// array16 header (3B) + 27 * 9B = 246B; element 28 is at offset 246..255;
			// element 29 starts at 255 and straddles the 256B refill boundary.
			wire = make([]byte, 0, 3+count*9+len(tail))
			wire = append(wire, 0xdc, byte(count>>8), byte(count))
			for index := 0; index < 28; index++ {
				var v [9]byte
				v[0] = tag
				binary.BigEndian.PutUint64(v[1:], uint64(0x1000000000000000)+uint64(index))
				wire = append(wire, v[:]...)
			}

			wire = append(wire, tail...)
			return wire
		}

		t.Run("valid 9-byte int64 uint64 float64 straddling 256B", func(t *testing.T) {
			var (
				trailer = []byte{0xa3, 'e', 'n', 'd'}
				tail    = make([]byte, 0, 2*9+len(trailer))
				wire    []byte
			)

			for index := 0; index < 2; index++ {
				var v [9]byte
				v[0] = 0xcf
				binary.BigEndian.PutUint64(v[1:], uint64(0x2000000000000000)+uint64(index))
				tail = append(tail, v[:]...)
			}

			tail = append(tail, trailer...)
			wire = buildStraddle(0xcf, 30, tail)

			var (
				brI64 = bytes.NewReader(wire)
				brU64 = bytes.NewReader(wire)
				gotI  []int64
				gotU  []uint64
				err   error
			)

			if err = NewDecoder(brI64).Decode(&gotI); err != nil {
				t.Fatalf("Decode []int64 = %v", err)
			}

			if err = NewDecoder(brU64).Decode(&gotU); err != nil {
				t.Fatalf("Decode []uint64 = %v", err)
			}

			if brI64.Len() != len(trailer) || brU64.Len() != len(trailer) {
				t.Fatalf("br.Len() i64=%d u64=%d, want %d", brI64.Len(), brU64.Len(), len(trailer))
			}

			if len(gotI) != 30 || len(gotU) != 30 || gotI[28] != 0x2000000000000000 || gotU[29] != 0x2000000000000001 {
				t.Fatalf("unexpected straddled values: i64[28]=%x u64[29]=%x", gotI[28], gotU[29])
			}

			var floatTail = make([]byte, 0, 2*9+len(trailer))
			for index := 0; index < 2; index++ {
				var v [9]byte
				v[0] = 0xcb
				binary.BigEndian.PutUint64(v[1:], math.Float64bits(float64(index)+1.5))
				floatTail = append(floatTail, v[:]...)
			}

			floatTail = append(floatTail, trailer...)
			var floatWire = make([]byte, 0, 3+30*9+len(trailer))
			floatWire = append(floatWire, 0xdc, 0x00, 30)
			for index := 0; index < 28; index++ {
				var v [9]byte
				v[0] = 0xcb
				binary.BigEndian.PutUint64(v[1:], math.Float64bits(float64(index)*0.25))
				floatWire = append(floatWire, v[:]...)
			}

			floatWire = append(floatWire, floatTail...)
			var (
				brF64 = bytes.NewReader(floatWire)
				gotF  []float64
			)

			if err = NewDecoder(brF64).Decode(&gotF); err != nil {
				t.Fatalf("Decode []float64 = %v", err)
			}

			if brF64.Len() != len(trailer) || len(gotF) != 30 || gotF[28] != 1.5 || gotF[29] != 2.5 {
				t.Fatalf("[]float64 straddle failed: len=%d br.Len=%d vals=%v", len(gotF), brF64.Len(), gotF[28:])
			}
		})

		t.Run("mid-slice 0xc1 overflow and truncation at 256B boundary", func(t *testing.T) {
			var (
				overflowTail = []byte{0xcf, 0x80, 0, 0, 0, 0, 0, 0, 0}
				floatTail    = []byte{0xcb, 0x3f, 0xf0, 0, 0, 0, 0, 0, 0}
				badTagTail   = []byte{0xc1}
				fullInt      = buildStraddle(0xcf, 29, overflowTail)
				fullFloat    = buildStraddle(0xcb, 29, floatTail)
				cases        = []struct {
					name      string
					wire      []byte
					newTarget func() any
					wantErr   error
				}{
					{
						name:      "[]int64 0xc1 at refill boundary",
						wire:      buildStraddle(0xcf, 29, badTagTail),
						newTarget: func() any { return new([]int64) },
						wantErr:   ErrInvalidFormat,
					},
					{
						name:      "[]uint64 0xc1 at refill boundary",
						wire:      buildStraddle(0xcf, 29, badTagTail),
						newTarget: func() any { return new([]uint64) },
						wantErr:   ErrInvalidFormat,
					},
					{
						name:      "[]float64 0xc1 at refill boundary",
						wire:      buildStraddle(0xcb, 29, badTagTail),
						newTarget: func() any { return new([]float64) },
						wantErr:   ErrInvalidFormat,
					},
					{
						name:      "[]int64 ErrOverflow straddling 256B",
						wire:      fullInt,
						newTarget: func() any { return new([]int64) },
						wantErr:   ErrOverflow,
					},
					{
						name:      "[]int64 truncated at 256B",
						wire:      fullInt[:256],
						newTarget: func() any { return new([]int64) },
						wantErr:   io.ErrUnexpectedEOF,
					},
					{
						name:      "[]uint64 truncated at 257B",
						wire:      fullInt[:257],
						newTarget: func() any { return new([]uint64) },
						wantErr:   io.ErrUnexpectedEOF,
					},
					{
						name:      "[]float64 truncated at 260B",
						wire:      fullFloat[:260],
						newTarget: func() any { return new([]float64) },
						wantErr:   io.ErrUnexpectedEOF,
					},
				}
			)

			for _, tt := range cases {
				t.Run(tt.name, func(t *testing.T) {
					var (
						bufSrc    = bytes.NewBuffer(append([]byte(nil), tt.wire...))
						readerSrc = bytes.NewReader(append([]byte(nil), tt.wire...))
						streamSrc = &decoderTestReader{data: append([]byte(nil), tt.wire...), maxRead: 1}
						errBuf    = NewDecoder(bufSrc).Decode(tt.newTarget())
						errReader = NewDecoder(readerSrc).Decode(tt.newTarget())
						errStream = NewDecoder(streamSrc).Decode(tt.newTarget())
						remBuf    = bufSrc.Len()
						remReader = readerSrc.Len()
						remStream = len(streamSrc.data) - streamSrc.position
					)

					if !errors.Is(errBuf, tt.wantErr) || !errors.Is(errReader, tt.wantErr) || !errors.Is(errStream, tt.wantErr) {
						t.Fatalf("Decode errors: buf=%v reader=%v stream=%v, want %v", errBuf, errReader, errStream, tt.wantErr)
					}

					if remBuf != remReader || remBuf != remStream {
						t.Fatalf("remaining mismatch: buf=%d reader=%d stream=%d", remBuf, remReader, remStream)
					}
				})
			}
		})
	})

	t.Run("[]string buffer encode boundaries and stageMaxSize streaming fallback", func(t *testing.T) {
		var (
			lengths = []int{31, 32, 255, 256, 65535, 65536}
			input   = make([]string, 0, len(lengths)+8)
		)

		for _, length := range lengths {
			input = append(input, strings.Repeat("s", length))
		}

		for index := 0; index < 8; index++ {
			input = append(input, strings.Repeat("q", stageMaxSize/2+index))
		}

		var (
			fastBuf   bytes.Buffer
			streamBuf bytes.Buffer
			streamDst = &hotPathStreamWriter{buffer: &streamBuf}
			got       []string
			err       error
		)

		if err = NewEncoder(&fastBuf).Encode(input); err != nil {
			t.Fatalf("buffer Encode = %v", err)
		}

		if err = NewEncoder(streamDst).Encode(input); err != nil {
			t.Fatalf("stream Encode = %v", err)
		}

		if !bytes.Equal(fastBuf.Bytes(), streamBuf.Bytes()) {
			t.Fatalf("[]string wire mismatch: fast=%d stream=%d", fastBuf.Len(), streamBuf.Len())
		}

		if err = NewDecoder(bytes.NewReader(fastBuf.Bytes())).Decode(&got); err != nil {
			t.Fatalf("Decode []string = %v", err)
		}

		if !reflect.DeepEqual(got, input) {
			t.Fatal("[]string roundtrip mismatch")
		}
	})

	t.Run("streaming Encoder.Encode edge cases", func(t *testing.T) {
		type bufferWrapper struct {
			*bytes.Buffer
		}

		t.Run("uncomparable funcWriter", func(t *testing.T) {
			var (
				dst     bytes.Buffer
				fastBuf bytes.Buffer
				fn      = safetyFuncWriter(func(p []byte) (n int, err error) {
					return dst.Write(p)
				})
				payload = map[string]any{"id": int64(7), "tags": []string{"a", "b"}}
				err     error
			)

			if err = NewEncoder(&fastBuf).Encode(payload); err != nil {
				t.Fatalf("buffer Encode = %v", err)
			}

			if err = NewEncoder(fn).Encode(payload); err != nil {
				t.Fatalf("funcWriter Encode = %v", err)
			}

			var (
				fastMap map[string]any
				fnMap   map[string]any
			)

			if err = NewDecoder(bytes.NewReader(fastBuf.Bytes())).Decode(&fastMap); err != nil {
				t.Fatal(err)
			}

			if err = NewDecoder(bytes.NewReader(dst.Bytes())).Decode(&fnMap); err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(fastMap, fnMap) {
				t.Fatalf("funcWriter mismatch: got %#v want %#v", fnMap, fastMap)
			}
		})

		t.Run("struct embedded bytes.Buffer wrapper", func(t *testing.T) {
			var (
				fastBuf bytes.Buffer
				wrapBuf bytes.Buffer
				wrapper = bufferWrapper{Buffer: &wrapBuf}
				input   = []int64{-1, 0, 1, 1024, math.MaxInt64}
				err     error
			)

			if err = NewEncoder(&fastBuf).Encode(input); err != nil {
				t.Fatal(err)
			}

			if err = NewEncoder(wrapper).Encode(input); err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(fastBuf.Bytes(), wrapBuf.Bytes()) {
				t.Fatalf("wrapper wire mismatch: fast=%x wrap=%x", fastBuf.Bytes(), wrapBuf.Bytes())
			}
		})

		t.Run("hook calling Encoder.Close", func(t *testing.T) {
			var (
				dst  = &encoderTestWriter{}
				enc  = NewEncoder(dst)
				hook = &encoderTestEncodee{encode: func(w Writer) (err error) {
					if err = w.EncodeUint64(1); err != nil {
						return err
					}

					if err = enc.Close(); err != nil {
						return err
					}

					return w.EncodeUint64(2)
				}}
				err = enc.Encode(hook)
			)

			if err == nil {
				t.Fatal("expected error after hook called Encoder.Close")
			}
		})

		t.Run("reentrant Encoder.Encode", func(t *testing.T) {
			var (
				dst  = &encoderTestWriter{}
				enc  = NewEncoder(dst)
				hook = &encoderTestEncodee{encode: func(w Writer) (err error) {
					if err = w.EncodeArrayHeader(2); err != nil {
						return err
					}

					if err = w.EncodeUint64(1); err != nil {
						return err
					}

					return enc.Encode(uint64(2))
				}}
				err = enc.Encode(hook)
			)

			if err != nil {
				t.Fatalf("reentrant Encode = %v", err)
			}

			var got []uint64
			if err = NewDecoder(bytes.NewReader(dst.data)).Decode(&got); err != nil {
				t.Fatalf("Decode reentrant output = %v (wire=%x)", err, dst.data)
			}

			if !reflect.DeepEqual(got, []uint64{1, 2}) {
				t.Fatalf("reentrant output = %v, want [1 2]", got)
			}
		})

		t.Run("nested struct with fastPrefixes=false (>4080B field name)", func(t *testing.T) {
			var (
				longName  = strings.Repeat("f", 4100)
				innerType = reflect.StructOf([]reflect.StructField{
					{Name: "Long", Type: reflect.TypeOf(int64(0)), Tag: reflect.StructTag(`msgpack:"` + longName + `"`)},
					{Name: "Short", Type: reflect.TypeOf(""), Tag: reflect.StructTag(`msgpack:"s"`)},
				})
				outerType = reflect.StructOf([]reflect.StructField{
					{Name: "ID", Type: reflect.TypeOf(int64(0)), Tag: reflect.StructTag(`msgpack:"id"`)},
					{Name: "Inner", Type: innerType, Tag: reflect.StructTag(`msgpack:"inner"`)},
				})
				value = reflect.New(outerType).Elem()
			)

			value.Field(0).SetInt(99)
			value.Field(1).Field(0).SetInt(12345)
			value.Field(1).Field(1).SetString("hello")

			var (
				fastBuf   bytes.Buffer
				streamBuf bytes.Buffer
				streamDst = &hotPathStreamWriter{buffer: &streamBuf}
				err       error
			)

			if err = NewEncoder(&fastBuf).Encode(value.Addr().Interface()); err != nil {
				t.Fatalf("buffer Encode = %v", err)
			}

			if err = NewEncoder(streamDst).Encode(value.Addr().Interface()); err != nil {
				t.Fatalf("stream Encode = %v", err)
			}

			if !bytes.Equal(fastBuf.Bytes(), streamBuf.Bytes()) {
				t.Fatalf("fastPrefixes=false wire mismatch: fast=%d stream=%d", fastBuf.Len(), streamBuf.Len())
			}

			var decoded = reflect.New(outerType)
			if err = NewDecoder(bytes.NewReader(fastBuf.Bytes())).Decode(decoded.Interface()); err != nil {
				t.Fatalf("Decode fastPrefixes=false = %v", err)
			}

			if decoded.Elem().Field(0).Int() != 99 ||
				decoded.Elem().Field(1).Field(0).Int() != 12345 ||
				decoded.Elem().Field(1).Field(1).String() != "hello" {
				t.Fatalf("decoded mismatch: %+v", decoded.Elem().Interface())
			}
		})
	})
}

type v060ReentryHook struct {
	mode  string
	seen  bool
	value int64
}

func (h *v060ReentryHook) DecodeMessagePack(r Reader) (err error) {
	if h.value, err = r.DecodeInt64(); err != nil {
		return err
	}

	h.seen = true
	switch h.mode {
	case "reset-buffer":
		r.Reset(bytes.NewBuffer([]byte{0xa1, 'B', 0x09}))
	case "limit-small":
		err = r.SetLimits(ReaderLimits{MaxPayloadBytes: 2})
	}

	return err
}

func TestV060StructAndStreamDecodeSafety(t *testing.T) {
	type keyStruct struct {
		ID   int64
		Name string
		Code string
		OK   bool
	}

	t.Run("non-minimal str8/str16/str32 struct keys", func(t *testing.T) {
		var wire = []byte{
			0x84,
			0xd9, 0x02, 'I', 'D', 0x2a,
			0xda, 0x00, 0x04, 'N', 'a', 'm', 'e', 0xa5, 'a', 'l', 'p', 'h', 'a',
			0xdb, 0x00, 0x00, 0x00, 0x04, 'C', 'o', 'd', 'e', 0xd9, 0x03, 'U', 'S', '1',
			0xd9, 0x02, 'O', 'K', 0xc3,
		}
		var want = keyStruct{ID: 42, Name: "alpha", Code: "US1", OK: true}
		var sources = []struct {
			name string
			src  func() io.Reader
		}{
			{name: "bytesBuffer", src: func() io.Reader { return bytes.NewBuffer(wire) }},
			{name: "bytesReader", src: func() io.Reader { return bytes.NewReader(wire) }},
			{name: "generic", src: func() io.Reader { return &decoderTestReader{data: wire} }},
			{name: "generic1Byte", src: func() io.Reader { return &decoderTestReader{data: wire, maxRead: 1} }},
		}

		for _, tt := range sources {
			t.Run(tt.name, func(t *testing.T) {
				var (
					got keyStruct
					err error
				)

				if err = NewDecoder(tt.src()).Decode(&got); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if got != want {
					t.Fatalf("got %+v, want %+v", got, want)
				}
			})
		}
	})

	t.Run("sub-8-byte trailing struct fields and truncated EOF", func(t *testing.T) {
		type tinyStruct struct {
			OK bool
		}

		var (
			validTiny = []byte{0x81, 0xa2, 'O', 'K', 0xc3}
			truncTiny = []byte{0x81, 0xa2, 'O', 'K'}
			validTail = []byte{0x82, 0xa2, 'I', 'D', 0x07, 0xa2, 'O', 'K', 0xc3}
			truncTail = []byte{0x82, 0xa2, 'I', 'D', 0x07, 0xa2, 'O', 'K'}
		)

		for _, kind := range []string{"bytesBuffer", "bytesReader", "generic"} {
			t.Run(kind, func(t *testing.T) {
				var makeReader = func(data []byte) io.Reader {
					switch kind {
					case "bytesBuffer":
						return bytes.NewBuffer(data)
					case "bytesReader":
						return bytes.NewReader(data)
					default:
						return &decoderTestReader{data: data}
					}
				}

				var (
					tiny tinyStruct
					full keyStruct
					err  error
				)

				if err = NewDecoder(makeReader(validTiny)).Decode(&tiny); err != nil || !tiny.OK {
					t.Fatalf("validTiny = %+v, err = %v", tiny, err)
				}

				if err = NewDecoder(makeReader(truncTiny)).Decode(&tiny); !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatalf("truncTiny err = %v, want io.ErrUnexpectedEOF", err)
				}

				if err = NewDecoder(makeReader(validTail)).Decode(&full); err != nil || full.ID != 7 || !full.OK {
					t.Fatalf("validTail = %+v, err = %v", full, err)
				}

				if err = NewDecoder(makeReader(truncTail)).Decode(&full); !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatalf("truncTail err = %v, want io.ErrUnexpectedEOF", err)
				}
			})
		}
	})

	t.Run("prefix8 respects MaxPayloadBytes smaller than key length", func(t *testing.T) {
		var wire bytes.Buffer
		if err := NewEncoder(&wire).Encode(keyStruct{ID: 1, Name: "ok", Code: "ok", OK: true}); err != nil {
			t.Fatalf("Encode = %v", err)
		}

		for _, kind := range []string{"bytesBuffer", "bytesReader", "generic"} {
			t.Run(kind, func(t *testing.T) {
				var src io.Reader
				switch kind {
				case "bytesBuffer":
					src = bytes.NewBuffer(wire.Bytes())
				case "bytesReader":
					src = bytes.NewReader(wire.Bytes())
				default:
					src = &decoderTestReader{data: wire.Bytes()}
				}

				var (
					dec = NewDecoder(src)
					dst keyStruct
					err error
				)

				if err = dec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 2}); err != nil {
					t.Fatalf("SetLimits = %v", err)
				}

				if err = dec.Decode(&dst); !errors.Is(err, ErrLimitExceeded) {
					t.Fatalf("Decode err = %v, want ErrLimitExceeded", err)
				}
			})
		}
	})

	t.Run("streaming nested struct with empty and outlier strings has zero over-read and reduced allocs", func(t *testing.T) {
		type meta struct {
			Source  string
			Version int32
			Retry   bool
		}

		type domain struct {
			ID       uint64
			UserID   int64
			Amount   float64
			Verified bool
			Region   string
			Tags     []string
			Meta     meta
		}

		var (
			outlier = strings.Repeat("z", stringSlabMaxItem+17)
			frame1  = domain{
				ID:       1048576991234,
				UserID:   -900123456,
				Amount:   149.95,
				Verified: true,
				Region:   "us-east-1",
				Tags:     []string{"priority", "", "express", "insured", "verified-buyer", "promo-2026"},
				Meta: meta{
					Source:  "checkout-service",
					Version: 42,
					Retry:   false,
				},
			}
			frame1Outlier = domain{
				ID:       2,
				Region:   "eu-west-1",
				Tags:     []string{"", outlier, "tail"},
				Meta:     meta{Source: "worker", Version: 7, Retry: true},
				Verified: false,
			}
			buf1 bytes.Buffer
			buf2 bytes.Buffer
			err  error
		)

		if err = NewEncoder(&buf1).Encode(&frame1); err != nil {
			t.Fatalf("Encode frame1 = %v", err)
		}

		if err = NewEncoder(&buf2).Encode(&frame1Outlier); err != nil {
			t.Fatalf("Encode frame2 = %v", err)
		}

		var (
			combined = append(append([]byte(nil), buf1.Bytes()...), buf2.Bytes()...)
			src      = &decoderTestReader{data: combined}
			dec      = NewDecoder(src)
			got1     domain
			got2     domain
		)

		if err = dec.Decode(&got1); err != nil {
			t.Fatalf("Decode frame1 = %v", err)
		}

		if src.position != buf1.Len() {
			t.Fatalf("over-read after frame1: position=%d, want %d", src.position, buf1.Len())
		}

		if !reflect.DeepEqual(got1, frame1) {
			t.Fatalf("frame1 mismatch: got %+v, want %+v", got1, frame1)
		}

		if err = dec.Decode(&got2); err != nil {
			t.Fatalf("Decode frame2 = %v", err)
		}

		if src.position != len(combined) {
			t.Fatalf("position after frame2 = %d, want %d", src.position, len(combined))
		}

		if !reflect.DeepEqual(got2, frame1Outlier) {
			t.Fatalf("frame2 mismatch: got %+v, want %+v", got2, frame1Outlier)
		}

		var (
			stream = &decoderTestReader{data: buf1.Bytes()}
			warmed = NewDecoder(stream)
			dst    domain
		)

		if err = warmed.Decode(&dst); err != nil {
			t.Fatalf("warmup Decode = %v", err)
		}

		var allocs = testing.AllocsPerRun(100, func() {
			stream.position = 0
			if err = warmed.Decode(&dst); err != nil {
				t.Fatalf("Decode = %v", err)
			}
		})

		if allocs != 3 {
			t.Fatalf("warmed streaming domain Decode allocs = %.0f, want 3", allocs)
		}
	})

	t.Run("streaming struct revalidates reader after Decodee Reset and SetLimits", func(t *testing.T) {
		type holder struct {
			A v060ReentryHook
			B int64
		}

		var (
			wire = []byte{0x82, 0xa1, 'A', 0x05, 0xa1, 'B', 0x03}
			dst  = holder{A: v060ReentryHook{mode: "reset-buffer"}}
			err  error
		)

		if err = NewDecoder(&decoderTestReader{data: wire}).Decode(&dst); err != nil {
			t.Fatalf("reset-buffer Decode = %v", err)
		}

		if !dst.A.seen || dst.A.value != 5 || dst.B != 9 {
			t.Fatalf("reset-buffer got %+v, want A={seen:true value:5} B=9", dst)
		}

		var wireLimit = []byte{0x82, 0xa1, 'A', 0x04, 0xa4, 'N', 'a', 'm', 'e', 0x01}
		type limitHolder struct {
			A    v060ReentryHook
			Name int64
		}

		var dstLimit = limitHolder{A: v060ReentryHook{mode: "limit-small"}}
		if err = NewDecoder(&decoderTestReader{data: wireLimit}).Decode(&dstLimit); !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("limit-small Decode err = %v, want ErrLimitExceeded", err)
		}
	})

	t.Run("field-0 keyPrefix8 excludes map header and preserves overflow precedence", func(t *testing.T) {
		type overflowStruct struct {
			ID int64
		}

		var (
			mapHeaderKey  = []byte{0x81, 0x81, 0xa2, 'I', 'D', '0', '0', '0', '0'}
			truncOverflow = []byte{0x8b, 0xa2, 'I', 'D', 0xcf, 0x9a, '0', '0', '0', '0', '0', '0', '0'}
		)

		for _, kind := range []string{"bytesBuffer", "bytesReader", "generic"} {
			t.Run(kind, func(t *testing.T) {
				var makeReader = func(data []byte) io.Reader {
					switch kind {
					case "bytesBuffer":
						return bytes.NewBuffer(data)
					case "bytesReader":
						return bytes.NewReader(data)
					default:
						return &decoderTestReader{data: data, maxRead: 1}
					}
				}

				var (
					dst overflowStruct
					err error
				)

				if err = NewDecoder(makeReader(mapHeaderKey)).Decode(&dst); !errors.Is(err, ErrTypeMismatch) {
					t.Fatalf("mapHeaderKey err = %v, want ErrTypeMismatch", err)
				}

				if err = NewDecoder(makeReader(truncOverflow)).Decode(&dst); !errors.Is(err, ErrOverflow) {
					t.Fatalf("truncOverflow err = %v, want ErrOverflow", err)
				}
			})
		}
	})
}

func TestCodecOvernightCoverageExpansion(t *testing.T) {
	t.Run("reflected decoder visit budgets and depth limits across cursors", func(t *testing.T) {
		type inner struct {
			A int64
		}

		type outer struct {
			I   inner
			S   []string
			Raw []byte
			Arr [2]int64
		}

		var (
			simpleMap = append(appendSafetyString(appendSafetyMapHeader(nil, 1), "A"), 0x01)
			nestedMap = append(appendSafetyString(appendSafetyMapHeader(nil, 1), "I"), simpleMap...)
			nestedArr = append(appendSafetyString(appendSafetyMapHeader(nil, 1), "S"), 0x91, 0xa1, 'x')
			nestedRaw = append(appendSafetyString(appendSafetyMapHeader(nil, 1), "Raw"), 0xc4, 0x01, 0xaa)
			nestedFix = append(appendSafetyString(appendSafetyMapHeader(nil, 1), "Arr"), 0x92, 0x01, 0x02)
			unknownM  = append(appendSafetyString(appendSafetyMapHeader(nil, 1), "ZZZ"), 0x01)
		)

		for _, kind := range []string{"buffer", "reader", "generic", "slow"} {
			t.Run(kind, func(t *testing.T) {
				var newDec = func(data []byte) *Decoder {
					switch kind {
					case "buffer":
						return NewDecoder(bytes.NewBuffer(append([]byte(nil), data...)))
					case "reader":
						return NewDecoder(bytes.NewReader(data))
					case "generic":
						return NewDecoder(&decoderTestReader{data: data, maxRead: 7})
					default:
						var d = NewDecoder(bytes.NewBuffer(append([]byte(nil), data...)))
						d.reflected.reader.state.hasTag = true
						d.reflected.reader.state.tag = data[0]
						_ = d.reflected.reader.state.reader.(*bytes.Buffer).Next(1)
						return d
					}
				}

				// Visit budget 1 allows map header (count=1 -> 2>1) or 2 allows header + key then fails on value/skip.
				for _, tc := range []struct {
					name   string
					wire   []byte
					visits uint64
				}{
					{name: "key-budget", wire: simpleMap, visits: 1},
					{name: "skip-budget", wire: unknownM, visits: 1},
					{name: "nested-depth-zero", wire: nestedMap, visits: 100},
					{name: "slice-depth-zero", wire: nestedArr, visits: 100},
					{name: "raw-depth-zero", wire: nestedRaw, visits: 100},
					{name: "arr-depth-zero", wire: nestedFix, visits: 100},
				} {
					var (
						d    = newDec(tc.wire)
						dst  outer
						plan = loadReflectionPlan(reflect.TypeOf(dst))
						val  = reflect.ValueOf(&dst).Elem()
						dpt  = 0
					)

					if strings.Contains(tc.name, "depth-zero") {
						dpt = maximumReflectionDepth - 1
					}

					d.reflected.remainingVisits = tc.visits
					if err := d.reflected.decodeStruct(val, plan.fields, plan.fieldsByName, dpt); err == nil {
						t.Fatalf("%s/%s: expected limit error", kind, tc.name)
					}
				}

				// Exact remainingVisits=0 at key entry in cursor loops.
				var (
					d   = newDec(simpleMap)
					dst inner
				)

				d.reflected.remainingVisits = 0
				if err := d.reflected.decodeStruct(reflect.ValueOf(&dst).Elem(), loadReflectionPlan(reflect.TypeOf(dst)).fields, loadReflectionPlan(reflect.TypeOf(dst)).fieldsByName, 0); err == nil {
					t.Fatalf("%s: expected error at remainingVisits=0", kind)
				}
			})
		}

		// Empty string slice and depth-limit inside buffer/reader string slice cursor.
		var emptyArr = []byte{0x90}
		for _, kind := range []string{"buffer", "reader"} {
			var (
				dst []string
				err error
			)

			if kind == "buffer" {
				var bb = bytes.NewBuffer(emptyArr)
				_, _, err = NewDecoder(bb).reflected.decodeStringSliceBufferCursor(&dst, 0, bb, bb.Bytes(), 0, 1024)
			} else {
				var (
					br  = bytes.NewReader(emptyArr)
					buf [512]byte
					n   int
				)

				n, _ = br.Read(buf[:])
				_, _, err = NewDecoder(br).reflected.decodeStringSliceReaderCursor(&dst, 0, br, &buf, 0, n, 1024)
			}

			if err != nil || dst == nil || len(dst) != 0 {
				t.Fatalf("%s empty string slice cursor = (%#v, %v)", kind, dst, err)
			}
		}

		// decodeStructGeneric specific edges: negfix into uint, empty str8, trunc map32, hasTag=false slice.
		type genEdges struct {
			U uint64
			S string
			L []string
		}

		var (
			negIntoU = append(appendSafetyString(appendSafetyMapHeader(nil, 1), "U"), 0xff)
			emptyS8  = append(appendSafetyString(appendSafetyMapHeader(nil, 1), "S"), 0xd9, 0x00)
			truncM32 = []byte{0xdf, 0x00, 0x01}
			badAny   = []byte{0xc1}
		)

		if err := NewDecoder(&decoderTestReader{data: negIntoU, maxRead: 3}).Decode(new(genEdges)); !errors.Is(err, ErrOverflow) {
			t.Fatalf("negIntoU err = %v, want ErrOverflow", err)
		}

		var gotGen genEdges
		if err := NewDecoder(&decoderTestReader{data: emptyS8, maxRead: 3}).Decode(&gotGen); err != nil || gotGen.S != "" {
			t.Fatalf("emptyS8 = (%+v, %v)", gotGen, err)
		}

		if err := NewDecoder(&decoderTestReader{data: truncM32, maxRead: 1}).Decode(new(genEdges)); err == nil {
			t.Fatalf("truncM32 expected error")
		}

		var anyDst any
		if err := NewDecoder(bytes.NewReader(badAny)).Decode(&anyDst); !errors.Is(err, ErrInvalidFormat) {
			t.Fatalf("badAny err = %v, want ErrInvalidFormat", err)
		}

		var (
			dStr = NewDecoder(&decoderTestReader{data: []byte{0x90}, maxRead: 1})
			sDst []string
		)

		if _, _, err := dStr.reflected.decodeStringSliceGenericField(&sDst, 0, false, 0, false); err != nil || len(sDst) != 0 {
			t.Fatalf("decodeStringSliceGenericField hasTag=false = (%#v, %v)", sDst, err)
		}

		// Non-empty interface target returns ErrUnsupportedType.
		var iface io.Reader
		if err := NewDecoder(bytes.NewReader([]byte{0x01})).Decode(&iface); !errors.Is(err, ErrUnsupportedType) {
			t.Fatalf("non-empty interface err = %v, want ErrUnsupportedType", err)
		}

		// Empty str8 via decodeAnyTaggedLeafFast.
		if v, step, ok := decodeAnyTaggedLeafFast(0xd9, []byte{0x00}, 1024); !ok || step != 2 || v != "" {
			t.Fatalf("decodeAnyTaggedLeafFast empty str8 = (%v, %d, %v)", v, step, ok)
		}

		// Fixed array & generic map element decode errors.
		var arr [2]int64
		if err := NewDecoder(bytes.NewReader([]byte{0x92, 0x01, 0xc3})).Decode(&arr); !errors.Is(err, ErrTypeMismatch) {
			t.Fatalf("fixed array bad elem err = %v, want ErrTypeMismatch", err)
		}

		var mIntKey map[int]string
		if err := NewDecoder(bytes.NewReader([]byte{0x81, 0xc3, 0xa1, 'a'})).Decode(&mIntKey); !errors.Is(err, ErrTypeMismatch) {
			t.Fatalf("map bad key err = %v, want ErrTypeMismatch", err)
		}

		if err := NewDecoder(bytes.NewReader([]byte{0x81, 0x01, 0xc3})).Decode(&mIntKey); !errors.Is(err, ErrTypeMismatch) {
			t.Fatalf("map bad val err = %v, want ErrTypeMismatch", err)
		}
	})

	t.Run("any slice and map[string]any slab wrap, visit limit, and nested error edges", func(t *testing.T) {
		// []any with >=40 strings triggers slab batch/wrap flushes across buffer and reader.
		var (
			arrN    = 40
			anyWire = []byte{0xdc, 0x00, byte(arrN)}
		)

		for index := 0; index < arrN; index++ {
			anyWire = appendSafetyString(anyWire, fmt.Sprintf("item-%02d-%s", index, strings.Repeat("s", 16)))
		}

		for _, kind := range []string{"buffer", "reader"} {
			var (
				dst []any
				src io.Reader
			)

			if kind == "buffer" {
				src = bytes.NewBuffer(append([]byte(nil), anyWire...))
			} else {
				src = bytes.NewReader(anyWire)
			}

			if err := NewDecoder(src).Decode(&dst); err != nil || len(dst) != arrN {
				t.Fatalf("%s []any slab flush = (len %d, %v)", kind, len(dst), err)
			}
		}

		// map[string]any slab-wrap where value overflows slabBuf after key is written.
		var (
			wrapMap = appendSafetyMapHeader(nil, 24)
			badMap  = append(appendSafetyString(appendSafetyMapHeader(nil, 1), "k"), 0xc1)
			bigVal  = append(appendSafetyString(appendSafetyMapHeader(nil, 1), "k"), 0xd9, 50)
		)

		bigVal = append(bigVal, bytes.Repeat([]byte{'a'}, 50)...)
		for index := 0; index < 24; index++ {
			wrapMap = appendSafetyString(wrapMap, fmt.Sprintf("k%02d-%s", index, strings.Repeat("k", 200)))
			wrapMap = appendSafetyString(wrapMap, fmt.Sprintf("v%02d-%s", index, strings.Repeat("v", 120)))
		}

		for _, kind := range []string{"buffer", "reader", "generic"} {
			var makeSrc = func(w []byte) io.Reader {
				switch kind {
				case "buffer":
					return bytes.NewBuffer(append([]byte(nil), w...))
				case "reader":
					return bytes.NewReader(w)
				default:
					return &decoderTestReader{data: w, maxRead: 13}
				}
			}

			var m map[string]any
			if err := NewDecoder(makeSrc(wrapMap)).Decode(&m); err != nil || len(m) != 24 {
				t.Fatalf("%s map[string]any slab wrap = (len %d, %v)", kind, len(m), err)
			}

			if err := NewDecoder(makeSrc(badMap)).Decode(&m); err == nil {
				t.Fatalf("%s map[string]any badMap expected error", kind)
			}

			var limDec = NewDecoder(makeSrc(bigVal))
			if err := limDec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 10}); err != nil {
				t.Fatalf("SetLimits = %v", err)
			}

			if err := limDec.Decode(&m); !errors.Is(err, ErrLimitExceeded) {
				t.Fatalf("%s map[string]any limit err = %v, want ErrLimitExceeded", kind, err)
			}

			// Exact remainingVisits=0 at key entry in map[string]any batched/single paths.
			var vDec = NewDecoder(makeSrc(wrapMap))
			vDec.reflected.remainingVisits = 0
			var gotMap = make(map[string]any)
			switch kind {
			case "buffer":
				var bb = vDec.reflected.reader.state.reader.(*bytes.Buffer)
				if err := vDec.reflected.decodeMapStringAnyBufferBatched(gotMap, 1, 0, bb, bb.Bytes(), 0, 1024); !errors.Is(err, ErrLimitExceeded) {
					t.Fatalf("buffer batched visit limit = %v", err)
				}

				if err := vDec.reflected.decodeMapStringAnyBufferSingle(gotMap, 0, bb, bb.Bytes(), 0, 1024); !errors.Is(err, ErrLimitExceeded) {
					t.Fatalf("buffer single visit limit = %v", err)
				}
			case "reader":
				var (
					br  = vDec.reflected.reader.state.reader.(*bytes.Reader)
					buf [512]byte
					n   int
				)

				n, _ = br.Read(buf[:])
				if err := vDec.reflected.decodeMapStringAnyReaderBatched(gotMap, 1, 0, br, &buf, 0, n, 1024); !errors.Is(err, ErrLimitExceeded) {
					t.Fatalf("reader batched visit limit = %v", err)
				}

				if err := vDec.reflected.decodeMapStringAnyReaderSingle(gotMap, 0, br, &buf, 0, n, 1024); !errors.Is(err, ErrLimitExceeded) {
					t.Fatalf("reader single visit limit = %v", err)
				}
			default:
				if err := vDec.reflected.decodeMapStringAnyGenericBatched(gotMap, 1, 0); !errors.Is(err, ErrLimitExceeded) {
					t.Fatalf("generic batched visit limit = %v", err)
				}
			}
		}
	})

	t.Run("reflected encoder large struct growHint and staged writeEncoded failures", func(t *testing.T) {
		type hugeMeta struct {
			F01 string
			F02 string
			F03 string
			F04 string
			F05 string
			F06 string
			F07 string
			F08 string
			F09 string
			F10 string
			F11 string
			F12 string
			F13 string
			F14 string
			F15 string
			F16 string
			F17 string
			F18 string
			F19 string
			F20 string
		}

		type hugeOuter struct {
			A hugeMeta
			B hugeMeta
			C hugeMeta
			D hugeMeta
			E hugeMeta
			F hugeMeta
			G hugeMeta
			H hugeMeta
			I hugeMeta
			J hugeMeta
			K hugeMeta
		}

		var (
			enc = NewEncoder(&bytes.Buffer{})
			ho  hugeOuter
		)

		if err := enc.Encode(ho); err != nil {
			t.Fatalf("hugeOuter Encode = %v", err)
		}

		// Force writeEncoded(prefix) failure after flushStaged succeeds in encodeStructStagedString/Bytes.
		type stagedPayload struct {
			S string
			B []byte
		}

		var (
			bigStr    = strings.Repeat("s", stageMaxSize)
			bigBytes  = bytes.Repeat([]byte{'b'}, stageMaxSize)
			calls     int
			failOn2nd = safetyFuncWriter(func(p []byte) (int, error) {
				calls++
				if calls >= 2 {
					return 0, errors.New("boom")
				}

				return len(p), nil
			})
		)

		if err := NewEncoder(failOn2nd).Encode(stagedPayload{S: bigStr}); err == nil {
			t.Fatalf("expected error on staged string prefix write")
		}

		calls = 0
		if err := NewEncoder(failOn2nd).Encode(stagedPayload{B: bigBytes}); err == nil {
			t.Fatalf("expected error on staged bytes prefix write")
		}

		// Trigger flushAndGrowBuffer on int value inside encodeBufferMapStringAny.
		var (
			tightMap = make(map[string]any, 40)
			encBuf   bytes.Buffer
		)

		for index := 0; index < 40; index++ {
			tightMap[fmt.Sprintf("k%02d-%s", index, strings.Repeat("m", index*3))] = index
		}

		if err := NewEncoder(&encBuf).Encode(tightMap); err != nil {
			t.Fatalf("tightMap Encode = %v", err)
		}

		// Empty nested struct when buffer has 0 bytes left.
		type emptySub struct{}
		type withEmpty struct {
			A string
			E emptySub
		}

		if err := NewEncoder(&encBuf).Encode(withEmpty{A: strings.Repeat("a", 60)}); err != nil {
			t.Fatalf("withEmpty Encode = %v", err)
		}

		// DecodeStructGeneric remainingVisits=0 at key entry, plus nested uninitialized childPlan.
		type freshChild struct {
			Z int64
		}

		type freshParent struct {
			C freshChild
		}

		var (
			freshWire = append(appendSafetyString(appendSafetyMapHeader(nil, 1), "C"), append(appendSafetyString(appendSafetyMapHeader(nil, 1), "Z"), 0x09)...)
			gotParent freshParent
		)

		if err := NewDecoder(&decoderTestReader{data: freshWire, maxRead: 3}).Decode(&gotParent); err != nil || gotParent.C.Z != 9 {
			t.Fatalf("freshParent generic = (%+v, %v)", gotParent, err)
		}

		// DecodeNil error paths inside decoder helpers via non-nil byte.
		var (
			badNil  = []byte{0x01}
			gotMap  map[string]int64
			gotSlc  []int64
			gotByte []byte
		)

		if err := NewDecoder(bytes.NewReader(badNil)).Decode(&gotMap); err == nil {
			t.Fatalf("expected error decoding 0x01 into map[string]int64")
		}

		if err := NewDecoder(bytes.NewReader(badNil)).Decode(&gotSlc); err == nil {
			t.Fatalf("expected error decoding 0x01 into []int64")
		}

		if err := NewDecoder(bytes.NewReader(badNil)).Decode(&gotByte); err == nil {
			t.Fatalf("expected error decoding 0x01 into []byte")
		}

		// encodeBufferMapAnyRevalidate with nil writer state.
		var (
			refEnc reflectedEncoder
			buf    bytes.Buffer
		)

		if _, _, err := refEnc.encodeBufferMapAnyRevalidate(&buf, 1, 0); !errors.Is(err, ErrUninitialized) {
			t.Fatalf("encodeBufferMapAnyRevalidate nil state = %v, want ErrUninitialized", err)
		}
	})
}
