# heredoc-replace

Edit UTF-8 text files without shell heredocs. Use `write` to create a file, `patch` to change exact lines, and `undo` to restore the last write. The npm package includes the native GitHub release binaries for Windows, macOS, and Linux on x64 and ARM64.

```sh
npm install -g heredoc-replace
heredoc-replace --version
heredoc-replace --help
```

[Usage and examples](https://github.com/vp-k/heredoc-replace#first-edit) · [GitHub releases](https://github.com/vp-k/heredoc-replace/releases)

## Building the package

Set `version` in `package.json` to the GitHub release version without the leading `v`. Download its six archives and `SHA256SUMS` into one directory, then run this command from the project root:

```sh
python packaging/npm/pack.py path/to/release-assets path/to/output
```

Install the generated `.tgz` with `npm install -g /absolute/path/to/heredoc-replace-1.0.0.tgz` and run `heredoc-replace --version` to check it.
