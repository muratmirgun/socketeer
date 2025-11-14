package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/muratmirgun/socketeer/internal/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	configShow     bool
	configValidate bool
	configInit     bool
	configFormat   string
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage Socketeer configuration",
	Long:  `Show, validate, or initialize Socketeer configuration files.`,
	Example: `  socketeer config --show
  socketeer config --validate
  socketeer config --init
  socketeer config --init --format json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runConfig(cmd, args)
	},
}

func runConfig(cmd *cobra.Command, args []string) error {
	// Default to show if no flags specified
	if !configShow && !configValidate && !configInit {
		configShow = true
	}

	if configInit {
		return initConfig()
	}

	if configValidate {
		return validateConfig()
	}

	if configShow {
		return showConfig()
	}

	return nil
}

func initConfig() error {
	// Determine config file path and format
	configFile := ".socketeer.yaml"
	if configFormat == "json" {
		configFile = ".socketeer.json"
	}

	// Check if config file already exists
	if _, err := os.Stat(configFile); err == nil {
		fmt.Printf("⚠️  Configuration file %s already exists\n", configFile)
		fmt.Print("Overwrite? (y/N): ")
		var response string
		fmt.Scanln(&response)
		if response != "y" && response != "Y" {
			fmt.Println("Cancelled")
			return nil
		}
	}

	// Create default configuration
	cfg := config.DefaultConfig()

	// Write configuration file
	var err error
	if configFormat == "json" {
		err = writeConfigJSON(configFile, cfg)
	} else {
		err = writeConfigYAML(configFile, cfg)
	}

	if err != nil {
		return fmt.Errorf("failed to write configuration: %w", err)
	}

	fmt.Printf("✅ Created configuration file: %s\n", configFile)
	fmt.Println("\n💡 Edit this file to customize Socketeer behavior")
	return nil
}

func validateConfig() error {
	// Load configuration
	mgr := config.NewManager()
	cfg, err := mgr.LoadWithoutFlags()
	if err != nil {
		fmt.Printf("❌ Configuration validation failed:\n")
		fmt.Printf("   %v\n", err)
		os.Exit(1)
		return err
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		fmt.Printf("❌ Configuration validation failed:\n")
		fmt.Printf("   %v\n", err)
		os.Exit(1)
		return err
	}

	fmt.Println("✅ Configuration is valid")
	return nil
}

func showConfig() error {
	// Load configuration
	mgr := config.NewManager()
	cfg, err := mgr.LoadWithoutFlags()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Display configuration
	fmt.Println("📋 Current Socketeer Configuration")
	fmt.Println("=" + strings.Repeat("=", 50))
	fmt.Println()

	// Parser configuration
	fmt.Println("Parser:")
	fmt.Printf("  Source Directory:    %s\n", cfg.Parser.SourceDir)
	fmt.Printf("  Exclude Patterns:    %v\n", cfg.Parser.ExcludePatterns)
	fmt.Printf("  Include Patterns:    %v\n", cfg.Parser.IncludePatterns)
	fmt.Printf("  Max Depth:           %d\n", cfg.Parser.MaxDepth)
	fmt.Printf("  Concurrency:         %d\n", cfg.Parser.Concurrency)
	fmt.Println()

	// Generator configuration
	fmt.Println("Generator:")
	fmt.Printf("  Format:              %s\n", cfg.Generator.Format)
	fmt.Printf("  Include Examples:    %t\n", cfg.Generator.IncludeExamples)
	fmt.Printf("  Pretty Print:        %t\n", cfg.Generator.PrettyPrint)
	if len(cfg.Generator.Servers) > 0 {
		fmt.Println("  Servers:")
		for _, srv := range cfg.Generator.Servers {
			fmt.Printf("    - %s (%s)\n", srv.URL, srv.Description)
		}
	}
	fmt.Println()

	// Server configuration
	fmt.Println("Server:")
	fmt.Printf("  Host:                %s\n", cfg.Server.Host)
	fmt.Printf("  Port:                %d\n", cfg.Server.Port)
	fmt.Printf("  Static Directory:    %s\n", cfg.Server.StaticDir)
	fmt.Printf("  Enable CORS:         %t\n", cfg.Server.EnableCORS)
	fmt.Printf("  Enable Playground:   %t\n", cfg.Server.EnablePlayground)
	if cfg.Server.TLS != nil && cfg.Server.TLS.Enabled {
		fmt.Printf("  TLS Enabled:         true\n")
		fmt.Printf("  TLS Cert:            %s\n", cfg.Server.TLS.CertFile)
		fmt.Printf("  TLS Key:             %s\n", cfg.Server.TLS.KeyFile)
	}
	fmt.Println()

	// Output configuration
	fmt.Println("Output:")
	fmt.Printf("  Directory:           %s\n", cfg.Output.Directory)
	fmt.Printf("  OpenAPI File:        %s\n", cfg.Output.OpenAPIFile)
	fmt.Printf("  WebSocket File:      %s\n", cfg.Output.WSSpecFile)
	fmt.Printf("  Format:              %s\n", cfg.Output.Format)
	fmt.Println()

	// Show config file locations
	fmt.Println("Configuration Sources:")

	// Check for project config
	projectConfig := ".socketeer.yaml"
	if _, err := os.Stat(projectConfig); err == nil {
		fmt.Printf("  ✓ Project:           %s\n", projectConfig)
	} else {
		projectConfig = ".socketeer.json"
		if _, err := os.Stat(projectConfig); err == nil {
			fmt.Printf("  ✓ Project:           %s\n", projectConfig)
		} else {
			fmt.Printf("  ✗ Project:           (not found)\n")
		}
	}

	// Check for user config
	homeDir, err := os.UserHomeDir()
	if err == nil {
		userConfig := filepath.Join(homeDir, ".socketeer", "config.yaml")
		if _, err := os.Stat(userConfig); err == nil {
			fmt.Printf("  ✓ User:              %s\n", userConfig)
		} else {
			userConfig = filepath.Join(homeDir, ".socketeer", "config.json")
			if _, err := os.Stat(userConfig); err == nil {
				fmt.Printf("  ✓ User:              %s\n", userConfig)
			} else {
				fmt.Printf("  ✗ User:              (not found)\n")
			}
		}
	}

	// Check for environment variables
	envVars := []string{
		"SOCKETEER_SOURCE_DIR",
		"SOCKETEER_PORT",
		"SOCKETEER_HOST",
		"SOCKETEER_OUTPUT_DIR",
	}
	hasEnvVars := false
	for _, envVar := range envVars {
		if os.Getenv(envVar) != "" {
			if !hasEnvVars {
				fmt.Println("  Environment Variables:")
				hasEnvVars = true
			}
			fmt.Printf("    %s=%s\n", envVar, os.Getenv(envVar))
		}
	}
	if !hasEnvVars {
		fmt.Printf("  ✗ Environment:       (none set)\n")
	}

	fmt.Println()
	fmt.Println("💡 Use 'socketeer config --init' to create a configuration file")
	fmt.Println("💡 Use 'socketeer config --validate' to check configuration validity")

	return nil
}

func writeConfigYAML(path string, cfg *config.Config) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := yaml.NewEncoder(file)
	encoder.SetIndent(2)
	defer encoder.Close()

	return encoder.Encode(cfg)
}

func writeConfigJSON(path string, cfg *config.Config) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(cfg)
}

func init() {
	configCmd.Flags().BoolVar(&configShow, "show", false, "Show current configuration")
	configCmd.Flags().BoolVar(&configValidate, "validate", false, "Validate configuration files")
	configCmd.Flags().BoolVar(&configInit, "init", false, "Initialize configuration file")
	configCmd.Flags().StringVar(&configFormat, "format", "yaml", "Configuration file format (yaml or json)")

	rootCmd.AddCommand(configCmd)
}
