package request

import "strings"

func marker(line, requestTag string) (kind, tail string) {
	kind, tag, tail := separateMarker(line)
	if tag != requestTag {
		return "", ""
	}
	return kind, tail
}

func separateMarker(line string) (kind, tag, tail string) {
	rest, ok := strings.CutPrefix(line, "@@@ ")
	if !ok {
		return "", "", ""
	}
	kind, rest, space := strings.Cut(rest, " ")
	if !space {
		return "", "", ""
	}
	switch kind {
	case "WRITE", "OLD", "NEW", "DONE", "END":
	default:
		return "", "", ""
	}
	n := tagLength(rest)
	if n < 4 || n > 32 {
		return "", "", ""
	}
	return kind, rest[:n], rest[n:]
}

func tagLength(s string) int {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if !(b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b == '_' || b == '-') {
			return i
		}
	}
	return len(s)
}

func lineOption(tail string) (int, bool) {
	if tail == "" {
		return 0, true
	}
	digits, ok := strings.CutPrefix(tail, " line=")
	return parseDigits(digits, ok)
}

func parseDigits(digits string, prefix bool) (int, bool) {
	if !prefix || len(digits) < 1 || len(digits) > 9 || digits[0] == '0' {
		return 0, false
	}
	n := 0
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return 0, false
		}
		n = 10*n + int(digits[i]-'0')
	}
	return n, true
}

func openPrefix(line, kind, tag string) bool {
	prefix := "@@@ " + kind + " " + tag
	if strings.HasPrefix(prefix, line) {
		return true
	}
	tail, ok := strings.CutPrefix(line, prefix)
	if !ok {
		return false
	}
	if tag == "" {
		n := tagLength(tail)
		if n > 32 {
			return false
		}
		tail = tail[n:]
		if n < 4 {
			return tail == ""
		}
	}
	if kind == "WRITE" {
		return strings.HasPrefix(" noeol", tail)
	}
	const lineOptionPrefix = " line="
	if strings.HasPrefix(lineOptionPrefix, tail) {
		return true
	}
	digits, ok := strings.CutPrefix(tail, lineOptionPrefix)
	_, valid := parseDigits(digits, ok)
	return valid
}
