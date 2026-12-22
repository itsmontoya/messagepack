package messagepack

import (
	"bytes"
	"errors"
	"io"
	"math"
	"reflect"
	"testing"
)

type decoderReuseReaderCase struct {
	name string
	make func(wire []byte) io.Reader
}

func decoderReuseReaders() (cases []decoderReuseReaderCase) {
	return []decoderReuseReaderCase{
		{
			name: "bytes.Reader",
			make: func(wire []byte) io.Reader {
				return bytes.NewReader(append([]byte(nil), wire...))
			},
		},
		{
			name: "bytes.Buffer",
			make: func(wire []byte) io.Reader {
				return bytes.NewBuffer(append([]byte(nil), wire...))
			},
		},
		{
			name: "streaming",
			make: func(wire []byte) io.Reader {
				return &decoderTestReader{data: append([]byte(nil), wire...), maxRead: 1}
			},
		},
	}
}

func encodeReuseTestValue(t *testing.T, value any) (wire []byte) {
	t.Helper()

	var (
		output bytes.Buffer
		err    = NewEncoder(&output).Encode(value)
	)

	if err != nil {
		t.Fatalf("Encode(%T) = %v", value, err)
	}

	return output.Bytes()
}

func TestDecoderConcreteSliceReuseAndNil(t *testing.T) {
	var (
		int64Wire   = encodeReuseTestValue(t, []int64{-3, 0, 9})
		intWire     = encodeReuseTestValue(t, []int{-2, 4, 8})
		uint64Wire  = encodeReuseTestValue(t, []uint64{1, 2, 3})
		float64Wire = encodeReuseTestValue(t, []float64{1.5, -2.5, 3.25})
		boolWire    = encodeReuseTestValue(t, []bool{true, false, true})
		stringWire  = encodeReuseTestValue(t, []string{"a", "b"})
		anyWire     = encodeReuseTestValue(t, []any{uint64(1), "two"})
		emptyWire   = []byte{0x90}
		nilWire     = []byte{0xc0}
		readers     = decoderReuseReaders()
	)

	for _, rc := range readers {
		t.Run(rc.name, func(t *testing.T) {
			t.Run("[]int64", func(t *testing.T) {
				var (
					backing = make([]int64, 5, 8)
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(int64Wire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if len(dst) != 3 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []int64{-3, 0, 9}) {
					t.Fatalf("got %#v (reused=%v)", dst, len(dst) > 0 && &dst[0] == &backing[0])
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("[]int", func(t *testing.T) {
				var (
					backing = make([]int, 5, 8)
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(intWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if len(dst) != 3 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []int{-2, 4, 8}) {
					t.Fatalf("got %#v (reused=%v)", dst, len(dst) > 0 && &dst[0] == &backing[0])
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("[]uint64", func(t *testing.T) {
				var (
					backing = make([]uint64, 5, 8)
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(uint64Wire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if len(dst) != 3 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []uint64{1, 2, 3}) {
					t.Fatalf("got %#v (reused=%v)", dst, len(dst) > 0 && &dst[0] == &backing[0])
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("[]float64", func(t *testing.T) {
				var (
					backing = make([]float64, 5, 8)
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(float64Wire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if len(dst) != 3 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []float64{1.5, -2.5, 3.25}) {
					t.Fatalf("got %#v (reused=%v)", dst, len(dst) > 0 && &dst[0] == &backing[0])
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("[]bool", func(t *testing.T) {
				var (
					backing = make([]bool, 5, 8)
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(boolWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if len(dst) != 3 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []bool{true, false, true}) {
					t.Fatalf("got %#v (reused=%v)", dst, len(dst) > 0 && &dst[0] == &backing[0])
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("[]string tail clear", func(t *testing.T) {
				var (
					backing = []string{"s0", "s1", "s2", "s3", "s4"}
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(stringWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode shrink = %v", err)
				}

				if len(dst) != 2 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []string{"a", "b"}) {
					t.Fatalf("Decode shrink = %#v", dst)
				}

				for index := 2; index < len(backing); index++ {
					if backing[index] != "" {
						t.Fatalf("backing[%d] = %q, want empty", index, backing[index])
					}
				}

				if err = NewDecoder(rc.make(emptyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode empty = %v", err)
				}

				if dst == nil || len(dst) != 0 || cap(dst) != cap(backing) {
					t.Fatalf("Decode empty = %#v (nil=%v len=%d cap=%d)", dst, dst == nil, len(dst), cap(dst))
				}

				for index := 0; index < len(backing); index++ {
					if backing[index] != "" {
						t.Fatalf("after empty, backing[%d] = %q, want empty", index, backing[index])
					}
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("[]any tail clear", func(t *testing.T) {
				var (
					backing = []any{"p0", "p1", "p2", "p3", "p4"}
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(anyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode shrink = %v", err)
				}

				if len(dst) != 2 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []any{uint64(1), "two"}) {
					t.Fatalf("Decode shrink = %#v", dst)
				}

				for index := 2; index < len(backing); index++ {
					if backing[index] != nil {
						t.Fatalf("backing[%d] = %#v, want nil", index, backing[index])
					}
				}

				if err = NewDecoder(rc.make(emptyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode empty = %v", err)
				}

				if dst == nil || len(dst) != 0 || cap(dst) != cap(backing) {
					t.Fatalf("Decode empty = %#v (nil=%v len=%d cap=%d)", dst, dst == nil, len(dst), cap(dst))
				}

				for index := 0; index < len(backing); index++ {
					if backing[index] != nil {
						t.Fatalf("after empty, backing[%d] = %#v, want nil", index, backing[index])
					}
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})
		})
	}
}

func TestDecoderConcreteSliceReuseAllocs(t *testing.T) {
	var (
		wire = encodeReuseTestValue(t, []int64{-5, -1, 0, 7, 42, 1024})
		dst  = make([]int64, 0, 16)
	)

	t.Run("bytes.Reader", func(t *testing.T) {
		var (
			input bytes.Reader
			dec   Decoder
		)

		input.Reset(wire)
		dec.reflected.reader.resetWithState(&dec.readerState, &input)
		var allocs = testing.AllocsPerRun(100, func() {
			input.Reset(wire)
			dec.reflected.reader.resetWithState(&dec.readerState, &input)
			if err := dec.Decode(&dst); err != nil {
				t.Fatal(err)
			}
		})

		if allocs != 0 {
			t.Fatalf("allocs = %v, want 0", allocs)
		}
	})

	t.Run("bytes.Buffer", func(t *testing.T) {
		var (
			input bytes.Buffer
			dec   Decoder
		)

		input.Write(wire)
		dec.reflected.reader.resetWithState(&dec.readerState, &input)
		var allocs = testing.AllocsPerRun(100, func() {
			input.Reset()
			input.Write(wire)
			dec.reflected.reader.resetWithState(&dec.readerState, &input)
			if err := dec.Decode(&dst); err != nil {
				t.Fatal(err)
			}
		})

		if allocs != 0 {
			t.Fatalf("allocs = %v, want 0", allocs)
		}
	})
}

func TestDecoderConcreteSliceMidErrors(t *testing.T) {
	var tests = []struct {
		name    string
		wire    []byte
		wantErr error
		decode  func(d *Decoder) error
	}{
		{
			name:    "[]int64 type mismatch",
			wire:    []byte{0x93, 0x01, 0xa1, 'x', 0x03},
			wantErr: ErrTypeMismatch,
			decode: func(d *Decoder) error {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]int64 overflow",
			wire:    []byte{0x92, 0x01, 0xcf, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
			wantErr: ErrOverflow,
			decode: func(d *Decoder) error {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]int64 invalid 0xc1",
			wire:    []byte{0x92, 0x01, 0xc1},
			wantErr: ErrInvalidFormat,
			decode: func(d *Decoder) error {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]any invalid 0xc1",
			wire:    []byte{0x92, 0x01, 0xc1},
			wantErr: ErrInvalidFormat,
			decode: func(d *Decoder) error {
				var dst []any
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]int64 unsupported 0xd4",
			wire:    []byte{0x92, 0x01, 0xd4, 0x01, 0x02},
			wantErr: ErrUnsupportedType,
			decode: func(d *Decoder) error {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]any unsupported 0xd4",
			wire:    []byte{0x92, 0x01, 0xd4, 0x01, 0x02},
			wantErr: ErrUnsupportedType,
			decode: func(d *Decoder) error {
				var dst []any
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]int64 truncated",
			wire:    []byte{0x92, 0x01},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) error {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]string truncated payload",
			wire:    []byte{0x92, 0xa1, 'a', 0xa5, 'x', 'y'},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) error {
				var dst []string
				return d.Decode(&dst)
			},
		},
	}

	var readers = decoderReuseReaders()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, rc := range readers {
				t.Run(rc.name, func(t *testing.T) {
					var err = tt.decode(NewDecoder(rc.make(tt.wire)))
					if !errors.Is(err, tt.wantErr) {
						t.Fatalf("Decode = %v, want %v", err, tt.wantErr)
					}
				})
			}
		})
	}
}

func TestDecoderConcreteMapReuseAndNil(t *testing.T) {
	var (
		int64Wire  = encodeReuseTestValue(t, map[string]int64{"a": 1, "b": -2})
		stringWire = encodeReuseTestValue(t, map[string]string{"x": "one", "y": "two"})
		anyWire    = encodeReuseTestValue(t, map[string]any{"n": int64(5), "s": "ok"})
		anyAnyWire = encodeReuseTestValue(t, map[any]any{"k": uint64(9), uint64(1): "v"})
		emptyWire  = []byte{0x80}
		nilWire    = []byte{0xc0}
		readers    = decoderReuseReaders()
	)

	for _, rc := range readers {
		t.Run(rc.name, func(t *testing.T) {
			t.Run("map[string]int64", func(t *testing.T) {
				var (
					dst = map[string]int64{"stale": 99}
					err error
				)

				if err = NewDecoder(rc.make(int64Wire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if !reflect.DeepEqual(dst, map[string]int64{"a": 1, "b": -2}) {
					t.Fatalf("Decode = %#v", dst)
				}

				if err = NewDecoder(rc.make(emptyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode empty = %v", err)
				}

				if dst == nil || len(dst) != 0 {
					t.Fatalf("Decode empty = %#v", dst)
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("map[string]string", func(t *testing.T) {
				var (
					dst = map[string]string{"stale": "old"}
					err error
				)

				if err = NewDecoder(rc.make(stringWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if !reflect.DeepEqual(dst, map[string]string{"x": "one", "y": "two"}) {
					t.Fatalf("Decode = %#v", dst)
				}

				if err = NewDecoder(rc.make(emptyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode empty = %v", err)
				}

				if dst == nil || len(dst) != 0 {
					t.Fatalf("Decode empty = %#v", dst)
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("map[string]any", func(t *testing.T) {
				var (
					dst = map[string]any{"stale": true}
					err error
				)

				if err = NewDecoder(rc.make(anyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if !reflect.DeepEqual(dst, map[string]any{"n": uint64(5), "s": "ok"}) {
					t.Fatalf("Decode = %#v", dst)
				}

				if err = NewDecoder(rc.make(emptyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode empty = %v", err)
				}

				if dst == nil || len(dst) != 0 {
					t.Fatalf("Decode empty = %#v", dst)
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("map[any]any", func(t *testing.T) {
				var (
					dst = map[any]any{"stale": "old"}
					err error
				)

				if err = NewDecoder(rc.make(anyAnyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if !reflect.DeepEqual(dst, map[any]any{"k": uint64(9), uint64(1): "v"}) {
					t.Fatalf("Decode = %#v", dst)
				}

				if err = NewDecoder(rc.make(emptyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode empty = %v", err)
				}

				if dst == nil || len(dst) != 0 {
					t.Fatalf("Decode empty = %#v", dst)
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})
		})
	}
}

func TestDecoderConcreteMapMidErrors(t *testing.T) {
	var tests = []struct {
		name    string
		wire    []byte
		limits  ReaderLimits
		wantErr error
		decode  func(d *Decoder) error
	}{
		{
			name:    "map[string]int64 type mismatch",
			wire:    []byte{0x82, 0xa1, 'a', 0x01, 0xa1, 'b', 0xa1, 'x'},
			wantErr: ErrTypeMismatch,
			decode: func(d *Decoder) error {
				var dst map[string]int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[string]string type mismatch",
			wire:    []byte{0x82, 0xa1, 'a', 0xa1, '1', 0xa1, 'b', 0x02},
			wantErr: ErrTypeMismatch,
			decode: func(d *Decoder) error {
				var dst map[string]string
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[string]int64 limit exceeded",
			wire:    []byte{0x82, 0xa1, 'a', 0x01, 0xa6, 'a', 'b', 'c', 'd', 'e', 'f', 0x02},
			limits:  ReaderLimits{MaxPayloadBytes: 4},
			wantErr: ErrLimitExceeded,
			decode: func(d *Decoder) error {
				var dst map[string]int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[string]string limit exceeded",
			wire:    []byte{0x82, 0xa1, 'a', 0xa1, '1', 0xa1, 'b', 0xa6, 'v', 'v', 'v', 'v', 'v', 'v'},
			limits:  ReaderLimits{MaxPayloadBytes: 4},
			wantErr: ErrLimitExceeded,
			decode: func(d *Decoder) error {
				var dst map[string]string
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[string]int64 truncated",
			wire:    []byte{0x82, 0xa1, 'a', 0x01, 0xa1, 'b'},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) error {
				var dst map[string]int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[string]string truncated",
			wire:    []byte{0x82, 0xa1, 'a', 0xa1, '1'},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) error {
				var dst map[string]string
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[string]any truncated",
			wire:    []byte{0x82, 0xa1, 'a', 0x01, 0xa1, 'b'},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) error {
				var dst map[string]any
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[any]any truncated",
			wire:    []byte{0x82, 0xa1, 'a', 0x01, 0xa1, 'b'},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) error {
				var dst map[any]any
				return d.Decode(&dst)
			},
		},
	}

	var readers = decoderReuseReaders()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, rc := range readers {
				t.Run(rc.name, func(t *testing.T) {
					var (
						dec = NewDecoder(rc.make(tt.wire))
						err error
					)

					if tt.limits.MaxPayloadBytes != 0 {
						if err = dec.reflected.reader.SetLimits(tt.limits); err != nil {
							t.Fatal(err)
						}
					}

					if err = tt.decode(dec); !errors.Is(err, tt.wantErr) {
						t.Fatalf("Decode = %v, want %v", err, tt.wantErr)
					}
				})
			}
		})
	}
}

func TestDecoderTruncatedLargeHeaders(t *testing.T) {
	var tests = []struct {
		name    string
		wire    []byte
		wantErr error
		decode  func(d *Decoder) error
	}{
		{
			name:    "array32 100000 truncated",
			wire:    []byte{0xdd, 0x00, 0x01, 0x86, 0xa0, 0x01, 0x02, 0x03, 0x04},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) error {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "array32 max uint32",
			wire:    []byte{0xdd, 0xff, 0xff, 0xff, 0xff},
			wantErr: ErrLimitExceeded,
			decode: func(d *Decoder) error {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "map32 100000 truncated",
			wire:    []byte{0xdf, 0x00, 0x01, 0x86, 0xa0, 0xa1, 'a', 0x01, 0xa1},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) error {
				var dst map[string]int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "map32 max uint32",
			wire:    []byte{0xdf, 0xff, 0xff, 0xff, 0xff},
			wantErr: ErrLimitExceeded,
			decode: func(d *Decoder) error {
				var dst map[string]int64
				return d.Decode(&dst)
			},
		},
	}

	var readers = decoderReuseReaders()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, rc := range readers {
				t.Run(rc.name, func(t *testing.T) {
					var err = tt.decode(NewDecoder(rc.make(tt.wire)))
					if !errors.Is(err, tt.wantErr) {
						t.Fatalf("Decode = %v, want %v", err, tt.wantErr)
					}
				})
			}
		})
	}
}

func TestDecoderEncodeeDecodeeZeroAlloc(t *testing.T) {
	var (
		want = decoderReuseHook{
			ID:     -42,
			Count:  9001,
			Score:  math.Pi,
			Active: true,
		}
		output bytes.Buffer
		enc    Encoder
		dec    Decoder
		input  bytes.Reader
		got    decoderReuseHook
	)

	enc.reflected.writer.resetWithState(&enc.writerState, &output)
	var encodeAllocs = testing.AllocsPerRun(100, func() {
		output.Reset()
		enc.reflected.writer.resetWithState(&enc.writerState, &output)
		if err := enc.Encode(&want); err != nil {
			t.Fatal(err)
		}
	})

	if encodeAllocs != 0 {
		t.Fatalf("Encode allocs = %v, want 0", encodeAllocs)
	}

	var wire = output.Bytes()
	input.Reset(wire)
	dec.reflected.reader.resetWithState(&dec.readerState, &input)
	var decodeAllocs = testing.AllocsPerRun(100, func() {
		input.Reset(wire)
		dec.reflected.reader.resetWithState(&dec.readerState, &input)
		if err := dec.Decode(&got); err != nil {
			t.Fatal(err)
		}
	})

	if decodeAllocs != 0 {
		t.Fatalf("Decode allocs = %v, want 0", decodeAllocs)
	}

	if got != want {
		t.Fatalf("roundtrip = %+v, want %+v", got, want)
	}
}
