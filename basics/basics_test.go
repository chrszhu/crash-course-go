package basics

import "testing"

func TestAddPositive(t *testing.T) {
	if s, err := AddPositive(2, 3); err != nil || s != 5 {
		t.Fatalf("expected 5, got %d, err=%v", s, err)
	}

	if _, err := AddPositive(-1, 3); err == nil {
		t.Fatalf("expected error for negative input")
	}
}
