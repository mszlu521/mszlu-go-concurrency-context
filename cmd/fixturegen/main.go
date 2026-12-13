package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
)

func main() {
	out := flag.String("out", "", "new directory for synthetic PNG/JPEG audit fixtures")
	flag.Parse()
	if *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := createFixtures(*out); err != nil {
		fmt.Fprintln(os.Stderr, "create fixtures:", err)
		os.Exit(1)
	}
	fmt.Println("created synthetic fixtures in", *out)
}

func createFixtures(dir string) error {
	return createFixturesWithWriter(dir, os.WriteFile)
}

func createFixturesWithWriter(dir string, writeFile func(string, []byte, os.FileMode) error) (result error) {
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return fmt.Errorf("create parent directories: %w", err)
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		return fmt.Errorf("target directory must not already exist: %w", err)
	}
	created := make([]string, 0, 3)
	defer func() {
		if result == nil {
			return
		}
		for _, path := range created {
			_ = os.Remove(path)
		}
		_ = os.Remove(dir)
	}()

	img := image.NewRGBA(image.Rect(0, 0, 16, 12))
	for y := 0; y < 12; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 12), G: uint8(y * 16), B: 80, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		return fmt.Errorf("encode synthetic PNG: %w", err)
	}
	files := []struct {
		name string
		data []byte
		mode os.FileMode
	}{
		{name: "course-card-a.png", data: encoded.Bytes(), mode: 0o600},
		{name: "course-card-copy.png", data: encoded.Bytes(), mode: 0o600},
		{name: "corrupt.jpg", data: []byte("synthetic invalid image"), mode: 0o600},
	}
	for _, file := range files {
		path := filepath.Join(dir, file.name)
		created = append(created, path)
		if err := writeFile(path, file.data, file.mode); err != nil {
			return fmt.Errorf("write %s: %w", file.name, err)
		}
	}
	return nil
}
