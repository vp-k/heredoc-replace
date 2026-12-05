package engine

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"myedit/internal/codes"
	"myedit/internal/diagnostic"
)

const (
	bom      = "\xef\xbb\xbf"
	maxBytes = 32 << 20
	maxLines = 1000000
)

type Line struct {
	Content string
	Term    string
}

type Doc struct {
	BOM   bool
	Lines []Line
}

type Error struct {
	Code               codes.Code
	Block, Count, Line int
	Lines              []int
	Detail             string
	Candidates         []diagnostic.Candidate
}

type Block struct {
	Anchor, Repl []string
	Line         int
}

type Edit struct {
	Bytes  []byte
	Same   bool
	Counts Counts
}

func Parse(data []byte) Doc {
	return split(string(data))
}

func split(data string) Doc {
	body, hasBOM := strings.CutPrefix(data, bom)
	doc := Doc{BOM: hasBOM, Lines: make([]Line, 0, lineCount(body))}
	for body != "" {
		content, rest, ended := strings.Cut(body, "\n")
		term := ""
		if ended {
			term = "\n"
			if trimmed, ok := strings.CutSuffix(content, "\r"); ok {
				content, term = trimmed, "\r\n"
			}
		}
		doc.Lines = append(doc.Lines, Line{content, term})
		body = rest
	}
	return doc
}

func lineCount(data string) int {
	n := strings.Count(data, "\n")
	if data != "" && data[len(data)-1] != '\n' {
		n++
	}
	return n
}

func validEncoding(data []byte) bool {
	return utf8.Valid(data) && bytes.IndexByte(data, 0) < 0
}

// Validate checks the raw target before allocating a line list.
func Validate(data []byte) *Error {
	if len(data) > maxBytes {
		return &Error{Code: codes.TargetTooLarge}
	}
	if !validEncoding(data) {
		return &Error{Code: codes.TargetEncoding}
	}
	body := bytes.TrimPrefix(data, []byte(bom))
	n := bytes.Count(body, []byte{'\n'})
	if len(body) > 0 && body[len(body)-1] != '\n' {
		n++
	}
	if n > maxLines {
		return &Error{Code: codes.TargetTooLarge}
	}
	return nil
}

func newline(doc Doc) string {
	lf, crlf := 0, 0
	for _, line := range doc.Lines {
		switch line.Term {
		case "\n":
			lf++
		case "\r\n":
			crlf++
		}
	}
	if crlf > lf {
		return "\r\n"
	}
	return "\n"
}

func validLines(lines []string) bool {
	for _, line := range lines {
		if strings.ContainsRune(line, '\n') {
			return false
		}
	}
	return true
}

func Write(orig []byte, content []string, noEOL, overwrite bool) (Edit, *Error) {
	if !validLines(content) {
		return Edit{}, &Error{Code: codes.InternalError}
	}
	var doc Doc
	if overwrite {
		doc = Parse(orig)
	}
	term := newline(doc)
	ids := make(lineIDs)
	lines, problem := pairLines(doc.Lines, content, term, ids, 0)
	if problem != nil {
		return Edit{}, problem
	}
	return finish(orig, doc.BOM, lines, noEOL, overwrite)
}

func finish(orig []byte, hasBOM bool, lines []Line, noEOL, compare bool) (Edit, *Error) {
	if len(lines) != 0 && noEOL {
		last := &lines[len(lines)-1]
		last.Term = ""
		if last.Content == "" {
			lines = lines[:len(lines)-1]
		}
	}
	if len(lines) > maxLines {
		return Edit{}, &Error{Code: codes.TargetTooLarge}
	}
	size := 0
	if hasBOM {
		size = len(bom)
	}
	for _, line := range lines {
		size += len(line.Content) + len(line.Term)
		if size > maxBytes {
			return Edit{}, &Error{Code: codes.TargetTooLarge}
		}
	}
	data := make([]byte, 0, size)
	if hasBOM {
		data = append(data, bom...)
	}
	for _, line := range lines {
		data = append(data, line.Content...)
		data = append(data, line.Term...)
	}
	if !validEncoding(data) || !roundTrips(data, lines, hasBOM) {
		return Edit{}, &Error{Code: codes.ContentUnrepresentable}
	}
	if compare && bytes.Equal(data, orig) {
		return Edit{Bytes: data, Same: true}, nil
	}
	return Edit{Bytes: data, Counts: Count(orig, data)}, nil
}

func roundTrips(data []byte, lines []Line, bomExpected bool) bool {
	parsed := Parse(data)
	if parsed.BOM != bomExpected || len(parsed.Lines) != len(lines) {
		return false
	}
	for i, line := range parsed.Lines {
		if line.Content != lines[i].Content {
			return false
		}
	}
	return true
}
