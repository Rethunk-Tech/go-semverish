package semverish

import (
	"strings"
	"testing"
)

func FuzzParse(f *testing.F) {
	for _, s := range []string{
		"v1.2.3",
		" V1.2.3.4-RC.1+b.7 ",
		"1.2.3-beta",
		"1.2.3-unofficial",
		"01.02-unofficial.10-pathoschild",
		"0.0.0",
		"  1.2.3  ",
		"1.2.3-",
		"1.2.3+",
	} {
		f.Add(s)
	}
	for _, c := range compareCases {
		f.Add(c.a)
		f.Add(c.b)
	}
	for _, s := range badSemver {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(strings.TrimSpace(s)) > MaxLen {
			if _, ok := Parse(s); ok {
				t.Fatalf("Parse accepted over MaxLen")
			}
			return
		}
		v, ok := Parse(s)
		if !ok {
			return
		}
		out := v.String()
		v2, ok := Parse(out)
		if !ok {
			t.Fatalf("Parse(%q) ok but Parse(String=%q) failed", s, out)
		}
		if v.Compare(v2) != 0 || v2 != v {
			t.Fatalf("round-trip %q -> %q: %+v vs %+v", s, out, v, v2)
		}
	})
}
