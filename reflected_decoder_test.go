package messagepack

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
)

func TestReflectedDecoderMapBudgetPreservesFirstKey(t *testing.T) {
	var wire = []byte{0x81, 0xa1, 'k', 0xc3}

	t.Run("buffer", func(t *testing.T) {
		var (
			src = bytes.NewBuffer(wire)
			d   = reflectedDecoder{reader: *NewReader(src)}
			got = make(map[string]any)
		)

		if err := d.decodeMapStringAnyBufferSingle(got, 0, src, wire, 1, 32); !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("map = %v, want visit limit", err)
		}

		if len(got) != 0 || !bytes.Equal(src.Bytes(), wire[1:]) {
			t.Fatalf("map = %v, unread = %x", got, src.Bytes())
		}
	})
	t.Run("reader", func(t *testing.T) {
		var (
			src = bytes.NewReader(wire)
			d   = reflectedDecoder{reader: *NewReader(src)}
			buf [256]byte
			got = make(map[string]any)
		)

		if n, err := src.Read(buf[:]); err != nil || n != len(wire) {
			t.Fatalf("prefetch = %d, %v", n, err)
		}

		if err := d.decodeMapStringAnyReaderSingle(got, 0, src, &buf, 1, len(wire), 32); !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("map = %v, want visit limit", err)
		}

		if len(got) != 0 || src.Len() != len(wire)-1 {
			t.Fatalf("map = %v, %d bytes unread", got, src.Len())
		}
	})
}

func TestReflectedDecoderSingleEntryRefill(t *testing.T) {
	t.Run("map", func(t *testing.T) {
		var (
			src = bytes.NewReader([]byte{0xa1, 'k', 0xc3, 0xc0})
			d   = reflectedDecoder{reader: *NewReader(src), remainingVisits: 3}
			buf [256]byte
			got = make(map[string]any)
		)

		if err := d.decodeMapStringAnyReaderSingle(got, 0, src, &buf, 0, 0, 32); err != nil {
			t.Fatal(err)
		}

		if len(got) != 1 || got["k"] != true || src.Len() != 1 || d.remainingVisits != 0 {
			t.Fatalf("got %v, %d bytes and %d visits left", got, src.Len(), d.remainingVisits)
		}
	})
	t.Run("slice", func(t *testing.T) {
		var (
			src = bytes.NewReader([]byte{0xa1, 'x', 0xc0})
			d   = reflectedDecoder{reader: *NewReader(src), remainingVisits: 2}
			buf [256]byte
			got = make([]any, 1)
		)

		if err := d.decodeAnySliceElementsReader(got, 0, src, &buf, 0, 0); err != nil {
			t.Fatal(err)
		}

		if got[0] != "x" || src.Len() != 1 || d.remainingVisits != 0 {
			t.Fatalf("got %v, %d bytes and %d visits left", got, src.Len(), d.remainingVisits)
		}
	})
}

func TestReflectedDecoderStringSliceRefill(t *testing.T) {
	for _, prefetch := range []int{0, 1} {
		var (
			src      = bytes.NewReader([]byte{0x91, 0xa1, 'x', 0xc3})
			d        = reflectedDecoder{reader: *NewReader(src), remainingVisits: 1}
			buf      [256]byte
			got      []string
			pos, end int
			err      error
		)

		if prefetch > 0 {
			if _, err = src.Read(buf[:prefetch]); err != nil {
				t.Fatal(err)
			}
		}

		if pos, end, err = d.decodeStringSliceReaderCursor(&got, 0, src, &buf, 0, prefetch, 32); err != nil {
			t.Fatal(err)
		}

		if len(got) != 1 || got[0] != "x" || end-pos != 1 || buf[pos] != 0xc3 {
			t.Fatalf("prefetched %d, got %q at %d/%d", prefetch, got, pos, end)
		}
	}
}

func TestReflectedDecoderStringSliceWithoutCachedTag(t *testing.T) {
	var (
		wire = []byte{0x91, 0xa1, 'x', 0xc3}
		src  = bytes.NewBuffer(wire)
		d    = reflectedDecoder{reader: *NewReader(src), remainingVisits: 1}
		got  []string
		rest []byte
		pos  int
		err  error
	)

	if rest, pos, err = d.decodeStringSliceBufferCursor(&got, 0, src, nil, 0, 32); err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got[0] != "x" || !bytes.Equal(rest[pos:], wire[3:]) {
		t.Fatalf("got %q, remaining %x", got, rest[pos:])
	}

	d = newFixtureDecoder(wire)
	if _, hasTag, readErr := d.decodeStringSliceGenericField(&got, 0, false, 0, false); readErr != nil || hasTag || len(got) != 1 || got[0] != "x" {
		t.Fatalf("uncached array = %q, pending tag = %t, error = %v", got, hasTag, readErr)
	}

	if next, readErr := d.reader.DecodeBool(); readErr != nil || !next {
		t.Fatalf("trailing bool = %t, %v", next, readErr)
	}
}

func TestReflectedDecoderStructHeaderRefill(t *testing.T) {
	type record struct{ X bool }
	var (
		plan = loadReflectionPlan(reflect.TypeFor[record]())
		wire = []byte{0x81, 0xa1, 'X', 0xc3, 0xc2}
	)

	t.Run("buffer", func(t *testing.T) {
		var (
			src = bytes.NewBuffer(wire)
			d   = reflectedDecoder{reader: *NewReader(src), remainingVisits: 2}
			got record
			raw []byte
			pos int
			err error
		)

		if raw, pos, err = d.decodeStructBufferCursor(reflect.ValueOf(&got).Elem(), plan.fields, plan.fieldsByName, 0, src, nil, 0); err != nil {
			t.Fatal(err)
		}

		if !got.X || !bytes.Equal(raw[pos:], wire[4:]) {
			t.Fatalf("got %+v, remaining %x", got, raw[pos:])
		}
	})
	t.Run("reader", func(t *testing.T) {
		var (
			src      = bytes.NewReader(wire)
			d        = reflectedDecoder{reader: *NewReader(src), remainingVisits: 2}
			got      record
			buf      [256]byte
			pos, end int
			err      error
		)

		if pos, end, err = d.decodeStructReaderCursor(reflect.ValueOf(&got).Elem(), plan.fields, plan.fieldsByName, 0, src, &buf, 0, 0); err != nil {
			t.Fatal(err)
		}

		if !got.X || !bytes.Equal(buf[pos:end], wire[4:]) {
			t.Fatalf("got %+v, remaining %x", got, buf[pos:end])
		}
	})
}

func TestReflectedDecoderUnaddressableSliceRejectsWrongTag(t *testing.T) {
	var (
		d      = newFixtureDecoder([]byte{0xc1})
		target = reflect.ValueOf([]int{42})
	)

	if err := d.decode(target, 0); !errors.Is(err, ErrInvalidFormat) || target.Index(0).Int() != 42 {
		t.Fatalf("target = %v, error = %v", target, err)
	}
}

func TestReflectedDecoderLazyChildPlan(t *testing.T) {
	type child struct{ V bool }
	type record struct{ C child }
	var (
		wire   = []byte{0x81, 0xa1, 'C', 0x81, 0xa1, 'V', 0xc3, 0xc2}
		src    = &decoderTestReader{data: wire, maxRead: 1}
		d      = reflectedDecoder{reader: *NewReader(src), remainingVisits: 4}
		plan   = newReflectionPlan(reflect.TypeFor[child]())
		fields = []reflectionField{{name: "C", plan: plan}}
		got    record
	)

	if _, _, err := d.decodeStructGeneric(reflect.ValueOf(&got).Elem(), fields, map[string]int{"C": 0}, 0, false, 0, false); err != nil {
		t.Fatal(err)
	}

	if !got.C.V || !plan.initialized.Load() || src.position != len(wire)-1 {
		t.Fatalf("decoded %+v, initialized = %t, consumed %d", got, plan.initialized.Load(), src.position)
	}
}
