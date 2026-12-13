package mediaaudit

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanRejectsTooManySupportedFilesBeforeStartingWorkers(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"a.png", "b.JPG", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("synthetic"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	_, err := Scan(context.Background(), root, 2, 1, 1024)
	if err == nil || !strings.Contains(err.Error(), "exceeds max-files") {
		t.Fatalf("error=%v", err)
	}
	if _, err := Scan(context.Background(), root, 2, 2, 1024); err != nil {
		t.Fatalf("exact supported-file limit rejected: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Scan(ctx, root, 2, 10, 1024); !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v, want context.Canceled", err)
	}
}
