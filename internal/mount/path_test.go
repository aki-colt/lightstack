package mount

import (
	"strings"
	"testing"
)

func TestCanonicalLimit(t *testing.T) {
	for _, n := range []int{509, 510, 511, 512} {
		raw := "/" + strings.Repeat("x", n)
		value, err := Path(raw)
		if (err == nil) != (n <= 510) {
			t.Fatalf("segment length %d got %v", n, err)
		}
		if err == nil {
			again, err := Path(value)
			if err != nil || again != value {
				t.Fatal("normalization must be idempotent", n)
			}
		}
	}
}
