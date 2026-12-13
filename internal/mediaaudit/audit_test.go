package mediaaudit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestRunAuditsSyntheticCourseAssetsAndWritesOrderedReport(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "assets")
	if err := os.Mkdir(input, 0o755); err != nil {
		t.Fatal(err)
	}
	writePNG(t, filepath.Join(input, "a.png"))
	if err := os.WriteFile(filepath.Join(input, "b.png"), mustRead(t, filepath.Join(input, "a.png")), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(input, "broken.jpg"), []byte("not an image"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(input, "notes.txt"), []byte("ignored"), 0o600); err != nil {
		t.Fatal(err)
	}
	reportPath := filepath.Join(root, "report.json")
	report, err := Run(context.Background(), input, reportPath, 2, 10, 1024)
	if err != nil {
		t.Fatal(err)
	}
	if want := (Summary{Scanned: 3, Valid: 2, Invalid: 1, Duplicates: 1}); report.Summary != want {
		t.Fatalf("summary=%+v, want %+v", report.Summary, want)
	}
	if got := report.Assets[1].Duplicate; got != "a.png" {
		t.Fatalf("duplicate_of=%q, want a.png", got)
	}
	if len(report.Assets[2].Issues) != 1 || report.Assets[2].Issues[0] != "image cannot be decoded" {
		t.Fatalf("broken asset issues=%v", report.Assets[2].Issues)
	}
	data, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatal(err)
	}
	var saved Report
	if err := json.Unmarshal(data, &saved); err != nil || saved.Summary != report.Summary {
		t.Fatalf("saved report=%+v, err=%v", saved, err)
	}
}

func TestRunRejectsOversizedInputAndDoesNotOverwriteReport(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "assets")
	if err := os.Mkdir(input, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(input, "large.png"), make([]byte, 32), 0o600); err != nil {
		t.Fatal(err)
	}
	reportPath := filepath.Join(root, "report.json")
	if err := os.WriteFile(reportPath, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := Run(context.Background(), input, filepath.Join(root, "new.json"), 1, 10, 8)
	if err != nil || report.Summary.Invalid != 1 || report.Assets[0].Issues[0] != "file exceeds max-bytes" {
		t.Fatalf("report=%+v err=%v", report, err)
	}
	if _, err := Run(context.Background(), input, reportPath, 1, 10, 1024); err == nil {
		t.Fatal("Run() overwrote an existing report")
	}
	if got := string(mustRead(t, reportPath)); got != "keep" {
		t.Fatalf("existing report changed to %q", got)
	}
}

func TestRunRejectsInvalidSettingsAndCanceledContext(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "assets")
	if err := os.Mkdir(input, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(context.Background(), input, filepath.Join(root, "a.json"), 1, 10, 0); err == nil {
		t.Fatal("zero max-bytes accepted")
	}
	if _, err := Run(context.Background(), input, filepath.Join(root, "invalid-files.json"), 1, maxFilesLimit+1, 10); err == nil {
		t.Fatal("max-files above the supported limit accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Run(ctx, input, filepath.Join(root, "b.json"), 1, 10, 10); !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v, want context.Canceled", err)
	}
}

func TestRunRejectsImageWithValidHeaderButCorruptPixelStream(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "assets")
	if err := os.Mkdir(input, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(input, "truncated.png")
	writePNG(t, path)
	content := mustRead(t, path)
	if err := os.WriteFile(path, content[:len(content)/2], 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := Run(context.Background(), input, filepath.Join(root, "report.json"), 1, 10, 1024)
	if err != nil {
		t.Fatal(err)
	}
	if report.Summary.Invalid != 1 || report.Assets[0].Issues[0] != "image pixel data cannot be decoded" {
		t.Fatalf("report=%+v", report)
	}
}

func TestRunRejectsTooManySupportedFilesBeforePublishingReport(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "assets")
	if err := os.Mkdir(input, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.png", "b.jpg", "ignored.txt"} {
		if err := os.WriteFile(filepath.Join(input, name), []byte("fixture"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	reportPath := filepath.Join(root, "report.json")
	if _, err := Run(context.Background(), input, reportPath, 1, 1, 1024); err == nil {
		t.Fatal("Run() accepted more supported files than max-files")
	}
	if _, err := os.Stat(reportPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("report exists after rejected input: %v", err)
	}
}

func TestRunReadsAcrossDirectoryBatchesAndAcceptsExactLimit(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "assets")
	if err := os.Mkdir(input, 0o755); err != nil {
		t.Fatal(err)
	}
	// More entries than ReadDir's batch size, including ignored extensions.
	for i := 0; i < 257; i++ {
		if err := os.WriteFile(filepath.Join(input, fmt.Sprintf("notes-%03d.txt", i)), []byte("ignored"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writePNG(t, filepath.Join(input, "one.PNG"))
	report, err := Run(context.Background(), input, filepath.Join(root, "report.json"), 2, 1, 1024)
	if err != nil {
		t.Fatal(err)
	}
	if report.Summary != (Summary{Scanned: 1, Valid: 1}) || report.Assets[0].Path != "one.PNG" {
		t.Fatalf("unexpected report across batches: %+v", report)
	}
}

func writePNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, img); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
