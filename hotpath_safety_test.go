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
