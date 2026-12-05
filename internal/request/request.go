package request

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"myedit/internal/codes"
	"myedit/internal/diagnostic"
)

const bom = "\xef\xbb\xbf"
const confirmation = "✓"
const maxBlocks = 1000

type Request struct {
	Write  *Write
	Blocks []Block
}

type Write struct {
	Lines []string
	NoEOL bool
}

type Block struct {
	Old, New []string
	Line     int
}

type Error struct {
	Code           codes.Code
	ReqLine, Block int
	Detail         string
}

type position uint8

const (
	first position = iota
	outside
	writing
	anchor
	replacement
)

type parser struct {
	wantOpen   string
	tag        string
	state      position
	opened     int
	result     Request
	received   int
	lastMarker string
}

// Parse analyzes a complete request. The reader enforces byte and line bounds
// before handing over the input.
func Parse(cmd string, data []byte) (Request, *Error) {
	if len(data) < len(bom) && strings.HasPrefix(bom, string(data)) {
		return Request{}, &Error{Code: codes.RequestMissing}
	}
	rest := strings.TrimPrefix(string(data), bom)
	if whitespace(rest) {
		return Request{}, &Error{Code: codes.RequestMissing}
	}

	var p parser
	p.received = len(data)
	switch cmd {
	case "write":
		p.wantOpen = "WRITE"
	case "replace":
		p.wantOpen = "OLD"
	default:
		return Request{}, &Error{Code: codes.InternalError}
	}

	for number := 1; rest != ""; number++ {
		line, remaining, ended := strings.Cut(rest, "\n")
		if ended {
			line = strings.TrimSuffix(line, "\r")
		}
		rest = remaining
		kind, tail := p.candidate(line)
		if p.state == outside && kind == "END" {
			return p.end(tail, remaining, number, ended)
		}
		block := p.errorBlock(kind)
		if invalidUTF8(line, !ended) {
			return Request{}, &Error{Code: codes.RequestEncoding, ReqLine: number, Block: block, Detail: invalidEncodingDetail(line)}
		}
		if p.accept(kind, tail, line) {
			if kind != "" {
				p.lastMarker = diagnostic.Clip(line, 64)
			}
			continue
		}
		if !ended && p.cutMarker(strings.TrimSuffix(line, "\r")) {
			return Request{}, p.truncated(0)
		}
		return Request{}, &Error{Code: codes.RequestSyntax, ReqLine: number, Block: block, Detail: p.syntaxDetail(line)}
	}
	return Request{}, p.truncated(0)
}

func (p *parser) expectedMarker(closing bool) string {
	switch p.state {
	case first:
		return "@@@ " + p.wantOpen + " <tag>"
	case anchor:
		return "@@@ NEW " + p.tag
	case writing, replacement:
		return "@@@ DONE " + p.tag
	default:
		if !closing && p.wantOpen == "OLD" {
			return "@@@ OLD " + p.tag + " or @@@ END " + p.tag + " U+2713"
		}
		return "@@@ END " + p.tag + " U+2713"
	}
}

func (p *parser) syntaxDetail(line string) string {
	preview := diagnostic.Quote(line, 56)
	if p.state == first {
		trimmed := strings.TrimLeft(line, " \t\r")
		switch {
		case strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "["):
			preview = "JSON wrapper; send raw request text, not JSON"
		case strings.HasPrefix(trimmed, "```"):
			preview = "code fence; remove the code fences"
		}
	}
	return fmt.Sprintf("expected %s; got %s; received_bytes=%d", p.expectedMarker(false), preview, p.received)
}

func (p *parser) truncated(line int) *Error {
	detail := fmt.Sprintf("received_bytes=%d; expected %s; got EOF", p.received, p.expectedMarker(true))
	if p.lastMarker != "" {
		detail += "; last_marker=" + diagnostic.Quote(p.lastMarker, 64)
	}
	return &Error{Code: codes.RequestTruncated, ReqLine: line, Detail: detail}
}

func invalidEncodingDetail(line string) string {
	for index := 0; index < len(line); {
		r, size := utf8.DecodeRuneInString(line[index:])
		if r == utf8.RuneError && size == 1 {
			return fmt.Sprintf("invalid UTF-8 at byte %d of request line; got bytes % X", index+1, []byte(line[index:min(len(line), index+8)]))
		}
		index += size
	}
	return "invalid UTF-8 in request"
}

func (p *parser) candidate(line string) (kind, tail string) {
	if p.state != first {
		return marker(line, p.tag)
	}
	kind, _, tail = separateMarker(line)
	if kind == "WRITE" || kind == "OLD" {
		return kind, tail
	}
	return "", ""
}

func (p *parser) errorBlock(kind string) int {
	switch p.state {
	case writing, anchor, replacement:
		return p.opened
	default:
		if kind == "WRITE" || kind == "OLD" {
			return p.opened + 1
		}
		return 0
	}
}

func (p *parser) accept(kind, tail, line string) bool {
	if p.state == first || p.state == outside {
		if whitespace(line) {
			return true
		}
		if kind != p.wantOpen || (p.state == outside && kind == "WRITE") {
			return false
		}
		if !p.open(kind, tail) {
			return false
		}
		if p.opened == 1 {
			_, p.tag, _ = separateMarker(line)
		}
		return true
	}

	if kind == "" {
		p.body(line)
		return true
	}
	if tail != "" {
		return false
	}
	if p.state == anchor && kind == "NEW" {
		p.state = replacement
		return true
	}
	if (p.state == writing || p.state == replacement) && kind == "DONE" {
		p.state = outside
		return true
	}
	return false
}

func (p *parser) open(kind, tail string) bool {
	if kind == "WRITE" {
		if tail != "" && tail != " noeol" {
			return false
		}
		p.result.Write = &Write{NoEOL: tail != ""}
		p.state = writing
	} else {
		line, valid := lineOption(tail)
		if !valid {
			return false
		}
		if p.opened < maxBlocks {
			p.result.Blocks = append(p.result.Blocks, Block{Line: line})
		}
		p.state = anchor
	}
	p.opened++
	return true
}

func (p *parser) body(line string) {
	if p.state == writing {
		p.result.Write.Lines = append(p.result.Write.Lines, line)
		return
	}
	if p.opened > maxBlocks {
		return
	}
	block := &p.result.Blocks[p.opened-1]
	if p.state == anchor {
		block.Old = append(block.Old, line)
	} else {
		block.New = append(block.New, line)
	}
}

func (p *parser) end(tail, rest string, line int, ended bool) (Request, *Error) {
	if after, ok := strings.CutPrefix(tail, " "+confirmation); ok {
		if after != "" {
			return Request{}, &Error{Code: codes.RequestTrailingData, ReqLine: line, Detail: "expected EOF or LF/CRLF after END; got " + diagnostic.Quote(after, 64)}
		}
		for rest != "" {
			switch {
			case rest[0] == '\n':
				rest = rest[1:]
			case strings.HasPrefix(rest, "\r\n"):
				rest = rest[2:]
			default:
				return Request{}, &Error{Code: codes.RequestTrailingData, ReqLine: line + 1, Detail: "expected EOF or LF/CRLF after END; got " + diagnostic.Quote(rest, 64)}
			}
			line++
		}
		if p.opened > maxBlocks {
			return Request{}, &Error{Code: codes.RequestTooLarge, Detail: "blocks"}
		}
		return p.result, nil
	}
	code := codes.RequestSyntax
	switch {
	case whitespace(tail) || !ended && (tail == " \xe2" || tail == " \xe2\x9c"):
		code = codes.RequestTruncated
	case strings.HasPrefix(tail, " ") && !strings.Contains(tail, confirmation):
		code = codes.RequestEncoding
	}
	problem := &Error{Code: code, ReqLine: line}
	if code == codes.RequestTruncated {
		return Request{}, p.truncated(line)
	} else if code == codes.RequestEncoding {
		problem.Detail = confirmationDetail(strings.TrimPrefix(tail, " "))
	} else {
		problem.Detail = "expected " + p.expectedMarker(true) + "; got " + diagnostic.Quote("@@@ END "+p.tag+tail, 64)
	}
	return Request{}, problem
}

func confirmationDetail(actual string) string {
	const expected = "expected confirmation U+2713 (UTF-8 E2 9C 93); got "
	if !utf8.ValidString(actual) {
		return fmt.Sprintf("%sbytes % X", expected, []byte(actual[:min(len(actual), 12)]))
	}
	var points []string
	for _, r := range actual {
		if len(points) == 6 {
			points = append(points, "...")
			break
		}
		points = append(points, fmt.Sprintf("U+%04X", r))
	}
	return expected + strings.Join(points, " ")
}

func (p *parser) cutMarker(line string) bool {
	switch p.state {
	case first:
		return openPrefix(line, p.wantOpen, "")
	case outside:
		return strings.HasPrefix("@@@ END "+p.tag+" "+confirmation, line) ||
			p.wantOpen == "OLD" && openPrefix(line, "OLD", p.tag)
	case anchor:
		return strings.HasPrefix("@@@ NEW "+p.tag, line)
	default:
		return strings.HasPrefix("@@@ DONE "+p.tag, line)
	}
}

func whitespace(s string) bool {
	return strings.Trim(s, " \t\r\n") == ""
}

func invalidUTF8(s string, eof bool) bool {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			return !eof || utf8.FullRuneInString(s[i:])
		}
		i += size
	}
	return false
}
