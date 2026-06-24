<div align="center">

# 🔍 Goprobe

**High-performance concurrent network port scanner written in Go**

[![Go Version](https://img.shields.io/badge/go-1.22+-00ADD8?style=for-the-badge&logo=go)](https://golang.org)
[![CI](https://img.shields.io/github/actions/workflow/status/HikmatAsifli/goprobe/ci.yml?style=for-the-badge&label=CI)](https://github.com/HikmatAsifli/goprobe/actions)
[![License](https://img.shields.io/badge/license-MIT-green?style=for-the-badge)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows-blue?style=for-the-badge)]()

</div>

---

## 📋 Table of Contents

- [Features](#-features)
- [Installation](#-installation)
- [Usage](#-usage)
- [Examples](#-examples)
- [Architecture](#-architecture)
- [Benchmarks](#-benchmarks)
- [Contributing](#-contributing)
- [License](#-license)

---

## ✨ Features

| Feature | Description |
|---------|-------------|
| ⚡ **Concurrent Scanning** | Configurable worker pools for blazing-fast scans |
| 🎯 **Multiple Target Types** | IP address, domain name, or CIDR notation |
| 🔧 **Flexible Ports** | Ranges (`1-1000`), lists (`22,80,443`), or combined |
| 🏷️ **Service Detection** | Automatic service identification for 20+ common ports |
| 📡 **Banner Grabbing** | Retrieve service banners with configurable timeout |
| 📊 **Multiple Outputs** | Pretty console tables or structured JSON export |
| 🛑 **Graceful Shutdown** | `Ctrl+C` ilə təhlükəsiz dayanma (context-based cancellation) |
| 🛡️ **Host Limit** | CIDR skan edərkən maksimum 65536 host limiti |
| 🐳 **Cross-Platform** | Linux, macOS, Windows — single binary deployment |

---

## 🚀 Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/HikmatAsifli/goprobe.git
cd goprobe

# Download dependencies
go mod tidy

# Build
make build        # Linux/macOS
.\build.bat      # Windows
```

### Pre-built Binaries

Download the latest release from the [Releases](https://github.com/HikmatAsifli/goprobe/releases) page.

---

## 📝 Usage

```
goprobe - Fast and efficient network port scanner

Usage:
  goprobe [flags]

Flags:
  -t, --target string    Target IP, domain, or CIDR (required)
  -p, --ports string     Port range (default "1-1000")
  -w, --workers int      Concurrent workers (default 200)
      --timeout int      Connection timeout in seconds (default 5)
  -o, --output string    Save results to JSON file
      --json             Output in JSON format
  -v, --verbose          Show closed ports too
  -h, --help             Show help
```

---

## 💡 Examples

### Single Target Scan

```bash
./goprobe -t scanme.nmap.org -p 1-1000
```

**Output:**
```
╔══════════════════════════════════════════════╗
║                 GOPROBE v1.0                 ║
║       High-Performance Network Scanner       ║
╚══════════════════════════════════════════════╝

[*] Target:     scanme.nmap.org
[*] Ports:      1-1000
[*] Workers:    200
[*] Timeout:    5s
[*] Started:    17:21:57

[+] Port 22    OPEN  ssh             SSH-2.0-OpenSSH_6.6.1p1
[+] Port 80    OPEN  http

══════════════════════════════════════════════════
                  RESULTS
══════════════════════════════════════════════════

PORT     STATUS          SERVICE              BANNER
------------------------------------------------------------
22       OPEN            ssh                  SSH-2.0-OpenSSH...
80       OPEN            http                 -

──────────────────────────────────────────────────
⏱  Duration: 17.59s
📊 Open ports: 2
══════════════════════════════════════════════════
```

### High-Concurrency CIDR Scan

```bash
./goprobe -t 192.168.1.0/24 -p 22,80,443,3306 -w 500
```

### JSON Export

```bash
./goprobe -t target.com -p 1-65535 -o results.json --json
```

### Verbose Mode

```bash
./goprobe -t 10.0.0.1 -p 1-100 -v
```

---

## 🏗️ Architecture

```
goprobe/
├── cmd/netscan/          # Entry point (CLI)
├── internal/
│   ├── scanner/          # Core scanning engine
│   │   ├── scanner.go    # Worker pool & port scanning logic
│   │   ├── ports.go      # Port range parser
│   │   └── targets.go    # IP/CIDR/domain resolver
│   ├── output/           # Result formatting
│   │   ├── formatter.go  # Console table / JSON output
│   │   └── json.go       # JSON serialization
│   ├── banner/           # Banner grabbing
│   │   └── banner.go     # Protocol-specific probes
│   └── utils/            # Utilities
│       └── utils.go      # Helpers & validators
├── .github/workflows/    # CI/CD
├── go.mod
├── Makefile
└── README.md
```

### Key Design Decisions

- **Context-based cancellation** — `Ctrl+C` ilə bütün goroutine-lər dərhal dayanır
- **Worker pool pattern** — Məhdud sayda goroutine ilə minlərlə port skan edilir
- **`DialContext` instead of `DialTimeout`** — Həm timeout, həm də cancellation eyni vaxtda işləyir
- **Mutex-protected output** — Concurrent write race condition aradan qaldırılıb
- **CIDR host limit** — Təsadüfən böyük diapazon skan etmənin qarşısı alınır

---

## 📊 Benchmarks

| Target | Ports | Workers | Duration | Open Ports |
|--------|-------|---------|----------|------------|
| `scanme.nmap.org` | 1-1000 | 200 | ~18s | 2 |
| `192.168.1.0/24` | 22,80,443 | 500 | ~25s | varies |
| `localhost` | 1-65535 | 1000 | ~45s | varies |

> Benchmarks local network şəraitində ölçülüb. Nəticələr şəbəkə sürətindən asılıdır.

---

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the Project
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit your Changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the Branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

---

## 📄 License

Distributed under the MIT License. See [LICENSE](LICENSE) for more information.

---

<div align="center">

**Built with ❤️ by [Hikmat Guliyev](https://github.com/HikmatAsifli)**

</div>
