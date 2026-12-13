package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/mszlu521/mszlu-go-concurrency-context/internal/mediaaudit"
)

func main() {
	inputDir := flag.String("input", "", "directory containing PNG/JPEG assets")
	reportPath := flag.String("report", "", "new JSON report file path")
	workers := flag.Int("workers", 4, "maximum concurrent file inspections")
	maxFiles := flag.Int("max-files", 10000, "maximum supported PNG/JPEG files in the input directory")
	maxBytes := flag.Int64("max-bytes", 10<<20, "maximum permitted size per asset")
	flag.Parse()
	if *inputDir == "" || *reportPath == "" {
		flag.Usage()
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	report, err := mediaaudit.Run(ctx, *inputDir, *reportPath, *workers, *maxFiles, *maxBytes)
	if err != nil {
		fmt.Fprintln(os.Stderr, "audit failed:", err)
		if errors.Is(err, context.Canceled) {
			os.Exit(130)
		}
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(report.Summary); err != nil {
		fmt.Fprintln(os.Stderr, "write summary:", err)
		os.Exit(1)
	}
}
