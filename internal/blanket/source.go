package blanket

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type LineState int

const (
	Neutral   LineState = iota
	Covered             // 1
	Uncovered           // 2
)

type Line struct {
	Number int
	Text   string
	State  LineState
}

type FileCoverage struct {
	Path       string
	ShortPath  string
	Lines      []Line
	Statements int
	Covered    int
}

func ReadModuleName(sourceDir string) (string, error) {
	modPath := filepath.Join(sourceDir, "go.mod")
	f, err := os.Open(modPath)
	if err != nil {
		return "", fmt.Errorf("go.mod not found in source directory %s: %w", sourceDir, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module ")), nil
		}
	}
	return "", fmt.Errorf("no module declaration found in %s", modPath)
}

func ResolveFileCoverage(moduleName, sourceDir string, blocks map[string][]Block) ([]FileCoverage, error) {
	var results []FileCoverage
	skipped := 0

	for filePath, fileBlocks := range blocks {
		if !strings.HasPrefix(filePath, moduleName+"/") && filePath != moduleName {
			skipped++
			continue
		}

		shortPath := strings.TrimPrefix(filePath, moduleName+"/")
		if shortPath == filePath {
			shortPath = ""
		}

		absFilePath := filepath.Join(sourceDir, filepath.FromSlash(shortPath))
		lines, err := readLines(absFilePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: cannot read %s: %v\n", absFilePath, err)
		}

		fc := FileCoverage{
			Path:      filePath,
			ShortPath: shortPath,
			Lines:     applyBlocks(lines, fileBlocks),
		}

		for _, b := range fileBlocks {
			fc.Statements += b.NumStmt
			if b.Count > 0 {
				fc.Covered += b.NumStmt
			}
		}

		results = append(results, fc)
	}

	if skipped > 0 {
		fmt.Fprintf(os.Stderr, "warning: skipped %d file(s) not matching module %q\n", skipped, moduleName)
	}

	if len(results) == 0 && len(blocks) > 0 {
		// Surface the paths seen so user can diagnose mismatch
		var sample []string
		for k := range blocks {
			sample = append(sample, k)
			if len(sample) >= 3 {
				break
			}
		}
		return nil, fmt.Errorf("no files matched module %q — coverage paths seen: %v\n(use -s to point at the correct source directory)", moduleName, sample)
	}

	return results, nil
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func applyBlocks(lines []string, blocks []Block) []Line {
	result := make([]Line, len(lines))
	for i, text := range lines {
		result[i] = Line{Number: i + 1, Text: text, State: Neutral}
	}

	for _, b := range blocks {
		start := b.StartLine - 1
		end := b.EndLine - 1
		if start < 0 {
			start = 0
		}
		if end >= len(result) {
			end = len(result) - 1
		}
		for i := start; i <= end; i++ {
			if b.Count > 0 {
				result[i].State = Covered
			} else if result[i].State == Neutral {
				result[i].State = Uncovered
			}
		}
	}

	return result
}
