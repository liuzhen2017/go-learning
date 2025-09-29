package _case

import "fmt"

type Gender uint8

const (
	PAY_INT Gender = iota
	PAY_SUCCESS
	PAY_FAIL
)

const (
	B = 1 << 10 * iota
	KB
	MB
	_
	GB
)

func ConstAndEnumCase() {
	var gender Gender = PAY_INT
	fmt.Println("gender:", gender)
}
