package blanket

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var Version = "1.0.1"

var sourcesFlag string
var outputFlag string

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(Version)
	},
}

var rootCmd = &cobra.Command{
	Use:   "blanket [coverage-file]",
	Short: "Generate an HTML coverage report from a Go coverage file",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		coverageFile := "./coverage.out"
		if len(args) == 1 {
			coverageFile = args[0]
		}

		absPath, err := filepath.Abs(coverageFile)
		if err != nil {
			return fmt.Errorf("resolving coverage file path: %w", err)
		}
		coverageFile = absPath

		if _, err := os.Stat(coverageFile); err != nil {
			return fmt.Errorf("coverage file not found: %s\n(run 'go test -coverprofile=coverage.out ./...' to generate it)", coverageFile)
		}

		sourceDir := filepath.Dir(coverageFile)
		if sourcesFlag != "" {
			sourceDir, err = filepath.Abs(sourcesFlag)
			if err != nil {
				return fmt.Errorf("resolving sources path: %w", err)
			}
			if _, err := os.Stat(sourceDir); err != nil {
				return fmt.Errorf("sources directory not found: %s", sourceDir)
			}
		}

		out := os.Stdout
		if outputFlag != "" {
			f, err := os.Create(outputFlag)
			if err != nil {
				return fmt.Errorf("creating output file: %w", err)
			}
			defer f.Close()
			out = f
		}

		return GenerateReport(coverageFile, sourceDir, out)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVarP(&sourcesFlag, "sources", "s", "", "source directory (defaults to directory of coverage file)")
	rootCmd.Flags().StringVarP(&outputFlag, "output", "o", "", "output file (defaults to stdout)")
	rootCmd.AddCommand(versionCmd)
}
