package commands

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/muratmirgun/socketeer/internal/config"
	"github.com/spf13/cobra"
)

var (
	fmtSrc    string
	fmtDryRun bool
	fmtWrite  bool
)

var fmtCmd = &cobra.Command{
	Use:   "fmt",
	Short: "Format annotation comments in Go source files",
	Long:  `Formats and fixes common annotation syntax issues in Go source files.`,
	Example: `  socketeer fmt
  socketeer fmt --src ./api
  socketeer fmt --dry-run
  socketeer fmt --write`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runFmt(cmd, args)
	},
}

func runFmt(cmd *cobra.Command, args []string) error {
	// Load configuration
	mgr := config.NewManager()
	flags := buildFmtFlags()
	cfg, err := mgr.Load(flags)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	var filesFormatted int
	var issuesFixed int

	// Walk through source directory
	err = filepath.WalkDir(cfg.Parser.SourceDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip directories and non-Go files
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		// Check if file should be excluded
		for _, pattern := range cfg.Parser.ExcludePatterns {
			if strings.Contains(path, pattern) {
				return nil
			}
		}

		// Format file
		fixed, err := formatFile(path, fmtDryRun, fmtWrite)
		if err != nil {
			fmt.Printf("⚠️  Error formatting %s: %v\n", path, err)
			return nil // Continue with other files
		}

		if fixed > 0 {
			filesFormatted++
			issuesFixed += fixed
			if fmtDryRun {
				fmt.Printf("📝 Would format %s (%d issues)\n", path, fixed)
			} else if fmtWrite {
				fmt.Printf("✅ Formatted %s (%d issues fixed)\n", path, fixed)
			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to walk directory: %w", err)
	}

	// Print summary
	fmt.Printf("\n📊 Summary:\n")
	fmt.Printf("   Files processed: %d\n", filesFormatted)
	fmt.Printf("   Issues fixed:    %d\n", issuesFixed)

	if fmtDryRun {
		fmt.Println("\n💡 Run with --write to apply changes")
	} else if filesFormatted == 0 {
		fmt.Println("\n✨ All files are already formatted")
	}

	return nil
}

func formatFile(path string, dryRun, write bool) (int, error) {
	// Read file
	content, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}

	// Parse file
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, content, parser.ParseComments)
	if err != nil {
		return 0, err
	}

	// Format annotations
	formatted, issuesFixed := formatAnnotations(file, fset, string(content))

	// Write back if changes were made and write flag is set
	if issuesFixed > 0 && write && !dryRun {
		if err := os.WriteFile(path, []byte(formatted), 0644); err != nil {
			return 0, err
		}
	}

	return issuesFixed, nil
}

func formatAnnotations(file *ast.File, fset *token.FileSet, content string) (string, int) {
	lines := strings.Split(content, "\n")
	issuesFixed := 0

	// Process each comment group
	for _, cg := range file.Comments {
		for _, comment := range cg.List {
			pos := fset.Position(comment.Pos())
			lineIdx := pos.Line - 1

			if lineIdx < 0 || lineIdx >= len(lines) {
				continue
			}

			originalLine := lines[lineIdx]
			formattedLine := formatAnnotationLine(originalLine)

			if originalLine != formattedLine {
				lines[lineIdx] = formattedLine
				issuesFixed++
			}
		}
	}

	return strings.Join(lines, "\n"), issuesFixed
}

func formatAnnotationLine(line string) string {
	trimmed := strings.TrimSpace(line)

	// Skip non-annotation comments
	if !strings.HasPrefix(trimmed, "// @") && !strings.HasPrefix(trimmed, "//@") {
		return line
	}

	// Ensure space after //
	if strings.HasPrefix(trimmed, "//@") {
		trimmed = "// @" + trimmed[3:]
	}

	// Common formatting fixes
	formatted := trimmed

	// Fix spacing around annotation name
	formatted = fixAnnotationSpacing(formatted)

	// Fix common typos
	formatted = fixCommonTypos(formatted)

	// Preserve original indentation
	indent := getIndentation(line)
	return indent + formatted
}

func fixAnnotationSpacing(line string) string {
	// Ensure consistent spacing after annotation markers
	annotations := []string{
		"@WebSocket", "@GET", "@POST", "@PUT", "@PATCH", "@DELETE", "@HEAD", "@OPTIONS",
		"@Route", "@PathParam", "@QueryParam", "@HeaderParam", "@CookieParam",
		"@Body", "@Response", "@Security", "@Summary", "@Description", "@Tags",
		"@Message", "@Send", "@Receive", "@Payload", "@Error", "@Deprecated",
		"@OnConnect", "@OnDisconnect", "@OnError", "@Subprotocol",
		"@ConnectionParam", "@Group", "@URL",
	}

	for _, annotation := range annotations {
		// Fix missing space after annotation
		line = strings.ReplaceAll(line, annotation+"  ", annotation+" ")
		line = strings.ReplaceAll(line, annotation+"\t", annotation+" ")
	}

	return line
}

func fixCommonTypos(line string) string {
	// Fix common typos in annotations
	typos := map[string]string{
		"@Websocket":   "@WebSocket",
		"@websocket":   "@WebSocket",
		"@get":         "@GET",
		"@post":        "@POST",
		"@put":         "@PUT",
		"@patch":       "@PATCH",
		"@delete":      "@DELETE",
		"@pathparam":   "@PathParam",
		"@queryparam":  "@QueryParam",
		"@headerparam": "@HeaderParam",
		"@cookieparam": "@CookieParam",
	}

	for typo, correct := range typos {
		line = strings.ReplaceAll(line, typo, correct)
	}

	return line
}

func getIndentation(line string) string {
	for i, ch := range line {
		if ch != ' ' && ch != '\t' {
			return line[:i]
		}
	}
	return ""
}

// formatSpecFile formats a specification YAML/JSON file
func formatSpecFile(path string, dryRun bool) error {
	// Read file
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	// Determine format
	ext := filepath.Ext(path)
	var formatted []byte

	switch ext {
	case ".yaml", ".yml":
		formatted, err = formatYAML(data)
	case ".json":
		formatted, err = formatJSON(data)
	default:
		return fmt.Errorf("unsupported file format: %s", ext)
	}

	if err != nil {
		return err
	}

	// Write back if not dry run
	if !dryRun {
		if err := os.WriteFile(path, formatted, 0644); err != nil {
			return err
		}
	}

	return nil
}

func formatYAML(data []byte) ([]byte, error) {
	// Simple YAML formatting - ensure consistent indentation
	lines := strings.Split(string(data), "\n")
	var formatted []string

	for _, line := range lines {
		// Trim trailing whitespace
		line = strings.TrimRight(line, " \t")
		formatted = append(formatted, line)
	}

	return []byte(strings.Join(formatted, "\n")), nil
}

func formatJSON(data []byte) ([]byte, error) {
	// Simple JSON formatting - ensure consistent indentation
	var result strings.Builder
	indent := 0
	inString := false
	escape := false

	for i := 0; i < len(data); i++ {
		ch := data[i]

		// Track string state
		if ch == '"' && !escape {
			inString = !inString
		}
		escape = ch == '\\' && !escape

		if inString {
			result.WriteByte(ch)
			continue
		}

		switch ch {
		case '{', '[':
			result.WriteByte(ch)
			indent++
			if i+1 < len(data) && data[i+1] != '}' && data[i+1] != ']' {
				result.WriteByte('\n')
				result.WriteString(strings.Repeat("  ", indent))
			}
		case '}', ']':
			indent--
			if data[i-1] != '{' && data[i-1] != '[' {
				result.WriteByte('\n')
				result.WriteString(strings.Repeat("  ", indent))
			}
			result.WriteByte(ch)
		case ',':
			result.WriteByte(ch)
			result.WriteByte('\n')
			result.WriteString(strings.Repeat("  ", indent))
		case ':':
			result.WriteString(": ")
		case ' ', '\t', '\n', '\r':
			// Skip whitespace
		default:
			result.WriteByte(ch)
		}
	}

	return []byte(result.String()), nil
}

func buildFmtFlags() *config.FlagConfig {
	flags := config.NewFlagConfig()

	if fmtSrc != "" {
		flags.Parser.SourceDir = &fmtSrc
	}

	return flags
}

func init() {
	fmtCmd.Flags().StringVar(&fmtSrc, "src", "", "Source directory to format")
	fmtCmd.Flags().BoolVar(&fmtDryRun, "dry-run", false, "Show what would be formatted without making changes")
	fmtCmd.Flags().BoolVar(&fmtWrite, "write", false, "Write formatting changes to files")

	rootCmd.AddCommand(fmtCmd)
}
