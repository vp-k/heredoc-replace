# heredoc-replace

[English](README.md) · [한국어](README.ko.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Português (Brasil)](README.pt-BR.md)

**面向 Codex、Claude Code 等编程代理的文件编辑 CLI，可替代用 heredoc 写文件的方式。** 通过请求文件或标准输入传入 UTF-8 内容，保留 Shell 特殊字符的原样，只修改与原文精确匹配的行。Windows、macOS 和 Linux 均可使用单个可执行文件运行。

[安装](#安装) · [运行示例](examples/demo/) · [代理集成](#代理集成) · [报告问题](https://github.com/vp-k/heredoc-replace/issues/new?template=bug.yml)

<img src="docs/assets/demo-en.png" alt="heredoc-replace: write, patch, undo" width="960">

| 命令 | 用途 |
| --- | --- |
| `write` | 新建文件。使用 `--overwrite` 可以覆盖整个文件。 |
| `patch` | 替换与原文锚点精确匹配的行。 |
| `undo` | 撤销对同一文件的最近一次写入。 |

在 24 个对至少 300 行文件修改 1 至 2 行的样本中，使用公开 BPE 分词器统计，`patch` 请求与响应的令牌数最多为取得相同结果的 heredoc 全量重写的 **14.47%**。 [测量方法及结果](tools/tokens/)

## 安装

**Homebrew（macOS 和 Linux）**

```sh
brew install vp-k/tap/heredoc-replace
```

**Scoop（Windows）**

```powershell
scoop bucket add heredoc-replace https://github.com/vp-k/heredoc-replace
scoop install heredoc-replace/heredoc-replace
```

**npm（Node.js 18 或更高版本）**

```sh
npm install -g heredoc-replace
```

手动安装时，请下载与系统和 CPU 对应的归档文件及 `SHA256SUMS`。校验哈希后解压，将可执行文件加入 PATH，再运行 `heredoc-replace --version`。从源码构建需要 Go 1.25.5。 [GitHub Releases](https://github.com/vp-k/heredoc-replace/releases) · [从源码构建](README.md#build-from-source)

## 首次编辑

当 `settings.txt` 中有两处 `timeout=30` 时，在原文锚点中加入 `[worker]` 就能只修改这一节。将下面的请求以 UTF-8 保存为 `patch.request`，然后在包含目标文件的项目中执行命令。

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

```text
heredoc-replace patch settings.txt --input patch.request --agent
heredoc-replace undo settings.txt --agent
```

完整示例在临时项目中演示 `write → patch → undo`。 [Bash 和 PowerShell 示例](examples/demo/) · [请求格式](docs/02_input_format_v1.md)

## 代理集成

`--agent` 以一行 JSON 返回写入结果、语法检查结果和下一步操作。将原文逐行复制到 `OLD`，包括空格和制表符。若收到 `next_action=inspect-file` 或没有收到结果，先重新读取目标文件再决定如何操作。`undo` 使用与写入时相同的项目根目录、用户和状态目录。

```json
{"status":"ok","command":"patch","path":"settings.txt","written":"yes","change":"modified","removed":1,"added":1,"check":"skipped","exit_code":0,"next_action":"done"}
```

[代理集成指南](docs/06_agent_integration_v1.md)

## 兼容性与验证

保留 UTF-8 文本原有的 BOM 和换行符。目标文件和状态目录需位于各系统支持的卷上：本地 NTFS、本地 APFS 或 HFS+，以及 Linux 的 ext2–4、XFS、Btrfs、tmpfs。

Windows、Linux 和 macOS 均通过了基础测试及长时间测试。Windows AMD64 的最低实测环境是本地 NTFS 上的 Windows 10 22H2 内部版本 19045。Codex 和 Claude Code 各自完成了四项 CLI 编辑任务。 [各平台验证记录](docs/10_release_verification_2026-12-05.md) · [Codex 与 Claude Code 评估](docs/08_agent_evaluation_2026-12-05.md)

## 许可证

[MIT](LICENSE) · [golang.org/x/sys 许可证声明](third_party/x-sys-LICENSE)
