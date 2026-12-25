package math

import "testing"

func TestRandSequenceForSeed(t *testing.T) {
	SetSeed(12345)
	for i, want := range []uint32{54236, 42756, 54885, 3498} {
		if got := Rand(); got != want {
			t.Errorf("value %d = %d, want %d", i, got, want)
		}
	}
}
