# heredoc-replace

[English](README.md) · [한국어](README.ko.md) · [日本語](README.ja.md) · [简体中文](README.zh-CN.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Português (Brasil)](README.pt-BR.md)

**파일 쓰기용 heredoc을 대신하는 Codex·Claude Code용 CLI입니다.** 수정할 줄과 원문을 UTF-8 요청 파일이나 stdin으로 보냅니다. `$HOME`, 백틱, `EOF`가 들어간 본문도 셸 해석 없이 그대로 전달됩니다. Windows·macOS·Linux에서 실행 파일 하나로 동작합니다.

[설치](#설치) · [예제 실행](https://github.com/vp-k/heredoc-replace/tree/master/examples/demo) · [에이전트 연동](#에이전트에-연결하기) · [버그 신고](https://github.com/vp-k/heredoc-replace/issues/new?template=bug.yml)

<img src="docs/assets/demo.png" alt="settings.txt의 timeout 두 곳 중 worker 한 곳만 30에서 60으로 바꾼 뒤 undo로 복원한 실제 실행 예제" width="960">

| 명령 | 하는 일 |
|---|---|
| `heredoc-replace write` | 새 파일을 만듭니다. `--overwrite`를 주면 기존 파일 전체를 바꿉니다. |
| `heredoc-replace patch` | 정확히 일치하는 원문 앵커를 찾아 해당 줄만 바꿉니다. |
| `heredoc-replace undo` | 같은 파일의 마지막 쓰기 한 건을 되돌립니다. |

`--agent`를 붙이면 에이전트가 쓰기 여부, 구문 검사 결과, 다음 행동을 JSON 한 줄로 읽을 수 있습니다. 300줄 이상 파일의 1~2줄 편집 표본 24건에서 공개 BPE로 센 `patch` 요청·응답 토큰 수는 같은 결과를 내는 heredoc 전체 쓰기의 최대 **14.47%**였습니다. [측정 방법과 전체 결과](https://github.com/vp-k/heredoc-replace/tree/master/tools/tokens)

## 설치

**Homebrew (macOS·Linux)**

```sh
brew install vp-k/tap/heredoc-replace
```

**Scoop (Windows)**

```powershell
scoop bucket add heredoc-replace https://github.com/vp-k/heredoc-replace
scoop install heredoc-replace/heredoc-replace
```

**npm (Node.js 18 이상)**

```sh
npm install -g heredoc-replace
```

직접 설치하려면 운영체제와 CPU에 맞는 바이너리 묶음과 `SHA256SUMS`를 받습니다. 바이너리 묶음은 `heredoc-replace_<버전>_<os>_<arch>` 형태이고 파일명에는 태그의 `v`를 뺀 버전이 들어갑니다. [GitHub Releases](https://github.com/vp-k/heredoc-replace/releases)

| 운영체제 | 파일명 끝부분 | 실행 파일 |
|---|---|---|
| macOS | `_darwin_amd64.tar.gz` 또는 `_darwin_arm64.tar.gz` | `heredoc-replace` |
| Linux | `_linux_amd64.tar.gz` 또는 `_linux_arm64.tar.gz` | `heredoc-replace` |
| Windows | `_windows_amd64.zip` 또는 `_windows_arm64.zip` | `heredoc-replace.exe` |

Intel·AMD 64비트는 `amd64`, Apple Silicon과 64비트 ARM은 `arm64`입니다. macOS의 `shasum -a 256`, Linux의 `sha256sum`, PowerShell의 `Get-FileHash -Algorithm SHA256`로 받은 묶음의 해시를 구합니다. `SHA256SUMS`의 같은 파일명에 적힌 값과 일치하면 압축을 풀고 실행 파일을 PATH에 둡니다. `heredoc-replace --version`으로 설치를 확인합니다.

Windows AMD64에서 검증한 최소 환경은 Windows 10 22H2 빌드 19045의 로컬 NTFS입니다.

첫 버전의 바이너리는 서명 없이 배포합니다. macOS Gatekeeper, Windows SmartScreen 또는 Smart App Control이 실행을 막으면 받은 출처와 해시를 확인하고 필요하면 소스에서 빌드합니다. [배포 절차](https://github.com/vp-k/heredoc-replace/blob/master/docs/07_implementation_plan_v1.md#배포)

### 소스에서 빌드

바이너리 묶음이 없으면 Go 1.25.5와 저장소에 읽기 권한이 있는 Git 계정으로 빌드할 수 있습니다.

```text
git clone https://github.com/vp-k/heredoc-replace.git
cd heredoc-replace
```

macOS·Linux에서 실행합니다.

```bash
mkdir -p build
CGO_ENABLED=0 GOTOOLCHAIN=local go build -p 1 -trimpath -o build/heredoc-replace ./cmd/myedit
export PATH="$PWD/build:$PATH"
heredoc-replace --version
```

Windows PowerShell에서 실행합니다.

```powershell
New-Item -ItemType Directory -Force -Path build | Out-Null
$env:CGO_ENABLED = '0'
$env:GOTOOLCHAIN = 'local'
go build -p 1 -trimpath -o build/heredoc-replace.exe ./cmd/myedit
$env:Path = "$(Join-Path (Get-Location).Path 'build');$env:Path"
heredoc-replace --version
```

태그가 없는 소스 체크아웃의 개발 빌드는 `(devel)` 또는 커밋 기반 버전으로 표시됩니다.

## 첫 편집

`settings.txt`에 `timeout=30`이 두 번 나와도 `OLD`에 `[worker]`를 함께 넣으면 그 구역만 수정합니다. 아래 내용을 UTF-8 `patch.request`로 저장합니다.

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

`settings.txt`와 요청 파일이 있는 프로젝트에서 실행합니다.

```text
heredoc-replace patch settings.txt --input patch.request --agent
heredoc-replace undo settings.txt --agent
```

빈 임시 프로젝트에서 `write → patch → undo`를 실행하고 결과를 확인할 수 있습니다. [Bash·Windows PowerShell 복사 예제](https://github.com/vp-k/heredoc-replace/tree/master/examples/demo)

### 요청 파일 작성법

요청 파일은 UTF-8로 저장합니다. `heredoc-replace --help`에서 복사할 수 있는 `WRITE`와 `OLD/NEW` 예제를 볼 수 있습니다.

- 요청 하나는 파일 하나를 다룹니다. `patch` 요청에 `OLD/NEW/DONE` 블록을 여러 개 담을 수 있습니다.
- 모든 표지에 같은 태그를 씁니다. 요청마다 본문에 없는 8자리 16진수 태그를 고르고 마지막 표지에는 `✓`(U+2713)를 붙입니다.
- `OLD`에는 원본에서 공백과 탭까지 그대로 복사한 줄을 넣습니다. 두 곳 이상에서 일치하면 주변 줄을 추가하거나 `@@@ OLD <tag> line=N`으로 시작 줄을 지정합니다.
- 실행기가 stdin을 직접 연결한다면 `--input`을 생략하고 요청을 다 보낸 뒤 EOF로 닫습니다. PowerShell 5.1에서는 UTF-8 요청 파일을 `--input`으로 넘깁니다.

[요청 형식](https://github.com/vp-k/heredoc-replace/blob/master/docs/02_input_format_v1.md) · [앵커와 줄바꿈 규칙](https://github.com/vp-k/heredoc-replace/blob/master/docs/03_edit_engine_v1.md)

## 에이전트에 연결하기

프로젝트의 에이전트 지침에 다음 내용을 붙입니다. 전체 지침에는 재시도, 원격 호출, 요청 파일 처리 규칙이 있습니다. [에이전트 연동](https://github.com/vp-k/heredoc-replace/blob/master/docs/06_agent_integration_v1.md#--agent용-짧은-지침)

```text
파일 편집에는 heredoc-replace write, patch, undo를 사용합니다.
heredoc-replace --help에서 요청 예제를 확인하고, write와 patch에는 UTF-8 요청 파일을 --input으로 넘깁니다.
patch의 OLD에는 원문 줄을 공백까지 그대로 넣습니다.
--agent로 호출하고 종료 코드와 함께 JSON의 written, check, next_action을 읽습니다.
결과가 없거나 next_action=inspect-file이면 대상 파일을 먼저 다시 읽습니다.
undo는 쓰기와 같은 루트, 계정, 상태 디렉터리에서 호출합니다.
```

`--agent`는 JSON 한 줄에 실제 종료 코드인 `exit_code`와 다음 행동인 `next_action`을 제공합니다. 위 `patch` 예제의 결과는 다음과 같습니다.

```json
{"status":"ok","command":"patch","path":"settings.txt","written":"yes","change":"modified","removed":1,"added":1,"check":"skipped","exit_code":0,"next_action":"done"}
```

- `written`은 파일 변경 여부이고 `check`는 구문 검사 결과입니다. 종료 코드 `10`과 `11`에서도 파일은 이미 바뀌었습니다.
- `next_action=inspect-file`이거나 전송 오류로 결과가 없으면 현재 파일을 다시 읽고 판단합니다. 구문 오류는 새 요청을 만들어 고칩니다.
- `--expect-sha256`에 수정 요청을 만들기 전 읽은 원본의 해시를 넘기면, 원본이 바뀌었을 때 쓰기를 거부합니다. `patch`와 `write --overwrite`에서 쓸 수 있습니다.
- `--input-timeout 30s`처럼 stdin 파이프 수신 기한을 지정할 수 있습니다. `--input`을 쓸 때는 생략합니다.

[출력과 종료 코드 계약](https://github.com/vp-k/heredoc-replace/blob/master/docs/01_cli_interface_v1.md#에이전트-래퍼---agent) · [구문 검사 범위](https://github.com/vp-k/heredoc-replace/blob/master/docs/05_syntax_check_v1.md)

## 지원 범위와 호환성

- 대상은 UTF-8 일반 텍스트 파일입니다. 기존 파일을 편집할 때 BOM과 줄바꿈을 보존하며, 보존해야 할 속성을 유지할 수 없으면 쓰기를 거부합니다. 원본과 결과는 각각 32 MiB 및 100만 줄까지 처리합니다. [크기와 형식 제한](https://github.com/vp-k/heredoc-replace/blob/master/docs/03_edit_engine_v1.md)
- 대상과 상태 디렉터리는 지원 볼륨에 있어야 합니다. Windows는 로컬 NTFS, macOS는 로컬 APFS·HFS, Linux는 ext2~4·XFS·Btrfs·tmpfs를 받습니다. Linux 컨테이너는 작업 트리와 상태 위치를 지원 볼륨에 둡니다. [지원 파일시스템](https://github.com/vp-k/heredoc-replace/blob/master/docs/04_safety_v1.md#지원-파일시스템)
- 프로젝트 루트는 `--root`, `MYEDIT_ROOT`, Git 루트, 현재 디렉터리 순으로 정합니다. 대상은 루트 안에 있어야 합니다. undo는 파일별 마지막 쓰기 한 건을 되돌리며, 그 뒤 대상이 바뀌면 거부합니다.
- 초기 개발 이름은 `myedit`입니다. `replace`는 `patch`의 별칭이며 기존 요청과 undo 기록을 사용할 수 있습니다. 결과의 `command`에는 실제로 호출한 하위 명령이 들어갑니다.

## 검증 결과

Windows, Linux, macOS의 기본·장시간 시험을 통과했습니다. Windows 10 22H2 NTFS의 Ex 교체·POSIX 삭제와 Linux Docker·SSH 입력 전달도 확인했습니다. [플랫폼별 검증 결과](https://github.com/vp-k/heredoc-replace/blob/master/docs/10_release_verification_2026-12-05.md)

개발 빌드 `e2554c0`을 macOS ARM64에서 실측했습니다. Codex와 Claude Code가 새 파일 쓰기, BOM·CRLF 보존, 중복 앵커 구분, 3,000줄 파일 부분 수정을 CLI로 각각 4건 모두 완료했습니다. 내장 도구와 heredoc도 같은 과제를 통과했습니다. [실측 보고서와 시간·토큰 비교](https://github.com/vp-k/heredoc-replace/blob/master/docs/08_agent_evaluation_2026-12-05.md)

[로컬 테스트 절차](https://github.com/vp-k/heredoc-replace/blob/master/docs/07_implementation_plan_v1.md#로컬-실행) · [출시 조건](https://github.com/vp-k/heredoc-replace/blob/master/docs/07_implementation_plan_v1.md#출시-조건) · [GitHub Actions](https://github.com/vp-k/heredoc-replace/actions)

예제가 작업에 도움이 됐다면 GitHub의 Star로 알려 주세요. 환경별 재현 사례와 도입 의견도 받습니다. [피드백](https://github.com/vp-k/heredoc-replace/issues)

## 라이선스

[MIT](LICENSE) · [golang.org/x/sys 라이선스 고지](third_party/x-sys-LICENSE)
