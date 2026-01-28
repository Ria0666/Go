//go:build !solution

package genericsum

import (
	"math/cmplx"

	"golang.org/x/exp/constraints"
	"golang.org/x/exp/slices"
)

func Min[T constraints.Ordered](a, b T) T {
	if b < a {
		return b
	}
	return a
}

func SortSlice[T constraints.Ordered](arr []T) {
	slices.Sort(arr)
}

func MapsEqual[M1, M2 ~map[K]V, K, V comparable](x M1, y M2) bool {
	if len(x) != len(y) {
		return false
	}
	for k := range x {
		v1 := x[k]
		v2, ok := y[k]
		if !ok || v1 != v2 {
			return false
		}
	}
	return true
}

func SliceContains[E comparable](items []E, target E) bool {
	for i := range items {
		if items[i] == target {
			return true
		}
	}
	return false
}

func MergeChans[T any](chs ...<-chan T) <-chan T {
	out := make(chan T)

	go func() {
		active := make([]bool, len(chs))
		for i := range active {
			active[i] = true
		}
		open := len(chs)

		for open > 0 {
			for i, ch := range chs {
				if !active[i] {
					continue
				}
				select {
				case v, ok := <-ch:
					if ok {
						out <- v
					} else {
						active[i] = false
						open--
						if open == 0 {
							close(out)
							return
						}
					}
				default:
				}
			}
		}
	}()

	return out
}

type Numeric interface {
	constraints.Integer | constraints.Float | constraints.Complex
}

func CompareComplex[T Numeric](a, b T) bool {
	switch x := any(a).(type) {
	case complex64:
		y, ok := any(b).(complex64)
		if !ok {
			return false
		}
		return real(x) == real(y) && imag(x) == -imag(y)
	case complex128:
		y, ok := any(b).(complex128)
		if !ok {
			return false
		}
		return cmplx.Conj(x) == y
	default:
		return false
	}
}

func CompareNumbers[T Numeric](a, b T) bool {
	return a == b
}

func isComplex[T Numeric](v T) bool {
	if _, ok := any(v).(complex64); ok {
		return true
	}
	_, ok := any(v).(complex128)
	return ok
}

func IsHermitianMatrix[T Numeric](mat [][]T) bool {
	n := len(mat)
	if n == 0 || len(mat[0]) != n {
		return false
	}

	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			a := mat[i][j]
			b := mat[j][i]

			if isComplex(a) {
				if !CompareComplex(a, b) {
					return false
				}
			} else {
				if !CompareNumbers(a, b) {
					return false
				}
			}
		}
	}
	return true
}
