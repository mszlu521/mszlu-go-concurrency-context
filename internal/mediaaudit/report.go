package mediaaudit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type Summary struct {
	Scanned    int `json:"scanned"`
	Valid      int `json:"valid"`
	Invalid    int `json:"invalid"`
	Duplicates int `json:"duplicates"`
}

type Report struct {
	Summary Summary `json:"summary"`
	Assets  []Asset `json:"assets"`
}

func Run(ctx context.Context, inputDir, reportPath string, workers, maxFiles int, maxBytes int64) (Report, error) {
	if ctx == nil {
		return Report{}, errors.New("context must not be nil")
	}
	assets, err := Scan(ctx, inputDir, workers, maxFiles, maxBytes)
	if err != nil {
		return Report{}, err
	}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	report := buildReport(assets)
	if err := writeNewReport(reportPath, report); err != nil {
		return Report{}, err
	}
	return report, nil
}

func buildReport(assets []Asset) Report {
	sort.Slice(assets, func(i, j int) bool { return assets[i].Path < assets[j].Path })
	firstByHash := make(map[string]string, len(assets))
	report := Report{Assets: assets}
	for index := range report.Assets {
		asset := &report.Assets[index]
		report.Summary.Scanned++
		if len(asset.Issues) > 0 {
			report.Summary.Invalid++
			continue
		}
		report.Summary.Valid++
		if first, ok := firstByHash[asset.SHA256]; ok {
			asset.Duplicate = first
			report.Summary.Duplicates++
		} else {
			firstByHash[asset.SHA256] = asset.Path
		}
	}
	return report
}

func writeNewReport(path string, report Report) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".media-audit-*.tmp")
	if err != nil {
		return fmt.Errorf("create report in %s: %w", dir, err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	encoder := json.NewEncoder(tmp)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		tmp.Close()
		return fmt.Errorf("encode report: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("sync report: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close report: %w", err)
	}
	if err := os.Link(tmpPath, path); err != nil {
		return fmt.Errorf("publish report (target must not already exist): %w", err)
	}
	return nil
}

