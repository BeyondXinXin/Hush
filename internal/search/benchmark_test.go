package search

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const searchBenchFiles = 100_000

func BenchmarkFileTree(b *testing.B) {
	if os.Getenv("HUSH_SEARCH_BENCH") != "1" {
		b.Skip("set HUSH_SEARCH_BENCH=1 to create the 100k-file fixture")
	}
	root := b.TempDir()
	for group := range searchBenchFiles / 1000 {
		dir := filepath.Join(root, fmt.Sprintf("package-%03d", group))
		if err := os.Mkdir(dir, 0o700); err != nil {
			b.Fatal(err)
		}
		for i := range 1000 {
			name := filepath.Join(dir, fmt.Sprintf("handler-%04d.go", i))
			if err := os.WriteFile(name, []byte("needle\n"), 0o600); err != nil {
				b.Fatal(err)
			}
		}
	}
	b.Run("RunFirstResult", benchmarkRunFirst(root))
}

func benchmarkRunFirst(root string) func(b *testing.B) {
	return func(b *testing.B) {
		query := Query{Pattern: "needle"}
		var elapsed time.Duration
		for b.Loop() {
			ctx, cancel := context.WithCancel(b.Context())
			start := time.Now()
			var first time.Duration
			_, err := Run(ctx, root, query, func(FileResult) {
				if first == 0 {
					first = time.Since(start)
				}
				cancel()
			})
			cancel()
			if !errors.Is(err, context.Canceled) || first == 0 {
				b.Fatalf("first result = %v, Run = %v", first, err)
			}
			elapsed += first
		}
		b.ReportMetric(float64(elapsed.Nanoseconds())/float64(b.N)/1e6, "ms-first/op")
	}
}
