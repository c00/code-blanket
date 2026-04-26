package blanket

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Block struct {
	StartLine, StartCol int
	EndLine, EndCol     int
	NumStmt, Count      int
}

func ParseCoverageFile(path string) (map[string][]Block, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening coverage file: %w", err)
	}
	defer f.Close()

	result := make(map[string][]Block)
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "mode:") {
			continue
		}
		if line == "" {
			continue
		}

		block, filePath, err := parseLine(line)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: skipping malformed line: %s\n", line)
			continue
		}
		result[filePath] = append(result[filePath], block)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading coverage file: %w", err)
	}

	return result, nil
}

func parseLine(line string) (Block, string, error) {
	// format: filepath:startLine.startCol,endLine.endCol numStmt count
	lastColon := strings.LastIndex(line, ":")
	if lastColon < 0 {
		return Block{}, "", fmt.Errorf("no colon")
	}
	filePath := line[:lastColon]
	rest := line[lastColon+1:]

	parts := strings.Fields(rest)
	if len(parts) != 3 {
		return Block{}, "", fmt.Errorf("expected 3 fields, got %d", len(parts))
	}

	rangeParts := strings.Split(parts[0], ",")
	if len(rangeParts) != 2 {
		return Block{}, "", fmt.Errorf("invalid range")
	}

	startLine, startCol, err := parsePos(rangeParts[0])
	if err != nil {
		return Block{}, "", err
	}
	endLine, endCol, err := parsePos(rangeParts[1])
	if err != nil {
		return Block{}, "", err
	}

	numStmt, err := strconv.Atoi(parts[1])
	if err != nil {
		return Block{}, "", err
	}
	count, err := strconv.Atoi(parts[2])
	if err != nil {
		return Block{}, "", err
	}

	return Block{startLine, startCol, endLine, endCol, numStmt, count}, filePath, nil
}

func parsePos(s string) (int, int, error) {
	dot := strings.IndexByte(s, '.')
	if dot < 0 {
		return 0, 0, fmt.Errorf("invalid position: %s", s)
	}
	line, err := strconv.Atoi(s[:dot])
	if err != nil {
		return 0, 0, err
	}
	col, err := strconv.Atoi(s[dot+1:])
	if err != nil {
		return 0, 0, err
	}
	return line, col, nil
}
