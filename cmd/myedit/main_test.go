package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestProcess(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want string
		exit int
	}{
		{"undo-input-json", []string{"undo", "a.py", "--input", "r.txt", "--json"}, "{\"status\":\"fail\",\"command\":\"undo\",\"path\":null,\"written\":\"no\",\"check\":\"skipped\",\"code\":\"option-not-allowed\",\"arg\":\"--input\",\"hint\":\"remove the option; it does not apply to this command\"}\n", 20},
		{"version", []string{"--version"}, "heredoc-replace (devel)\n", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], tt.args...)
			cmd.Env = append(os.Environ(), "MYEDIT_M1_CHILD=1")
			input, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			defer input.Close()
			got, err := cmd.CombinedOutput()
			exit := 0
			if e, ok := err.(*exec.ExitError); ok {
				exit = e.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want || exit != tt.exit {
				t.Errorf("got %q / exit %d, want %q / exit %d", got, exit, tt.want, tt.exit)
			}
		})
	}
}

func TestHelpDoesNotReadStdin(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"write", "--help"}, {"patch", "--help"}, {"replace", "--help"}, {"undo", "--help"}} {
		t.Run(strings.Join(args, "-"), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], args...)
			cmd.Env = append(os.Environ(), "MYEDIT_M1_CHILD=1")
			input, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			defer input.Close()
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("help did not finish with open stdin: %v / %s", err, output)
			}
			for _, required := range []string{"heredoc-replace write <path>", "heredoc-replace patch <path>", "heredoc-replace undo <path>", "@@@ END", "✓", "U+2713", "AFTER writing", "next_action"} {
				if !strings.Contains(string(output), required) {
					t.Errorf("help is missing %q", required)
				}
			}
		})
	}
}

func TestMain(m *testing.M) {
	if os.Getenv("MYEDIT_M1_CHILD") == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}
