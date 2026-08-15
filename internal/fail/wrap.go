package fail

import "errors"

var ErrDenied = errors.New("denied")

// Wrap annotates err with an operation name.
func Wrap(op string, err error) error {
	if err == nil {
		return nil
	}
	return errors.New(op + ": " + err.Error())
}

func IsDenied(err error) bool {
	return errors.Is(err, ErrDenied)
}
