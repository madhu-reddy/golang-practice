package main

import (
	"fmt"
	"os"
	"time"

	_ "github.com/joho/godotenv/autoload"

	"packages-test/pkg/config"
	"packages-test/pkg/version"
)

const commandName = "packages-test"

// ExtraConfig holds SnipeIT-specific configuration
type ExtraConfig struct {
	SnipeIT struct {
		BaseURL  string        `conf:"env:SNIPEIT_BASE_URL"`
		APIToken string        `conf:"env:SNIPEIT_API_TOKEN"`
		Timeout  time.Duration `conf:"default:30s,env:SNIPEIT_TIMEOUT"`
	}
}

func main() {
	cfg, showVersion, extra, err := config.LoadServerConfigWith[ExtraConfig](commandName, "v"+version.Version)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}
	if showVersion {
		fmt.Println(version.GetVersionString(commandName))
		os.Exit(0)
	}

	// Validate required config
	if extra.SnipeIT.BaseURL == "" {
		fmt.Fprintf(os.Stderr, "SNIPEIT_BASE_URL is required\n")
		os.Exit(2)
	}
	if extra.SnipeIT.APIToken == "" {
		fmt.Fprintf(os.Stderr, "SNIPEIT_API_TOKEN is required\n")
		os.Exit(2)
	}

	// Print loaded config
	fmt.Println("=== Server Config ===")
	fmt.Printf("LogLevel: %s\n", cfg.LogLevel)
	fmt.Printf("Verbose:  %v\n", cfg.Verbose)

	fmt.Println("\n=== SnipeIT Config ===")
	fmt.Printf("BaseURL:  %s\n", extra.SnipeIT.BaseURL)
	fmt.Printf("APIToken: %s\n", extra.SnipeIT.APIToken)
	fmt.Printf("Timeout:  %s\n", extra.SnipeIT.Timeout)

}
