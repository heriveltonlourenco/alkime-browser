package reactive

import (
	"slices"
	"testing"
)

func TestSignalGetAndSet(t *testing.T) {
	s := NewSignal(42)
	if got := s.Get(); got != 42 {
		t.Fatalf("initial value = %d, want 42", got)
	}
	s.Set(0)
	if got := s.Get(); got != 0 {
		t.Errorf("value after Set(0) = %d, want 0", got)
	}
}

func TestSignalNotifiesInRegistrationOrder(t *testing.T) {
	s := NewSignal("initial")
	var calls []string
	s.Subscribe(func() { calls = append(calls, "first:"+s.Get()) })
	s.Subscribe(func() { calls = append(calls, "second:"+s.Get()) })

	if len(calls) != 0 {
		t.Fatalf("unexpected calls before Set: %v", calls)
	}
	s.Set("one")
	s.Set("two")

	want := []string{"first:one", "second:one", "first:two", "second:two"}
	if !slices.Equal(calls, want) {
		t.Errorf("calls = %v, want %v", calls, want)
	}
}
