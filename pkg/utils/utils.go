package utils

import (
	"fmt"

	"github.com/bytedance/sonic"
)

func IsZero[T comparable](v T) bool {
	var zero T
	return v == zero
}

func Println(v any) {
	// Marshal with 4 spaces indentation
	b, err := sonic.MarshalIndent(v, "", "    ")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(string(b))
}
