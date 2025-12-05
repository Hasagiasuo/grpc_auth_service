package errform

import "fmt"

func ErrBase(op string, err error) error {
	return fmt.Errorf("%s : %w", op, err)
}
