package javaruntime

import (
	"math"
	"testing"
)

func TestIdentityHashCodeWrapsAround(t *testing.T) {
	SetIdentityHashSeq(math.MaxInt32)
	objs := []any{Object_new(), Object_new(), Object_new()}
	want := []int32{math.MaxInt32, 0xBAD, 1}
	for i, o := range objs {
		if got := IdentityHashCode(o); got != want[i] {
			t.Errorf("object %d: got hash %d, want %d", i, got, want[i])
		}
	}
	for i, o := range objs {
		if got := IdentityHashCode(o); got != want[i] {
			t.Errorf("object %d hashed again: got %d, want %d", i, got, want[i])
		}
	}
}
