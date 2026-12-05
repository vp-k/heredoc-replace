package check

import (
	"bytes"
	"regexp"
	"strconv"
	"strings"
)

const captureLimit = 64 << 10

var (
	goExact = regexp.MustCompile("^input\\.go:([0-9]+):[0-9]+: .+$")
	goAny   = regexp.MustCompile("^.+:[0-9]+(:[0-9]+)?: .+$")
	pyExact = regexp.MustCompile("^input\\.(py|json):([0-9]+):[0-9]+: .+$")
	pyOther = regexp.MustCompile("^input\\.(py|json): .+$")
	nodeLoc = regexp.MustCompile("^(.+)[\\\\/]input\\.(js|mjs|cjs):([0-9]+)$")
	nodeErr = regexp.MustCompile("^SyntaxError: .+$")
	tsExact = regexp.MustCompile("^input\\.(ts|mts|cts|tsx|d\\.ts|d\\.mts|d\\.cts)\\(([0-9]+),[0-9]+\\): error TS[0-9]+: .+$")
	bashLoc = regexp.MustCompile("^input\\.(sh|bash): line ([0-9]+): (.+)$")
	ignored = regexp.MustCompile("^(\\(node:[0-9]+\\) |\\(Use \x60node(?:\\.(?i:exe))? --trace-warnings)")
)

type streamResult struct {
	lines      []string
	size       int
	overflow   bool
	readFailed bool
	panicValue any

	tsMessages int
	tsOther    bool
	tsLeading  bool
	firstTS    string
}

func (s *streamResult) add(line []byte, length int, ts bool) {
	line = bytes.TrimSuffix(bytes.TrimSuffix(line, []byte{'\n'}), []byte{'\r'})
	text := string(line)
	s.size += length
	if s.size <= captureLimit {
		s.lines = append(s.lines, text)
	} else {
		s.overflow = true
	}
	if !ts {
		return
	}
	if length > captureLimit {
		s.tsMessages++
		s.tsOther = true
	} else if strings.TrimSpace(text) == "" {
		return
	} else if strings.HasPrefix(text, " ") || strings.HasPrefix(text, "\t") {
		if s.tsMessages == 0 {
			s.tsLeading = true
		}
	} else {
		s.tsMessages++
		if !tsExact.MatchString(text) {
			s.tsOther = true
		} else if s.firstTS == "" {
			s.firstTS = text
		}
	}
}

func firstMeaningful(lines []string) string {
	for _, line := range lines {
		if strings.TrimSpace(line) != "" && !ignored.MatchString(line) {
			return line
		}
	}
	return ""
}

func firstMatch(lines []string, pattern *regexp.Regexp) (string, []string) {
	for _, line := range lines {
		if match := pattern.FindStringSubmatch(line); len(match) != 0 {
			return line, match
		}
	}
	return "", nil
}

func num(matches []string, i int) int {
	if len(matches) <= i {
		return 0
	}
	n, _ := strconv.Atoi(matches[i])
	return n
}

type execution struct {
	exit     int
	started  bool
	abnormal bool
	timeout  bool
	out, err streamResult
}

func classify(res *Result, tool, dir, suffix string, data []byte, execution execution) {
	out, err := execution.out, execution.err
	res.Status = "tool-error"
	if !execution.started {
		return
	}
	message := firstMeaningful(err.lines)
	if message == "" {
		message = firstMeaningful(out.lines)
	}
	if execution.timeout {
		res.Status, res.Message = "timeout", message
		return
	}
	if execution.abnormal || out.readFailed || err.readFailed {
		res.Message = message
		return
	}
	exit := execution.exit
	syntax, pass := false, exit == 0
	var reason, warning string
	number := 0

	switch tool {
	case "gofmt":
		reason, _ = firstMatch(err.lines, goAny)
		syntax = exit == 2 && reason != ""
		if !lineDirectives(data) {
			_, match := firstMatch(err.lines, goExact)
			number = num(match, 1)
		}
	case "python", "python3":
		if len(out.lines) > 0 {
			reason = out.lines[0]
		}
		match := pyExact.FindStringSubmatch(reason)
		syntax = exit == 3 && (len(match) > 0 || pyOther.MatchString(reason))
		number = num(match, 2)
	case "node":
		loc := nodeLoc.FindStringSubmatch(firstMeaningful(err.lines))
		reason, _ = firstMatch(err.lines, nodeErr)
		syntax = exit == 1 && len(loc) != 0 && equivalentPath(loc[1], dir) && "."+loc[2] == suffix && reason != ""
		number = num(loc, 3)
	case "tsc":
		count := out.tsMessages + err.tsMessages
		foreign := out.tsOther || err.tsOther || out.tsLeading || err.tsLeading && out.tsMessages == 0
		syntax = (exit == 1 || exit == 2) && count > 0 && !foreign
		pass = exit == 0 && count == 0 && !foreign && !out.overflow && !err.overflow
		reason = out.firstTS
		if reason == "" {
			reason = err.firstTS
		}
		number = num(tsExact.FindStringSubmatch(reason), 2)
	case "bash":
		for _, line := range err.lines {
			m := bashLoc.FindStringSubmatch(line)
			if len(m) == 0 {
				continue
			}
			switch {
			case strings.HasPrefix(m[3], "warning:") && warning == "":
				warning = line
			case reason == "" && (strings.HasPrefix(m[3], "syntax error") || strings.HasPrefix(m[3], "unexpected EOF")):
				reason, number = line, num(m, 2)
			}
		}
		syntax = exit == 2 && reason != ""
	}

	switch {
	case syntax:
		res.Status, res.Message = "syntax-error", reason
		if !loneCR(data) && !((tool == "node" || tool == "tsc") && bytes.ContainsAny(data, "\u2028\u2029")) {
			res.Line = number
		}
	case pass:
		res.Status, res.Message = "pass", warning
		res.Tool = ""
	default:
		res.Message = message
	}
}

func lineDirectives(data []byte) bool {
	prefix := []byte("//line ")
	return bytes.HasPrefix(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), prefix) ||
		bytes.Contains(data, []byte("\n//line ")) || bytes.Contains(data, []byte("/*line "))
}

func loneCR(b []byte) bool {
	for i, c := range b {
		if c == '\r' && (i+1 == len(b) || b[i+1] != '\n') {
			return true
		}
	}
	return false
}
