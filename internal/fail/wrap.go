package fail

import (
	"errors"
	"fmt"
)

var ErrDenied = errors.New("denied")

// Wrap annotates err with an operation name.
func Wrap(op string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", op, err)
}

func IsDenied(err error) bool {
	return errors.Is(err, ErrDenied)
}
