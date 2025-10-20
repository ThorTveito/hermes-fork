package paths

import (
	"os"
)

// To check if it ran in a docker environment for proper output directory resolution

func ResolveOutputDir() string {
	outputDir := os.Getenv("OUTPUT_DIR")
	if outputDir == "" {
		// Default fallback
		if _, err := os.Stat("/.dockerenv"); err == nil {
			return "/app/output"
		}
		return "output"
	}
	return outputDir
}
