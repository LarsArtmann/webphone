// Package errwrap is the ONE home for family-neutral error context: it
// formats a message around a cause WITHOUT adding or replacing a family
// or code, so errorfamily classification walks through Unwrap to the
// cause that owns the verdict (the family-neutral wrap class the boot,
// gateway, paperless and server seams share).
package errwrap

import (
	"fmt"
	"strings"
)

// wrapped is a formatted message around an optional cause. Error renders
// the message byte-identically to fmt.Errorf; Unwrap exposes the cause.
type wrapped struct {
	msg   string
	cause error
}

func (e *wrapped) Error() string { return e.msg }

func (e *wrapped) Unwrap() error { return e.cause }

// Errorf formats like fmt.Errorf for the repository's "<prefix>: %w"
// shape: when the format carries a single %w verb, the trailing error
// argument becomes the unwrap cause and the rendered text is identical
// to fmt.Errorf's. Without %w it is a plain family-neutral message.
func Errorf(format string, args ...any) error {
	var cause error

	if strings.Contains(format, "%w") {
		if n := len(args); n > 0 {
			if c, ok := args[n-1].(error); ok {
				cause = c
				format = strings.ReplaceAll(format, "%w", "%v")
			}
		}
	}

	return &wrapped{msg: fmt.Sprintf(format, args...), cause: cause}
}

// joined aggregates several errors with errors.Join's text shape (one
// line per non-nil cause) while staying family-neutral: Unwrap exposes
// every cause so errors.Is/As still find their verdict. errorfamily has
// no Join; this is the shared home for that gap.
type joined struct {
	errs []error
}

func (e *joined) Error() string {
	parts := make([]string, 0, len(e.errs))

	for _, err := range e.errs {
		if err != nil {
			parts = append(parts, err.Error())
		}
	}

	return strings.Join(parts, "\n")
}

func (e *joined) Unwrap() []error { return e.errs }

// Join drops nil errors and answers nil when none remain, matching
// errors.Join's contract without constructing a stdlib error value.
func Join(errs ...error) error {
	kept := make([]error, 0, len(errs))

	for _, err := range errs {
		if err != nil {
			kept = append(kept, err)
		}
	}

	if len(kept) == 0 {
		return nil
	}

	return &joined{errs: kept}
}
