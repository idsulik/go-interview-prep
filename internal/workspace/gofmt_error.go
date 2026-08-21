package workspace

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// GofmtError is returned when gofmt cannot parse or format source code.
type GofmtError struct {
	Output string
	Line   int
	Column int
	Detail string
}

func (e *GofmtError) Error() string {
	return fmt.Sprintf("gofmt failed:\n%s", e.Output)
}

var gofmtDiagRE = regexp.MustCompile(`(?m)^(.+):(\d+):(\d+):\s*(.+)$`)

func newGofmtError(msg, filename string) error {
	if filename != "" {
		msg = strings.ReplaceAll(msg, "<standard input>", filename)
	}
	ge := &GofmtError{Output: msg}
	if m := gofmtDiagRE.FindStringSubmatch(msg); len(m) == 5 {
		ge.Line, _ = strconv.Atoi(m[2])
		ge.Column, _ = strconv.Atoi(m[3])
		ge.Detail = m[4]
	}
	return ge
}
