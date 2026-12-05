package engine

import (
	"bytes"
	"context"
	"encoding/hex"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"

	"myedit/internal/codes"
)

func TestDocumentationExamples(t *testing.T) {
	generated := runExamples()
	expected := readTestFile(t, "../../tools/probe/03/docex.txt")
	actualLines, expectedLines := strings.Split(generated, "\n"), strings.Split(expected, "\n")
	if len(actualLines) != len(expectedLines) {
		t.Errorf("got %d example output lines, want %d", len(actualLines), len(expectedLines))
	}
	for i := 0; i < min(len(actualLines), len(expectedLines)); i++ {
		if actualLines[i] != expectedLines[i] {
			t.Errorf("example output line %d: got %q, want %q", i+1, actualLines[i], expectedLines[i])
		}
	}

	encodingRows := readTestFile(t, "../../tools/probe/03/enc.txt")
	re := regexp.MustCompile("(?m)^== enc (.*?)\\s+hex=([0-9A-F ]*) +utf8\\.Valid=\\S+ +accept=(true|false)")
	rows := re.FindAllStringSubmatch(encodingRows, -1)
	if len(rows) != 21 {
		t.Fatalf("got %d encoding examples, want 21", len(rows))
	}
	for _, row := range rows {
		t.Run(row[1], func(t *testing.T) {
			raw, err := hex.DecodeString(strings.ReplaceAll(row[2], " ", ""))
			if err != nil {
				t.Fatal(err)
			}
			if got := Validate(raw) == nil; got != (row[3] == "true") {
				t.Errorf("accepted %q = %v", raw, got)
			}
		})
	}
	checkDocHex(t, readTestFile(t, "../../docs/03_edit_engine_v1.md"), generated, encodingRows)
}

func readTestFile(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Check each documented byte sequence and confirm the associated counts appear
// together in the engine output for that result, including the multiline E3.
func checkDocHex(t *testing.T, doc, examples, encodingRows string) {
	t.Helper()
	spaces := regexp.MustCompile(" +")
	norm := func(s string) string { return spaces.ReplaceAllString(s, " ") }
	all := norm(examples + "\n" + encodingRows)
	results := make(map[string]bool)
	re := regexp.MustCompile("(?m)^  after hex  (.*)\n  removed=(\\d+) added=(\\d+) ")
	for _, m := range re.FindAllStringSubmatch(examples, -1) {
		results[m[1]+":"+m[2]+"/"+m[3]] = true
	}
	re = regexp.MustCompile("(?m)^ (?:overwrite|new file) .*?((?:[0-9A-F]{2} )*[0-9A-F]{2}) removed (\\d+) added (\\d+)$")
	for _, m := range re.FindAllStringSubmatch(norm(examples), -1) {
		results[m[1]+":"+m[2]+"/"+m[3]] = true
	}
	hexToken := regexp.MustCompile("\x60((?:[0-9A-F]{2} )*[0-9A-F]{2})\x60")
	pair := regexp.MustCompile("(?:removed=(\\d+) added=(\\d+))|(?:\\| (\\d+)/(\\d+) \\|)|(?:\x60 (\\d+)/(\\d+) \\|)")
	checkedHex, checkedPairs := 0, 0
	inBlock := false
	for n, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(line, "\x60\x60\x60") {
			inBlock = !inBlock
		}
		if inBlock {
			continue
		}
		tokens := hexToken.FindAllStringSubmatch(line, -1)
		for _, token := range tokens {
			checkedHex++
			if !strings.Contains(all, token[1]) {
				t.Errorf("doc line %d byte sequence %q missing", n+1, token[1])
			}
		}
		if m := pair.FindStringSubmatch(line); len(tokens) > 0 && m != nil {
			checkedPairs++
			key := tokens[len(tokens)-1][1] + ":" + m[1] + m[3] + m[5] + "/" + m[2] + m[4] + m[6]
			if !results[key] {
				t.Errorf("doc line %d result and counts %q missing", n+1, key)
			}
		}
	}
	e3 := regexp.MustCompile("(?s)\n원본 ([0-9A-F \n]+)결과 ([0-9A-F \n]+)removed=(\\d+) added=(\\d+)").FindStringSubmatch(doc)
	if len(e3) != 5 {
		t.Fatal("missing E3 byte block")
	}
	joined := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	if !strings.Contains(all, joined(e3[1])) || !results[joined(e3[2])+":"+e3[3]+"/"+e3[4]] {
		t.Errorf("documented E3 bytes and counts do not match")
	}
	if checkedHex+1 != 104 || checkedPairs != 40 {
		t.Errorf("checked %d byte examples and %d count pairs, want 104 and 40", checkedHex+1, checkedPairs)
	}
}

func TestDiffBoundaries(t *testing.T) {
	for _, tt := range []struct {
		name           string
		bLength        int
		removed, added int
		upperBound     bool
	}{
		{"1999", 999, 1000, 999, false},
		{"2000", 1000, 1000, 1000, false},
		{"2001", 1001, 2000, 2001, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			before := strings.Repeat("a\n", 1000) + strings.Repeat("b\n", 1000)
			after := strings.Repeat("b\n", tt.bLength) + strings.Repeat("a\n", 1000)
			got := Count([]byte(before), []byte(after))
			if got.Removed != tt.removed || got.Added != tt.added || got.UpperBound != tt.upperBound {
				t.Errorf("got %+v, want removed=%d added=%d upper=%v", got, tt.removed, tt.added, tt.upperBound)
			}
		})
	}
}

func TestResourceBoundary(t *testing.T) {
	scenarios := map[string]func(*testing.T){
		"original-bytes": func(t *testing.T) {
			at := bytes.Repeat([]byte{'a'}, 32<<20)
			checkCode(t, Validate(at), "")
			checkCode(t, Validate(append(at, 'a')), codes.TargetTooLarge)
		},
		"original-lines": func(t *testing.T) {
			at := bytes.Repeat([]byte{'\n'}, 1000000)
			checkCode(t, Validate(at), "")
			checkCode(t, Validate(append(at, 'a')), codes.TargetTooLarge)
		},
		"result-bytes": func(t *testing.T) {
			at := strings.Repeat("a", 32<<20)
			_, problem := Write(nil, []string{at}, true, false)
			checkCode(t, problem, "")
			_, problem = Write(nil, []string{at}, false, false)
			checkCode(t, problem, codes.TargetTooLarge)
		},
		"result-lines": func(t *testing.T) {
			body := make([]string, 1000001)
			_, problem := Write(nil, body, true, false)
			checkCode(t, problem, "")
			_, problem = Write(nil, body, false, false)
			checkCode(t, problem, codes.TargetTooLarge)
		},
		"pair-below":         func(t *testing.T) { checkPairCap(t, 1999, 2001, true, "") },
		"pair-equal":         func(t *testing.T) { checkPairCap(t, 2000, 2000, true, "") },
		"pair-above-mixed":   func(t *testing.T) { checkPairCap(t, 41, 97561, true, codes.ChangeTooLarge) },
		"pair-above-uniform": func(t *testing.T) { checkPairCap(t, 41, 97561, false, "") },
	}
	const childKey = "MYEDIT_TEST_ENGINE_BOUNDARY"
	if scenario := os.Getenv(childKey); scenario != "" {
		if run := scenarios[scenario]; run != nil {
			run(t)
		} else {
			t.Fatalf("unknown test scenario %q", scenario)
		}
		return
	}
	for name := range scenarios {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestResourceBoundary$")
			cmd.Env = append(os.Environ(), childKey+"="+name)
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, output)
			}
		})
	}
}

func checkPairCap(t *testing.T, m, n int, mixed bool, code codes.Code) {
	t.Helper()
	first := "a\r\n"
	if mixed {
		first = "a\n"
	}
	before := first + strings.Repeat("a\r\n", m-2) + "b\r\n"
	body := make([]string, n)
	for i := 0; i < n-1; i++ {
		body[i] = "b"
	}
	body[n-1] = "a"
	_, problem := Write([]byte(before), body, false, true)
	checkCode(t, problem, code)
}

func checkCode(t *testing.T, problem *Error, want codes.Code) {
	t.Helper()
	if problem == nil && want != "" || problem != nil && problem.Code != want {
		t.Errorf("got %v, want %q", problem, want)
	}
}
