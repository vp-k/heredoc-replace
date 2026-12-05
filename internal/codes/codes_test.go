package codes

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestDocumentedCodes(t *testing.T) {
	doc, err := os.ReadFile("../../docs/01_cli_interface_v1.md")
	if err != nil {
		t.Fatal(err)
	}
	_, table, ok := strings.Cut(string(doc), "## 오류 코드 목록\n")
	if !ok {
		t.Fatal("error code section not found")
	}
	table, _, _ = strings.Cut(table, "코드 목록은 아래")
	count := 0
	for _, line := range strings.Split(table, "\n") {
		cells := strings.Split(line, "|")
		if len(cells) != 9 {
			continue
		}
		exit, err := strconv.Atoi(strings.TrimSpace(cells[2]))
		if err != nil {
			continue
		}
		code := Code(strings.TrimSpace(cells[1]))
		count++
		t.Run(string(code), func(t *testing.T) {
			want := Definition{
				Exit:    exit,
				Written: strings.TrimSpace(cells[3]),
				Hint:    strings.TrimSpace(strings.TrimSuffix(cells[7], "\r")),
			}
			if got := code.Definition(); got != want {
				t.Fatalf("definition = %#v, want %#v", got, want)
			}
		})
	}
	if count != 44 || len(definitions) != count {
		t.Errorf("doc has %d codes and implementation has %d, want 44 each", count, len(definitions))
	}
}
