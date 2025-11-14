package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/muratmirgun/socketeer/internal/config"
	"github.com/muratmirgun/socketeer/internal/generator"
	"github.com/muratmirgun/socketeer/internal/parser"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	generateSrc         string
	generateOut         string
	generateFormat      string
	generateType        string
	generateExamples    bool
	generatePrettyPrint bool
	generateProgress    bool
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate API specifications from Go source annotations",
	Long:  `Scans Go files for REST and WebSocket annotations and generates OpenAPI and WebSocket specifications.`,
	Example: `  socketeer generate --src ./api --out ./docs
  socketeer generate --type rest --format json
  socketeer generate --type websocket --format yaml
  socketeer generate --type both --progress`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runGenerate(cmd, args)
	},
}

func runGenerate(cmd *cobra.Command, args []string) error {
	// Load configuration
	mgr := config.NewManager()
	flags := buildGenerateFlags()
	cfg, err := mgr.Load(flags)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Show progress if enabled
	if generateProgress {
		fmt.Printf("🔍 Scanning Go files in %s...\n", cfg.Parser.SourceDir)
	}

	// Parse source files
	p := parser.NewParser()
	parseResult, err := p.Parse(ctx, parser.ParseConfig{
		SourceDir:       cfg.Parser.SourceDir,
		ExcludePatterns: cfg.Parser.ExcludePatterns,
		IncludePatterns: cfg.Parser.IncludePatterns,
		MaxDepth:        cfg.Parser.MaxDepth,
		Concurrency:     cfg.Parser.Concurrency,
	})
	if err != nil {
		return fmt.Errorf("failed to parse source files: %w", err)
	}

	if generateProgress {
		fmt.Printf("✅ Found %d REST endpoints and %d WebSocket endpoints\n",
			len(parseResult.RESTEndpoints), len(parseResult.WSEndpoints))
	}

	// Generate specifications based on type
	genType := cfg.Generator.Format
	if generateType != "" {
		genType = generateType
	}

	var generatedFiles []string

	switch genType {
	case "openapi", "rest":
		files, err := generateOpenAPI(ctx, parseResult, cfg)
		if err != nil {
			return fmt.Errorf("failed to generate OpenAPI spec: %w", err)
		}
		generatedFiles = append(generatedFiles, files...)

	case "websocket", "ws":
		files, err := generateWebSocket(ctx, parseResult, cfg)
		if err != nil {
			return fmt.Errorf("failed to generate WebSocket spec: %w", err)
		}
		generatedFiles = append(generatedFiles, files...)

	case "both", "all":
		// Generate both OpenAPI and WebSocket specs
		files, err := generateOpenAPI(ctx, parseResult, cfg)
		if err != nil {
			return fmt.Errorf("failed to generate OpenAPI spec: %w", err)
		}
		generatedFiles = append(generatedFiles, files...)

		files, err = generateWebSocket(ctx, parseResult, cfg)
		if err != nil {
			return fmt.Errorf("failed to generate WebSocket spec: %w", err)
		}
		generatedFiles = append(generatedFiles, files...)

	default:
		return fmt.Errorf("invalid generation type: %s (must be openapi, websocket, or both)", genType)
	}

	// Print summary
	if generateProgress {
		fmt.Println("\n✨ Generation complete!")
		fmt.Println("\nGenerated files:")
		for _, file := range generatedFiles {
			fmt.Printf("  📄 %s\n", file)
		}
	}

	return nil
}

func generateOpenAPI(ctx context.Context, parseResult *parser.ParseResult, cfg *config.Config) ([]string, error) {
	if len(parseResult.RESTEndpoints) == 0 {
		if generateProgress {
			fmt.Println("⚠️  No REST endpoints found, skipping OpenAPI generation")
		}
		return nil, nil
	}

	gen := generator.NewOpenAPIGenerator()
	spec, err := gen.Generate(parseResult)
	if err != nil {
		return nil, err
	}

	var files []string
	outputFormat := cfg.Output.Format
	if generateFormat != "" {
		outputFormat = generateFormat
	}

	// Ensure output directory exists
	if err := os.MkdirAll(cfg.Output.Directory, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	// Write YAML
	if outputFormat == "yaml" || outputFormat == "both" {
		yamlPath := filepath.Join(cfg.Output.Directory, cfg.Output.OpenAPIFile)
		if err := writeYAML(yamlPath, spec, cfg.Generator.PrettyPrint); err != nil {
			return nil, fmt.Errorf("failed to write OpenAPI YAML: %w", err)
		}
		files = append(files, yamlPath)
	}

	// Write JSON
	if outputFormat == "json" || outputFormat == "both" {
		jsonFile := changeExtension(cfg.Output.OpenAPIFile, ".json")
		jsonPath := filepath.Join(cfg.Output.Directory, jsonFile)
		if err := writeJSON(jsonPath, spec, cfg.Generator.PrettyPrint); err != nil {
			return nil, fmt.Errorf("failed to write OpenAPI JSON: %w", err)
		}
		files = append(files, jsonPath)
	}

	return files, nil
}

func generateWebSocket(ctx context.Context, parseResult *parser.ParseResult, cfg *config.Config) ([]string, error) {
	if len(parseResult.WSEndpoints) == 0 {
		if generateProgress {
			fmt.Println("⚠️  No WebSocket endpoints found, skipping WebSocket generation")
		}
		return nil, nil
	}

	gen := generator.NewWSSpecGenerator()
	spec, err := gen.Generate(parseResult)
	if err != nil {
		return nil, err
	}

	var files []string
	outputFormat := cfg.Output.Format
	if generateFormat != "" {
		outputFormat = generateFormat
	}

	// Ensure output directory exists
	if err := os.MkdirAll(cfg.Output.Directory, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	// Write YAML
	if outputFormat == "yaml" || outputFormat == "both" {
		yamlPath := filepath.Join(cfg.Output.Directory, cfg.Output.WSSpecFile)
		if err := writeYAML(yamlPath, spec, cfg.Generator.PrettyPrint); err != nil {
			return nil, fmt.Errorf("failed to write WebSocket YAML: %w", err)
		}
		files = append(files, yamlPath)
	}

	// Write JSON
	if outputFormat == "json" || outputFormat == "both" {
		jsonFile := changeExtension(cfg.Output.WSSpecFile, ".json")
		jsonPath := filepath.Join(cfg.Output.Directory, jsonFile)
		if err := writeJSON(jsonPath, spec, cfg.Generator.PrettyPrint); err != nil {
			return nil, fmt.Errorf("failed to write WebSocket JSON: %w", err)
		}
		files = append(files, jsonPath)
	}

	return files, nil
}

func writeYAML(path string, data interface{}, prettyPrint bool) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := yaml.NewEncoder(file)
	if prettyPrint {
		encoder.SetIndent(2)
	}
	defer encoder.Close()

	return encoder.Encode(data)
}

func writeJSON(path string, data interface{}, prettyPrint bool) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	if prettyPrint {
		encoder.SetIndent("", "  ")
	}

	return encoder.Encode(data)
}

func changeExtension(filename, newExt string) string {
	ext := filepath.Ext(filename)
	return filename[:len(filename)-len(ext)] + newExt
}

func buildGenerateFlags() *config.FlagConfig {
	flags := config.NewFlagConfig()

	if generateSrc != "" {
		flags.Parser.SourceDir = &generateSrc
	}
	if generateOut != "" {
		flags.Output.Directory = &generateOut
	}
	if generateFormat != "" {
		flags.Output.Format = &generateFormat
	}
	flags.Generator.IncludeExamples = &generateExamples
	flags.Generator.PrettyPrint = &generatePrettyPrint

	return flags
}

func init() {
	generateCmd.Flags().StringVar(&generateSrc, "src", "", "Source directory to scan for Go files")
	generateCmd.Flags().StringVar(&generateOut, "out", "", "Output directory for generated files")
	generateCmd.Flags().StringVar(&generateFormat, "format", "", "Output format: yaml, json, or both")
	generateCmd.Flags().StringVar(&generateType, "type", "", "Generation type: openapi, websocket, or both")
	generateCmd.Flags().BoolVar(&generateExamples, "examples", true, "Include example payloads in generated specs")
	generateCmd.Flags().BoolVar(&generatePrettyPrint, "pretty", true, "Pretty-print output files")
	generateCmd.Flags().BoolVar(&generateProgress, "progress", true, "Show progress during generation")

	rootCmd.AddCommand(generateCmd)
}
