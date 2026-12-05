//go:build unix

package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func configureShellExit(*exec.Cmd, string) {}

func shellDeliveries(t *testing.T) []delivery {
	t.Helper()
	if os.Getenv("CI") != "" && os.Getenv("MYEDIT_TEST_SHELLS") == "" {
		t.Skip("shell matrix runs on the primary CI runners")
	}
	var configured []delivery
	names := []string{"bash", "zsh", "sh", "pwsh"}
	if runtime.GOOS == "darwin" {
		names = []string{"zsh", "bash", "pwsh"}
	}
	for _, name := range names {
		exe, err := exec.LookPath(name)
		if err != nil {
			if os.Getenv("CI") != "" {
				t.Fatal(err)
			}
			continue
		}
		if name == "pwsh" {
			configured = append(configured, delivery{"pwsh-input", exe, "input", "opaque"}, delivery{"pwsh-here", exe, "here", "ending"})
			continue
		}
		for _, form := range []string{"input", "redirect", "heredoc"} {
			wire := "opaque"
			if form == "heredoc" {
				wire = "ending"
			}
			configured = append(configured, delivery{name + "-" + form, exe, form, wire})
		}
	}
	return configured
}

func shellArgs(t *testing.T, shell delivery, tc deliveredCase, input string) []string {
	if filepath.Base(shell.shell) == "pwsh" {
		return powerShellDelivery(t, tc, input, shell.form)
	}
	return bashDelivery(tc, input, shell.form)
}
