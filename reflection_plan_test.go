package messagepack

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"
)

func TestReflectionPlanCache(t *testing.T) {
	type first struct{ ID uint64 }
	type second struct{ ID uint64 }
	var (
		typ    = reflect.TypeFor[first]()
		plan   = loadReflectionPlan(typ)
		cached *reflectionPlan
		allocs = testing.AllocsPerRun(100, func() {
			cached = loadReflectionPlan(typ)
		})
	)

	if cached != plan || allocs != 0 {
		t.Fatalf("cached lookup = %p, %.0f allocations, want (%p, 0)", cached, allocs, plan)
	}

	if loadReflectionPlan(reflect.TypeFor[second]()) == plan {
		t.Fatal("distinct named types share a reflection plan")
	}

	if loadReflectionPlan(reflect.TypeFor[*first]()) == plan {
		t.Fatal("pointer and value types share a reflection plan")
	}
}

func TestReflectionPlanConcurrentRecursiveStruct(t *testing.T) {
	type node struct {
		ID   uint64
		Next *node
	}
	type result struct {
		plan *reflectionPlan
		err  error
	}
	var (
		start   = make(chan struct{})
		results = make(chan result, 32)
		plan    *reflectionPlan
	)

	for index := uint64(0); index < 32; index++ {
		go func(id uint64) {
			<-start
			var (
				cached = loadReflectionPlan(reflect.TypeFor[node]())
				value  = node{ID: id, Next: &node{ID: id + 1}}
				output bytes.Buffer
				target node
				err    error
			)

			if err = NewEncoder(&output).Encode(&value); err != nil {
				results <- result{plan: cached, err: err}
				return
			}

			if err = NewDecoder(&output).Decode(&target); err != nil {
				results <- result{plan: cached, err: err}
				return
			}

			if !reflect.DeepEqual(target, value) || output.Len() != 0 {
				err = fmt.Errorf("decoded %+v, want %+v, remaining %d", target, value, output.Len())
			}

			results <- result{plan: cached, err: err}
		}(index)
	}
	close(start)
	for index := 0; index < 32; index++ {
		var completed = <-results
		if completed.err != nil {
			t.Error(completed.err)
		}

		if plan == nil {
			plan = completed.plan
		}

		if completed.plan != plan {
			t.Errorf("concurrent lookup = %p, want %p", completed.plan, plan)
		}
	}
}

func TestReflectionHelpersAndReaderStateCoverage(t *testing.T) {
	if cappedSliceCap(0, 8) != 0 {
		t.Fatal("expected 0 cap for empty slice")
	}

	if cappedSliceCap(10, maxInitialSliceBytes+1) != 1 {
		t.Fatal("expected 1 cap when elemSize exceeds budget")
	}

	if cappedSliceCap(100, 128) != maxInitialSliceBytes/128 {
		t.Fatal("expected budget-capped slice capacity")
	}

	if cappedSliceCap(5, 8) != 5 {
		t.Fatal("expected exact count cap for small slice")
	}

	if cappedSliceCap(1000, 1) != maxInitialSliceCap {
		t.Fatal("expected maxInitialSliceCap for large slice")
	}

	if cappedMapCap(5) != 5 || cappedMapCap(maxInitialMapCap+10) != maxInitialMapCap {
		t.Fatal("unexpected cappedMapCap result")
	}

	var r = NewReader(&decoderTestReader{})
	if _, known := r.state.remainingBytes(); known {
		t.Fatal("generic reader should not report known remaining bytes")
	}

	var nilReader bytes.Reader
	r.Reset(&nilReader)
	if rem, known := r.state.remainingBytes(); !known || rem != 0 {
		t.Fatalf("bytes.Reader remaining = (%d, %t), want (0, true)", rem, known)
	}

	var bb bytes.Buffer
	r.Reset(&bb)
	if rem, known := r.state.remainingBytes(); !known || rem != 0 {
		t.Fatalf("bytes.Buffer remaining = (%d, %t), want (0, true)", rem, known)
	}
}
