# heredoc-replace

[English](README.md) · [한국어](README.ko.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Português (Brasil)](README.pt-BR.md)

**A file-editing CLI for coding agents that use heredocs to write files.** Send UTF-8 requests through a file or stdin, preserve literal shell characters, and patch exact lines without resending the entire file. Runs as a single executable on Windows, macOS, and Linux.

[Install](#install) · [Runnable demo](examples/demo/) · [Agent integration](#agent-integration) · [Report a bug](https://github.com/vp-k/heredoc-replace/issues/new?template=bug.yml)

<img src="docs/assets/demo-en.png" alt="Editing only the worker timeout in two matching settings and restoring it with undo" width="960">

| Command | What it does |
| --- | --- |
| `write` | Creates a file. Use `--overwrite` to replace its entire contents. |
| `patch` | Replaces lines matched by exact source anchors. |
| `undo` | Reverts the most recent write to the same file. |

With `--agent`, the CLI returns the write outcome, syntax-check result, and next action in one JSON line. In 24 one- or two-line edits to files of at least 300 lines, the `patch` request and response used at most **14.47%** of the tokens needed to rewrite the whole file with a heredoc. The benchmark uses a fixed public BPE tokenizer. [Method and full results](tools/tokens/)

## Install

**Homebrew (macOS and Linux)**

```sh
brew install vp-k/tap/heredoc-replace
```

**Scoop (Windows)**

```powershell
scoop bucket add heredoc-replace https://github.com/vp-k/heredoc-replace
scoop install heredoc-replace/heredoc-replace
```

**npm (Node.js 18 or later)**

```sh
npm install -g heredoc-replace
```

You can also download the archive for your OS and CPU along with `SHA256SUMS`. [GitHub Releases](https://github.com/vp-k/heredoc-replace/releases)

| OS | Archive suffix | Executable |
| --- | --- | --- |
| macOS | `_darwin_amd64.tar.gz` or `_darwin_arm64.tar.gz` | `heredoc-replace` |
| Linux | `_linux_amd64.tar.gz` or `_linux_arm64.tar.gz` | `heredoc-replace` |
| Windows | `_windows_amd64.zip` or `_windows_arm64.zip` | `heredoc-replace.exe` |

Use `amd64` for 64-bit Intel and AMD processors, or `arm64` for Apple Silicon and 64-bit ARM. Compare the archive hash with `SHA256SUMS` using `shasum -a 256` on macOS, `sha256sum` on Linux, or `Get-FileHash -Algorithm SHA256` in PowerShell. Extract it, put the executable on PATH, and run `heredoc-replace --version`.

The earliest tested Windows AMD64 setup is Windows 10 22H2 build 19045 on local NTFS. The v1 distribution uses unsigned binaries. If the OS blocks execution, verify the source and checksum, then build from source if needed. [Packaging and verification](https://github.com/vp-k/heredoc-replace/blob/master/docs/07_implementation_plan_v1.md#배포)

### Build from source

Use Go 1.25.5 and a Git account with access to the repository.

```text
git clone https://github.com/vp-k/heredoc-replace.git
cd heredoc-replace
```

On macOS and Linux:

```bash
mkdir -p build
CGO_ENABLED=0 GOTOOLCHAIN=local go build -p 1 -trimpath -o build/heredoc-replace ./cmd/myedit
export PATH="$PWD/build:$PATH"
heredoc-replace --version
```

In Windows PowerShell:

```powershell
New-Item -ItemType Directory -Force -Path build | Out-Null
$env:CGO_ENABLED = '0'
$env:GOTOOLCHAIN = 'local'
go build -p 1 -trimpath -o build/heredoc-replace.exe ./cmd/myedit
$env:Path = "$(Join-Path (Get-Location).Path 'build');$env:Path"
heredoc-replace --version
```

## First edit

In a `settings.txt` containing duplicate `timeout=30` values, include `[worker]` in the source anchor to edit only that section. Save this UTF-8 request as `patch.request`:

```text
@@@ OLD 2a0f91c8
[worker]
timeout=30
@@@ NEW 2a0f91c8
[worker]
timeout=60
@@@ DONE 2a0f91c8
@@@ END 2a0f91c8 ✓
```

Run these commands from the project containing `settings.txt` and the request:

```text
heredoc-replace patch settings.txt --input patch.request --agent
heredoc-replace undo settings.txt --agent
```

The demo creates its own temporary project and exercises `write → patch → undo`. [Copyable Bash and Windows PowerShell commands](examples/demo/)

- A request targets one file. A patch can contain several `OLD/NEW/DONE` blocks.
- Use the same eight-digit hexadecimal tag in each marker, choose a tag absent from the body, and include `✓` (U+2713) on the final marker.
- Copy `OLD` lines exactly, including spaces and tabs. Add context or use `@@@ OLD <tag> line=N` to disambiguate a match.
- For direct stdin delivery, omit `--input` and close the stream after the request. In PowerShell 5.1, pass a UTF-8 request file with `--input`.

[Request format](docs/02_input_format_v1.md) · [Anchors and line endings](docs/03_edit_engine_v1.md)

## Agent integration

Add the following to your project's agent instructions:

```text
Use heredoc-replace write, patch, and undo for file edits.
Read heredoc-replace --help for the request format. Send UTF-8 request files with --input.
Copy source lines exactly into OLD, including whitespace.
Use --agent and inspect the exit code along with written, check, and next_action.
If no result arrives or next_action=inspect-file, read the target again before deciding what to do.
Use the same project root, user, and state directory for undo.
```

```json
{"status":"ok","command":"patch","path":"settings.txt","written":"yes","change":"modified","removed":1,"added":1,"check":"skipped","exit_code":0,"next_action":"done"}
```

- `written` tells you whether the file changed. `check` reports the syntax checker separately. Exit codes `10` and `11` mean the write already happened.
- Pass the original file's hash via `--expect-sha256` to reject stale input for `patch` or `write --overwrite`.
- `--input-timeout 30s` sets a stdin read deadline. Use it only with stdin.
- `undo` covers the most recent write to a file. It refuses to restore it if the target has changed since that write.

[Agent instructions and remote delivery](docs/06_agent_integration_v1.md) · [CLI and exit codes](docs/01_cli_interface_v1.md) · [Syntax checks](docs/05_syntax_check_v1.md)

## Compatibility

- UTF-8 text files. Existing BOM and line endings are preserved. Inputs and results support up to 32 MiB and one million lines each.
- The target and state directory must both use supported storage. Windows uses local NTFS, macOS uses local APFS or HFS+, and Linux uses ext2–4, XFS, Btrfs, or tmpfs. Place the working tree and state on supported volumes in containers.
- The project root is resolved from `--root`, `MYEDIT_ROOT`, the Git root, or the current directory, in that order. The target must stay inside the root.
- `replace` remains a compatibility alias for `patch`. Existing requests and undo records still work.

[Filesystem and safety rules](docs/04_safety_v1.md)

## Verification

The base and long-running suites passed on Windows, Linux, and macOS. Platform checks also covered NTFS replacement and deletion on Windows 10 22H2 and Docker and SSH input delivery on Linux. [Full record and remaining release checks](docs/10_release_verification_2026-12-05.md)

In a macOS ARM64 pilot, Codex and Claude Code each completed four CLI editing tasks, including a one-line change in a 3,000-line file. Their built-in tools and heredoc also completed the tasks. [Evaluation, timings, and token counts](docs/08_agent_evaluation_2026-12-05.md)

If the demo helps with your workflow, consider starring the repository. [Feedback and reproducible reports](https://github.com/vp-k/heredoc-replace/issues)

## License

[MIT](LICENSE) · [golang.org/x/sys notice](third_party/x-sys-LICENSE)
