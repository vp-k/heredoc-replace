// judge is a throwaway reference implementation of the 02 request rules (r1 revision).
// Usage: judge [write|replace file]...   (also runs built-in cases and a prefix sweep)
package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

const confirm = "✓" // E2 9C 93

var bom = []byte{0xEF, 0xBB, 0xBF}

type result struct {
	code    string
	reqLine int
	block   int
	blocks  []blk
}

type blk struct {
	kind  string
	line  int
	noeol bool
	old   []string
	new   []string
}

type ln struct {
	text  string // without LF and without the one CR right before LF
	start int    // byte offset of the line start (after BOM)
	eof   bool   // last line, not ended by LF
}

func isTagByte(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-'
}

func blank(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\t' && s[i] != '\r' {
			return false
		}
	}
	return true
}

func lineOf(b []byte, off int) int { return bytes.Count(b[:off], []byte{'\n'}) + 1 }

// candidate reports whether s is a marker candidate for keyword kw and tag,
// and returns the rest of the line after the tag.
func candidate(s, kw, tag string) (bool, string) {
	p := "@@@ " + kw + " " + tag
	if !strings.HasPrefix(s, p) {
		return false, ""
	}
	rest := s[len(p):]
	if rest != "" && isTagByte(rest[0]) {
		return false, ""
	}
	return true, rest
}

// firstCandidate extracts kw and tag from a first line "@@@ WRITE|OLD <4-32 tag chars>"
// followed by end of line or a non-tag byte.
func firstCandidate(s string) (kw, tag, rest string, ok bool) {
	for _, k := range []string{"WRITE", "OLD"} {
		p := "@@@ " + k + " "
		if !strings.HasPrefix(s, p) {
			continue
		}
		r := s[len(p):]
		i := 0
		for i < len(r) && isTagByte(r[i]) {
			i++
		}
		if i < 4 || i > 32 {
			return "", "", "", false
		}
		return k, r[:i], r[i:], true
	}
	return "", "", "", false
}

func parseOpts(kw, rest string) (blk, bool) {
	b := blk{kind: kw}
	if rest == "" {
		return b, true
	}
	switch kw {
	case "WRITE":
		if rest == " noeol" {
			b.noeol = true
			return b, true
		}
	case "OLD":
		if strings.HasPrefix(rest, " line=") {
			d := rest[len(" line="):]
			if len(d) < 1 || len(d) > 9 || d[0] < '1' || d[0] > '9' {
				return b, false
			}
			n := 0
			for i := 0; i < len(d); i++ {
				if d[i] < '0' || d[i] > '9' {
					return b, false
				}
				n = n*10 + int(d[i]-'0')
			}
			b.line = n
			return b, true
		}
	}
	return b, false
}

// tailPrefix reports whether r is a prefix (or all) of a valid tail for kw.
func tailPrefix(kw, r string) bool {
	switch kw {
	case "WRITE":
		return strings.HasPrefix(" noeol", r)
	case "OLD":
		if len(r) <= len(" line=") {
			return strings.HasPrefix(" line=", r)
		}
		if !strings.HasPrefix(r, " line=") {
			return false
		}
		d := r[len(" line="):]
		if len(d) > 9 || d[0] < '1' || d[0] > '9' {
			return false
		}
		for i := 0; i < len(d); i++ {
			if d[i] < '0' || d[i] > '9' {
				return false
			}
		}
		return true
	case "END":
		return strings.HasPrefix(" "+confirm, r)
	}
	return r == ""
}

// markerPrefix reports whether s is a prefix (or all) of a valid marker line
// "@@@ kw tag [tail]". tag == "" means any tag of 4-32 tag chars.
func markerPrefix(s, kw, tag string) bool {
	head := "@@@ " + kw + " "
	if len(s) <= len(head) {
		return strings.HasPrefix(head, s)
	}
	if !strings.HasPrefix(s, head) {
		return false
	}
	r := s[len(head):]
	if tag != "" {
		if len(r) <= len(tag) {
			return strings.HasPrefix(tag, r)
		}
		if !strings.HasPrefix(r, tag) {
			return false
		}
		r = r[len(tag):]
	} else {
		i := 0
		for i < len(r) && isTagByte(r[i]) {
			i++
		}
		if i > 32 {
			return false
		}
		if i == len(r) {
			return true
		}
		if i < 4 {
			return false
		}
		r = r[i:]
	}
	return tailPrefix(kw, r)
}

// badUTF8 returns the offset of the first invalid byte in s, or -1.
// On the last line (eof), a valid but incomplete sequence at the very end is a cut, not an error.
func badUTF8(s string, eof bool) int {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			if eof && !utf8.FullRuneInString(s[i:]) {
				return -1
			}
			return i
		}
		i += size
	}
	return -1
}

func splitLines(b []byte) []ln {
	var lines []ln
	start := 0
	for i := 0; i < len(b); i++ {
		if b[i] == '\n' {
			t := b[start:i]
			t = bytes.TrimSuffix(t, []byte{'\r'})
			lines = append(lines, ln{string(t), start, false})
			start = i + 1
		}
	}
	if start < len(b) {
		lines = append(lines, ln{string(b[start:]), start, true})
	}
	return lines
}

const (
	first = iota
	out
	inWrite
	inOld
	inNew
)

func judge(cmd string, in []byte) result {
	syntax := func(i, block int) result { return result{code: "request-syntax", reqLine: i + 1, block: block} }
	truncated := result{code: "request-truncated"}
	// 1. missing: empty, cut inside the BOM, or only whitespace after the BOM
	if len(in) == 0 || len(in) < 3 && bytes.HasPrefix(bom, in) {
		return result{code: "request-missing"}
	}
	b := bytes.TrimPrefix(in, bom)
	if len(bytes.Trim(b, " \t\r\n")) == 0 {
		return result{code: "request-missing"}
	}
	openKW := map[string]string{"write": "WRITE", "replace": "OLD"}[cmd]
	lines := splitLines(b)
	state := first
	tag := ""
	var blocks []blk
	cur := func() *blk { return &blocks[len(blocks)-1] }
	for i, l := range lines {
		s := l.text
		// END candidate outside a block: decided by the rest table only
		if state == out {
			if c, r := candidate(s, "END", tag); c {
				return endLine(b, l, i, r, blocks)
			}
		}
		// 3a. UTF-8 of this line. block follows the same rule as request-syntax
		if j := badUTF8(s, l.eof); j >= 0 {
			blk := 0
			switch state {
			case first:
				if _, _, _, c := firstCandidate(s); c {
					blk = 1
				}
			case out:
				cw, _ := candidate(s, "WRITE", tag)
				co, _ := candidate(s, "OLD", tag)
				if cw || co {
					blk = len(blocks) + 1
				}
			default:
				blk = len(blocks)
			}
			return result{code: "request-encoding", reqLine: lineOf(b, l.start+j), block: blk}
		}
		cut := strings.TrimSuffix(s, "\r") // CR may be the first half of a cut CRLF
		switch state {
		case first:
			if blank(s) {
				continue
			}
			kw, t, rest, isCand := firstCandidate(s)
			if isCand && kw == openKW {
				if nb, ok := parseOpts(kw, rest); ok {
					tag = t
					blocks = append(blocks, nb)
					state = map[string]int{"WRITE": inWrite, "OLD": inOld}[kw]
					continue
				}
			}
			if l.eof && markerPrefix(cut, openKW, "") {
				return truncated
			}
			if isCand {
				return syntax(i, 1)
			}
			return syntax(i, 0)
		case out:
			if blank(s) {
				continue
			}
			if c, r := candidate(s, "OLD", tag); c && cmd == "replace" {
				if nb, ok := parseOpts("OLD", r); ok {
					blocks = append(blocks, nb)
					state = inOld
					continue
				}
			}
			if l.eof && (markerPrefix(cut, "END", tag) || cmd == "replace" && markerPrefix(cut, "OLD", tag)) {
				return truncated
			}
			cw, _ := candidate(s, "WRITE", tag)
			co, _ := candidate(s, "OLD", tag)
			if cw || co {
				return syntax(i, len(blocks)+1)
			}
			return syntax(i, 0)
		default: // inside a block
			kw, r := "", ""
			for _, k := range []string{"WRITE", "OLD", "NEW", "DONE", "END"} {
				if c, rr := candidate(s, k, tag); c {
					kw, r = k, rr
					break
				}
			}
			if kw == "" {
				if state == inNew {
					cur().new = append(cur().new, s)
				} else {
					cur().old = append(cur().old, s)
				}
				continue
			}
			valid := func(tail string) bool {
				return tail == "" && (state == inOld && kw == "NEW" || (state == inNew || state == inWrite) && kw == "DONE")
			}
			if valid(r) {
				if kw == "NEW" {
					state = inNew
				} else {
					state = out
				}
				continue
			}
			if l.eof && valid(strings.TrimSuffix(r, "\r")) {
				return truncated
			}
			return syntax(i, len(blocks))
		}
	}
	return truncated // EOF without the end marker
}

func endLine(b []byte, l ln, i int, r string, blocks []blk) result {
	at := result{reqLine: i + 1}
	switch {
	case strings.HasPrefix(r, " "+confirm):
		// trailing data: only (LF | CRLF)* after the check mark
		off := l.start + len(l.text) - len(r) + len(" "+confirm)
		for j := off; j < len(b); {
			switch {
			case b[j] == '\n':
				j++
			case b[j] == '\r' && j+1 < len(b) && b[j+1] == '\n':
				j += 2
			default:
				return result{code: "request-trailing-data", reqLine: lineOf(b, j)}
			}
		}
		return result{code: "ok", blocks: blocks}
	case blank(r):
		at.code = "request-truncated"
	case l.eof && (r == " \xE2" || r == " \xE2\x9C"):
		at.code = "request-truncated"
	case r[0] == ' ' && !strings.Contains(r, confirm):
		at.code = "request-encoding"
	default:
		at.code = "request-syntax"
	}
	return at
}

func show(name string, r result) {
	s := name + ": " + r.code
	if r.reqLine > 0 {
		s += fmt.Sprintf(" req_line=%d", r.reqLine)
	}
	if r.block > 0 {
		s += fmt.Sprintf(" block=%d", r.block)
	}
	for i, b := range r.blocks {
		if b.kind == "WRITE" {
			if len(b.old) == 1 && len(b.old[0]) > 100 {
				s += fmt.Sprintf(" [%d WRITE lines=1 len=%d]", i+1, len(b.old[0]))
				continue
			}
			s += fmt.Sprintf(" [%d WRITE lines=%d noeol=%v %q]", i+1, len(b.old), b.noeol, b.old)
		} else {
			s += fmt.Sprintf(" [%d OLD line=%d %q NEW %q]", i+1, b.line, b.old, b.new)
		}
	}
	fmt.Println(s)
}

// sweep judges every byte prefix of a valid request and prints only violations.
// Before the check mark is complete the code must be missing or truncated.
func sweep(name, cmd, req string) {
	full := []byte(req)
	if r := judge(cmd, full); r.code != "ok" {
		fmt.Printf("SWEEP %s: full request is %s\n", name, r.code)
		return
	}
	endAt := strings.LastIndex(req, confirm) + len(confirm)
	bad := 0
	for k := 0; k < len(full); k++ {
		r := judge(cmd, full[:k])
		okCode := r.code == "request-missing" || r.code == "request-truncated"
		if k >= endAt {
			okCode = r.code == "ok"
		}
		if !okCode {
			bad++
			fmt.Printf("SWEEP %s: prefix %d/%d tail=%q -> %s req_line=%d block=%d\n",
				name, k, len(full), string(full[max(0, k-12):k]), r.code, r.reqLine, r.block)
		}
	}
	fmt.Printf("SWEEP %s: %d prefixes, %d violations\n", name, len(full), bad)
}

func main() {
	for i := 1; i+1 < len(os.Args); i += 2 {
		data, err := os.ReadFile(os.Args[i+1])
		if err != nil {
			fmt.Println(os.Args[i+1], err)
			continue
		}
		name := os.Args[i+1]
		if j := strings.LastIndexAny(name, `\/`); j >= 0 {
			name = name[j+1:]
		}
		show(name, judge(os.Args[i], data))
	}
	E := "@@@ END 9f2c " + confirm
	W := "@@@ WRITE 9f2c\n"
	D := "@@@ DONE 9f2c\n"
	R1 := "@@@ OLD 9f2c\na\n@@@ NEW 9f2c\nb\n" + D
	long := strings.Repeat("x", 70000)
	cases := []struct{ name, cmd, req string }{
		{"missing_empty", "write", ""},
		{"missing_bom_crlf", "write", "\xEF\xBB\xBF\r\n"},
		{"missing_spaces", "write", " \t\n\n"},
		{"missing_bom_cut", "write", "\xEF\xBB"},
		{"e5_cut_first_line", "write", "@@@ WRI"},
		{"e5_cut_first_tag", "write", "@@@ WRITE 9f"},
		{"e5_cut_open_tail", "write", "@@@ WRITE 9f2c no"},
		{"e5_cut_open_crlf", "write", "@@@ WRITE 9f2c\r"},
		{"e5_open_line_only", "write", "@@@ WRITE 9f2c"},
		{"e5_cut_body", "write", W + "hello\nwor"},
		{"e5_cut_mid_char", "write", W + "\xED\x95"},
		{"e5_cut_invalid_ed_a0", "write", W + "\xED\xA0"},
		{"e5_cut_done_crlf", "write", W + "a\r\n@@@ DONE 9f2c\r"},
		{"e5_cut_after_done", "write", W + "hi\n" + D},
		{"e5_cut_end_tag", "write", W + "hi\n" + D + "@@@ END 9f"},
		{"e5_cut_before_check", "write", W + "hi\n" + D + "@@@ END 9f2c "},
		{"e5_cut_mid_check", "write", W + "hi\n" + D + "@@@ END 9f2c \xE2\x9C"},
		{"e5_cut_old_tail", "replace", R1 + "@@@ OLD 9f2c line="},
		{"e5_fake_end_other_tag", "write", W + "@@@ END abcd " + confirm + "\nmore\nbo"},
		{"cut_after_other_tag_end", "write", W + "@@@ END abcd " + confirm + "\n"},
		{"e5_end_no_check", "write", W + "hi\n" + D + "@@@ END 9f2c\n"},
		{"end_tab_only", "write", W + "hi\n" + D + "@@@ END 9f2c\t\n"},
		{"check_dropped_crlf", "write", W + "hi\n" + D + "@@@ END 9f2c \r\n"},
		{"end_tag_typo", "write", W + "hi\n" + D + "@@@ END 9f2x " + confirm + "\n"},
		{"end_tag_typo_eof", "write", W + "hi\n" + D + "@@@ END 9f2x " + confirm},
		{"end_wrong_char", "write", W + "hi\n" + D + "@@@ END 9f2c ✔\n"},
		{"end_qmark", "write", W + "hi\n" + D + "@@@ END 9f2c ?\r\n"},
		{"end_dot", "write", W + "hi\n" + D + "@@@ END 9f2c.\n"},
		{"end_no_space", "write", W + "hi\n" + D + "@@@ END 9f2c" + confirm + "\n"},
		{"end_two_spaces", "write", W + "hi\n" + D + "@@@ END 9f2c  " + confirm + "\n"},
		{"end_bad_byte_after_sp", "write", W + "hi\n" + D + "@@@ END 9f2c \xFF\n"},
		{"trailing_same_line", "write", W + "hi\n" + D + E + " x\n"},
		{"trailing_next_line", "write", W + "hi\n" + D + E + "\nfoo\n"},
		{"trailing_space_line", "write", W + "hi\n" + D + E + "\n \n"},
		{"trailing_bad_end", "write", W + "hi\n" + D + E + "\n@@@ END 9f2c ?\n"},
		{"trailing_e2_eof", "write", W + "hi\n" + D + E + "\n\xE2"},
		{"trailing_ff", "write", W + "hi\n" + D + E + "\n\xFF"},
		{"trailing_ff_same_line", "write", W + "hi\n" + D + E + "\xFF\n"},
		{"newlines_after_end_ok", "write", W + "hi\n" + D + E + "\r\n\r\n\n"},
		{"lone_cr_after_end", "write", W + "hi\n" + D + E + "\r"},
		{"cr_cr_lf_after_end", "write", W + "hi\n" + D + E + "\r\r\n"},
		{"end_eof_no_newline", "write", W + "hi\n" + D + E},
		{"concat_two_requests", "write", W + "a\n" + D + E + "\n" + W + "b\n" + D + E + "\n"},
		{"concat_other_tag", "write", W + "a\n" + D + E + "\n@@@ WRITE abcd\nb\n@@@ DONE abcd\n@@@ END abcd " + confirm + "\n"},
		{"e1_write", "write", W + "Title\n=======\n<<<<<<< HEAD\nx\n>>>>>>> b\n@@@ OLD abcd\n@@@ END abcd " + confirm + "\n@@END " + confirm + "\n  @@@ DONE 9f2c\n" + D + E + "\n"},
		{"e1_same_tag_old_in_write", "write", W + "a\n@@@ OLD 9f2c\nb\n" + D + E + "\n"},
		{"e1_same_tag_done_in_write", "write", W + "a\n@@@ DONE 9f2c\nb\n" + D + E + "\n"},
		{"collision_end_in_body", "write", W + "a\n" + E + "\nb\n" + D + E + "\n"},
		{"collision_end_in_body_cut", "write", W + "a\n" + E + "\nb\nc"},
		{"collision_end_no_check_in_body", "write", W + "@@@ END 9f2c\nb\n" + D + E + "\n"},
		{"second_write_in_open_block", "write", W + "a\n" + W + "b\n" + D + E + "\n"},
		{"second_write", "write", W + "a\n" + D + W + "b\n" + D + E + "\n"},
		{"mixed_newlines", "write", "@@@ WRITE 9f2c\r\na\nb\r\n" + D + E + "\r\n"},
		{"data_cr_at_line_end", "write", W + "a\r\r\n" + D + E + "\n"},
		{"noeol_final_cr", "write", "@@@ WRITE 9f2c noeol\nabc\r\r\n" + D + E + "\n"},
		{"cr_at_eof_in_body", "write", W + "a\r"},
		{"long_line_70000", "write", W + long + "\n" + D + E + "\n"},
		{"e2_write_noeol", "write", "@@@ WRITE 9f2c noeol\nx = 1\nprint(x)\n" + D + E + "\n"},
		{"e2_write_add_eol", "write", W + "x = 1\nprint(x)\n" + D + E + "\n"},
		{"noeol_last_empty", "write", "@@@ WRITE 9f2c noeol\nabc\n\n" + D + E + "\n"},
		{"write_zero_lines", "write", W + D + E},
		{"write_one_empty_line", "write", W + "\n" + D + E},
		{"e2_replace", "replace", "@@@ OLD 9f2c\nprint(x)\n@@@ NEW 9f2c\nprint(x + 1)\n" + D + E + "\n"},
		{"line_ok", "replace", "@@@ OLD 9f2c line=12\na\n@@@ NEW 9f2c\nb\n" + D + E + "\n"},
		{"line_zero", "replace", "@@@ OLD 9f2c line=0\na\n@@@ NEW 9f2c\nb\n" + D + E + "\n"},
		{"line_leading_zero", "replace", "@@@ OLD 9f2c line=012\na\n@@@ NEW 9f2c\nb\n" + D + E + "\n"},
		{"line_10_digits", "replace", "@@@ OLD 9f2c line=1234567890\na\n@@@ NEW 9f2c\nb\n" + D + E + "\n"},
		{"first_line_dot", "replace", "@@@ OLD 9f2c.\na\n@@@ NEW 9f2c\nb\n" + D + E + "\n"},
		{"blank_between_blocks", "replace", R1 + "\n@@@ OLD 9f2c line=3\nc\n@@@ NEW 9f2c\nd\n" + D + "\n" + E + "\n"},
		{"text_between_blocks", "replace", R1 + "note\n@@@ OLD 9f2c\nc\n@@@ NEW 9f2c\nd\n" + D + E + "\n"},
		{"bad_line_in_block2", "replace", R1 + "@@@ OLD 9f2c line=x\nc\n@@@ NEW 9f2c\nd\n" + D + E + "\n"},
		{"write_in_out_replace", "replace", R1 + W + "c\n" + D + E + "\n"},
		{"missing_done", "replace", "@@@ OLD 9f2c\na\n@@@ NEW 9f2c\nb\n" + E + "\n"},
		{"missing_done_end_eof", "write", W + "a\n" + E},
		{"missing_done_and_end_typo", "write", W + "a\n@@@ END 9f2x " + confirm + "\n"},
		{"missing_new", "replace", "@@@ OLD 9f2c\na\n" + D + E + "\n"},
		{"wrong_kind_write_cmd", "write", R1 + E + "\n"},
		{"wrong_kind_replace_cmd", "replace", W + "a\n" + D + E + "\n"},
		{"utf16le_bom", "write", "\xFF\xFE@\x00@\x00@\x00"},
		{"utf16le_no_bom", "write", "@\x00@\x00@\x00 \x00W\x00"},
		{"utf16le_no_bom_leading_lf", "write", "\n\x00@\x00@\x00\n\x00"},
		{"invalid_mid", "write", W + "ok\n\xFFbad\n" + D + E + "\n"},
		{"fence", "write", "```\n" + W + "a\n" + D + E + "\n```\n"},
		{"empty_sections", "replace", "@@@ OLD 9f2c\n@@@ NEW 9f2c\n" + D + E + "\n"},
		{"trailing_space_marker", "replace", "@@@ OLD 9f2c\na\n@@@ NEW 9f2c\nb\n@@@ DONE 9f2c \n" + E + "\n"},
		{"leading_blank_lines", "write", "\n  \n" + W + "a\n" + D + E + "\n"},
		{"short_tag", "write", "@@@ WRITE abc\na\n@@@ DONE abc\n@@@ END abc " + confirm + "\n"},
		{"other_tag_end_last", "write", W + "a\n" + D + "@@@ END zzzz " + confirm + "\n"},
		{"bad_open_option", "write", "@@@ WRITE 9f2c eol\na\n" + D + E + "\n"},
		{"lone_cr_request", "write", "@@@ WRITE 9f2c\rhi\r@@@ DONE 9f2c\r" + E + "\r"},
		{"r2_e1_done_end_in_body", "write", W + "a\n" + D + E + "\n" + D + E + "\n"},
		{"r2_e1_done_end_in_body_cut", "write", W + "a\n" + D + E},
		{"r2_e1_replace_markers_in_new", "replace", "@@@ OLD 9f2c\na\n@@@ NEW 9f2c\nb\n" + D + "@@@ OLD 9f2c\nx\n@@@ NEW 9f2c\ny\n" + D + E + "\n"},
		{"r2_enc_in_block2_old", "replace", R1 + "@@@ OLD 9f2c\n\xFF\n@@@ NEW 9f2c\nd\n" + D + E + "\n"},
		{"r2_enc_in_new", "replace", "@@@ OLD 9f2c\na\n@@@ NEW 9f2c\n\xFF\n" + D + E + "\n"},
		{"r2_enc_between_blocks", "replace", R1 + "\xFF\n@@@ OLD 9f2c\nc\n@@@ NEW 9f2c\nd\n" + D + E + "\n"},
		{"r2_enc_old_marker_out", "replace", R1 + "@@@ OLD 9f2c line=\xFF\nc\n@@@ NEW 9f2c\nd\n" + D + E + "\n"},
		{"r2_enc_first_line_text", "write", "\xFF\n" + W + "a\n" + D + E + "\n"},
		{"r2_enc_first_line_marker", "write", "@@@ WRITE 9f2c \xFF\na\n" + D + E + "\n"},
		{"r2_noeol_one_empty_line", "write", "@@@ WRITE 9f2c noeol\n\n" + D + E + "\n"},
		{"crlf_body_kept_as_lines", "replace", "@@@ OLD 9f2c\r\na\r\n@@@ NEW 9f2c\r\nb\r\n@@@ DONE 9f2c\r\n" + E + "\r\n"},
	}
	for _, c := range cases {
		show(c.name, judge(c.cmd, []byte(c.req)))
	}
	sweep("write", "write", W+"hello\n"+D+E+"\n")
	sweep("write_noeol_crlf", "write", "@@@ WRITE 9f2c noeol\r\nhello\r\n\r\n@@@ DONE 9f2c\r\n"+E+"\r\n")
	sweep("write_bom_korean", "write", "\xEF\xBB\xBF\n"+W+"한a\n"+D+"\n"+E+"\n")
	sweep("replace_two_blocks", "replace", "@@@ OLD 9f2c line=12\n    return a - b\n@@@ NEW 9f2c\n    return a + b\n"+D+"\n@@@ OLD 9f2c\n한a\n@@@ NEW 9f2c\n한b\n"+D+E+"\n")
	sweep("replace_crlf", "replace", "@@@ OLD 9f2c line=3\r\na\r\n@@@ NEW 9f2c\r\nb\r\n@@@ DONE 9f2c\r\n"+E+"\r\n")
	sweep("e1_write", "write", W+"=======\n@@@ END abcd "+confirm+"\n  @@@ DONE 9f2c\n"+D+E+"\n")
}
