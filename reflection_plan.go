package messagepack

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"sync"
	"sync/atomic"
)

// newReflectionPlan allocates a plan whose initialization is guarded by the cache.
func newReflectionPlan(typ reflect.Type) (out *reflectionPlan) {
	var p reflectionPlan
	p.typ = typ
	return &p
}

// reflectionPlan stores immutable dispatch, hook eligibility, and struct metadata.
type reflectionPlan struct {
	typ               reflect.Type
	once              sync.Once
	initialized       atomic.Bool
	kind              reflect.Kind
	encodeKind        uint8
	decodeKind        uint8
	nullable          bool
	encodeHook        bool
	encodeAddressHook bool
	decodeHook        bool
	decodeAddressHook bool
	encode            func(*reflectedEncoder, *reflectionPlan, reflect.Value, int) error
	decode            func(*reflectedDecoder, *reflectionPlan, reflect.Value, byte, int) error
	fields            []reflectionField
	fieldsByName      map[string]int
	prefix            []byte
	structGrowHint    int
	fastPrefixes      bool
	encodeErr         error
	element           *reflectionPlan
	key               *reflectionPlan
}

func (p *reflectionPlan) initialize() {
	p.kind = p.typ.Kind()
	p.nullable = p.kind == reflect.Pointer || p.kind == reflect.Interface || p.kind == reflect.Slice || p.kind == reflect.Map
	p.encodeHook = p.typ.Implements(reflect.TypeFor[Encodee]())
	p.encodeAddressHook = reflect.PointerTo(p.typ).Implements(reflect.TypeFor[Encodee]())
	p.decodeHook = p.typ.Implements(reflect.TypeFor[Decodee]())
	p.decodeAddressHook = reflect.PointerTo(p.typ).Implements(reflect.TypeFor[Decodee]())

	var (
		hasEncodeHook = p.encodeHook || p.encodeAddressHook
		hasDecodeHook = p.decodeHook || p.decodeAddressHook
	)

	switch p.kind {
	case reflect.Pointer:
		p.initializePointer(hasEncodeHook, hasDecodeHook)
	case reflect.Interface:
		p.encode = (*reflectedEncoder).encodeIndirect
		p.decode = (*reflectedDecoder).decodeInterface
	case reflect.Bool:
		p.encode = (*reflectedEncoder).encodeBool
		p.decode = (*reflectedDecoder).decodeBool
		p.setFastKinds(planKindBool, planKindBool, hasEncodeHook, hasDecodeHook)
	case reflect.Int64:
		p.encode = (*reflectedEncoder).encodeInt
		p.decode = (*reflectedDecoder).decodeInt
		p.setFastKinds(planKindInt, planKindInt64, hasEncodeHook, hasDecodeHook)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		p.encode = (*reflectedEncoder).encodeInt
		p.decode = (*reflectedDecoder).decodeInt
		p.setFastKinds(planKindInt, planKindInt, hasEncodeHook, hasDecodeHook)
	case reflect.Uint64:
		p.encode = (*reflectedEncoder).encodeUint
		p.decode = (*reflectedDecoder).decodeUint
		p.setFastKinds(planKindUint, planKindUint64, hasEncodeHook, hasDecodeHook)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uintptr:
		p.encode = (*reflectedEncoder).encodeUint
		p.decode = (*reflectedDecoder).decodeUint
		p.setFastKinds(planKindUint, planKindUint, hasEncodeHook, hasDecodeHook)
	case reflect.Float32:
		p.encode = (*reflectedEncoder).encodeFloat32
		p.decode = (*reflectedDecoder).decodeFloat
		p.setFastKinds(planKindFloat32, planKindFloat32, hasEncodeHook, hasDecodeHook)
	case reflect.Float64:
		p.encode = (*reflectedEncoder).encodeFloat64
		p.decode = (*reflectedDecoder).decodeFloat
		p.setFastKinds(planKindFloat64, planKindFloat64, hasEncodeHook, hasDecodeHook)
	case reflect.String:
		p.encode = (*reflectedEncoder).encodeString
		p.decode = (*reflectedDecoder).decodeString
		p.setFastKinds(planKindString, planKindString, hasEncodeHook, hasDecodeHook)
	case reflect.Array, reflect.Slice:
		p.initializeArray(hasEncodeHook, hasDecodeHook)
	case reflect.Map:
		p.initializeMap(hasEncodeHook, hasDecodeHook)
	case reflect.Struct:
		p.initializeStruct(hasEncodeHook, hasDecodeHook)
	default:
		p.encode = (*reflectedEncoder).encodeUnsupported
		p.decode = (*reflectedDecoder).decodeUnsupported
	}
	p.initialized.Store(true)
}

func (p *reflectionPlan) setFastKinds(encodeKind, decodeKind uint8, hasEncodeHook, hasDecodeHook bool) {
	if !hasEncodeHook {
		p.encodeKind = encodeKind
	}

	if !hasDecodeHook {
		p.decodeKind = decodeKind
	}
}

func (p *reflectionPlan) initializePointer(hasEncodeHook, hasDecodeHook bool) {
	p.element = lookupReflectionPlan(p.typ.Elem())
	p.encode = (*reflectedEncoder).encodePointer
	p.decode = (*reflectedDecoder).decodePointer
	p.setFastKinds(planKindPointer, planKindPointer, hasEncodeHook, hasDecodeHook)
}

func (p *reflectionPlan) initializeArray(hasEncodeHook, hasDecodeHook bool) {
	if p.kind == reflect.Slice && p.typ.Elem().Kind() == reflect.Uint8 {
		p.encode = (*reflectedEncoder).encodeBytes
		p.decode = (*reflectedDecoder).decodeBytes
		p.setFastKinds(planKindBytes, planKindBytes, hasEncodeHook, hasDecodeHook)
		return
	}

	p.element = lookupReflectionPlan(p.typ.Elem())
	p.encode = (*reflectedEncoder).encodeArray
	p.decode = (*reflectedDecoder).decodeArray
	if p.kind == reflect.Array {
		p.setFastKinds(planKindGeneric, planKindArray, hasEncodeHook, hasDecodeHook)
		return
	}

	var concreteKind = concreteSlicePlanKind(p.typ)
	if concreteKind != planKindGeneric {
		p.setFastKinds(concreteKind, concreteKind, hasEncodeHook, hasDecodeHook)
	}
}

func (p *reflectionPlan) initializeMap(hasEncodeHook, hasDecodeHook bool) {
	p.key = lookupReflectionPlan(p.typ.Key())
	p.element = lookupReflectionPlan(p.typ.Elem())
	p.encode = (*reflectedEncoder).encodeMap
	p.decode = (*reflectedDecoder).decodeMap

	var concreteKind = concreteMapPlanKind(p.typ)
	if concreteKind != planKindGeneric {
		p.setFastKinds(concreteKind, concreteKind, hasEncodeHook, hasDecodeHook)
	}
}

func (p *reflectionPlan) initializeStruct(hasEncodeHook, hasDecodeHook bool) {
	p.fieldsByName = make(map[string]int)
	for index := 0; index < p.typ.NumField(); index++ {
		var field = p.typ.Field(index)
		if field.PkgPath != "" {
			continue
		}

		var (
			childPlan  *reflectionPlan
			encodeKind uint8
			decodeKind uint8
		)

		if isLeafScalarKind(field.Type.Kind()) {
			childPlan = loadReflectionPlan(field.Type)
			encodeKind = childPlan.encodeKind
			decodeKind = childPlan.decodeKind
		} else if isEagerEncodeFieldType(field.Type) {
			childPlan = loadReflectionPlan(field.Type)
			encodeKind = childPlan.encodeKind
		} else {
			childPlan = lookupReflectionPlan(field.Type)
		}

		p.fields = append(p.fields, reflectionField{
			index:      index,
			name:       field.Name,
			plan:       childPlan,
			encodeKind: encodeKind,
			decodeKind: decodeKind,
		})
		p.fieldsByName[field.Name] = len(p.fields) - 1
	}
	// Resolve child plans during traversal so recursive types cannot deadlock initialization.
	p.encode = (*reflectedEncoder).encodeStructPlan
	p.decode = (*reflectedDecoder).decodeStructPlan
	p.setFastKinds(planKindStruct, planKindStruct, hasEncodeHook, hasDecodeHook)
	p.initializePrefixes()
}

func (p *reflectionPlan) initializePrefixes() {
	var (
		prefix bytes.Buffer
		writer = NewWriter(&prefix)
	)

	if p.encodeErr = writer.EncodeMapHeader(uint32(len(p.fields))); p.encodeErr != nil {
		return
	}

	if len(p.fields) == 0 {
		p.prefix = append([]byte(nil), prefix.Bytes()...)
		p.fastPrefixes = true
		return
	}

	var (
		hint         int
		fastPrefixes = true
	)

	for index := range p.fields {
		var (
			encoded   []byte
			fastField bool
			keyStart  = prefix.Len()
		)

		if encoded, fastField, p.encodeErr = initializeFieldPrefix(&prefix, writer, &p.fields[index], keyStart); p.encodeErr != nil {
			return
		}

		if !fastField {
			fastPrefixes = false
		}

		if hint < maxStructGrowHint {
			var add = fieldGrowHint(&p.fields[index], len(encoded))
			if add >= maxStructGrowHint-hint {
				hint = maxStructGrowHint
			} else {
				hint += add
			}
		}
	}
	p.structGrowHint = hint
	p.fastPrefixes = fastPrefixes
}

func initializeFieldPrefix(prefix *bytes.Buffer, writer *Writer, field *reflectionField, keyStart int) (encoded []byte, fastPrefix bool, err error) {
	if err = writer.EncodeString(field.name); err != nil {
		return nil, false, err
	}

	encoded = append([]byte(nil), prefix.Bytes()...)
	field.prefix = encoded
	if len(encoded) <= 8 {
		var raw [8]byte
		copy(raw[:], encoded)
		field.prefix8 = binary.LittleEndian.Uint64(raw[:])
	}

	var keyEncoded = encoded[keyStart:]
	if len(keyEncoded) <= 8 {
		var raw [8]byte
		copy(raw[:], keyEncoded)
		field.keyPrefix8 = binary.LittleEndian.Uint64(raw[:])
		if len(keyEncoded) > 0 {
			field.keyMask = ^uint64(0) >> ((8 - len(keyEncoded)) * 8)
			field.keyLen = uint8(len(keyEncoded))
		}
	}

	fastPrefix = len(encoded) <= stageMaxSize-16
	prefix.Reset()
	return encoded, fastPrefix, nil
}

func fieldGrowHint(field *reflectionField, prefixLen int) (add int) {
	add = prefixLen
	switch field.encodeKind {
	case planKindBool:
		add += 1
	case planKindFloat32:
		add += 5
	case planKindInt, planKindUint, planKindFloat64:
		add += 9
	case planKindString, planKindBytes:
		add += 24
	case planKindSliceString, planKindSliceInt, planKindSliceInt64,
		planKindSliceUint64, planKindSliceFloat64, planKindSliceBool:
		add += 32
	case planKindStruct:
		add += field.plan.structGrowHint
	default:
		add += 8
	}
	return add
}
