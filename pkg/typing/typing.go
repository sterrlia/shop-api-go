package typing

import "slices"

func IntsToIds[T ~int](ints []int) []T {
	out := make([]T, len(ints))
	for i, n := range ints {
		out[i] = T(n)
	}
	return slices.Clip(out)
}

func IdsToInts[T ~int](ids []T) []int {
	ints := make([]int, len(ids))
	for i, id := range ids {
		ints[i] = int(id)
	}
	return slices.Clip(ints)
}

