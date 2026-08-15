package fail_test

import (
	"testing"

	"example.com/errstrip/internal/fail"
)

func TestWrapNil(t *testing.T) {
	if fail.Wrap("open", nil) != nil {
		t.Fatal("nil")
	}
}

func TestWrapKeepsDenied(t *testing.T) {
	err := fail.Wrap("open", fail.ErrDenied)
	if !fail.IsDenied(err) {
		t.Fatalf("IsDenied=false err=%v", err)
	}
}
