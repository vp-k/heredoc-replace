package verification

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestAgentInstructionSize(t *testing.T) {
	data, err := os.ReadFile("../docs/06_agent_integration_v1.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	const opener = "### 블록\n\n```text\n"
	_, body, ok := strings.Cut(doc, opener)
	if !ok {
		t.Fatal("missing 06 instruction block")
	}
	base, _, ok := strings.Cut(body, "\n```")
	if !ok {
		t.Fatal("missing closing fence")
	}
	_, table, ok := strings.Cut(doc, "### 덧붙임 줄\n")
	if !ok {
		t.Fatal("missing 06 addendum")
	}
	table, _, _ = strings.Cut(table, "\n### ")
	var appendices []string
	for _, row := range strings.Split(table, "\n") {
		cells := strings.Split(row, "|")
		if len(cells) == 5 {
			cell := strings.TrimSpace(cells[2])
			if strings.HasPrefix(cell, "`") && strings.HasSuffix(cell, "`") {
				appendices = append(appendices, cell[1:len(cell)-1])
			}
		}
	}
	if len(appendices) != 3 {
		t.Fatalf("got %d addenda, want 3", len(appendices))
	}
	rows := regexp.MustCompile(`(?m)^\| 기본 블록[^|]*\| (\d+) \| (\d+) \|$`).FindAllStringSubmatch(doc, -1)
	if len(rows) != 5 {
		t.Fatalf("got %d sizing rows, want 5", len(rows))
	}
	variants := []string{base, base + "\n" + appendices[0], base + "\n" + appendices[1],
		base + "\n" + appendices[2], base + "\n" + strings.Join(appendices, "\n")}
	for i, text := range variants {
		lines, chars := strings.Count(text, "\n")+1, utf8.RuneCountInString(text)
		if lines > 53 || chars > 4328 || rows[i][1] != strconv.Itoa(lines) || rows[i][2] != strconv.Itoa(chars) {
			t.Errorf("row %d: got %d lines, %d characters; table specifies %s lines, %s characters", i+1, lines, chars, rows[i][1], rows[i][2])
		}
	}
}

func TestAgentQuickStartSize(t *testing.T) {
	data, err := os.ReadFile("../docs/06_agent_integration_v1.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(data), "## --agent용 짧은 지침\n")
	if !ok {
		t.Fatal("missing agent quick start")
	}
	_, block, ok := strings.Cut(section, "```text\n")
	if !ok {
		t.Fatal("missing agent quick-start block")
	}
	block, _, ok = strings.Cut(block, "\n```")
	if !ok {
		t.Fatal("missing agent quick-start closing fence")
	}
	if lines, chars := strings.Count(block, "\n")+1, utf8.RuneCountInString(block); lines > 15 || chars > 1500 {
		t.Fatalf("agent quick start grew to %d lines / %d characters", lines, chars)
	}
	for _, required := range []string{"--agent", "next_action", "nonzero exit", "file was written", "never automatically resend", "same root/account/state"} {
		if !strings.Contains(block, required) {
			t.Errorf("quick start omits %q", required)
		}
	}
}
