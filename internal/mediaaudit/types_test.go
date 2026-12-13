package mediaaudit

import "testing"

func TestSupportedImageExtensions(t *testing.T) {
	for _, name := range []string{"cover.png", "cover.JPG", "cover.jpeg"} {
		if !supported(name) { t.Errorf("supported(%q) = false", name) }
	}
	for _, name := range []string{"cover.gif", "cover.png.txt", "README.md"} {
		if supported(name) { t.Errorf("supported(%q) = true", name) }
	}
}
