package mosaic

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("skygrid retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	return fmt.Errorf("%s: %w", op, ErrRetryable)
}

func IsRetryable(err error) bool {
	// Walk the wrap chain instead of comparing for identity: WrapRetryable
	// returns fmt.Errorf("...: %w", ErrRetryable), a distinct *fmt.wrapError
	// that merely contains the sentinel. A direct == comparison never matches
	// the wrapped value, so a wrapped retryable error is misclassified as
	// terminal and the upper layer stops retrying. errors.Is unwraps until it
	// finds ErrRetryable (or reaches nil), restoring the retry verdict.
	return errors.Is(err, ErrRetryable)
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	if IsRetryable(err) {
		return "retry"
	}
	return "terminal"
}
