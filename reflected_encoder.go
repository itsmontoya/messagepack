package messagepack

import (
	"math"
	"reflect"
)

// reflectedEncoder traverses one value while sharing the Encoder's Writer state.
type reflectedEncoder struct {
	writer         Writer
	lastType       reflect.Type
	lastPlan       *reflectionPlan
	nonAddressable bool
}

func (e *reflectedEncoder) lookupPlan(typ reflect.Type) (plan *reflectionPlan) {
	if e.lastType == typ {
		return e.lastPlan
	}

	plan = lookupReflectionPlan(typ)
	e.lastType = typ
	e.lastPlan = plan
	return plan
}

func (e *reflectedEncoder) encodeConcrete(value any) (handled bool, err error) {
	switch v := value.(type) {
	case nil:
		return true, e.writer.EncodeNil()
	case bool:
		return true, e.writer.EncodeBool(v)
	case int:
		return true, e.writer.EncodeInt64(int64(v))
	case int8:
		return true, e.writer.EncodeInt64(int64(v))
	case int16:
		return true, e.writer.EncodeInt64(int64(v))
	case int32:
		return true, e.writer.EncodeInt64(int64(v))
	case int64:
		return true, e.writer.EncodeInt64(v)
	case uint:
		return true, e.writer.EncodeUint64(uint64(v))
	case uint8:
		return true, e.writer.EncodeUint64(uint64(v))
	case uint16:
		return true, e.writer.EncodeUint64(uint64(v))
	case uint32:
		return true, e.writer.EncodeUint64(uint64(v))
	case uint64:
		return true, e.writer.EncodeUint64(v)
	case uintptr:
		return true, e.writer.EncodeUint64(uint64(v))
	case float32:
		return true, e.writer.EncodeFloat32(v)
	case float64:
		return true, e.writer.EncodeFloat64(v)
	case string:
		return true, e.writer.EncodeString(v)
	case []byte:
		return true, e.writer.EncodeBytes(v)
	case []string:
		return true, e.encodeStringSlice(v, 0)
	case *[]string:
		if v == nil {
			return true, e.writer.EncodeNil()
		}

		return true, e.encodeStringSlice(*v, 1)
	case []int:
		return true, e.encodeIntSlice(v, 0)
	case *[]int:
		if v == nil {
			return true, e.writer.EncodeNil()
		}

		return true, e.encodeIntSlice(*v, 1)
	case []int64:
		return true, e.encodeInt64Slice(v, 0)
	case *[]int64:
		if v == nil {
			return true, e.writer.EncodeNil()
		}

		return true, e.encodeInt64Slice(*v, 1)
	case []uint64:
		return true, e.encodeUint64Slice(v, 0)
	case *[]uint64:
		if v == nil {
			return true, e.writer.EncodeNil()
		}

		return true, e.encodeUint64Slice(*v, 1)
	case []float64:
		return true, e.encodeFloat64Slice(v, 0)
	case *[]float64:
		if v == nil {
			return true, e.writer.EncodeNil()
		}

		return true, e.encodeFloat64Slice(*v, 1)
	case []bool:
		return true, e.encodeBoolSlice(v, 0)
	case *[]bool:
		if v == nil {
			return true, e.writer.EncodeNil()
		}

		return true, e.encodeBoolSlice(*v, 1)
	case []any:
		return true, e.encodeAnySlice(v, 0)
	case map[string]string:
		return true, e.encodeMapStringString(v, 0)
	case *map[string]string:
		if v == nil {
			return true, e.writer.EncodeNil()
		}

		return true, e.encodeMapStringString(*v, 1)
	case map[string]int:
		return true, e.encodeMapStringInt(v, 0)
	case *map[string]int:
		if v == nil {
			return true, e.writer.EncodeNil()
		}

		return true, e.encodeMapStringInt(*v, 1)
	case map[string]int64:
		return true, e.encodeMapStringInt64(v, 0)
	case *map[string]int64:
		if v == nil {
			return true, e.writer.EncodeNil()
		}

		return true, e.encodeMapStringInt64(*v, 1)
	case map[string]uint64:
		return true, e.encodeMapStringUint64(v, 0)
	case *map[string]uint64:
		if v == nil {
			return true, e.writer.EncodeNil()
		}

		return true, e.encodeMapStringUint64(*v, 1)
	case map[string]float64:
		return true, e.encodeMapStringFloat64(v, 0)
	case *map[string]float64:
		if v == nil {
			return true, e.writer.EncodeNil()
		}

		return true, e.encodeMapStringFloat64(*v, 1)
	case map[string]bool:
		return true, e.encodeMapStringBool(v, 0)
	case *map[string]bool:
		if v == nil {
			return true, e.writer.EncodeNil()
		}

		return true, e.encodeMapStringBool(*v, 1)
	case map[string]any:
		return true, e.encodeMapStringAny(v, 0)
	case *map[string]any:
		if v == nil {
			return true, e.writer.EncodeNil()
		}

		return true, e.encodeMapStringAny(*v, 1)
	case map[any]any:
		return true, e.encodeMapAnyAny(v, 0)
	default:
		return false, nil
	}
}

func (e *reflectedEncoder) encodeAny(value any, depth int) (err error) {
	if depth == maximumReflectionDepth {
		return e.fail(ErrLimitExceeded)
	}

	if value == nil {
		return e.writer.EncodeNil()
	}

	if depth+1 == maximumReflectionDepth {
		if hook, ok := value.(Encodee); ok {
			return hook.EncodeMessagePack(e.writer)
		}

		return e.fail(ErrLimitExceeded)
	}

	depth++
	switch v := value.(type) {
	case string:
		return e.writer.EncodeString(v)
	case int64:
		return e.writer.EncodeInt64(v)
	case uint64:
		return e.writer.EncodeUint64(v)
	case int:
		return e.writer.EncodeInt64(int64(v))
	case float64:
		return e.writer.EncodeFloat64(v)
	case bool:
		return e.writer.EncodeBool(v)
	case []byte:
		return e.writer.EncodeBytes(v)
	case float32:
		return e.writer.EncodeFloat32(v)
	case int32:
		return e.writer.EncodeInt64(int64(v))
	case int16:
		return e.writer.EncodeInt64(int64(v))
	case int8:
		return e.writer.EncodeInt64(int64(v))
	case uint:
		return e.writer.EncodeUint64(uint64(v))
	case uint32:
		return e.writer.EncodeUint64(uint64(v))
	case uint16:
		return e.writer.EncodeUint64(uint64(v))
	case uint8:
		return e.writer.EncodeUint64(uint64(v))
	case uintptr:
		return e.writer.EncodeUint64(uint64(v))
	case []string:
		return e.encodeStringSlice(v, depth)
	case *[]string:
		if v == nil {
			return e.writer.EncodeNil()
		}

		if depth+1 == maximumReflectionDepth {
			return e.fail(ErrLimitExceeded)
		}

		return e.encodeStringSlice(*v, depth+1)
	case []int:
		return e.encodeIntSlice(v, depth)
	case *[]int:
		if v == nil {
			return e.writer.EncodeNil()
		}

		if depth+1 == maximumReflectionDepth {
			return e.fail(ErrLimitExceeded)
		}

		return e.encodeIntSlice(*v, depth+1)
	case []int64:
		return e.encodeInt64Slice(v, depth)
	case *[]int64:
		if v == nil {
			return e.writer.EncodeNil()
		}

		if depth+1 == maximumReflectionDepth {
			return e.fail(ErrLimitExceeded)
		}

		return e.encodeInt64Slice(*v, depth+1)
	case []uint64:
		return e.encodeUint64Slice(v, depth)
	case *[]uint64:
		if v == nil {
			return e.writer.EncodeNil()
		}

		if depth+1 == maximumReflectionDepth {
			return e.fail(ErrLimitExceeded)
		}

		return e.encodeUint64Slice(*v, depth+1)
	case []float64:
		return e.encodeFloat64Slice(v, depth)
	case *[]float64:
		if v == nil {
			return e.writer.EncodeNil()
		}

		if depth+1 == maximumReflectionDepth {
			return e.fail(ErrLimitExceeded)
		}

		return e.encodeFloat64Slice(*v, depth+1)
	case []bool:
		return e.encodeBoolSlice(v, depth)
	case *[]bool:
		if v == nil {
			return e.writer.EncodeNil()
		}

		if depth+1 == maximumReflectionDepth {
			return e.fail(ErrLimitExceeded)
		}

		return e.encodeBoolSlice(*v, depth+1)
	case []any:
		return e.encodeAnySlice(v, depth)
	case map[string]string:
		return e.encodeMapStringString(v, depth)
	case *map[string]string:
		if v == nil {
			return e.writer.EncodeNil()
		}

		if depth+1 == maximumReflectionDepth {
			return e.fail(ErrLimitExceeded)
		}

		return e.encodeMapStringString(*v, depth+1)
	case map[string]int:
		return e.encodeMapStringInt(v, depth)
	case *map[string]int:
		if v == nil {
			return e.writer.EncodeNil()
		}

		if depth+1 == maximumReflectionDepth {
			return e.fail(ErrLimitExceeded)
		}

		return e.encodeMapStringInt(*v, depth+1)
	case map[string]int64:
		return e.encodeMapStringInt64(v, depth)
	case *map[string]int64:
		if v == nil {
			return e.writer.EncodeNil()
		}

		if depth+1 == maximumReflectionDepth {
			return e.fail(ErrLimitExceeded)
		}

		return e.encodeMapStringInt64(*v, depth+1)
	case map[string]uint64:
		return e.encodeMapStringUint64(v, depth)
	case *map[string]uint64:
		if v == nil {
			return e.writer.EncodeNil()
		}

		if depth+1 == maximumReflectionDepth {
			return e.fail(ErrLimitExceeded)
		}

		return e.encodeMapStringUint64(*v, depth+1)
	case map[string]float64:
		return e.encodeMapStringFloat64(v, depth)
	case *map[string]float64:
		if v == nil {
			return e.writer.EncodeNil()
		}

		if depth+1 == maximumReflectionDepth {
			return e.fail(ErrLimitExceeded)
		}

		return e.encodeMapStringFloat64(*v, depth+1)
	case map[string]bool:
		return e.encodeMapStringBool(v, depth)
	case *map[string]bool:
		if v == nil {
			return e.writer.EncodeNil()
		}

		if depth+1 == maximumReflectionDepth {
			return e.fail(ErrLimitExceeded)
		}

		return e.encodeMapStringBool(*v, depth+1)
	case map[string]any:
		return e.encodeMapStringAny(v, depth)
	case *map[string]any:
		if v == nil {
			return e.writer.EncodeNil()
		}

		if depth+1 == maximumReflectionDepth {
			return e.fail(ErrLimitExceeded)
		}

		return e.encodeMapStringAny(*v, depth+1)
	case map[any]any:
		return e.encodeMapAnyAny(v, depth)
	default:
		if hook, ok := value.(Encodee); ok {
			return hook.EncodeMessagePack(e.writer)
		}

		return e.encode(reflect.ValueOf(value), depth)
	}
}

func (e *reflectedEncoder) encode(value reflect.Value, depth int) (err error) {
	if depth == maximumReflectionDepth {
		return e.fail(ErrLimitExceeded)
	}

	if !value.IsValid() {
		return e.writer.EncodeNil()
	}

	return e.encodePlanned(value, e.lookupPlan(value.Type()), depth)
}

func (e *reflectedEncoder) encodePlanned(value reflect.Value, plan *reflectionPlan, depth int) (err error) {
	if depth == maximumReflectionDepth {
		return e.fail(ErrLimitExceeded)
	}

	if !plan.initialized.Load() {
		plan.once.Do(plan.initialize)
	}

	switch plan.encodeKind {
	case planKindUint:
		return e.writer.EncodeUint64(value.Uint())
	case planKindInt:
		return e.writer.EncodeInt64(value.Int())
	case planKindString:
		return e.writer.EncodeString(value.String())
	case planKindBool:
		return e.writer.EncodeBool(value.Bool())
	case planKindFloat64:
		return e.writer.EncodeFloat64(value.Float())
	case planKindFloat32:
		return e.encodeFloat32(plan, value, depth)
	case planKindBytes:
		return e.writer.EncodeBytes(value.Bytes())
	case planKindStruct:
		return e.encodeStructPlan(plan, value, depth)
	case planKindPointer:
		return e.encodePointer(plan, value, depth)
	case planKindSliceString:
		if value.CanAddr() {
			return e.encodeStringSlice(*value.Addr().Interface().(*[]string), depth)
		}

		return e.encodeArray(plan, value, depth)
	case planKindSliceInt:
		if value.CanAddr() {
			return e.encodeIntSlice(*value.Addr().Interface().(*[]int), depth)
		}

		return e.encodeArray(plan, value, depth)
	case planKindSliceInt64:
		if value.CanAddr() {
			return e.encodeInt64Slice(*value.Addr().Interface().(*[]int64), depth)
		}

		return e.encodeArray(plan, value, depth)
	case planKindSliceUint64:
		if value.CanAddr() {
			return e.encodeUint64Slice(*value.Addr().Interface().(*[]uint64), depth)
		}

		return e.encodeArray(plan, value, depth)
	case planKindSliceFloat64:
		if value.CanAddr() {
			return e.encodeFloat64Slice(*value.Addr().Interface().(*[]float64), depth)
		}

		return e.encodeArray(plan, value, depth)
	case planKindSliceBool:
		if value.CanAddr() {
			return e.encodeBoolSlice(*value.Addr().Interface().(*[]bool), depth)
		}

		return e.encodeArray(plan, value, depth)
	case planKindSliceAny:
		if value.CanAddr() {
			return e.encodeAnySlice(*value.Addr().Interface().(*[]any), depth)
		}

		return e.encodeArray(plan, value, depth)
	case planKindMapStringString:
		return e.encodeMapStringString(value.Interface().(map[string]string), depth)
	case planKindMapStringInt:
		return e.encodeMapStringInt(value.Interface().(map[string]int), depth)
	case planKindMapStringInt64:
		return e.encodeMapStringInt64(value.Interface().(map[string]int64), depth)
	case planKindMapStringUint64:
		return e.encodeMapStringUint64(value.Interface().(map[string]uint64), depth)
	case planKindMapStringFloat64:
		return e.encodeMapStringFloat64(value.Interface().(map[string]float64), depth)
	case planKindMapStringBool:
		return e.encodeMapStringBool(value.Interface().(map[string]bool), depth)
	case planKindMapStringAny:
		return e.encodeMapStringAny(value.Interface().(map[string]any), depth)
	case planKindMapAnyAny:
		return e.encodeMapAnyAny(value.Interface().(map[any]any), depth)
	default:
		if (plan.encodeHook || plan.kind == reflect.Interface) && value.CanInterface() {
			if hook, ok := value.Interface().(Encodee); ok {
				return hook.EncodeMessagePack(e.writer)
			}
		}

		if !e.nonAddressable && plan.encodeAddressHook && value.CanAddr() && value.Addr().CanInterface() {
			if hook, ok := value.Addr().Interface().(Encodee); ok {
				return hook.EncodeMessagePack(e.writer)
			}
		}

		return plan.encode(e, plan, value, depth)
	}
}

func (e *reflectedEncoder) encodeIndirect(_ *reflectionPlan, value reflect.Value, depth int) (err error) {
	if value.IsNil() {
		return e.writer.EncodeNil()
	}

	return e.encode(value.Elem(), depth+1)
}

func (e *reflectedEncoder) encodePointer(plan *reflectionPlan, value reflect.Value, depth int) (err error) {
	if value.IsNil() {
		return e.writer.EncodeNil()
	}

	if e.nonAddressable {
		e.nonAddressable = false
		err = e.encodePlanned(value.Elem(), plan.element, depth+1)
		e.nonAddressable = true
		return err
	}

	return e.encodePlanned(value.Elem(), plan.element, depth+1)
}

func (e *reflectedEncoder) encodeBool(_ *reflectionPlan, value reflect.Value, _ int) (err error) {
	return e.writer.EncodeBool(value.Bool())
}

func (e *reflectedEncoder) encodeInt(_ *reflectionPlan, value reflect.Value, _ int) (err error) {
	return e.writer.EncodeInt64(value.Int())
}

func (e *reflectedEncoder) encodeUint(_ *reflectionPlan, value reflect.Value, _ int) (err error) {
	return e.writer.EncodeUint64(value.Uint())
}

func (e *reflectedEncoder) encodeFloat32(_ *reflectionPlan, value reflect.Value, _ int) (err error) {
	if value.CanAddr() {
		// A typed pointer preserves NaN bits without boxing the field value.
		return e.writer.EncodeFloat32(*value.Addr().Convert(reflect.TypeFor[*float32]()).Interface().(*float32))
	}

	if value.Type() == reflect.TypeFor[float32]() {
		return e.writer.EncodeFloat32(value.Interface().(float32))
	}

	return e.writer.EncodeFloat32(value.Convert(reflect.TypeFor[float32]()).Interface().(float32))
}

func (e *reflectedEncoder) encodeFloat64(_ *reflectionPlan, value reflect.Value, _ int) (err error) {
	return e.writer.EncodeFloat64(value.Float())
}

func (e *reflectedEncoder) encodeString(_ *reflectionPlan, value reflect.Value, _ int) (err error) {
	return e.writer.EncodeString(value.String())
}

func (e *reflectedEncoder) encodeBytes(_ *reflectionPlan, value reflect.Value, _ int) (err error) {
	return e.writer.EncodeBytes(value.Bytes())
}

func (e *reflectedEncoder) encodeUnsupported(_ *reflectionPlan, _ reflect.Value, _ int) (err error) {
	return e.fail(ErrUnsupportedType)
}

func (e *reflectedEncoder) encodeSliceHeader(length int, depth int, leaf bool) (err error) {
	if uint64(length) > math.MaxUint32 {
		return e.fail(ErrOverflow)
	}

	if err = e.writer.EncodeArrayHeader(uint32(length)); err != nil {
		return err
	}

	if leaf && length > 0 && depth+1 == maximumReflectionDepth {
		return e.fail(ErrLimitExceeded)
	}

	return nil
}

func (e *reflectedEncoder) encodeMapHeader(length int, depth int, leaf bool) (err error) {
	if uint64(length) > math.MaxUint32 {
		return e.fail(ErrOverflow)
	}

	if err = e.writer.EncodeMapHeader(uint32(length)); err != nil {
		return err
	}

	if leaf && length > 0 && depth+1 == maximumReflectionDepth {
		return e.fail(ErrLimitExceeded)
	}

	return nil
}

func (e *reflectedEncoder) encodeStringSlice(value []string, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if e.canBatchLeafSlice(len(value), depth) && e.writer.encodeBufferStringSlice(value) {
		return nil
	}

	if err = e.encodeSliceHeader(len(value), depth, true); err != nil {
		return err
	}

	for _, item := range value {
		if err = e.writer.EncodeString(item); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) encodeIntSlice(value []int, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if e.canBatchLeafSlice(len(value), depth) {
		e.writer.encodeBufferIntSlice(value)
		return nil
	}

	if err = e.encodeSliceHeader(len(value), depth, true); err != nil {
		return err
	}

	for _, item := range value {
		if err = e.writer.EncodeInt64(int64(item)); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) encodeInt64Slice(value []int64, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if e.canBatchLeafSlice(len(value), depth) {
		e.writer.encodeBufferInt64Slice(value)
		return nil
	}

	if err = e.encodeSliceHeader(len(value), depth, true); err != nil {
		return err
	}

	for _, item := range value {
		if err = e.writer.EncodeInt64(item); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) encodeUint64Slice(value []uint64, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if e.canBatchLeafSlice(len(value), depth) {
		e.writer.encodeBufferUint64Slice(value)
		return nil
	}

	if err = e.encodeSliceHeader(len(value), depth, true); err != nil {
		return err
	}

	for _, item := range value {
		if err = e.writer.EncodeUint64(item); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) encodeFloat64Slice(value []float64, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if e.canBatchLeafSlice(len(value), depth) {
		e.writer.encodeBufferFloat64Slice(value)
		return nil
	}

	if err = e.encodeSliceHeader(len(value), depth, true); err != nil {
		return err
	}

	for _, item := range value {
		if err = e.writer.EncodeFloat64(item); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) encodeBoolSlice(value []bool, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if e.canBatchLeafSlice(len(value), depth) {
		e.writer.encodeBufferBoolSlice(value)
		return nil
	}

	if err = e.encodeSliceHeader(len(value), depth, true); err != nil {
		return err
	}

	for _, item := range value {
		if err = e.writer.EncodeBool(item); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) canBatchLeafSlice(length int, depth int) (ok bool) {
	return e.writer.state.bufferWriter != nil &&
		e.writer.state.err == nil &&
		uint64(length) <= math.MaxUint32 &&
		(length == 0 || depth+1 < maximumReflectionDepth)
}

func (e *reflectedEncoder) encodeAnySlice(value []any, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if err = e.encodeSliceHeader(len(value), depth, false); err != nil {
		return err
	}

	var prevNonAddr = e.nonAddressable
	e.nonAddressable = false
	for _, item := range value {
		if err = e.encodeAny(item, depth+1); err != nil {
			e.nonAddressable = prevNonAddr
			return err
		}
	}
	e.nonAddressable = prevNonAddr
	return nil
}

func (e *reflectedEncoder) canBatchLeafMap(length int, depth int) (ok bool) {
	return e.writer.state.bufferWriter != nil &&
		e.writer.state.err == nil &&
		uint64(length) <= math.MaxUint32 &&
		(length == 0 || depth+1 < maximumReflectionDepth)
}

func (e *reflectedEncoder) canBatchMapStringAny(length int, depth int) (ok bool) {
	return e.writer.state.bufferWriter != nil &&
		e.writer.state.err == nil &&
		uint64(length) <= math.MaxUint32 &&
		(length == 0 || depth+2 < maximumReflectionDepth)
}

func (e *reflectedEncoder) encodeMapStringString(value map[string]string, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if e.canBatchLeafMap(len(value), depth) {
		return e.writer.encodeBufferMapStringString(value)
	}

	if err = e.encodeMapHeader(len(value), depth, true); err != nil {
		return err
	}

	for key, item := range value {
		if err = e.writer.EncodeString(key); err != nil {
			return err
		}

		if err = e.writer.EncodeString(item); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) encodeMapStringInt(value map[string]int, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if e.canBatchLeafMap(len(value), depth) {
		return e.writer.encodeBufferMapStringInt(value)
	}

	if err = e.encodeMapHeader(len(value), depth, true); err != nil {
		return err
	}

	for key, item := range value {
		if err = e.writer.EncodeString(key); err != nil {
			return err
		}

		if err = e.writer.EncodeInt64(int64(item)); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) encodeMapStringInt64(value map[string]int64, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if e.canBatchLeafMap(len(value), depth) {
		return e.writer.encodeBufferMapStringInt64(value)
	}

	if err = e.encodeMapHeader(len(value), depth, true); err != nil {
		return err
	}

	for key, item := range value {
		if err = e.writer.EncodeString(key); err != nil {
			return err
		}

		if err = e.writer.EncodeInt64(item); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) encodeMapStringUint64(value map[string]uint64, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if e.canBatchLeafMap(len(value), depth) {
		return e.writer.encodeBufferMapStringUint64(value)
	}

	if err = e.encodeMapHeader(len(value), depth, true); err != nil {
		return err
	}

	for key, item := range value {
		if err = e.writer.EncodeString(key); err != nil {
			return err
		}

		if err = e.writer.EncodeUint64(item); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) encodeMapStringFloat64(value map[string]float64, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if e.canBatchLeafMap(len(value), depth) {
		return e.writer.encodeBufferMapStringFloat64(value)
	}

	if err = e.encodeMapHeader(len(value), depth, true); err != nil {
		return err
	}

	for key, item := range value {
		if err = e.writer.EncodeString(key); err != nil {
			return err
		}

		if err = e.writer.EncodeFloat64(item); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) encodeMapStringBool(value map[string]bool, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if e.canBatchLeafMap(len(value), depth) {
		return e.writer.encodeBufferMapStringBool(value)
	}

	if err = e.encodeMapHeader(len(value), depth, true); err != nil {
		return err
	}

	for key, item := range value {
		if err = e.writer.EncodeString(key); err != nil {
			return err
		}

		if err = e.writer.EncodeBool(item); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) encodeMapStringAny(value map[string]any, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if e.canBatchMapStringAny(len(value), depth) {
		return e.encodeBufferMapStringAny(value, depth)
	}

	if err = e.encodeMapHeader(len(value), depth, true); err != nil {
		return err
	}

	for key, item := range value {
		if err = e.writer.EncodeString(key); err != nil {
			return err
		}

		if err = e.encodeAny(item, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) encodeBufferMapStringAny(value map[string]any, depth int) (err error) {
	var buf = e.writer.state.bufferWriter
	if len(value) == 0 {
		_ = buf.WriteByte(0x80)
		return nil
	}

	var (
		count     = uint32(len(value))
		headerLen = mapHeaderLen(count)
		initial   = len(value)
	)

	if initial > batchMapGrowElems {
		initial = batchMapGrowElems
	}

	if buf.Available() < headerLen+initial*2 {
		buf.Grow(headerLen + initial*16)
	}

	var (
		dst = buf.AvailableBuffer()
		pos = putMapHeader(dst[:headerLen], count)
	)

	dst = dst[:cap(dst)]
	for key, item := range value {
		if buf == nil {
			if err = e.writer.EncodeString(key); err != nil {
				return err
			}

			if err = e.encodeAny(item, depth+1); err != nil {
				return err
			}

			continue
		}

		var keyLen = len(key)
		if uint64(keyLen) > math.MaxUint32 {
			_, _ = buf.Write(dst[:pos])
			return ErrOverflow
		}

		if keyLen > math.MaxInt-14 {
			_, _ = buf.Write(dst[:pos])
			pos = 0
			e.writer.writeBufferString(key)
			if err = e.encodeAny(item, depth+1); err != nil {
				return err
			}

			if e.writer.state == nil {
				return ErrUninitialized
			}

			if e.writer.state.err != nil {
				return e.writer.state.err
			}

			if e.writer.state.writer == nil || e.writer.state.bufferWriter != buf {
				buf = nil
				dst = nil
				continue
			}

			dst = buf.AvailableBuffer()
			dst = dst[:cap(dst)]
			continue
		}

		switch val := item.(type) {
		case nil:
			var need = 6 + keyLen
			if need > len(dst)-pos {
				need = stringHeaderLen(keyLen) + keyLen + 1
				if need > len(dst)-pos {
					dst = flushAndGrowBuffer(buf, dst, pos, need)
					pos = 0
				}
			}

			pos += putString(dst[pos:], key)
			dst[pos] = 0xc0
			pos++
		case bool:
			var need = 6 + keyLen
			if need > len(dst)-pos {
				need = stringHeaderLen(keyLen) + keyLen + 1
				if need > len(dst)-pos {
					dst = flushAndGrowBuffer(buf, dst, pos, need)
					pos = 0
				}
			}

			pos += putString(dst[pos:], key)
			var tag byte = 0xc2
			if val {
				tag = 0xc3
			}

			dst[pos] = tag
			pos++
		case string:
			var valLen = len(val)
			if uint64(valLen) > math.MaxUint32 {
				_, _ = buf.Write(dst[:pos])
				e.writer.writeBufferString(key)
				return ErrOverflow
			}

			if valLen > math.MaxInt-10-keyLen {
				_, _ = buf.Write(dst[:pos])
				e.writer.writeBufferString(key)
				e.writer.writeBufferString(val)
				dst = buf.AvailableBuffer()
				dst = dst[:cap(dst)]
				pos = 0
				continue
			}

			var need = 10 + keyLen + valLen
			if need > len(dst)-pos {
				need = stringHeaderLen(keyLen) + keyLen + stringHeaderLen(valLen) + valLen
				if need > len(dst)-pos {
					dst = flushAndGrowBuffer(buf, dst, pos, need)
					pos = 0
				}
			}

			pos += putString(dst[pos:], key)
			pos += putString(dst[pos:], val)
		case int:
			var (
				signed = int64(val)
				need   = 14 + keyLen
			)

			if need > len(dst)-pos {
				need = stringHeaderLen(keyLen) + keyLen + int64WireLen(signed)
				if need > len(dst)-pos {
					dst = flushAndGrowBuffer(buf, dst, pos, need)
					pos = 0
				}
			}

			pos += putString(dst[pos:], key)
			if signed >= 0 {
				pos += putUint64(dst[pos:], uint64(signed))
			} else {
				pos += putNegativeInt64(dst[pos:], signed)
			}
		case int64:
			var need = 14 + keyLen
			if need > len(dst)-pos {
				need = stringHeaderLen(keyLen) + keyLen + int64WireLen(val)
				if need > len(dst)-pos {
					dst = flushAndGrowBuffer(buf, dst, pos, need)
					pos = 0
				}
			}

			pos += putString(dst[pos:], key)
			if val >= 0 {
				pos += putUint64(dst[pos:], uint64(val))
			} else {
				pos += putNegativeInt64(dst[pos:], val)
			}
		case uint64:
			var need = 14 + keyLen
			if need > len(dst)-pos {
				need = stringHeaderLen(keyLen) + keyLen + uint64WireLen(val)
				if need > len(dst)-pos {
					dst = flushAndGrowBuffer(buf, dst, pos, need)
					pos = 0
				}
			}

			pos += putString(dst[pos:], key)
			pos += putUint64(dst[pos:], val)
		case float64:
			var need = 14 + keyLen
			if need > len(dst)-pos {
				need = stringHeaderLen(keyLen) + keyLen + 9
				if need > len(dst)-pos {
					dst = flushAndGrowBuffer(buf, dst, pos, need)
					pos = 0
				}
			}

			pos += putString(dst[pos:], key)
			pos += putFloat64(dst[pos:], val)
		default:
			if 5+keyLen <= len(dst)-pos {
				pos += putString(dst[pos:], key)
				_, _ = buf.Write(dst[:pos])
			} else {
				_, _ = buf.Write(dst[:pos])
				e.writer.writeBufferString(key)
			}

			pos = 0
			if err = e.encodeAny(item, depth+1); err != nil {
				return err
			}

			if e.writer.state == nil {
				return ErrUninitialized
			}

			if e.writer.state.err != nil {
				return e.writer.state.err
			}

			if e.writer.state.writer == nil || e.writer.state.bufferWriter != buf {
				buf = nil
				dst = nil
				continue
			}

			dst = buf.AvailableBuffer()
			dst = dst[:cap(dst)]
		}
	}
	if buf != nil {
		_, _ = buf.Write(dst[:pos])
	}

	return nil
}

func (e *reflectedEncoder) encodeMapAnyAny(value map[any]any, depth int) (err error) {
	if value == nil {
		return e.writer.EncodeNil()
	}

	if err = e.encodeMapHeader(len(value), depth, false); err != nil {
		return err
	}

	for key, item := range value {
		if err = e.encodeAny(key, depth+1); err != nil {
			return err
		}

		if err = e.encodeAny(item, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (e *reflectedEncoder) encodeArray(plan *reflectionPlan, value reflect.Value, depth int) (err error) {
	var isSlice = value.Kind() == reflect.Slice
	if isSlice && value.IsNil() {
		return e.writer.EncodeNil()
	}

	var length = value.Len()
	if uint64(length) > math.MaxUint32 {
		return e.fail(ErrOverflow)
	}

	if err = e.writer.EncodeArrayHeader(uint32(length)); err != nil {
		return err
	}

	var (
		element     = plan.element
		prevNonAddr = e.nonAddressable
	)

	if isSlice && prevNonAddr {
		e.nonAddressable = false
	}

	for index := 0; index < length; index++ {
		if err = e.encodePlanned(value.Index(index), element, depth+1); err != nil {
			e.nonAddressable = prevNonAddr
			return err
		}
	}
	e.nonAddressable = prevNonAddr
	return nil
}

func (e *reflectedEncoder) fail(err error) (out error) {
	if e.writer.state.err == nil {
		e.writer.state.err = err
	}

	return e.writer.state.err
}

func (e *reflectedEncoder) encodeMap(plan *reflectionPlan, value reflect.Value, depth int) (err error) {
	if value.IsNil() {
		return e.writer.EncodeNil()
	}

	var length = value.Len()
	if uint64(length) > math.MaxUint32 {
		return e.fail(ErrOverflow)
	}

	if err = e.writer.EncodeMapHeader(uint32(length)); err != nil {
		return err
	}

	if length == 0 {
		return nil
	}

	var (
		keyBuf      = reflect.New(value.Type().Key()).Elem()
		valBuf      = reflect.New(value.Type().Elem()).Elem()
		entries     = value.MapRange()
		prevNonAddr = e.nonAddressable
	)

	e.nonAddressable = true
	for entries.Next() {
		keyBuf.SetIterKey(entries)
		if err = e.encodePlanned(keyBuf, plan.key, depth+1); err != nil {
			e.nonAddressable = prevNonAddr
			return err
		}

		valBuf.SetIterValue(entries)
		if err = e.encodePlanned(valBuf, plan.element, depth+1); err != nil {
			e.nonAddressable = prevNonAddr
			return err
		}
	}
	e.nonAddressable = prevNonAddr
	return nil
}

func (e *reflectedEncoder) encodeStructPlan(plan *reflectionPlan, value reflect.Value, depth int) (err error) {
	if plan.encodeErr != nil {
		return e.fail(plan.encodeErr)
	}

	return e.encodeStruct(value, plan.fields, plan.prefix, depth)
}

func (e *reflectedEncoder) encodeStruct(value reflect.Value, fields []reflectionField, prefix []byte, depth int) (err error) {
	if len(fields) == 0 {
		return e.writer.writeEncoded(prefix)
	}

	if depth+1 == maximumReflectionDepth {
		return e.fail(ErrLimitExceeded)
	}

	for index := range fields {
		var field = &fields[index]
		if err = e.writer.writeEncoded(field.prefix); err != nil {
			return err
		}

		switch field.encodeKind {
		case planKindUint:
			err = e.writer.EncodeUint64(value.Field(field.index).Uint())
		case planKindInt:
			err = e.writer.EncodeInt64(value.Field(field.index).Int())
		case planKindString:
			err = e.writer.EncodeString(value.Field(field.index).String())
		case planKindBool:
			err = e.writer.EncodeBool(value.Field(field.index).Bool())
		case planKindFloat64:
			err = e.writer.EncodeFloat64(value.Field(field.index).Float())
		default:
			err = e.encodePlanned(value.Field(field.index), field.plan, depth+1)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
