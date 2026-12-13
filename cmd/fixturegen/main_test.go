package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCreateFixturesRemovesPartialOutputOnWriteFailure(t *testing.T) {
	parent := t.TempDir()
	target := filepath.Join(parent, "assets")
	wantErr := errors.New("simulated disk write failure")

	err := createFixturesWithWriter(target, func(path string, data []byte, mode os.FileMode) error {
		if filepath.Base(path) == "corrupt.jpg" {
			return wantErr
		}
		return os.WriteFile(path, data, mode)
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("createFixturesWithWriter() error = %v, want %v", err, wantErr)
	}
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial fixture directory remains: stat error = %v", err)
	}
	if _, err := os.Stat(parent); err != nil {
		t.Fatalf("parent directory was removed: %v", err)
	}
}

func TestCreateFixturesRefusesExistingDirectoryWithoutChangingIt(t *testing.T) {
	target := t.TempDir()
	marker := filepath.Join(target, "keep.txt")
	if err := os.WriteFile(marker, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := createFixtures(target); err == nil {
		t.Fatal("createFixtures() unexpectedly accepted an existing target")
	}
	data, err := os.ReadFile(marker)
	if err != nil || string(data) != "keep" {
		t.Fatalf("existing marker changed: data=%q err=%v", data, err)
	}
}
