//go:build !solution

package speller

import "strings"

var small = []string{
	"", "one", "two", "three", "four", "five",
	"six", "seven", "eight", "nine",
}
var teen = []string{
	"ten", "eleven", "twelve", "thirteen", "fourteen",
	"fifteen", "sixteen", "seventeen", "eighteen", "nineteen",
}
var tens = []string{
	"", "", "twenty", "thirty", "forty", "fifty",
	"sixty", "seventy", "eighty", "ninety",
}

var scale = []string{"", "thousand", "million", "billion"}

func Spell(n int64) string {
	if n == 0 {
		return "zero"
	}
	if n < 0 {
		return "minus " + Spell(-n)
	}

	parts := make([]string, 0, 4)

	i := 0
	for n > 0 && i < len(scale) {
		chunk := int(n % 1000)
		if chunk != 0 {
			word := under1000(chunk)
			if s := scale[i]; s != "" {
				word = word + " " + s
			}
			parts = append(parts, word)
		}
		n /= 1000
		i++
	}

	for l, r := 0, len(parts)-1; l < r; l, r = l+1, r-1 {
		parts[l], parts[r] = parts[r], parts[l]
	}
	return strings.Join(parts, " ")
}

func under1000(x int) string {
	h := x / 100
	r := x % 100

	out := ""
	if h > 0 {
		out = small[h] + " hundred"
	}

	if r == 0 {
		return out
	}
	if out != "" {
		out += " "
	}

	if r < 10 {
		return out + small[r]
	}
	if r < 20 {
		return out + teen[r-10]
	}

	t := tens[r/10]
	u := r % 10
	if u == 0 {
		return out + t
	}
	return out + t + "-" + small[u]
}
