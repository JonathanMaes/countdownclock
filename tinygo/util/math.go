package util

import (
	"cmp"
)

func Clamp[T cmp.Ordered](value, min, max T) T {
	if value < min {
		return min
	} else if value > max {
		return max
	}
	return value
}
