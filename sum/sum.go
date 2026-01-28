//go:build !solution

package sum

import "math"

func Sum(a, b int64) int64 {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return math.MinInt64
	}
	return a + b
}
