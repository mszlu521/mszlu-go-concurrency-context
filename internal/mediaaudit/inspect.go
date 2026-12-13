package mediaaudit

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
)

func inspect(ctx context.Context, root, path string, maxBytes int64) Asset {
	rel, err := filepath.Rel(root, path)
	asset := Asset{Path: filepath.ToSlash(rel)}
	if err != nil {
		asset.Path = filepath.Base(path)
	}
	if err := ctx.Err(); err != nil {
		asset.Issues = []string{"inspection canceled"}
		return asset
	}
	file, err := os.Open(path)
	if err != nil {
		asset.Issues = []string{"cannot open file"}
		return asset
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		asset.Issues = []string{"cannot read file metadata"}
		return asset
	}
	asset.Bytes = info.Size()
	if info.Size() > maxBytes {
		asset.Issues = append(asset.Issues, "file exceeds max-bytes")
		return asset
	}
	content, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		asset.Issues = append(asset.Issues, "cannot read file")
		return asset
	}
	if int64(len(content)) > maxBytes {
		asset.Issues = append(asset.Issues, "file exceeds max-bytes")
		return asset
	}
	asset.Bytes = int64(len(content))
	config, format, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		asset.Issues = append(asset.Issues, "image cannot be decoded")
		return asset
	}
	if format != "png" && format != "jpeg" {
		asset.Issues = append(asset.Issues, "unsupported decoded image format")
		return asset
	}
	asset.Width, asset.Height = config.Width, config.Height
	if config.Width < 1 || config.Height < 1 {
		asset.Issues = append(asset.Issues, "image dimensions must be positive")
		return asset
	}
	if config.Width > maxPixels/config.Height {
		asset.Issues = append(asset.Issues, "image exceeds max-pixels")
		return asset
	}
	decoded, decodedFormat, err := image.Decode(bytes.NewReader(content))
	if err != nil || decodedFormat != format || decoded.Bounds().Dx() != config.Width || decoded.Bounds().Dy() != config.Height {
		asset.Issues = append(asset.Issues, "image pixel data cannot be decoded")
		return asset
	}
	digest := sha256.Sum256(content)
	asset.SHA256 = hex.EncodeToString(digest[:])
	return asset
}
