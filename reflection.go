package messagepack

import (
	"reflect"
	"sync"
)

const (
	maximumReflectionDepth  = 256
	maximumReflectionVisits = 1048576
	maxInitialSliceCap      = 64
	maxInitialSliceBytes    = 4096
	maxInitialMapCap        = 64
	maxStructGrowHint       = 4096
)

const (
	planKindGeneric uint8 = iota
	planKindBool
	planKindInt
	planKindInt64
	planKindUint
	planKindUint64
	planKindFloat32
	planKindFloat64
	planKindString
	planKindBytes
	planKindStruct
	planKindPointer
	planKindArray
	planKindSliceString
	planKindSliceInt
	planKindSliceInt64
	planKindSliceUint64
	planKindSliceFloat64
	planKindSliceBool
	planKindSliceAny
	planKindMapStringString
	planKindMapStringInt
	planKindMapStringInt64
	planKindMapStringUint64
	planKindMapStringFloat64
	planKindMapStringBool
	planKindMapStringAny
	planKindMapAnyAny
)

var reflectionPlans sync.Map

// loadReflectionPlan publishes one initialized plan per type without retaining values.
func loadReflectionPlan(typ reflect.Type) (plan *reflectionPlan) {
	plan = lookupReflectionPlan(typ)
	if !plan.initialized.Load() {
		plan.once.Do(plan.initialize)
	}

	return plan
}

// lookupReflectionPlan links child types without recursively initializing them.
func lookupReflectionPlan(typ reflect.Type) (plan *reflectionPlan) {
	var (
		cached any
		ok     bool
	)

	if cached, ok = reflectionPlans.Load(typ); !ok {
		cached, _ = reflectionPlans.LoadOrStore(typ, newReflectionPlan(typ))
	}

	plan = cached.(*reflectionPlan)
	return plan
}

func supportsReflection(kind reflect.Kind) (supported bool) {
	switch kind {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.String, reflect.Pointer, reflect.Interface,
		reflect.Array, reflect.Slice, reflect.Map, reflect.Struct:
		return true
	default:
		return false
	}
}

func isLeafScalarKind(kind reflect.Kind) (leaf bool) {
	switch kind {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.String:
		return true
	default:
		return false
	}
}

func isEagerEncodeFieldType(typ reflect.Type) (eager bool) {
	switch typ.Kind() {
	case reflect.Struct:
		return true
	case reflect.Slice:
		if typ.Elem().Kind() == reflect.Uint8 {
			return true
		}

		var kind = concreteSlicePlanKind(typ)
		return kind != planKindGeneric && kind != planKindSliceAny
	default:
		return false
	}
}

func cappedSliceCap(count uint32, elemSize uintptr) (capacity int) {
	if count == 0 {
		return 0
	}

	var limit uint32 = maxInitialSliceCap
	if elemSize > 0 {
		var byBytes = maxInitialSliceBytes / elemSize
		if byBytes == 0 {
			return 1
		}

		if byBytes < uintptr(limit) {
			limit = uint32(byBytes)
		}
	}

	if count < limit {
		return int(count)
	}

	return int(limit)
}

func cappedMapCap(count uint32) (capacity int) {
	if count > maxInitialMapCap {
		return maxInitialMapCap
	}

	return int(count)
}

func concreteSlicePlanKind(typ reflect.Type) (kind uint8) {
	switch typ {
	case reflect.TypeFor[[]string]():
		return planKindSliceString
	case reflect.TypeFor[[]int]():
		return planKindSliceInt
	case reflect.TypeFor[[]int64]():
		return planKindSliceInt64
	case reflect.TypeFor[[]uint64]():
		return planKindSliceUint64
	case reflect.TypeFor[[]float64]():
		return planKindSliceFloat64
	case reflect.TypeFor[[]bool]():
		return planKindSliceBool
	case reflect.TypeFor[[]any]():
		return planKindSliceAny
	default:
		return planKindGeneric
	}
}

func concreteMapPlanKind(typ reflect.Type) (kind uint8) {
	switch typ {
	case reflect.TypeFor[map[string]string]():
		return planKindMapStringString
	case reflect.TypeFor[map[string]int]():
		return planKindMapStringInt
	case reflect.TypeFor[map[string]int64]():
		return planKindMapStringInt64
	case reflect.TypeFor[map[string]uint64]():
		return planKindMapStringUint64
	case reflect.TypeFor[map[string]float64]():
		return planKindMapStringFloat64
	case reflect.TypeFor[map[string]bool]():
		return planKindMapStringBool
	case reflect.TypeFor[map[string]any]():
		return planKindMapStringAny
	case reflect.TypeFor[map[any]any]():
		return planKindMapAnyAny
	default:
		return planKindGeneric
	}
}
