package blanket

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

//go:embed assets/report.html
var reportTemplate string

type reportData struct {
	Files []FileCoverage
}

func GenerateReport(coverageFile, sourceDir string, w io.Writer) error {
	blocks, err := ParseCoverageFile(coverageFile)
	if err != nil {
		return err
	}

	moduleName, err := ReadModuleName(sourceDir)
	if err != nil {
		return err
	}

	files, err := ResolveFileCoverage(moduleName, sourceDir, blocks)
	if err != nil {
		return err
	}

	data := reportData{Files: files}
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("encoding report data: %w", err)
	}

	injection := "window.COVERAGE_DATA = " + string(jsonBytes) + ";"
	html := strings.Replace(reportTemplate, "/* __DATA__ */", injection, 1)

	_, err = io.WriteString(w, html)
	return err
}
