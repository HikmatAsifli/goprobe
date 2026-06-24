package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/HikmatAsifli/goprobe/internal/output"
	"github.com/HikmatAsifli/goprobe/internal/scanner"
	"github.com/spf13/cobra"
)

var (
	target     string
	ports      string
	workers    int
	timeout    int
	outputFile string
	jsonOutput bool
	verbose    bool
)

var rootCmd = &cobra.Command{
	Use:   "goprobe",
	Short: "Fast and efficient network port scanner",
	Long: `goprobe - A high-performance network scanner written in Go.
Features parallel execution, banner grabbing, and multiple output formats.`,
	Example: `  goprobe -t 192.168.1.1 -p 1-1000
  goprobe -t scanme.nmap.org -p 22,80,443 -w 500
  goprobe -t 10.0.0.0/24 -p 80,443 -o results.json --json`,
	Run: runScan,
}

func init() {
	rootCmd.Flags().StringVarP(&target, "target", "t", "", "Target IP, domain, or CIDR (required)")
	rootCmd.Flags().StringVarP(&ports, "ports", "p", "1-1000", "Port range (e.g., 1-1000, 22,80,443)")
	rootCmd.Flags().IntVarP(&workers, "workers", "w", 200, "Number of concurrent workers")
	rootCmd.Flags().IntVar(&timeout, "timeout", 5, "Timeout in seconds (per connection)")
	rootCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output file (JSON)")
	rootCmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")

	_ = rootCmd.MarkFlagRequired("target")
}

func runScan(cmd *cobra.Command, args []string) {
	if target == "" {
		fmt.Println("[!] Target not specified. Use -t flag.")
		os.Exit(1)
	}

	// Context with cancellation for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signals (Ctrl+C)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n[!] Interrupted. Shutting down...")
		cancel()
	}()

	fmt.Printf("\n%s\n", "╔══════════════════════════════════════════════╗")
	fmt.Printf("║%s║\n", centerText(" GOPROBE v1.0 ", 46))
	fmt.Printf("║%s║\n", centerText(" High-Performance Network Scanner ", 46))
	fmt.Printf("%s\n\n", "╚══════════════════════════════════════════════╝")

	fmt.Printf("[*] Target:     %s\n", target)
	fmt.Printf("[*] Ports:      %s\n", ports)
	fmt.Printf("[*] Workers:    %d\n", workers)
	fmt.Printf("[*] Timeout:    %ds\n", timeout)
	fmt.Printf("[*] Started:    %s\n\n", time.Now().Format("15:04:05"))

	start := time.Now()

	// Create scanner with context
	s := scanner.New(scanner.Config{
		Target:  target,
		Ports:   ports,
		Workers: workers,
		Timeout: time.Duration(timeout) * time.Second,
		Verbose: verbose,
	})

	// Run scan with context
	results, err := s.Scan(ctx)
	if err != nil {
		fmt.Printf("[!] Error: %v\n", err)
		os.Exit(1)
	}

	duration := time.Since(start)

	// Display results
	formatter := output.NewFormatter(jsonOutput, verbose)
	formatter.Display(results, duration)

	// Save to file
	if outputFile != "" {
		if err := output.SaveJSON(outputFile, target, ports, results, duration); err != nil {
			fmt.Printf("[!] File write error: %v\n", err)
		} else {
			fmt.Printf("\n[✓] Results saved: %s\n", outputFile)
		}
	}
}

func centerText(text string, width int) string {
	if len(text) >= width {
		return text
	}
	padding := (width - len(text)) / 2
	return fmt.Sprintf("%*s%s%*s", padding, "", text, width-len(text)-padding, "")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
