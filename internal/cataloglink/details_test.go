package cataloglink

import "testing"

func TestRemoteDetailURLs(t *testing.T) {
	for _, v := range []string{"https://doi.org/10.1038/test.123", "https://openlibrary.org/works/OL123W"} {
		if !Valid(v) {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"file:///media/a.txt", "https://doi.org.evil.invalid/10.1038/x", "https://openlibrary.org/works/OL2W?x=1", "https://openlibrary.org/works//works/OL2W", "https://doi.org/10.1111/%2e%2e/x", "https://doi.org/10.1038/..", "http://doi.org/10.1038/test", "javascript:alert(0)", "https://doi.org/10.1234/abc\\file", "https://openlibrary.org/works/OL99W#x"} {
		if Valid(v) {
			t.Fatal("unapproved remote detail link", v)
		}
	}
}
