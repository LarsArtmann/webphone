package errwrap

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrorfMatchesFmtErrorfAndUnwraps(t *testing.T) {
	cause := errors.New("boom")

	got := Errorf("paperless: %w", cause)
	want := fmt.Errorf("paperless: %w", cause)

	if got.Error() != want.Error() {
		t.Fatalf("Error() = %q, want %q", got.Error(), want.Error())
	}
	if !errors.Is(got, cause) {
		t.Fatal("Errorf wrap does not unwrap to its cause")
	}
}

func TestErrorfWithoutWrapVerbIsPlainMessage(t *testing.T) {
	got := Errorf("plain %d", 42)

	if got.Error() != "plain 42" {
		t.Fatalf("Error() = %q, want %q", got.Error(), "plain 42")
	}
	if errors.Unwrap(got) != nil {
		t.Fatal("plain message unexpectedly exposes a cause")
	}
}

func TestJoinDropsNilsAndMatchesErrorsJoinShape(t *testing.T) {
	first := errors.New("first")
	second := errors.New("second")

	got := Join(nil, first, nil, second)
	if got == nil {
		t.Fatal("Join returned nil for two causes")
	}
	if got.Error() != "first\nsecond" {
		t.Fatalf("Error() = %q, want %q", got.Error(), "first\nsecond")
	}
	if !errors.Is(got, first) || !errors.Is(got, second) {
		t.Fatal("Join does not unwrap to both causes")
	}
	if Join(nil, nil) != nil {
		t.Fatal("Join returned a non-nil error for all-nil inputs")
	}
}
