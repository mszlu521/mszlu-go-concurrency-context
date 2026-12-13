package mediaaudit

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestInspectReportsDecodeAndSizeProblems(t *testing.T) {
	root := t.TempDir()
	broken := filepath.Join(root, "broken.jpg")
	if err := os.WriteFile(broken, []byte("not an image"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := inspect(context.Background(), root, broken, 1024)
	if len(got.Issues) != 1 || got.Issues[0] != "image cannot be decoded" {
		t.Fatalf("asset = %+v", got)
	}

	large := filepath.Join(root, "large.png")
	if err := os.WriteFile(large, make([]byte, 16), 0o600); err != nil {
		t.Fatal(err)
	}
	got = inspect(context.Background(), root, large, 8)
	if len(got.Issues) != 1 || got.Issues[0] != "file exceeds max-bytes" {
		t.Fatalf("asset = %+v", got)
	}
}
