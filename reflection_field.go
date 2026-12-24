package messagepack

import "encoding/binary"

// reflectionField binds a struct field to cached wire metadata and its type plan.
type reflectionField struct {
	index      int
	name       string
	prefix     []byte
	prefix8    uint64
	keyPrefix8 uint64
	keyMask    uint64
	plan       *reflectionPlan
	keyLen     uint8
	encodeKind uint8
	decodeKind uint8
}

// The first prefix includes the map header. Key matching must exclude it.
func (f *reflectionField) setPrefix(encoded []byte, keyStart int) {
	f.prefix = append([]byte(nil), encoded...)
	if len(encoded) <= 8 {
		var raw [8]byte
		copy(raw[:], encoded)
		f.prefix8 = binary.LittleEndian.Uint64(raw[:])
	}

	var keyEncoded = encoded[keyStart:]
	if len(keyEncoded) == 0 || len(keyEncoded) > 8 {
		return
	}

	var raw [8]byte
	copy(raw[:], keyEncoded)
	f.keyPrefix8 = binary.LittleEndian.Uint64(raw[:])
	f.keyMask = ^uint64(0) >> ((8 - len(keyEncoded)) * 8)
	f.keyLen = uint8(len(keyEncoded))
}

func (f *reflectionField) growHint() (size int) {
	size = min(len(f.prefix), maxStructGrowHint)
	switch f.encodeKind {
	case planKindBool:
		size += 1
	case planKindFloat32:
		size += 5
	case planKindInt, planKindUint, planKindFloat64:
		size += 9
	case planKindString, planKindBytes:
		size += 24
	case planKindSliceString, planKindSliceInt, planKindSliceInt64,
		planKindSliceUint64, planKindSliceFloat64, planKindSliceBool:
		size += 32
	case planKindStruct:
		size += f.plan.structGrowHint
	default:
		size += 8
	}

	return size
}
