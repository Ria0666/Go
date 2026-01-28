package tabletest

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"time"
)

func mustParseEq(t *testing.T, in string, want time.Duration) {
	t.Helper()
	got, err := ParseDuration(in)
	if err != nil {
		t.Fatalf("ParseDuration(%q) unexpected error: %v", in, err)
	}
	if got != want {
		t.Fatalf("ParseDuration(%q)=%v, want %v", in, got, want)
	}
}

func mustParseErr(t *testing.T, in string) {
	t.Helper()
	if d, err := ParseDuration(in); err == nil {
		t.Fatalf("ParseDuration(%q) returned %v, want error", in, d)
	}
}

func TestParseDuration_GoodSingles(t *testing.T) {
	cases := map[string]time.Duration{
		"0":      0,
		"+0":     0,
		"-0":     0,
		"7s":     7 * time.Second,
		"15m":    15 * time.Minute,
		"8h":     8 * time.Hour,
		"500ms":  500 * time.Millisecond,
		"1200ns": 1200 * time.Nanosecond,
		"1000us": 1000 * time.Microsecond,
		"750µs":  750 * time.Microsecond,
		"750μs":  750 * time.Microsecond,
		".5s":    500 * time.Millisecond,
		"-.5s":   -500 * time.Millisecond,
		"+.5s":   500 * time.Millisecond,
		"3.5h":   3*time.Hour + 30*time.Minute,
		"2.25m":  2*time.Minute + 15*time.Second,
		"0.25s":  250 * time.Millisecond,
	}
	for in, want := range cases {
		in, want := in, want
		t.Run(in, func(t *testing.T) { mustParseEq(t, in, want) })
	}
}

func TestParseDuration_GoodMixed(t *testing.T) {
	cases := []struct {
		in   string
		want time.Duration
	}{
		{"2h30m", 2*time.Hour + 30*time.Minute},
		{"45m15s", 45*time.Minute + 15*time.Second},
		{"1h20m5s200ms", 1*time.Hour + 20*time.Minute + 5*time.Second + 200*time.Millisecond},
		{"10s20ms5µs", 10*time.Second + 20*time.Millisecond + 5*time.Microsecond},
		{"1h2m3s4ms6µs5ns", 1*time.Hour + 2*time.Minute + 3*time.Second + 4*time.Millisecond + 6*time.Microsecond + 5*time.Nanosecond},
		{"2h15.75m", 2*time.Hour + 15*time.Minute + 45*time.Second},
		{"5m0.75s", 5*time.Minute + 750*time.Millisecond},
		{"-3m10s", -(3*time.Minute + 10*time.Second)},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.in, func(t *testing.T) { mustParseEq(t, tc.in, tc.want) })
	}
}

func TestParseDuration_InvalidFormats(t *testing.T) {
	bad := []string{
		"",
		"5",
		"s",
		".",
		"s.",
		"m10",
		"1s1",
		"2..5s",
		"2h-5m",
		"10minutes",
		" 1s",
		"1s ",
	}
	for _, in := range bad {
		in := in
		t.Run("bad_"+strings.ReplaceAll(in, " ", "_"), func(t *testing.T) { mustParseErr(t, in) })
	}
}

func TestParseDuration_BoundariesAndOverflow(t *testing.T) {
	maxNS := (1<<63 - 1)
	mustParseEq(t, strconv.FormatInt(int64(maxNS), 10)+"ns", time.Duration(maxNS))
	mustParseErr(t, strconv.FormatInt(int64(maxNS)+1, 10)+"ns")
	mustParseErr(t, "3000001h")
	mustParseErr(t, "9223372036854ms775μs808ns")
}

func TestParseDuration_FractionPrecisionIssues(t *testing.T) {
	mustParseEq(t, "0.000000001s", 1*time.Nanosecond)
	mustParseEq(t, "0.3333333333333333333h", 20*time.Minute)
	mustParseEq(t, "0.100000000000000000000h", 6*time.Minute)
	mustParseEq(t, "0.9223372036854775807h", 55*time.Minute+20*time.Second+413933267*time.Nanosecond)
}

func TestParseDuration_RoundTrip_String(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	for i := 0; i < 200; i++ {
		base := time.Duration(r.Int31()) * time.Millisecond
		if i%3 == 0 {
			base *= time.Duration(1000)
		}
		s := base.String()
		got, err := ParseDuration(s)
		if err != nil {
			t.Fatalf("round-trip: %v => %q => error %v", base, s, err)
		}
		if got != base {
			t.Fatalf("round-trip mismatch: %v => %q => %v", base, s, got)
		}
	}
}

func TestParseDuration_SignsAppliedToWholeExpr(t *testing.T) {
	mustParseEq(t, "-1h30m", -(time.Hour + 30*time.Minute))
	mustParseEq(t, "+2m500ms", 2*time.Minute+500*time.Millisecond)
}

func TestParseDuration_SyntheticGenerator(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	units := []struct {
		s string
		d time.Duration
	}{
		{"ns", time.Nanosecond},
		{"us", time.Microsecond},
		{"µs", time.Microsecond},
		{"ms", time.Millisecond},
		{"s", time.Second},
		{"m", time.Minute},
		{"h", time.Hour},
	}
	for i := 0; i < 100; i++ {
		parts := r.Intn(3) + 1
		var (
			builder strings.Builder
			expect  time.Duration
		)
		if r.Intn(2) == 0 {
			builder.WriteByte('-')
		}
		for p := 0; p < parts; p++ {
			u := units[r.Intn(len(units))]
			val := r.Intn(5000)
			if r.Intn(5) == 0 {
				if p == 0 && (u.s == "s" || u.s == "m" || u.s == "h") && val > 0 {
					builder.WriteString(strconv.Itoa(val))
					builder.WriteByte('.')
					builder.WriteByte('5')
					builder.WriteString(u.s)
					expect += time.Duration(val)*u.d + u.d/2
					continue
				}
			}
			builder.WriteString(strconv.Itoa(val))
			builder.WriteString(u.s)
			expect += time.Duration(val) * u.d
		}
		in := builder.String()
		got, err := ParseDuration(in)
		if err != nil {
			t.Fatalf("synthetic valid %q unexpected error: %v", in, err)
		}
		if got != expect && got != -expect {
			t.Fatalf("synthetic %q => %v, want %v (or -%v)", in, got, expect, expect)
		}
	}
	mustParseErr(t, "--1s")
	mustParseErr(t, "1..2s")
	mustParseErr(t, "1x")
}
