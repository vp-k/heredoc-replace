package request

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"myedit/internal/codes"
)

type testCase struct{ name, cmd, req string }

func fixtures() (cases, sweeps []testCase) {
	const (
		confirm = "✓"
		E       = "@@@ END 9f2c " + confirm
		W       = "@@@ WRITE 9f2c\n"
		D       = "@@@ DONE 9f2c\n"
		R1      = "@@@ OLD 9f2c\na\n@@@ NEW 9f2c\nb\n" + D
	)
	long := strings.Repeat("x", 70000)
	cases = []testCase{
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
	sweeps = []testCase{
		{"write", "write", W + "hello\n" + D + E + "\n"},
		{"write_noeol_crlf", "write", "@@@ WRITE 9f2c noeol\r\nhello\r\n\r\n@@@ DONE 9f2c\r\n" + E + "\r\n"},
		{"write_bom_korean", "write", "\xEF\xBB\xBF\n" + W + "한a\n" + D + "\n" + E + "\n"},
		{"replace_two_blocks", "replace", "@@@ OLD 9f2c line=12\n    return a - b\n@@@ NEW 9f2c\n    return a + b\n" + D + "\n@@@ OLD 9f2c\n한a\n@@@ NEW 9f2c\n한b\n" + D + E + "\n"},
		{"replace_crlf", "replace", "@@@ OLD 9f2c line=3\r\na\r\n@@@ NEW 9f2c\r\nb\r\n@@@ DONE 9f2c\r\n" + E + "\r\n"},
		{"e1_write", "write", W + "=======\n@@@ END abcd " + confirm + "\n  @@@ DONE 9f2c\n" + D + E + "\n"},
	}
	return cases, sweeps
}

func TestProbeCases(t *testing.T) {
	data, err := os.ReadFile("../../tools/probe/02/judge_result_r2.txt")
	if err != nil {
		t.Fatal(err)
	}
	expectations := make(map[string]string)
	for _, line := range strings.Split(string(data), "\n") {
		name, want, ok := strings.Cut(line, ": ")
		if ok && !strings.HasPrefix(name, "SWEEP ") {
			expectations[name] = want
		}
	}
	cases, _ := fixtures()
	bins, err := filepath.Glob("../../testdata/shell/*.bin")
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 101 || len(bins) != 10 || len(expectations) != len(cases)+len(bins) {
		t.Fatalf("%d cases, %d captures, %d expected lines", len(cases), len(bins), len(expectations))
	}
	for _, filename := range bins {
		data, err := os.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(filename)
		command := "write"
		if strings.Contains(name, "_korean") {
			command = "replace"
		}
		cases = append(cases, testCase{name, command, string(data)})
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			r, problem := Parse(tt.cmd, []byte(tt.req))
			if got, want := describe(r, problem), expectations[tt.name]; got != want {
				t.Fatalf("got %s, want %s", got, want)
			}
			delete(expectations, tt.name)
		})
	}
	if len(expectations) != 0 {
		t.Errorf("missing tests for %v", expectations)
	}
}

func describe(r Request, problem *Error) string {
	var out strings.Builder
	if problem != nil {
		out.WriteString(string(problem.Code))
		if problem.ReqLine > 0 {
			fmt.Fprintf(&out, " req_line=%d", problem.ReqLine)
		}
		if problem.Block > 0 {
			fmt.Fprintf(&out, " block=%d", problem.Block)
		}
		return out.String()
	}
	out.WriteString("ok")
	if r.Write != nil {
		if len(r.Write.Lines) == 1 && len(r.Write.Lines[0]) > 100 {
			fmt.Fprintf(&out, " [1 WRITE lines=1 len=%d]", len(r.Write.Lines[0]))
		} else {
			fmt.Fprintf(&out, " [1 WRITE lines=%d noeol=%t %q]", len(r.Write.Lines), r.Write.NoEOL, r.Write.Lines)
		}
	}
	for i, b := range r.Blocks {
		fmt.Fprintf(&out, " [%d OLD line=%d %q NEW %q]", i+1, b.Line, b.Old, b.New)
	}
	return out.String()
}

func TestPrefixSweeps(t *testing.T) {
	_, sweeps := fixtures()
	prefixes := 0
	for _, tt := range sweeps {
		prefixes += len(tt.req)
		t.Run(tt.name, func(t *testing.T) {
			b := []byte(tt.req)
			end := strings.LastIndex(tt.req, "✓") + len("✓")
			for cut := 0; cut <= len(b); cut++ {
				_, problem := Parse(tt.cmd, b[:cut])
				var code codes.Code
				if problem != nil {
					code = problem.Code
				}
				switch {
				case cut < end:
					if code != codes.RequestMissing && code != codes.RequestTruncated {
						t.Errorf("cut at %d, before full confirmation: %v", cut, problem)
					}
				case cut == end+1 && b[end] == '\r':
					if code != codes.RequestTrailingData || problem.ReqLine != strings.Count(tt.req[:end], "\n")+1 {
						t.Errorf("cut at %d, between CR and LF: %v", cut, problem)
					}
				default:
					if problem != nil {
						t.Errorf("cut at %d, after full confirmation: %v", cut, problem)
					}
				}
			}
		})
	}
	if len(sweeps) != 6 || prefixes != 483 {
		t.Fatalf("%d sweeps, %d prefixes, want 6 and 483", len(sweeps), prefixes)
	}
}

func TestBlockLimit(t *testing.T) {
	const block = "@@@ OLD 1234\na\n@@@ NEW 1234\nb\n@@@ DONE 1234\n"
	const end = "@@@ END 1234 ✓\n"
	r, err := Parse("replace", []byte(strings.Repeat(block, 1000)+end))
	if err != nil || len(r.Blocks) != 1000 {
		t.Fatalf("1000 blocks: %d, %v", len(r.Blocks), err)
	}
	over := strings.Repeat(block, 1001)
	for _, tt := range []struct {
		name, suffix string
		want         Error
	}{
		{"truncated", "", Error{Code: codes.RequestTruncated}},
		{"malformed", "error\n" + end, Error{Code: codes.RequestSyntax, ReqLine: 5006}},
		{"trailing", end + "\xff", Error{Code: codes.RequestTrailingData, ReqLine: 5007}},
		{"blocks", end, Error{Code: codes.RequestTooLarge, Detail: "blocks"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Parse("replace", []byte(over+tt.suffix)); err == nil || err.Code != tt.want.Code || err.ReqLine != tt.want.ReqLine || err.Block != tt.want.Block || tt.want.Detail != "" && err.Detail != tt.want.Detail {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestRequestStateDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name, command, input, expected, got string
		code                                codes.Code
	}{
		{"missing-new", "replace", "@@@ OLD abcd\nhello\n@@@ DONE abcd\n", "@@@ NEW abcd", "@@@ DONE abcd", codes.RequestSyntax},
		{"json-wrapper", "write", "{\"request\":\"body\"}\n", "@@@ WRITE <tag>", "JSON wrapper", codes.RequestSyntax},
		{"code-fence", "replace", "```text\n@@@ OLD abcd\n", "@@@ OLD <tag>", "code fence", codes.RequestSyntax},
		{"missing-done", "write", "@@@ WRITE abcd\nhello\n", "@@@ DONE abcd", "EOF", codes.RequestTruncated},
		{"missing-end", "write", "@@@ WRITE abcd\nhello\n@@@ DONE abcd\n", "@@@ END abcd U+2713", "EOF", codes.RequestTruncated},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, problem := Parse(tc.command, []byte(tc.input))
			if problem == nil || problem.Code != tc.code || !strings.Contains(problem.Detail, tc.expected) || !strings.Contains(problem.Detail, tc.got) || !strings.Contains(problem.Detail, "received_bytes=") {
				t.Fatalf("wrong diagnostic: %+v", problem)
			}
			if tc.code == codes.RequestTruncated && !strings.Contains(problem.Detail, "last_marker=") {
				t.Fatalf("missing last marker: %+v", problem)
			}
		})
	}
}

func TestCandidateRoles(t *testing.T) {
	for _, tt := range []struct{ input, kind, tail string }{
		{"@@@ DONE 9f2c", "DONE", ""},
		{"@@@ DONE 9f2c ", "DONE", " "},
		{"@@@ DONE 9f2c.", "DONE", "."},
		{"@@@ DONE 9f2cd", "", ""},
		{"  @@@ DONE 9f2c", "", ""},
		{"@@@ done 9f2c", "", ""},
		{"=======", "", ""},
		{"<<<<<<< SEARCH", "", ""},
		{">>>>>>> REPLACE", "", ""},
		{"@@END ✓", "", ""},
		{"@@@ END abcd ✓", "", ""},
	} {
		t.Run(tt.input, func(t *testing.T) {
			kind, tail := marker(tt.input, "9f2c")
			if kind != tt.kind || tail != tt.tail {
				t.Errorf("got %q %q, want %q %q", kind, tail, tt.kind, tt.tail)
			}
		})
	}
}

func TestConfirmationDiagnostics(t *testing.T) {
	const prefix = "@@@ WRITE abcd\nhello\n@@@ DONE abcd\n@@@ END abcd "
	for _, tc := range []struct{ name, actual, received string }{
		{"similar-checkmark", "✔", "U+2714"},
		{"variation-selector", "✔️", "U+2714 U+FE0F"},
		{"question-mark", "?", "U+003F"},
		{"damaged-utf8", "\xe2\x9c", "bytes E2 9C"},
		{"long-tail", strings.Repeat("x", 1000), "U+0078 U+0078 U+0078 U+0078 U+0078 U+0078 ..."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, problem := Parse("write", []byte(prefix+tc.actual+"\n"))
			if problem == nil || problem.Code != codes.RequestEncoding || problem.ReqLine != 4 {
				t.Fatalf("unexpected classification: %+v", problem)
			}
			if !strings.Contains(problem.Detail, "U+2713 (UTF-8 E2 9C 93)") || !strings.Contains(problem.Detail, "got "+tc.received) || len(problem.Detail) > 200 {
				t.Fatalf("unhelpful confirmation detail: %q", problem.Detail)
			}
		})
	}
}
