package cataloglink

import "testing"

func TestMuseumLink(t *testing.T) {
	const base = "https://www.artic.edu/artworks/"
	if Details("artic", "123") != base+"123" || !Valid(base+"123") {
		t.Fatal("museum record missing")
	}
	for _, id := range []string{"", "0", "012", "+12", "-1", "12345678901234567", "12/../34", "5#frag", "7?next=1", "8/"} {
		if Details("artic", id) != "" || Valid(base+id) {
			t.Fatal("invalid museum record", id)
		}
	}
}
