package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/muratmirgun/socketeer/internal/config"
	"github.com/muratmirgun/socketeer/internal/parser"
	"github.com/muratmirgun/socketeer/internal/validator"
	"github.com/spf13/cobra"
)

var (
	validateSrc        string
	validateJSONOutput bool
	validateStrict     bool
)

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate API annotations and specifications",
	Long:  `Validates Go source annotations and generated API specifications for errors and compliance.`,
	Example: `  socketeer validate
  socketeer validate --src ./api
  socketeer validate --json
  socketeer validate --strict`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runValidate(cmd, args)
	},
}

func runValidate(cmd *cobra.Command, args []string) error {
	// Load configuration
	mgr := config.NewManager()
	flags := buildValidateFlags()
	cfg, err := mgr.Load(flags)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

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

	// Validate parse result
	v := validator.New()
	validationErrors, err := v.ValidateSpec(parseResult)
	if err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Count errors by severity
	var errorCount, warningCount, infoCount int
	for _, verr := range validationErrors {
		switch verr.Severity {
		case validator.SeverityError:
			errorCount++
		case validator.SeverityWarning:
			warningCount++
		case validator.SeverityInfo:
			infoCount++
		}
	}

	// Output results
	if validateJSONOutput {
		return outputJSON(validationErrors, errorCount, warningCount, infoCount)
	}

	return outputHuman(validationErrors, errorCount, warningCount, infoCount)
}

func outputJSON(errors []validator.ValidationError, errorCount, warningCount, infoCount int) error {
	type JSONError struct {
		Type     string `json:"type"`
		Severity string `json:"severity"`
		Location struct {
			File   string `json:"file,omitempty"`
			Line   int    `json:"line,omitempty"`
			Column int    `json:"column,omitempty"`
		} `json:"location,omitempty"`
		Field   string `json:"field,omitempty"`
		Message string `json:"message"`
	}

	type JSONOutput struct {
		Valid    bool        `json:"valid"`
		Errors   int         `json:"errors"`
		Warnings int         `json:"warnings"`
		Info     int         `json:"info"`
		Issues   []JSONError `json:"issues"`
	}

	output := JSONOutput{
		Valid:    errorCount == 0,
		Errors:   errorCount,
		Warnings: warningCount,
		Info:     infoCount,
		Issues:   make([]JSONError, 0, len(errors)),
	}

	for _, verr := range errors {
		jsonErr := JSONError{
			Type:    getErrorTypeName(verr.Type),
			Field:   verr.Field,
			Message: verr.Message,
		}

		switch verr.Severity {
		case validator.SeverityError:
			jsonErr.Severity = "error"
		case validator.SeverityWarning:
			jsonErr.Severity = "warning"
		case validator.SeverityInfo:
			jsonErr.Severity = "info"
		}

		if verr.Location.File != "" {
			jsonErr.Location.File = verr.Location.File
			jsonErr.Location.Line = verr.Location.Line
			jsonErr.Location.Column = verr.Location.Column
		}

		output.Issues = append(output.Issues, jsonErr)
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(output); err != nil {
		return fmt.Errorf("failed to encode JSON output: %w", err)
	}

	// Return error if validation failed
	if errorCount > 0 {
		return fmt.Errorf("validation failed with %d error(s)", errorCount)
	}

	return nil
}

func outputHuman(errors []validator.ValidationError, errorCount, warningCount, infoCount int) error {
	if len(errors) == 0 {
		fmt.Println("✅ Validation passed - no issues found")
		return nil
	}

	// Print errors by severity
	if errorCount > 0 {
		fmt.Printf("\n❌ Errors (%d):\n", errorCount)
		for _, verr := range errors {
			if verr.Severity == validator.SeverityError {
				printError(verr)
			}
		}
	}

	if warningCount > 0 {
		fmt.Printf("\n⚠️  Warnings (%d):\n", warningCount)
		for _, verr := range errors {
			if verr.Severity == validator.SeverityWarning {
				printError(verr)
			}
		}
	}

	if infoCount > 0 && validateStrict {
		fmt.Printf("\nℹ️  Info (%d):\n", infoCount)
		for _, verr := range errors {
			if verr.Severity == validator.SeverityInfo {
				printError(verr)
			}
		}
	}

	// Print summary
	fmt.Printf("\n📊 Summary:\n")
	fmt.Printf("   Errors:   %d\n", errorCount)
	fmt.Printf("   Warnings: %d\n", warningCount)
	if validateStrict {
		fmt.Printf("   Info:     %d\n", infoCount)
	}

	// Return error if validation failed
	if errorCount > 0 {
		fmt.Println("\n❌ Validation failed")
		return fmt.Errorf("validation failed with %d error(s)", errorCount)
	} else if warningCount > 0 {
		fmt.Println("\n⚠️  Validation passed with warnings")
	} else {
		fmt.Println("\n✅ Validation passed")
	}

	return nil
}

func printError(verr validator.ValidationError) {
	location := ""
	if verr.Location.File != "" {
		location = fmt.Sprintf(" [%s:%d:%d]", verr.Location.File, verr.Location.Line, verr.Location.Column)
	}

	field := ""
	if verr.Field != "" {
		field = fmt.Sprintf(" (%s)", verr.Field)
	}

	fmt.Printf("  • %s%s%s: %s\n", getErrorTypeName(verr.Type), field, location, verr.Message)
}

func getErrorTypeName(errType validator.ErrorType) string {
	switch errType {
	case validator.ErrorTypeSyntax:
		return "Syntax"
	case validator.ErrorTypeSchema:
		return "Schema"
	case validator.ErrorTypeReference:
		return "Reference"
	case validator.ErrorTypeConstraint:
		return "Constraint"
	case validator.ErrorTypeRequired:
		return "Required"
	case validator.ErrorTypeFormat:
		return "Format"
	default:
		return "Unknown"
	}
}

func buildValidateFlags() *config.FlagConfig {
	flags := config.NewFlagConfig()

	if validateSrc != "" {
		flags.Parser.SourceDir = &validateSrc
	}

	return flags
}

func init() {
	validateCmd.Flags().StringVar(&validateSrc, "src", "", "Source directory to validate")
	validateCmd.Flags().BoolVar(&validateJSONOutput, "json", false, "Output validation results as JSON")
	validateCmd.Flags().BoolVar(&validateStrict, "strict", false, "Enable strict validation (include info messages)")

	rootCmd.AddCommand(validateCmd)
}
