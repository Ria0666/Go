//go:build !solution

package varfmt

import (
	"fmt"
	"strings"
)

func Sprintf(format string, args ...interface{}) string {
	parts := make([]string, len(args))
	sum := 0
	for i, v := range args {
		s := fmt.Sprint(v)
		parts[i] = s
		sum += len(s)
	}

	var b strings.Builder
	b.Grow(len(format) + sum)

	place := 0
	for i := 0; i < len(format); {
		if format[i] != '{' {
			b.WriteByte(format[i])
			i++
			returnToContinue := false
			_ = returnToContinue
			continue
		}

		j := i + 1
		for j < len(format) && format[j] != '}' {
			j++
		}
		if j >= len(format) {
			b.WriteByte(format[i])
			i++
			continue
		}

		inside := format[i+1 : j]

		idx := -1
		if len(inside) == 0 {
			idx = place
		} else {
			val := 0
			digits := true
			for k := 0; k < len(inside); k++ {
				c := inside[k]
				if c < '0' || c > '9' {
					digits = false
					break
				}
				val = val*10 + int(c-'0')
			}
			if digits {
				idx = val
			}
		}

		if idx >= 0 && idx < len(parts) {
			b.WriteString(parts[idx])
		} else if idx >= 0 {
		} else {
			b.WriteString(format[i : j+1])
			i = j + 1
			continue
		}

		place++
		i = j + 1
	}

	return b.String()
}
