# Code Blanket

Generate a nice HTML coverage report from Go test coverage files.

## Install

```sh
# Globally
go install github.com/c00/code-blanket/cmd/blanket@latest
blanket -o report.html

# As a tool
go get -tool github.com/c00/code-blanket/cmd/blanket
go tool blanket -o report.html
```

## Usage

```sh
# Use ./coverage.out, source dir = same folder
blanket

# Specify coverage file (source dir = directory of that file)
blanket /path/to/coverage.out

# Specify both coverage file and source directory
blanket -s /path/to/source /path/to/coverage.out
blanket --sources /path/to/source /path/to/coverage.out

# Write to file
blanket -o report.html
blanket --output report.html

# Write to stdout (default)
blanket > report.html
```

Generate a coverage file with:

```sh
go test -coverprofile=coverage.out ./...
```

![Table overview](overview.png)

![File detail view](file-details.png)

## Features

- Sortable table: path, statements (covered/total), coverage %
- Search bar filters by path
- Click any file to see source with covered/uncovered lines highlighted
- Single self-contained HTML output — no external dependencies
