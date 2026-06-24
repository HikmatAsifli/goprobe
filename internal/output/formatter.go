package output

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/fatih/color"
	"github.com/HikmatAsifli/goprobe/internal/scanner"
)

// Formatter - Result formatter
type Formatter struct {
	jsonMode bool
	verbose  bool
	mu       sync.Mutex
}

// NewFormatter - Create new formatter
func NewFormatter(json, verbose bool) *Formatter {
	return &Formatter{
		jsonMode: json,
		verbose:  verbose,
	}
}

// Display - Display results on screen
func (f *Formatter) Display(results []scanner.Result, duration time.Duration) {
	if f.jsonMode {
		f.displaySummary(results, duration)
		return
	}
	f.displayTable(results, duration)
}

func (f *Formatter) displaySummary(results []scanner.Result, duration time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()

	fmt.Printf("\n%s\n", "══════════════════════════════════════════════════")
	fmt.Printf("Scan completed: %.2f seconds\n", duration.Seconds())
	fmt.Printf("Total open ports: %d\n", len(results))
}

func (f *Formatter) displayTable(results []scanner.Result, duration time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()

	cyan := color.New(color.FgCyan, color.Bold).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()

	fmt.Printf("\n%s\n", "══════════════════════════════════════════════════")
	fmt.Printf("%s\n", cyan("                  RESULTS"))
	fmt.Printf("%s\n", "══════════════════════════════════════════════════")

	if len(results) == 0 {
		red := color.New(color.FgRed, color.Bold).SprintFunc()
		fmt.Printf("\n%s No open ports found\n\n", red("✗"))
	} else {
		fmt.Printf("\n%-8s %-15s %-20s %s\n", "PORT", "STATUS", "SERVICE", "BANNER")
		fmt.Printf("%s\n", strings.Repeat("-", 60))

		for _, r := range results {
			status := color.New(color.FgGreen, color.Bold).Sprint("OPEN")
			banner := r.Banner
			if len(banner) > 30 {
				banner = banner[:27] + "..."
			}
			if banner == "" {
				banner = "-"
			}

			fmt.Printf("%-8d %-15s %-20s %s\n", r.Port, status, r.Service, banner)
		}
	}

	fmt.Printf("\n%s\n", "──────────────────────────────────────────────────")
	fmt.Printf("⏱  Duration: %s\n", yellow(fmt.Sprintf("%.2fs", duration.Seconds())))
	fmt.Printf("📊 Open ports: %s\n", yellow(fmt.Sprintf("%d", len(results))))
	fmt.Printf("%s\n\n", "══════════════════════════════════════════════════")
}
