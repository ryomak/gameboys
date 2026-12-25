package math

import "testing"

func TestSourceRepeatsForSameSeedRegardlessOfOtherRandomness(t *testing.T) {
	a, b := NewSource(7), NewSource(7)
	other := NewSource(8)
	differs := false
	for i := 0; i < 100; i++ {
		want := a.Intn(1000)
		Rand()
		if got := b.Intn(1000); got != want {
			t.Fatalf("value %d = %d, want %d", i, got, want)
		}
		differs = differs || other.Intn(1000) != want
	}
	if !differs {
		t.Error("different seeds gave the same sequence")
	}
}

func TestSourceIntnCoversWholeRange(t *testing.T) {
	s := NewSource(0)
	seen := map[int]bool{}
	for i := 0; i < 1000; i++ {
		v := s.Intn(6)
		if v < 0 || v >= 6 {
			t.Fatalf("Intn(6) = %d", v)
		}
		seen[v] = true
	}
	if len(seen) != 6 {
		t.Errorf("Intn(6) gave only %v", seen)
	}
}
