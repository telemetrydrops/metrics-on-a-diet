package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	// --- Setup: SDK initialization ---
	sdk := InitSDK()

	// --- Setup: Instrument initialization ---
	instruments := InitInstruments(sdk.Registry)

	// --- Measurement: Simulate business activity ---
	RecordMetrics(instruments)

	// --- Benchmark execution ---
	runBenchmark(sdk)
}

func runBenchmark(sdk *SDK) {
	const scrapeCount = 10

	fmt.Println("=== Prometheus Payload Sizes ===")

	totalBytes := 0

	for i := range scrapeCount {
		req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
		w := httptest.NewRecorder()

		sdk.Handler.ServeHTTP(w, req)

		size := sdk.Capture.bytesWritten
		totalBytes += size

		fmt.Printf("Scrape %d: %s bytes\n", i+1, formatNumber(size))
	}

	avgBytes := totalBytes / scrapeCount

	fmt.Println()
	fmt.Println("=== Summary ===")
	fmt.Printf("Total: %s bytes\n", formatNumber(totalBytes))
	fmt.Printf("Average: %s bytes/scrape\n", formatNumber(avgBytes))
}

// formatNumber formats an integer with thousand separators
func formatNumber(n int) string {
	str := fmt.Sprintf("%d", n)
	if len(str) <= 3 {
		return str
	}

	result := ""
	for i, c := range str {
		if i > 0 && (len(str)-i)%3 == 0 {
			result += ","
		}
		result += string(c)
	}
	return result
}
