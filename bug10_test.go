package slotbroker_test

import (
	"context"
	"errors"
	"testing"

	sb "github.com/LYH2263/go-slotbroker"
)

func TestBug10_CloseSetsClosedImmediately(t *testing.T) {
	brk := newBroker(t)
	regPool(t, brk, "close/now", 1, defaultPol())
	if err := brk.Close(); err != nil {
		t.Fatal(err)
	}
	_, err := brk.Acquire(context.Background(), "close/now", "late", 0)
	if err == nil || !errors.Is(err, sb.ErrClosed) {
		t.Fatalf("want ErrClosed, got %v", err)
	}
}
