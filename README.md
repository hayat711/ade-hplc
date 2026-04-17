# ADE - Agilent Data Extractor

[![Go Version](https://img.shields.io/badge/Go-1.24-blue.svg)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**ADE** is a high-performance, modular Go library and CLI tool designed for extracting peak and time-series chromatographic data from Agilent HPLC instrument files (ChemStation/OpenLab CDS).

---

## Table of Contents

- [Overview](#overview)
- [Key Features](#key-features)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [Project Structure](#project-structure)
- [Usage](#usage)
- [Configuration](#configuration)
- [Output Formats](#output-formats)
- [API Reference](#api-reference)
- [Development](#development)
- [Testing](#testing)
- [Performance](#performance)
- [Contributing](#contributing)
- [License](#license)

---

## Overview

ADE processes Agilent HPLC data bundles that contain:

- **`.dx` files** (ACMD - Injection Metadata): ZIP archives containing:
  - `injection.acmd`: XML with signal/channel information
  - `*.CH`: Binary channel data files with chromatogram traces

- **`.rx` files** (ACAML - Integration Results): ZIP archives containing:
  - `Base/InjectionACAML`: XML with peak integration results

The tool matches `.dx`/`.rx` file pairs, extracts chromatogram data from `.CH` files, and associates peak information from integration results.

---

## Key Features

| Feature | Description |
|---------|-------------|
| **Multi-Format Output** | Export data as CBOR, JSON, CSV, or MOCCA2-compatible format |
| **Concurrent Processing** | Worker pool with configurable parallelism for high throughput |
| **Channel Filtering** | Extract specific detector channels (e.g., DAD1A, DAD1B) |
| **Sample Classification** | Automatic detection of blanks, washes, and sample runs |
| **Manual Integration Detection** | Identifies and separates manually integrated injections |
| **Cross-Platform** | Runs on Windows, Linux, and macOS |
| **Library + CLI** | Use as a standalone tool or embed in your application |
| **Well-Tested** | Unit tests with CBOR/JSON round-trip validation |

---

## Installation

### Prerequisites

- Go 1.24 or higher
- Git

### Install CLI Tool

```bash
# From source
git clone https://github.com/hayat711/ade.git
cd ade
make build
sudo make install   # or: go install ./cmd/ade

# Via go install
go install github.com/hayat711/ade/cmd/ade@latest
```

### Install as Library

```bash
go get github.com/hayat711/ade
```

---

## Quick Start

### CLI Usage

```bash
# Basic extraction
ade -datadir "C:\Chem32\1\Data" -output ./results

# With verbose output
ade -datadir "./test/fixtures" -output ./output -verbose

# Specify formats
ade -datadir "./data" -output ./output -formats json,csv,mocca2

# Use custom config
ade -config myconfig.json
```

### Library Usage

```go
package main

import (
    "log"
    "github.com/hayat711/ade/pkg/config"
    "github.com/hayat711/ade/pkg/extractor"
)

func main() {
    cfg := config.New()
    cfg.SetDataDir("C:\\Chem32\\1\\Data")
    cfg.OutputDir = "./output"
    cfg.OutputFormats = []string{"json", "csv"}
    
    ext := extractor.New(cfg)
    stats, err := ext.Run()
    if err != nil {
        log.Fatal(err)
    }
    
    log.Printf("Extracted %d files in %.2f sec", 
        stats.FilesExtracted, elapsed.Seconds())
}
```

---

## Project Structure

```
ade/
├── cmd/
│   └── ade/
│       └── main.go              # CLI entry point
│
├── pkg/                          # Public API packages
│   ├── config/                  # Configuration management
│   │   ├── config.go            # Config struct and methods
│   │   └── defaults.go          # Default configuration values
│   │
│   ├── parser/                  # File format parsers
│   │   ├── ch/                  # .CH binary parser (format 179)
│   │   │   ├── parser.go        # Main parser implementation
│   │   │   ├── validator.go     # Data validation
│   │   │   └── stats.go         # Statistical calculations
│   │   ├── dx/                  # .dx ACMD parser
│   │   │   └── parser.go        # ZIP/XML parsing for ACMD
│   │   └── rx/                  # .rx ACAML parser
│   │       └── parser.go        # ZIP/XML parsing for ACAML
│   │
│   ├── extractor/              # Core extraction engine
│   │   ├── extractor.go        # Main extraction orchestrator
│   │   ├── walker.go           # Directory/file discovery
│   │   ├── matcher.go         # .dx/.rx pair matching
│   │   └── worker.go           # Worker pool management
│   │
│   ├── output/                 # Output writers
│   │   ├── writer.go          # Multi-format writer
│   │   ├── formats.go         # Format handling
│   │   ├── cbor.go            # CBOR serialization
│   │   ├── json.go            # JSON serialization
│   │   └── csv.go             # CSV export
│   │
│   ├── models/                # Data structures
│   │   ├── model.go           # Core models (CHData, Peak, OutputData)
│   │   ├── output.go         # Output-specific structures
│   │   ├── metadata.go       # Metadata structures
│   │   └── injection.go      # Injection-related models
│   │
│   └── ui/                    # CLI UI components
│       ├── banner.go          # ASCII banner
│       ├── colors.go          # Color utilities
│       └── progress.go        # Progress display
│
├── internal/
│   └── version/
│       └── version.go         # Version information
│
├── test/
│   ├── fixtures/              # Test data files
│   ├── integration/           # Integration tests
│   └── generate_fixtures.go  # Test data generator
│
├── scripts/                   # Utility scripts
│   ├── load_cbor.py          # Python CBOR loader
│   └── process_mocca2.py     # MOCCA2 processor
│
├── go.mod                     # Go module definition
├── go.sum                     # Dependency checksums
├── Makefile                   # Build automation
├── README.md                  # This file
└── config.json               # Default configuration
```

---


## System Architecture

![system architecture](/system_architecture.png)

## Usage

### Command-Line Options

| Flag | Description | Default |
|------|-------------|---------|
| `-config` | Path to configuration file | `config.json` |
| `-datadir` | Override data directory | (from config) |
| `-output` | Override output directory | `output` |
| `-formats` | Output formats (cbor,json,csv,mocca2) | (from config) |
| `-workers` | Number of concurrent workers (0=auto) | CPU count |
| `-verbose` | Enable verbose logging | false |
| `-version` | Show version information | - |

### Example Commands

```bash
# Run with test data
make demo

# Quick test
make quick-test

# Full extraction with verbose output
ade -datadir "./data" -output "./results" -verbose -workers 8
```

---

## Configuration

Create a `config.json` file:

```json
{
  "data_dirs": [
    "C:\\Chem32\\1\\Data"
  ],
  "output_dir": "output",
  "output_formats": ["cbor", "json", "csv", "mocca2"],
  "channel_filter": "DAD1A",
  "exclude_pattern": ["wash", "bl", "blank"],
  "max_workers": 8
}
```

### Configuration Fields

| Field | Type | Description |
|-------|------|-------------|
| `data_dirs` | `[]string` | Directories to scan for data files |
| `output_dir` | `string` | Output directory for extracted data |
| `output_formats` | `[]string` | Output formats: `cbor`, `json`, `csv`, `mocca2` |
| `channel_filter` | `string` | Detector channel to extract (e.g., `DAD1A`) |
| `exclude_pattern` | `[]string` | Sample name patterns to exclude |
| `max_workers` | `int` | Concurrent worker count (0 = auto) |

---

## Output Formats

### CBOR (Binary)

Compact binary format using [RFC 8949 CBOR](https://tools.ietf.org/html/rfc8949). Ideal for storage and high-performance applications.

```go
data, _ := output.ReadCBOR("sample.cbor")
```

### JSON

Human-readable format with structured metadata.

```json
{
  "x": {
    "name": "Sample1",
    "date": "14-May-25, 16:40:20",
    "method": "Gradient_5min",
    "signal": "DAD1A,Sig=230,4  Ref=off",
    "unit": "mAU",
    "data": [
      {"time": 0.0, "intensity": 0.5},
      {"time": 0.1, "intensity": 0.8}
    ]
  },
  "y": [
    {"begin_time": 1.2, "end_time": 2.5},
    {"begin_time": 3.8, "end_time": 4.2}
  ]
}
```

### CSV

Multi-file CSV export with separate files for metadata, chromatogram, and peaks.

### MOCCA2

Compatibility format for the MOCCA2 processing pipeline with:
- Separate time/intensity arrays
- Extracted wavelength from signal metadata
- Sample classification (sample/blank/wash)
- ISO 8601 acquisition timestamps

---

## API Reference

### config Package

```go
// Create new configuration with defaults
cfg := config.New()

// Load from file (creates default if not exists)
cfg, err := config.LoadOrCreate("config.json")

// Load from specific file
cfg, err := config.LoadFromFile("config.json")

// Modify configuration
cfg.SetDataDir("/path/to/data")
cfg.OutputDir = "./output"
cfg.OutputFormats = []string{"json", "csv"}
cfg.MaxWorkers = 8

// Validate
err := cfg.Validate()

// Save configuration
err = cfg.SaveToFile("config.json")
```

### extractor Package

```go
// Create extractor
ext := extractor.New(cfg)

// Enable verbose output
ext.SetVerbose(true)

// Run extraction
stats, err := ext.Run()

// Access statistics
fmt.Printf("Files extracted: %d\n", stats.FilesExtracted)
fmt.Printf("Errors: %d\n", stats.Errors)
```

### parser/ch Package

```go
import "github.com/hayat711/ade/pkg/parser/ch"

// Parse .CH binary file
parser := ch.New()
chData, err := parser.Parse(fileData)

// Calculate statistics
stats := ch.CalculateStatistics(chData)
fmt.Printf("Data points: %d\n", stats.DataPoints)
fmt.Printf("Max intensity: %.2f %s\n", stats.MaxIntensity, chData.Unit)

// Interpolate at specific time
intensity, err := ch.Interpolate(chData, 5.5) // at 5.5 minutes

// Validate data
err = ch.Validate(chData)
```

### parser/dx Package

```go
import "github.com/hayat711/ade/pkg/parser/dx"

// Parse ACMD from ZIP
parser := dx.New()
acmd, err := parser.ParseFromZip(zipReader)

// Find signal by channel
signal, err := dx.FindSignalByChannel(acmd, "DAD1A")

// Get trace ID
traceID, err := dx.GetTraceID(acmd, "DAD1A")

// List all channels
channels := dx.ListChannels(acmd)
```

### parser/rx Package

```go
import "github.com/hayat711/ade/pkg/parser/rx"

// Parse ACAML from ZIP
parser := rx.New()
acaml, err := parser.ParseFromZip(zipReader)

// Extract peaks
peaks := rx.ExtractPeaks(acaml)

// Check for manual integration
hasManual := rx.HasManualIntegration(acaml)

// Get peak count
count := rx.GetPeakCount(acaml)
```

### output Package

```go
import "github.com/hayat711/ade/pkg/output"

// Create writer
writer := output.New("./output")

// Write in specific format
err := writer.Write(data, "sample1", "json")

// Write in multiple formats
err = writer.WriteMultiple(data, "sample1", []string{"cbor", "json", "csv"})

// Read back
data, err := output.ReadJSON("output/sample1.json")
data, err := output.ReadCBOR("output/sample1.cbor")

// Format conversion
err = output.CBORToJSON("input.cbor", "output.json")
```

---

## Development

### Build Commands

```bash
make build           # Build for current platform
make build-all      # Build for all platforms
make deps           # Download dependencies
make install        # Install to $GOPATH/bin
```

### Code Quality

```bash
make fmt            # Format code (go fmt)
make vet            # Run go vet
make lint           # Run golangci-lint
make check          # fmt + vet + lint + test
```

### Generate Test Data

```bash
make build-testgen      # Build test data generator
make generate-testdata  # Generate synthetic test data
```

---

## Testing

```bash
# Run all tests
make test

# Run with coverage report
make test-coverage

# Run benchmarks
make benchmark

# Generate test data and run full suite
make test-with-data

# Quick test
make quick-test
```

### Test Structure

- **Unit Tests**: Individual package tests with mocking
- **Integration Tests**: End-to-end extraction tests
- **Round-Trip Tests**: CBOR/JSON encode/decode validation
- **Benchmarks**: Performance profiling tests

---

## Performance

| Metric | Value |
|--------|-------|
| **File Scanning** | ~50,000 files/second |
| **Extraction Rate** | 20-50 files/second (parallel) |
| **Memory Usage** | 50-200 MB typical |
| **Scalability** | Linear with CPU cores |

Performance scales linearly with available CPU cores. Configure `max_workers` for optimal throughput.

---

## Contributing

Contributions are welcome! Please follow these steps:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/your-feature`)
3. Commit your changes (`git commit -am 'Add new feature'`)
4. Push to the branch (`git push origin feature/your-feature`)
5. Create a Pull Request

Please ensure all tests pass and code is properly formatted before submitting.

---

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

## References

- [Agilent ChemStation Documentation](https://www.agilent.com)
- [OpenLab CDS Documentation](https://www.agilent.com)
- [Go Documentation](https://golang.org/doc/)
- [CBOR RFC 8949](https://tools.ietf.org/html/rfc8949)

---

## Support

- **Issues**: [GitHub Issues](https://github.com/hayat711/ade/issues)
- **Documentation**: [pkg.go.dev](https://pkg.go.dev/github.com/hayat711/ade)
