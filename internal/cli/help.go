package cli

// HelpRequested handles only dedicated help calls, never option values or paths.
func HelpRequested(args []string) bool {
	if len(args) == 1 {
		return args[0] == "--help"
	}
	if len(args) == 2 && args[1] == "--help" {
		switch args[0] {
		case "write", "patch", "replace", "undo":
			return true
		}
	}
	return false
}

const Name = "heredoc-replace"

const Help = Name + ` - file edits for coding agents without shell heredocs

Usage:
  heredoc-replace write <path> [--overwrite] [--input <request-file>] [--root <dir>] [--json | --agent]
  heredoc-replace patch <path> [--input <request-file>] [--root <dir>] [--json | --agent]
  heredoc-replace undo <path> [--root <dir>] [--json | --agent]
  heredoc-replace --help | heredoc-replace <write|patch|undo> --help
  heredoc-replace --version

Conditional options (disabled unless specified):
  --expect-sha256 <64 hex digits>  Require the raw file hash read earlier.
                                 Allowed for patch and write --overwrite.
  --input-timeout <duration>      Bound total stdin pipe/socket reception, e.g. 30s.
                                 Requires EOF; cannot be combined with --input.
                                 Does not interrupt writing or syntax checking.

write creates a new file; write --overwrite requires an existing file.
patch matches exact whole lines. Add context or OLD's line=N if they repeat.
replace is accepted as an alias for patch.
undo reverts only the last write, using the same root and account.

Create a file (request file example):
@@@ WRITE 7c41a6f0
hello
@@@ DONE 7c41a6f0
@@@ END 7c41a6f0 ✓

Replace part of a file:
@@@ OLD 2a0f91c8
hello
@@@ NEW 2a0f91c8
world
@@@ DONE 2a0f91c8
@@@ END 2a0f91c8 ✓

Save the block as UTF-8, then run:
  heredoc-replace write hello.txt --input create.request --agent
  heredoc-replace patch hello.txt --input edit.request --agent
  heredoc-replace undo hello.txt --agent

Choose a new tag absent from the content for each request. Every marker in one
request uses that tag. The final check mark is exactly U+2713 (UTF-8 E2 9C 93).
One request edits one file; patch may contain several OLD/NEW/DONE blocks.
Without --input, write/patch read stdin to EOF. Prefer a request file or direct
stdin; a shell heredoc still needs its own collision-free delimiter.

Results:
  written=yes/no/unknown says whether this call changed the file.
  check=pass/syntax-error/tool-error/timeout/skipped is a separate syntax result.
  Syntax checks run AFTER writing. A nonzero exit does not imply an unchanged file.
  --json returns one JSON result. --agent adds exit_code and next_action to JSON.
  Read next_action even on nonzero exits; the wrapper never retries or undoes.
  check=pass does not replace a project build or test run.
  anchor-not-found may include up to 3 advisory candidates with escaped whitespace.
  Candidates never change the exact matching rule and are never applied automatically.
  Request errors describe expected markers, received input, and truncation progress.

Exit codes:
  0 done; 10 written with syntax error; 11 written, syntax check inconclusive.
  12 written, later step failed: inspect; never resend or undo this failed call.
  20 fix command; 21 fix request/path; 22 fix environment (internal-error: report).
  23 unchanged, apply failed; 30 write outcome unknown: inspect before any new edit.

--root overrides MYEDIT_ROOT, then Git root, then the current directory.
Targets must remain inside root. Existing UTF-8 BOM, line endings and permissions
are preserved. Undo is one level; external changes make undo refuse.
`
