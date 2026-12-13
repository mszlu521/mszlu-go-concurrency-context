package mediaaudit

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/mszlu521/mszlu-go-concurrency-context/internal/batch"
)

// Scan lists supported image files and inspects them with a bounded worker pool.
func Scan(ctx context.Context, inputDir string, workers, maxFiles int, maxBytes int64) ([]Asset, error) {
	if ctx == nil {
		return nil, errors.New("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if maxBytes < 1 {
		return nil, errors.New("max-bytes must be positive")
	}
	if maxBytes > 1<<30 {
		return nil, errors.New("max-bytes must not exceed 1 GiB")
	}
	if workers < 1 || workers > maxWorkers {
		return nil, fmt.Errorf("workers must be between 1 and %d", maxWorkers)
	}
	if maxFiles < 1 || maxFiles > maxFilesLimit {
		return nil, fmt.Errorf("max-files must be between 1 and %d", maxFilesLimit)
	}
	directory, err := os.Open(inputDir)
	if err != nil {
		return nil, fmt.Errorf("read input directory: %w", err)
	}
	defer directory.Close()
	paths := make([]string, 0)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		entries, readErr := directory.ReadDir(256)
		for _, entry := range entries {
			if entry.IsDir() || !supported(entry.Name()) {
				continue
			}
			if len(paths) == maxFiles {
				return nil, fmt.Errorf("input directory exceeds max-files (%d)", maxFiles)
			}
			paths = append(paths, filepath.Join(inputDir, entry.Name()))
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return nil, fmt.Errorf("read input directory entries: %w", readErr)
		}
	}
	sort.Strings(paths)
	return batch.Map(ctx, paths, workers, func(ctx context.Context, path string) (Asset, error) {
		return inspect(ctx, inputDir, path, maxBytes), nil
	})
}
