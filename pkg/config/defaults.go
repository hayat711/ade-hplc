package config

import (
	"os"
	"runtime"
)

// getDefaultDataDirs returns platform-specific default data directories
func getDefaultDataDirs() []string {
	switch runtime.GOOS {
	case "windows":
		return getWindowsDefaultDirs()
	case "linux":
		return getLinuxDefaultDirs()
	case "darwin":
		return getMacOSDefaultDirs()
	default:
		return []string{"./data"}
	}
}

// getWindowsDefaultDirs returns common Agilent data paths on Windows
func getWindowsDefaultDirs() []string {
	possiblePaths := []string{
		// ChemStation paths
		"C:\\Chem32\\1\\Data",
		"C:\\ChemStation\\Data",
		"D:\\Chem32\\Data",
		"D:\\Chem32\\1\\Data",
		
		// OpenLab CDS paths
		"C:\\ProgramData\\Agilent\\OpenLab\\Data",
		"C:\\ProgramData\\Agilent\\OpenLabCDS\\Data",
		
		// Enterprise/Network storage
		"D:\\DSData\\DsContent\\contentstore",
		"E:\\Agilent\\Data",
		
		// User-specific paths (Windows 10/11)
		"C:\\Users\\Public\\Documents\\Agilent\\Data",
	}

	var existingPaths []string
	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			existingPaths = append(existingPaths, path)
		}
	}

	// If no paths exist, return the most common defaults
	if len(existingPaths) == 0 {
		return []string{
			"C:\\Chem32\\1\\Data",
			"D:\\DSData\\DsContent\\contentstore",
		}
	}

	return existingPaths
}

// getLinuxDefaultDirs returns default paths for Linux systems
func getLinuxDefaultDirs() []string {
	possiblePaths := []string{
		"/opt/agilent/data",
		"/data/agilent",
		"/mnt/data/agilent",
		"$HOME/agilent/data",
		"./data",
	}

	var existingPaths []string
	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			existingPaths = append(existingPaths, path)
		}
	}

	if len(existingPaths) == 0 {
		return []string{"./data"}
	}

	return existingPaths
}

// getMacOSDefaultDirs returns default paths for macOS systems
func getMacOSDefaultDirs() []string {
	possiblePaths := []string{
		"/Applications/Agilent/Data",
		"/Users/Shared/Agilent/Data",
		"$HOME/Documents/Agilent/Data",
		"./data",
	}

	var existingPaths []string
	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			existingPaths = append(existingPaths, path)
		}
	}

	if len(existingPaths) == 0 {
		return []string{"./data"}
	}

	return existingPaths
}

// GetDefaultChannels returns common detector channel names
func GetDefaultChannels() []string {
	return []string{
		"DAD1A", // Diode Array Detector
		"FID1A", // Flame Ionization Detector
		"TCD1A", // Thermal Conductivity Detector
		"ECD1A", // Electron Capture Detector
		"MSD1",  // Mass Selective Detector
		"RID1A", // Refractive Index Detector
		"FLD1A", // Fluorescence Detector
	}
}

// GetCommonExcludePatterns returns commonly excluded sample patterns
func GetCommonExcludePatterns() []string {
	return []string{
		"wash",
		"bl",
		"blank",
		"system",
		"calibration",
		"prime",
		"purge",
		"equil",
		"equilibration",
	}
}

// DetectorConfig represents configuration for specific detectors
type DetectorConfig struct {
	Name         string
	ChannelName  string
	UnitExpected string
	Description  string
}

// GetSupportedDetectors returns configurations for supported detectors
func GetSupportedDetectors() []DetectorConfig {
	return []DetectorConfig{
		{
			Name:         "DAD",
			ChannelName:  "DAD1A",
			UnitExpected: "mAU",
			Description:  "Diode Array Detector",
		},
		{
			Name:         "FID",
			ChannelName:  "FID1A",
			UnitExpected: "pA",
			Description:  "Flame Ionization Detector",
		},
		{
			Name:         "TCD",
			ChannelName:  "TCD1A",
			UnitExpected: "pA",
			Description:  "Thermal Conductivity Detector",
		},
		{
			Name:         "MSD",
			ChannelName:  "MSD1",
			UnitExpected: "TIC",
			Description:  "Mass Selective Detector",
		},
	}
}