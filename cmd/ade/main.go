package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/hayat711/ade/pkg/config"
	"github.com/hayat711/ade/pkg/extractor"
	"github.com/hayat711/ade/pkg/models"
)

const VERSION = "2.0.0"

var (
	configPath = flag.String("config", "config.json", "Path to configuration file")
	outputDir  = flag.String("output", "", "Override output directory")
	formats    = flag.String("formats", "", "Override output formats (comma-separated: cbor,json,csv)")
	dataDir    = flag.String("datadir", "", "Override data directory")
	workers    = flag.Int("workers", 0, "Number of concurrent workers (0 = auto)")
	verbose    = flag.Bool("verbose", false, "Enable verbose logging")
	version    = flag.Bool("version", false, "Show version information")
)

func main() {
	flag.Parse()

	printBanner()

	if *version {
		printVersion()
		return
	}

	// Load configuration
	cfg, err := config.LoadOrCreate(*configPath)
	if err != nil {
		color.Red("❌ Error loading configuration: %v", err)
		os.Exit(1)
	}

	// Apply command-line overrides
	applyOverrides(cfg)

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		color.Red("❌ Configuration validation failed: %v", err)
		os.Exit(1)
	}

	// Print configuration
	printConfig(cfg)

	// Create output directory
	if err := os.MkdirAll(cfg.OutputDir, 0755); err != nil {
		color.Red("❌ Failed to create output directory: %v", err)
		os.Exit(1)
	}

	// Start extraction
	color.Cyan("\n🔍 Starting data extraction...")
	startTime := time.Now()
	
	ext := extractor.New(cfg)
	
	// ✨ NEW: Enable verbose mode if requested
	if *verbose {
		ext.SetVerbose(true)
	}
	
	stats, err := ext.Run()
	if err != nil {
		color.Red("❌ Extraction failed: %v", err)
		os.Exit(1)
	}

	// Print results
	duration := time.Since(startTime)
	printResults(cfg, stats, duration)
}

func printBanner() {
	banner := `
╔═══════════════════════════════════════════════════════╗
║                                                       ║
║   █████╗ ██████╗ ███████╗                             ║
║  ██╔══██╗██╔══██╗██╔════╝                             ║
║  ███████║██║  ██║█████╗                               ║
║  ██╔══██║██║  ██║██╔══╝                               ║
║  ██║  ██║██████╔╝███████╗                             ║
║  ╚═╝  ╚═╝╚═════╝ ╚══════╝                             ║
║                                                       ║
║  Agilent Data Extractor - Next Generation             ║
║  High-Performance HPLC Data Processing                ║
║                                                       ║
╚═══════════════════════════════════════════════════════╝
`
	color.Cyan(banner)
}

func printVersion() {
	fmt.Printf("ADE (Agilent Data Extractor) version %s\n", VERSION)
	fmt.Printf("Go version: %s\n", runtime.Version())
	fmt.Printf("OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
}

func applyOverrides(cfg *config.Config) {
	if *outputDir != "" {
		cfg.OutputDir = *outputDir
	}
	if *formats != "" {
		cfg.OutputFormats = splitFormats(*formats)
	}
	if *dataDir != "" {
		cfg.SetDataDir(*dataDir)
	}
	if *workers > 0 {
		cfg.MaxWorkers = *workers
	}
}

func printConfig(cfg *config.Config) {
	color.Cyan("\n📋 Configuration:")
	fmt.Printf("  Data Directories: %v\n", cfg.DataDirs)
	fmt.Printf("  Output Directory: %s\n", cfg.OutputDir)
	fmt.Printf("  Output Formats: %v\n", cfg.OutputFormats)
	fmt.Printf("  Channel Filter: %s\n", cfg.ChannelFilter)
	fmt.Printf("  Exclude Patterns: %v\n", cfg.ExcludePattern)
	fmt.Printf("  Max Workers: %d\n", cfg.MaxWorkers)
}

func printResults(cfg *config.Config, stats *models.ExtractionStats, duration time.Duration) {
	color.Cyan("\n" + strings.Repeat("═", 55))
	color.Cyan("📊 Extraction Results")
	color.Cyan(strings.Repeat("═", 55) + "\n")

	fmt.Printf("  Files Scanned:    %s\n", color.CyanString("%d", stats.FilesScanned))
	fmt.Printf("  Bundles Found:    %s\n", color.GreenString("%d", stats.BundlesFound))
	fmt.Printf("  Pairs Matched:    %s\n", color.GreenString("%d", stats.PairsMatched))
	fmt.Printf("  Files Extracted:  %s\n", color.GreenString("%d", stats.FilesExtracted))

	if stats.Errors > 0 {
		fmt.Printf("  Errors:           %s\n", color.RedString("%d", stats.Errors))
	} else {
		fmt.Printf("  Errors:           %s\n", color.GreenString("0"))
	}

	fmt.Printf("  Duration:         %s\n", color.YellowString("%s", duration.Round(time.Millisecond)))

	if duration.Seconds() > 0 {
		rate := float64(stats.FilesExtracted) / duration.Seconds()
		fmt.Printf("  Extraction Rate:  %s\n", color.MagentaString("%.2f files/sec", rate))
	}

	color.Cyan("\n" + strings.Repeat("═", 55))

	if stats.FilesExtracted > 0 {
		color.Green("\n✅ Extraction completed successfully!")
		color.Green("📁 Output files saved to: %s\n", cfg.OutputDir)
	} else {
		color.Yellow("\n⚠️  No files were extracted. Check your configuration and data directories.")
	}
}

func splitFormats(s string) []string {
	var result []string
	parts := strings.Split(s, ",")
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}