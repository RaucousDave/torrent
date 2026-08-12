package functions

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

type ResultsExport struct {
	Summary struct {
		TotalRequests int    `json:"total_requests"`
		Success       int    `json:"success"`
		Failure       int    `json:"failure"`
		MinLatency    string `json:"min_latency_ms"`
		MaxLatency    string `json:"max_latency_ms"`
		MeanLatency   string `json:"mean_latency_ms"`
		P50Latency    string `json:"p50_latency_ms"`
		P95Latency    string `json:"p95_latency_ms"`
		P99Latency    string `json:"p99_latency_ms"`
		MinTTFB       string `json:"min_ttfb_ms"`
		MeanTTFB      string `json:"mean_ttfb_ms"`
		MaxTTFB       string `json:"max_ttfb_ms"`
		MinBytes      int    `json:"min_bytes"`
		MeanBytes     int    `json:"mean_bytes"`
		MaxBytes      int    `json:"max_bytes"`
	} `json:"summary"`
	Request []*RequestMetric `json:"requests"`
}

// ProcessAndExportResults aggregates request metrics, logs a human-readable
// summary, and optionally writes the summary as indented JSON.
func ProcessAndExportResults(count int, metrics []*RequestMetric, outputFile string) *ResultsExport {

	successCount := 0
	failureCount := 0

	var latencies []time.Duration
	var ttfbs []time.Duration
	var bytesIn []int

	for _, metric := range metrics {
		if metric.Error != "" || metric.StatusCode == 400 {
			failureCount++
		} else {
			successCount++
			latencies = append(latencies, metric.Latency)
			ttfbs = append(ttfbs, metric.TTFB)
			bytesIn = append(bytesIn, metric.BytesIn)
		}
	}
	minLat, maxLat, meanLat := CalculateDuration(latencies)
	minTtfb, maxTtfb, meanTtfb := CalculateDuration(ttfbs)
	minBytes, maxBytes, meanBytes := CalculateIntStats(bytesIn)
	p50Lat := CalculatePercentile(latencies, 50)
	p95Lat := CalculatePercentile(latencies, 95)
	p99Lat := CalculatePercentile(latencies, 99)

	// Build the serializable export structure.
	export := &ResultsExport{}
	export.Summary.TotalRequests = count
	export.Summary.Success = successCount
	export.Summary.Failure = failureCount
	export.Summary.MinLatency = minLat.String()
	export.Summary.MaxLatency = maxLat.String()
	export.Summary.MeanLatency = meanLat.String()
	export.Summary.P50Latency = p50Lat.String()
	export.Summary.P95Latency = p95Lat.String()
	export.Summary.P99Latency = p99Lat.String()
	export.Summary.MinTTFB = minTtfb.String()
	export.Summary.MeanTTFB = meanTtfb.String()
	export.Summary.MaxTTFB = maxTtfb.String()
	export.Summary.MinBytes = minBytes
	export.Summary.MaxBytes = maxBytes
	export.Summary.MeanBytes = meanBytes

	fmt.Printf(`
		=== Summary ===
		Total Requests: %d
		Success: %d | Failure: %d
		=== Latency Stats ===
		Min:  %v
		Mean: %v
		Max:  %v
		P50: %v
		P95: %v
		P99: %v
		=== Time to First Byte (TTFB) ===
		Min:  %v
		Mean: %v
		Max:  %v
		=== Bytes Received ===
		Min:  %d bytes
		Mean: %d bytes
		Max:  %d bytes
		`,
		count, successCount, failureCount, minLat, meanLat, maxLat, p50Lat, p95Lat, p99Lat, minTtfb, meanTtfb, maxTtfb, minBytes, meanBytes, maxBytes)

	// Export to a file when the caller supplied a path.
	if outputFile != "" {
		jsonData, err := json.MarshalIndent(export, "", "  ")
		if err != nil {
			log.Fatal(err)
		}
		err = os.WriteFile(outputFile, jsonData, 0644)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("Results exported to %s\n", outputFile)
	}

	return export
}
