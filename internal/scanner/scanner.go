package scanner

import (
	"context"
	"fmt"
	"net"
	"sort"
	"sync"
	"time"

	"github.com/fatih/color"
)

// Config - Scanner configuration
type Config struct {
	Target  string
	Ports   string
	Workers int
	Timeout time.Duration
	Verbose bool
}

// Result - Single port scan result
type Result struct {
	Port      int       `json:"port"`
	Open      bool      `json:"open"`
	Service   string    `json:"service"`
	Banner    string    `json:"banner,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// Scanner - Main scanner structure
type Scanner struct {
	config Config
}

// New - Create new scanner
func New(cfg Config) *Scanner {
	return &Scanner{config: cfg}
}

// Scan - Start scanning process with context support
func (s *Scanner) Scan(ctx context.Context) ([]Result, error) {
	// Parse targets (IP, domain, CIDR)
	targets, err := parseTargets(s.config.Target)
	if err != nil {
		return nil, fmt.Errorf("target parse error: %w", err)
	}

	// Parse ports
	portList, err := parsePorts(s.config.Ports)
	if err != nil {
		return nil, fmt.Errorf("port parse error: %w", err)
	}

	var allResults []Result
	var mu sync.Mutex

	// Scan each target
	for _, target := range targets {
		select {
		case <-ctx.Done():
			return allResults, ctx.Err()
		default:
		}

		results := s.scanTarget(ctx, target, portList)
		mu.Lock()
		allResults = append(allResults, results...)
		mu.Unlock()
	}

	// Sort by port number
	sort.Slice(allResults, func(i, j int) bool {
		return allResults[i].Port < allResults[j].Port
	})

	return allResults, nil
}

func (s *Scanner) scanTarget(ctx context.Context, target string, ports []int) []Result {
	results := make(chan Result, len(ports))
	portQueue := make(chan int, len(ports))

	// Add ports to queue
	for _, p := range ports {
		select {
		case portQueue <- p:
		case <-ctx.Done():
			close(portQueue)
			return nil
		}
	}
	close(portQueue)

	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < s.config.Workers; i++ {
		wg.Add(1)
		go s.worker(ctx, target, portQueue, results, &wg)
	}

	// Collect results (in separate goroutine)
	go func() {
		wg.Wait()
		close(results)
	}()

	var openPorts []Result
	for r := range results {
		select {
		case <-ctx.Done():
			return openPorts
		default:
		}

		if r.Open {
			openPorts = append(openPorts, r)
			green := color.New(color.FgGreen, color.Bold).SprintFunc()
			fmt.Printf("%s Port %-5d OPEN  %-15s %s\n",
				green("[+]"), r.Port, r.Service, r.Banner)
		} else if s.config.Verbose {
			gray := color.New(color.FgHiBlack).SprintFunc()
			fmt.Printf("%s Port %-5d closed\n", gray("[-]"), r.Port)
		}
	}

	return openPorts
}

func (s *Scanner) worker(ctx context.Context, target string, ports <-chan int, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	for port := range ports {
		select {
		case <-ctx.Done():
			return
		default:
		}
		result := s.scanPort(ctx, target, port)
		select {
		case results <- result:
		case <-ctx.Done():
			return
		}
	}
}

func (s *Scanner) scanPort(ctx context.Context, target string, port int) Result {
	result := Result{
		Port:      port,
		Timestamp: time.Now(),
	}

	address := fmt.Sprintf("%s:%d", target, port)

	// Use DialTimeout with context for proper cancellation
	dialer := &net.Dialer{
		Timeout: s.config.Timeout,
	}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return result // Open = false (default)
	}
	defer conn.Close()

	result.Open = true
	result.Service = getServiceName(port)

	// Attempt banner grabbing with timeout
	_ = conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	banner := make([]byte, 1024)
	n, _ := conn.Read(banner)
	if n > 0 {
		result.Banner = string(banner[:n])
	}

	return result
}

func getServiceName(port int) string {
	services := map[int]string{
		20:    "ftp-data", 21: "ftp", 22: "ssh", 23: "telnet",
		25:    "smtp", 53: "dns", 80: "http", 110: "pop3",
		143:   "imap", 443: "https", 445: "smb", 3306: "mysql",
		3389:  "rdp", 5432: "postgresql", 5900: "vnc",
		6379:  "redis", 8080: "http-proxy", 8443: "https-alt",
		9200:  "elasticsearch", 27017: "mongodb",
	}
	if svc, ok := services[port]; ok {
		return svc
	}
	return "unknown"
}
