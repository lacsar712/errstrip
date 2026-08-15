package main

import (
	"fmt"

	"example.com/errstrip/internal/fail"
)

func main() {
	err := fail.Wrap("open", fail.ErrDenied)
	fmt.Println(err, fail.IsDenied(err))
}
