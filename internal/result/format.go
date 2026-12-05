package result

import (
	"strconv"
	"strings"
	"unicode/utf16"

	"myedit/internal/diagnostic"
)

func formatText(fields []field) string {
	var out strings.Builder
	for i, f := range fields {
		if i > 0 {
			out.WriteByte(' ')
		}
		if i >= 3 {
			out.WriteString(f.key)
			out.WriteByte('=')
		}
		writeValue(&out, f.value, false)
	}
	out.WriteByte('\n')
	return out.String()
}

func formatJSON(fields []field) string {
	var out strings.Builder
	out.WriteByte('{')
	for i, f := range fields {
		if i > 0 {
			out.WriteByte(',')
		}
		writeQuoted(&out, f.key)
		out.WriteByte(':')
		writeValue(&out, f.value, true)
	}
	out.WriteString("}\n")
	return out.String()
}

func writeValue(out *strings.Builder, value any, json bool) {
	switch value := value.(type) {
	case nil:
		if json {
			out.WriteString("null")
		} else {
			out.WriteByte('-')
		}
	case string:
		if !json && bare(value) {
			out.WriteString(value)
		} else {
			writeQuoted(out, value)
		}
	case int:
		out.WriteString(strconv.Itoa(value))
	case []int:
		if json {
			out.WriteByte('[')
		}
		for i, number := range value {
			if i > 0 {
				out.WriteByte(',')
			}
			out.WriteString(strconv.Itoa(number))
		}
		if json {
			out.WriteByte(']')
		}
	case []diagnostic.Candidate:
		var array strings.Builder
		array.WriteByte('[')
		for i, candidate := range value {
			if i > 0 {
				array.WriteByte(',')
			}
			expected, actual := diagnostic.PreviewPair(candidate.Expected, candidate.Actual)
			object := formatJSON([]field{{"line", candidate.Line}, {"anchor_line", candidate.AnchorLine}, {"reason", candidate.Reason},
				{"expected", expected}, {"actual", actual}})
			array.WriteString(strings.TrimSuffix(object, "\n"))
		}
		array.WriteByte(']')
		if json {
			out.WriteString(array.String())
		} else {
			writeQuoted(out, array.String())
		}
	}
}

func bare(s string) bool {
	if s == "" || s == "-" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x21 || s[i] > 0x7e || s[i] == '"' {
			return false
		}
	}
	return true
}

func writeQuoted(out *strings.Builder, s string) {
	out.WriteByte('"')
	for _, r := range strings.ToValidUTF8(s, "\ufffd") {
		switch r {
		case '"', '\\':
			out.WriteByte('\\')
			out.WriteByte(byte(r))
		case '\n':
			out.WriteString("\\n")
		case '\r':
			out.WriteString("\\r")
		case '\t':
			out.WriteString("\\t")
		default:
			switch {
			case r >= 0x20 && r <= 0x7e:
				out.WriteByte(byte(r))
			case r <= 0xffff:
				writeUnicode(out, r)
			default:
				hi, lo := utf16.EncodeRune(r)
				writeUnicode(out, hi)
				writeUnicode(out, lo)
			}
		}
	}
	out.WriteByte('"')
}

func writeUnicode(out *strings.Builder, r rune) {
	const hex = "0123456789abcdef"
	out.WriteString("\\u")
	for shift := 12; shift >= 0; shift -= 4 {
		out.WriteByte(hex[(r>>shift)&0xf])
	}
}
