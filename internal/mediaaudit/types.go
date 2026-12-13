package mediaaudit

import (
	"path/filepath"
	"strings"
)

type Asset struct {
	Path      string   `json:"path"`
	Bytes     int64    `json:"bytes"`
	Width     int      `json:"width,omitempty"`
	Height    int      `json:"height,omitempty"`
	SHA256    string   `json:"sha256,omitempty"`
	Duplicate string   `json:"duplicate_of,omitempty"`
	Issues    []string `json:"issues,omitempty"`
}

const maxPixels = 16_000_000
const maxWorkers = 16
const maxFilesLimit = 100_000

func supported(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".png" || ext == ".jpg" || ext == ".jpeg"
}
