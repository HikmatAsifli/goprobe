package output

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/HikmatAsifli/goprobe/internal/scanner"
)

// ScanReport - Complete scan report
type ScanReport struct {
	ScanTime  time.Time        `json:"scan_time"`
	Target    string           `json:"target"`
	Ports     string           `json:"ports_scanned"`
	TotalOpen int              `json:"total_open"`
	Duration  float64          `json:"duration_seconds"`
	Results   []scanner.Result `json:"results"`
}

// SaveJSON - Write results to JSON file
func SaveJSON(filename string, target string, ports string, results []scanner.Result, duration time.Duration) error {
	report := ScanReport{
		ScanTime:  time.Now(),
		Target:    target,
		Ports:     ports,
		TotalOpen: len(results),
		Duration:  duration.Seconds(),
		Results:   results,
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("JSON marshal error: %w", err)
	}

	return os.WriteFile(filename, data, 0644)
}

// ToJSON - Convert results to JSON string
func ToJSON(results []scanner.Result) (string, error) {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
