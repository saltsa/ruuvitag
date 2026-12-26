package ruuvitag

import (
	"errors"
	"testing"
)

func TestError(t *testing.T) {
	var err error = errors.New("test error")

	if got, want := err.Error(), "test error"; got != want {
		t.Fatalf("err.Error() = %q, want %q", got, want)
	}
}
