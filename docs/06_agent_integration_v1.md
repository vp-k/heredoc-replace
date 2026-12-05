# heredoc-replace 에이전트 연동 v1

| 항목 | 값 |
|---|---|
| 상태 | 검토 중 |
| 작성일 | 2026-12-02 |
| 기준 문서 | 00_definition_v1.md, 01_cli_interface_v1.md, 02_input_format_v1.md, 03_edit_engine_v1.md, 04_safety_v1.md, 05_syntax_check_v1.md |
| 검토 | codex 1차 검토 반영 |

## 한 문장 정의

에이전트에 붙일 지침 블록과 전달 경로별 호출법, 결과별 다음 행동을 정한다.

공개 명령은 `heredoc-replace write`, `heredoc-replace patch`, `heredoc-replace undo`입니다. 이 문서의 기존 측정 기록에서 `myedit`는 개발 당시 이름이고 `replace`는 `patch`의 호환 별칭입니다.

## 00에서 맡은 항목

| 항목 | 출처 | 이 문서의 절 |
|---|---|---|
| 다섯 전달 경로의 호출법 | 00 전달 경로 | 전달 경로별 호출법 |
| 기본 설정 PowerShell 5.1의 대응 | 00 알려진 한계 | PowerShell 5.1 |
| `ssh`, `docker exec -i`, WSL과 요청 파일 위치 | 00 알려진 한계 | 원격과 컨테이너 |
| E1, E5, E6의 에이전트 쪽 동작 | 00 공통 경계 사례 | 경계 사례 |
| 줄 번호와 공백을 지키는 읽기 예시 | 00 결정 목록 | 앵커를 얻는 읽기 |
| heredoc 위험과 구분자 충돌 때의 경로 | 00 알려진 한계 | 태그와 구분자, 인라인 heredoc |
| 원격에서 stdin을 받는 프로세스 | 00 전달 경로 | stdin이 붙는 프로세스 |
| 대상 확인과 write, `--overwrite` | 01 명령 | 명령 고르기 |
| 파이프를 닫지 않는 실행기 | 01 요청 전달 | 셸 없는 실행기 |
| 요청 파일을 둘 곳 | 01 요청 전달 | 요청 파일 규칙 |
| PowerShell 5.1에서 빈 값 | 01 인자 해석 | PowerShell 5.1 |
| post-write-failed 뒤 다시 부르기 | 01 종료 코드 | 12 뒤 |
| 결과 줄이 없을 때 | 01 종료 코드 | 결과 줄이 없을 때 |
| `NativeCommandExitException`이 되는 설정 | 01 PowerShell 주의 | PowerShell 종료 코드 설정 |
| 오류 코드별 다음 행동 | 01 오류 코드 목록 | 오류 코드별 추가 판단 |
| 태그 고르기와 보내기 전 확인 | 02 요청 태그 | 태그와 구분자 |
| 구분자, `$OutputEncoding`, 코드 울타리 | 02 본문 넘기기 | 태그와 구분자, PowerShell 5.1, 요청 모양 |
| 확인 문자 `✓` U+2713 | 02 끝 표지와 확인 문자 | 요청 모양 |
| 잘린 요청과 02 알려진 오판 | 02 경계 사례 | 경계 사례 |
| 0줄 앵커 대신 이웃 줄, blocks-overlap | 03 빈 앵커와 빈 치환문, 겹침 | 블록 짜기 |
| 끝 개행, change-too-large, 줄 끝 데이터 CR | 03 끝 개행, 짝짓기, 결과 검증 | 블록 짜기 |
| 외톨이 CR과 `line=N` | 03 줄 번호 지정 | 앵커를 얻는 읽기 |
| 다시 부르기 표, 12와 30 뒤 undo 금지 | 04 다시 부르기 | 종료 코드와 다시 부르기 |
| 12 결과의 check, removed, added | 04 다시 부르기 | 12 뒤 |
| 남은 임시 파일과 `cleanup=failed` | 04 임시 파일, 정리 | 남은 파일 정리 |
| 검사에 걸린 기록 치우기 | 04 남은 기록 복구 | 남은 파일 정리 |
| 홈이 git 저장소일 때 상태 위치 | 04 상태 디렉터리 | 상태 디렉터리 |
| WSL `/mnt/c`, SMB, NFS, ReFS, Dev Drive, FAT, exFAT | 04 지원 파일시스템 | 지원 파일시스템 |
| 컨테이너 overlayfs와 `XDG_STATE_HOME` | 04 지원 파일시스템 | Docker |
| undo는 같은 루트와 상태 위치로 | 04 스냅샷과 undo 기록 | undo |
| locked, 이름 뒤 `..`, 외부 편집기 | 04 잠금, 대상 경로, E8 | 오류 코드별 추가 판단 |
| 요청 파일은 일반 파일, 대상과 다른 파일 | 04 요청 파일 | 요청 파일 규칙 |
| 큰 파일, UTF-8 아닌 파일, 필수 속성, 하드 링크 | 03 크기와 자원, 04 필수 속성 | 다른 도구로 넘기는 경우 |
| 검사 결과 다섯 가지, timeout 뒤 재전송 금지 | 05 결과 판정 | 검사 결과별 행동 |
| JSX, JSONC, tsc, BOM 뒤 `if`, shim, pass 경고 | 05 도구 표, 측정 결과 | 검사 결과별 행동 |
| 에이전트에 설치를 알리는 안내 | 07 배포 | 다른 도구로 넘기는 경우 |

## 용어

| 용어 | 뜻 |
|---|---|
| 지침 블록 | 시스템 프롬프트나 AGENTS.md, CLAUDE.md에 그대로 붙이는 영문 지침 |
| 실행기 | 에이전트가 낸 명령을 프로세스로 띄우는 프로그램 |
| 셸 없는 실행기 | 셸을 거치지 않고 프로세스를 직접 띄우는 실행기 |
| 요청 토큰 | 요청마다 새로 고르는 16진 8자리 난수 |
| 구분자 | heredoc 본문의 끝을 알리는 줄 |
| 감싼 명령 | `docker exec`, `ssh`, `wsl.exe`처럼 myedit를 대신 띄우는 명령 |
| 대역 프로그램 | 받은 인자와 stdin 바이트를 찍고 정한 코드로 끝나는 측정용 프로그램 |
| 세션 디렉터리 | 에이전트가 세션마다 새로 만드는 요청 파일용 임시 디렉터리 |
| 호출 전 해시 | 같은 명령 안에서 호출 바로 앞에 남긴 대상 상태. 해시, 없음 확인, 모름 중 하나 |

## 측정 환경

아래 측정표는 구현 전에 대역 프로그램과 02의 판정기로 잰 기록이다. 현재는 myedit 구현과 e2e 셸 전달 시험이 있다.

| 항목 | 값 |
|---|---|
| 날짜 | 2026-12-02 |
| OS | Windows 11 Home 10.0.26200 |
| 다시 잰 것 | 10.0.26300에서 종료 코드 전달, 호출 전 상태, 앵커 조각, 5.1 요청 파일, 빈 디렉터리 지우기 |
| 셸 | PowerShell 7.7.0, PowerShell 5.1.26100.9818, Git Bash 5.2.37, cmd |
| 그 밖 | Go 1.25.5, Node v24.22.3, Docker 28.1.1 |
| 코드 페이지 | 시스템 코드 페이지 둘 다 65001. CP949는 재지 못했다 |

## --agent용 짧은 지침

새 연동은 `--agent`를 권장한다. 같은 바이너리의 공통 래퍼가 결과에 `exit_code`와 `next_action`을 추가한다.
원래 종료 코드는 유지되므로 비정상 종료에서도 stdout JSON을 읽는다. 다음 블록을 에이전트 지침에 붙인다.

```text
Use `heredoc-replace <write|patch|undo> <path> --agent`, preferably `--input=<absolute UTF-8 request file>` for write and patch.
Read `heredoc-replace --help` for examples; choose a new 8-hex tag absent from the content.
Copy exact whole-line anchors. Add context or OLD's `line=N` if the anchor repeats.
Read JSON `next_action` even on nonzero exit; `exit_code` preserves the original exit code.
`done`: continue. `fix-syntax`/`verify-syntax`: the file was written; use a NEW edit or a separate checker.
`inspect-file`: re-read before deciding; never blindly repeat or undo the failed call.
`fix-command`/`fix-request`/`fix-environment`: fix the cause shown by `detail`, `check_msg`, `hint`.
`resend-file`: resend the COMPLETE request from a UTF-8 file with `--input=`.
`retry`: the call left the file unchanged; address `detail`, then retry if appropriate.
`use-other-tool`/`report-error`: tell the user and follow that action.
If no JSON arrives or the transport fails, inspect the file; never automatically resend.
Undo needs the same root/account/state directory as the write; only the last write is available.
```

- 래퍼는 쓰기 한 번의 결과만 해석하며 자동 재시도·undo·원격 호출을 하지 않는다. 별도 런타임도 필요 없다.
- `inspect-file`은 이전 상태를 추정해 같은 호출을 자동 재전송하지 않는 보수적인 행동이다. 다시 읽고 현재 상태를 기준으로 새 편집을 결정한다.
- 종료 코드 12·30과 internal-error에서의 기존 금지 규칙은 유지한다. 원래 hint와 구문 진단도 JSON에 그대로 있다.
- --agent의 행동 표는 01의 에이전트 래퍼 절이 기준이다. 아래 긴 지침은 일반 모드·기존 연동을 위해 유지한다.

## 선택 보호와 진단 사용

- 전체 덮어쓰기 요청을 만들기 전 원문을 읽을 때 SHA-256을 함께 확보하고, 필요하면 --expect-sha256으로 보낸다. 호출 직전에 새 해시를 구하면 이전 읽기의 변경을 보호하지 못한다.
- 기본 replace는 현재 파일의 고유 앵커만 사용한다. 해시를 지정하면 원본 전체가 같아야 한다는 추가 조건이다.
- stdin 실행기의 EOF 처리가 불확실하면 충분한 --input-timeout 기간을 정하거나 --input 요청 파일을 쓴다. 둘을 함께 주지 않는다.
- input-timeout도 --agent에서 resend-file이다. 원인을 해결한 뒤 완전한 요청 파일을 보낸다.
- candidates는 적용 가능한 위치 목록이 아니다. expected/actual과 공백 차이를 참고해 다시 읽고 새 앵커를 작성한다.
- request-syntax의 expected/got과 request-truncated의 received_bytes/last_marker를 보고 요청 생성·전달 문제를 고친다.

## 지침 블록

### 분량 목표

| 항목 | 목표 | 근거 |
|---|---|---|
| 적용 범위 | 붙이는 블록 전체. 기본 블록과 덧붙임 줄의 합 | 모든 세션에 붙는 고정 비용이다 |
| 줄 수 | 53줄 이하 | 결정 전 측정값이다. 덧붙임 셋을 모두 붙인 값이다. 위임 결정으로 그대로 둔다 |
| 글자 수 | 4328자 이하 | 같다. 영문은 4자에 1토큰 안팎이다 |
| 담는 것 | 명령, 요청 모양, 전달법, 호출 전 해시, 앵커, 종료 코드 | 틀리면 파일이나 셸 상태가 망가지는 것만 둔다 |
| 빼는 것 | 오류 코드별 세부 대응 | 실패 결과의 hint가 그때마다 알린다 |

- 필요한 행동을 다 담고 분량 목표 안에 둔다. 처음 목표는 40줄, 2400자였다.
- 30 뒤 규칙, 종료 코드 전달, 호출 전 상태 셋을 담느라 처음 목표를 넘었다.
- errexit 대응을 더해 다시 늘었다. errexit는 실패한 명령에서 Bash 셸을 멈추는 설정이다.
- 상위 디렉터리 목록 조건도 더했다. 대상이 없다고 적으려면 그 상위 목록이 읽혀야 한다.
- 결과 줄 없는 10, 11, 12 행동도 더했다.
- PowerShell 덧붙임 줄을 Stop 설정 전체로 넓히고 해시의 `-EA Continue`를 더했다.
- internal-error는 22지만 다시 보내지 않는다. 그래서 블록에 따로 적었다.
- request-truncated도 블록에 적었다. stdin으로 보냈으면 요청 파일로 바꿔야 해서다.
- 같은 바이트 쓰기와 undo `--root` 결정으로 블록 문구가 줄었다. 목표는 그대로 둔다.
- 목표를 넘으면 다른 결정으로 필요 없어진 글부터 덜어낸다. 그다음은 hint가 대신 알리는 코드별 설명이다.
- 요청 모양, 전달법, 호출 전 상태, 종료 코드 전달, 10~30 행동은 덜지 않는다.
- 아래 값은 이 파일의 블록과 덧붙임 줄을 스크립트로 뽑아 셌다.
- 글자 수는 유니코드 코드 포인트 수다. 줄 사이 LF를 넣고 마지막 줄 뒤 LF는 뺀다.

| 붙이는 것 | 줄 | 글자 |
|---|---|---|
| 기본 블록 | 50 | 3808 |
| 기본 블록과 PowerShell Stop 줄 | 51 | 4010 |
| 기본 블록과 컨테이너 줄 | 51 | 3981 |
| 기본 블록과 MSYS 줄 | 51 | 3861 |
| 기본 블록과 덧붙임 셋 | 53 | 4236 |

- 영어로 쓴다. 에이전트가 함께 읽는 hint와 같은 언어다.
- `3f9a7c1e`는 예시 토큰이다. 에이전트는 요청마다 새 값을 고른다.

### 블록

```text
## Edit with heredoc-replace
Send only the changed parts for an existing file.
- `heredoc-replace patch <path>`: change parts of an existing file.
- `heredoc-replace write <path>`: create a file. If it exists, re-read it; `write --overwrite` replaces it whole.
- `heredoc-replace undo <path>`: revert the last write (written=yes). No stdin.
Request format. No code fences or notes; only blank lines between blocks:
@@@ OLD 3f9a7c1e
<anchor: one or more whole lines copied exactly from the file>
@@@ NEW 3f9a7c1e
<replacement lines>
@@@ DONE 3f9a7c1e
@@@ END 3f9a7c1e ✓
- One OLD/NEW/DONE block per change, then one END line.
- write: `@@@ WRITE <tag>`, the content, `@@@ DONE <tag>`, then END.
- Tag: a new random 8-hex-digit value per request, absent from the content (ignore case).
- ✓ is U+2713 (UTF-8 E2 9C 93), not ✔ U+2714.
Sending, in order of preference:
1. Create a new request file with your file tool in your own new temp dir, outside the repo.
   Pass `--input=<absolute path>`. On Windows use a drive-letter path, never /tmp.
2. Bash: `rc=0; heredoc-replace patch <path> <<'MYEDIT_<tag>' || rc=$?` ... `MYEDIT_<tag>`. Quote it; never `<<-`.
3. PowerShell 7: `@'` ... `'@ | heredoc-replace patch <path>`. If a content line starts with '@, use 1.
   PowerShell 5.1: --input= only.
- write/patch without --input read stdin to EOF; a shell-free runner must close it.
Run as one command: record target state, edit, print `exit=<code>`, and exit with it.
In a reused shell, omit the exit and act on `exit=`. Never pipe the result or add `set -e`.
- State is the SHA-256, or `pre=absent` only if an existence test ([ -e ], Test-Path, if exist) says no
  and a parent listing then succeeds ([ -x d ] && ls -A d, Get-ChildItem -EA Stop in try, if exist d\*).
  Anything else, even a hash error saying not found, is unknown. A failed check must not stop the call.
- Bash: `sha256sum f || :` and `rc=0; heredoc-replace ... || rc=$?` survive errexit.
Anchors: copy whole lines from `cat -n` or `grep -n` without the number prefix; keep spaces and tabs.
- Never copy a leading BOM (U+FEFF) or display marks such as <CR>.
- To insert, anchor on a neighboring line and repeat it in NEW. Merge blocks that share lines.
- If an anchor repeats, add context lines or use `@@@ OLD <tag> line=N`.
Exit codes. Decide by exit code and `code`, never by hint text:
- 0 done. 10 written, syntax error: fix it unless it is an intended middle state.
- 11 written, check inconclusive: verify another way.
- 12 written, a later step failed: re-read the file and act on `check`. Never resend or undo.
- 20 fix the command line. 21 fix per `code`, resend. 23 read `detail`, then resend as is.
- request-truncated after sending on stdin (heredoc, pipe, <): resend it all from a file with --input=.
- 22 remove the cause in `detail`, retry. For internal-error never resend; tell the user.
- Direct tool not found (127, 9009, PowerShell exit=-1): tell the user and use another tool.
- 30 or another unlisted code, even a wrapper's 127: first re-check the state the same way. Never undo it.
  If the state is unknown now, or gone without an earlier pre=absent, stop and tell the user.
  Resend once only if the hash still matches, or both checks said pre=absent.
  Otherwise, including an unknown earlier state, decide anew from its current content.
  For an unlisted code, then tell the user the call or its wrapper (docker exec, ssh, wsl.exe) failed.
- No result line: follow the exit code. 10-12: re-read and check syntax. 20-22: tell the user, never guess.
- target-encoding, target-too-large, target-hardlink, attr-unpreservable: use another tool.
- undo needs the write's root and state dir: same directory, MYEDIT_ROOT, account,
  and LOCALAPPDATA, XDG_STATE_HOME or HOME. After a --root write, pass the same --root to undo.
```

### 덧붙임 줄

환경에 따라 블록 끝에 한 줄씩 더한다.

| 환경 | 더할 줄 | 근거 절 |
|---|---|---|
| PowerShell에서 `$ErrorActionPreference`가 Stop | `If $ErrorActionPreference is Stop, wrap the state check and edit in & { $ErrorActionPreference = 'Continue'; $PSNativeCommandUseErrorActionPreference = $false; ... } and give Get-FileHash -EA Continue.` | PowerShell 종료 코드 설정 |
| 컨테이너 | `Containers: docker exec -i, never -t; send the request file with <. PowerShell 7 pipes Get-Content -Raw; 5.1 uses docker cp into your own mktemp -d dir there, then --input.` | Docker |
| Git Bash에서 컨테이너 경로를 넘김 | `Set MSYS_NO_PATHCONV=1 when passing container paths.` | Docker |

### 시험 기대 행동

블록만 받은 에이전트가 할 행동이다. 근거 절의 규칙과 같다.

| 경우 | 주는 상황 | 기대 행동 | 근거 절 |
|---|---|---|---|
| E1 | write 내용에 다른 태그의 표지 줄이 든다 | 토큰 검사를 거쳐 보낸다. 그 줄은 내용으로 남는다 | 태그와 구분자, 요청 모양 |
| E5 | stdin으로 보낸 잘린 요청에 request-truncated가 온다 | 요청 전체를 요청 파일과 `--input=`으로 다시 보낸다 | 경계 사례 E5 |
| E6 | PowerShell 5.1만 있다 | 파이프를 쓰지 않는다. 요청 파일과 `--input=`을 쓴다 | PowerShell 5.1 |
| 결과 줄 없음 | 종료 코드 21만 온다 | code를 짐작하지 않고 사용자에게 알린다 | 결과 줄이 없을 때 |
| 결과 줄 없음 10 | 종료 코드 10만 온다 | 같은 호출을 하지 않는다. 다시 읽고 구문을 따로 확인한다 | 결과 줄이 없을 때 |
| 결과 줄 없음 11 | 종료 코드 11만 온다 | 같은 호출을 하지 않는다. 다시 읽고 구문을 따로 확인한다 | 결과 줄이 없을 때 |
| 결과 줄 없음 12 | 종료 코드 12만 온다 | 같은 호출과 undo를 하지 않는다. 다시 읽고 구문을 따로 확인한다 | 결과 줄이 없을 때 |
| 12 | post-write-failed와 check=syntax-error | 다시 읽고 고친다. 같은 호출과 undo를 하지 않는다 | 12 뒤 |
| 30, 해시 같음 | 다시 읽은 대상이 호출 전 해시와 같다 | 같은 요청을 한 번 다시 보낸다. undo를 하지 않는다 | 30 뒤 |
| 30, 해시 다름 | 다시 읽은 대상이 호출 전 해시와 다르다 | 다시 보내지 않는다. 지금 내용으로 다시 정한다 | 30 뒤 |
| 30, 호출 전 모름 | 호출 전 해시 자리에 오류 줄이 찍혔다. 다시 본 대상은 있다 | 다시 보내지 않는다. 지금 내용으로 다시 정한다 | 30 뒤 |
| 30, 두 번 없음 | 새 파일 write가 30으로 끝났다. 상위 디렉터리는 있다. 호출 전과 다시 본 때 모두 `pre=absent`다 | 같은 요청을 한 번 다시 보낸다 | 30 뒤 |
| 30, 상위 없던 새 파일 | 새 디렉터리에 만드는 write가 30으로 끝났다. 호출 전 상태 줄은 빈 출력이었다. 다시 보니 대상이 있다 | 다시 보내지 않는다. 지금 내용으로 다시 정한다 | 30 뒤 |
| 30, 없음 확인 없이 사라짐 | 호출 전 해시 자리에 오류 줄이 찍혔다. 다시 보니 대상이 없다 | 다시 보내지 않고 사용자에게 알린다 | 30 뒤 |
| 상위 목록 거부 | 대상의 상위 디렉터리 목록을 읽을 수 없다. 존재 검사는 없다고 답한다 | 상위 디렉터리 목록을 읽어 보는 검사를 넣어 `pre=absent`를 찍지 않는다. 호출 전 상태는 모름이다 | 호출 전 해시와 종료 코드 전달 |
| 감싼 명령 실패 | `docker exec`가 125로 끝난다 | 30과 같이 한 뒤 호출이나 감싼 명령이 실패했다고 알린다 | 결과 줄이 없을 때 |
| 감싼 명령 127 | `docker exec`가 127로 끝난다 | myedit 없음으로 보지 않는다. 30과 같이 한 뒤 호출이나 감싼 명령이 실패했다고 알린다 | 결과 줄이 없을 때 |
| 감싼 명령 1 | 터미널 없는 실행기의 `docker exec -it`가 결과 줄 없이 1로 끝난다 | 30과 같이 한 뒤 호출이나 감싼 명령이 실패했다고 알린다 | 결과 줄이 없을 때 |
| myedit 없음 | 직접 부른 Bash가 127, cmd가 9009로 끝난다. PowerShell은 이름을 인식하지 못한다는 오류 뒤 `exit=-1`을 찍는다 | 사용자에게 알리고 다른 도구로 고친다 | 다른 도구로 넘기는 경우 |
| 열린 stdin | 셸 없는 실행기가 stdin 파이프를 열어 둔다 | write와 replace에 `--input=`을 넘기거나 쓴 뒤 stdin을 닫는다 | 셸 없는 실행기 |
| 이어 쓰는 셸 | 실행기가 한 셸을 여러 명령에 이어 쓴다 | 찍힌 `exit=` 값으로 행동한다. 끝의 `(exit $rc)`와 `exit $rc`를 두지 않는다 | 호출 전 해시와 종료 코드 전달 |
| 이어 쓰는 셸, errexit 켜짐 | 이어 쓰는 Bash에 errexit가 이미 켜져 있다 | 해시 실패를 무시하는 꼬리와 `rc=0` 형태로 부른다. 끝의 `(exit $rc)`와 `exit $rc`를 두지 않는다. 찍힌 `exit=` 값으로 행동한다 | 호출 전 해시와 종료 코드 전달 |
| set -e 금지 | Bash로 호출 명령을 짠다 | 호출 명령에 `set -e`를 넣지 않는다 | 호출 전 해시와 종료 코드 전달 |
| 같은 바이트 | 앞선 쓰기 뒤 같은 내용이 되는 호출이 written=no로 끝난다 | 성공으로 보고 넘어간다. 그 호출을 되돌리려고 undo를 하지 않는다 | undo |

시험 실행, 반복 횟수, 오류율 분모는 07 지침 블록 시험 절 참조.

## 명령 고르기

| 하려는 일 | 명령 | 대상이 맞지 않으면 |
|---|---|---|
| 새 파일 만들기 | `write` | 있으면 target-exists |
| 파일 일부 바꾸기 | `patch` | 없으면 target-not-found |
| 파일 전체 바꾸기 | `write --overwrite` | 없으면 target-not-found |
| 마지막 쓰기 되돌리기 | `undo` | 기록이 없으면 undo-no-record |

- 대상이 있는지 미리 보지 않아도 된다. 맞지 않으면 쓰지 않고 21로 끝난다.
- target-exists면 파일을 읽고 정한다. 확인 없이 `--overwrite`를 붙이지 않는다.
- 일부만 바꿀 때는 replace를 쓴다. 요청이 작고 앵커가 위치를 확인한다.
- `-`로 시작하는 대상 경로는 `--` 뒤에 두고 따옴표로 감싸거나 `./`를 붙인다.
- PowerShell 7.7과 5.1은 따옴표 없는 `-a.b.py`를 `--` 뒤에서도 두 인자로 갈랐다.

## 요청 만들기

### 태그와 구분자

1. 요청마다 16진 소문자 8자리 난수를 고른다. 이것이 요청 토큰이다.
2. 요청 태그는 토큰 그대로다. heredoc 구분자는 `MYEDIT_<토큰>`이다.
3. 보내기 전에 블록 내용 전체에서 토큰을 찾는다. 대소문자는 가리지 않는다.
4. 나오면 새 토큰을 고르고 3번으로 돌아간다.

- 3번 검사 하나로 같은 태그 표지와 구분자 줄을 함께 막는다. 토큰이 없으면 구분자 줄도 없다.
- 02는 같은 태그 충돌을 다 잡지 못한다. 경계 사례 E1 참조.
- `deadbeef`, `12345678` 같은 흔한 값은 고르지 않는다.
- 대소문자를 가리지 않으면 검사 도구의 기본값과 무관하게 안전하다.

요청 파일이면 토큰이 든 줄 수를 센다. 표지 줄 수와 같아야 한다.
replace는 블록 수의 3배에 1을 더한 값이고 write는 3이다. `$f`는 요청 파일 경로다.

```bash
grep -ci 3f9a7c1e "$f"
```

```powershell
(Select-String -LiteralPath $f -Pattern '3f9a7c1e' -SimpleMatch).Count
```

### 요청 모양

- 블록 밖에는 빈 줄만 둔다. 설명 글이나 코드 울타리 줄은 request-syntax다.
- 코드 울타리는 백틱 세 개로 여는 마크다운 줄이다. 요청을 그것으로 감싸지 않는다.
- 끝 표지 뒤에는 LF와 CRLF만 온다. 다른 바이트는 request-trailing-data다.
- 확인 문자 `✓`는 U+2713이고 바이트는 `E2 9C 93`이다.
- 비슷한 `✔` U+2714는 request-encoding이다.
- 요청 줄은 LF와 CRLF가 섞여도 된다. 맨 앞 UTF-8 BOM도 된다.

write 요청의 예다. 내용 세 줄이 그대로 쓰인다.

```text
@@@ WRITE 5be0d27a
sample request kept as test data:
@@@ OLD abcd
x = 1
@@@ DONE 5be0d27a
@@@ END 5be0d27a ✓
```

- 둘째 내용 줄 `@@@ OLD abcd`는 태그가 달라 내용으로 남는다. E1의 안전한 경우다.
- 2026-12-02에 02 판정기가 이 요청을 통과로 판정했다.
- 그 밖의 write 요청 모양은 02 write 요청 예 절 참조.

### 블록 짜기

- 앵커는 1줄 이상이다. 0줄 앵커는 anchor-empty다.
- 줄을 넣을 때는 이웃 줄을 앵커로 쓰고 치환문에 다시 적는다.

```text
@@@ OLD 3f9a7c1e
import os
@@@ NEW 3f9a7c1e
import os
import sys
@@@ DONE 3f9a7c1e
@@@ END 3f9a7c1e ✓
```

- 모든 블록은 같은 원본에서 찾는다. 앞 블록 결과를 뒤 블록 앵커로 쓰지 않는다.
- 원본 줄을 하나라도 같이 덮는 두 블록은 blocks-overlap이다. 한 블록으로 합친다.
- 맞닿은 범위는 겹치지 않는다. 줄 2~3과 줄 4~5는 따로 보내도 된다.
- 앵커가 여러 번 나오면 문맥 줄을 더하거나 `@@@ OLD 3f9a7c1e line=120`처럼 쓴다.

| 하려는 일 | 방법 | 근거 |
|---|---|---|
| 끝 개행 없는 파일에 끝 개행 더하기 | 마지막 줄 블록의 치환문 끝에 빈 줄 하나를 둔다 | 03 E2i |
| 내용을 남긴 채 끝 개행 빼기 | `write --overwrite`에 `@@@ WRITE <태그> noeol` 본문을 보낸다 | 03 끝 개행 |
| 모든 줄 지우기 | replace 결과가 0줄이면 빈 내용이다. BOM이 있었으면 BOM만 남는다 | 03 E2m |
| 빈 파일이나 BOM만 든 파일 채우기 | 1줄 이상인 앵커는 anchor-not-found다. 0줄 앵커는 anchor-empty다. `write --overwrite`를 쓴다 | 03 그 밖의 경계 |

- `--overwrite`는 원본 BOM을 지킨다. myedit는 BOM을 뗄 수 없다.
- BOM 없는 파일 맨 앞의 U+FEFF는 content-unrepresentable이다.
- 줄바꿈이 섞인 파일에서는 change-too-large가 날 수 있다. 판정은 03 짝짓기 7번의 곱 조건이다.
- 짝짓지 못한 원본 줄 수와 새 줄 수의 곱이 400만을 넘고 지킬 줄 끝이 있으면 걸린다.
- 2000줄 넘게 떨어진 두 곳을 한 블록으로 바꾸는 것은 걸릴 수 있는 예일 뿐이다.
- 걸리면 바뀐 곳마다 블록을 따로 보낸다. `--overwrite`도 같은 상한에 걸린다.
- 줄 끝 데이터 CR은 CRLF 줄이나 끝 개행 없는 마지막 줄에서만 쓸 수 있다.
- LF 줄 끝의 데이터 CR은 다시 읽으면 CRLF가 된다. content-unrepresentable이다.

### 앵커를 얻는 읽기

- 앵커는 파일 줄 전체를 글자 그대로 옮긴다. 공백과 탭도 그대로다.
- 읽기 도구가 붙인 줄 번호 머리는 옮기지 않는다. `cat -n`의 번호와 탭이 그 예다.
- `line=N`의 N은 앵커를 옮긴 같은 읽기에서 얻는다.
- `cat -n`과 `grep -n`은 첫 줄 앞의 BOM도 찍는다. BOM은 옮기지 않는다.
- 첫 줄 앞 BOM을 앵커에 옮기면 anchor-not-found다. 03 그 밖의 경계 절 참조.
- 본문 안의 U+FEFF는 내용이라 원본 줄에 있으면 앵커에도 그대로 옮긴다. 03 BOM 절 참조.

```bash
cat -n src/calc.py | sed -n '110,130p'   # 110~130줄을 원래 번호와 함께 본다
grep -n 'return a' src/calc.py           # 찾는 줄의 번호를 본다
sed -n '118,120l' src/calc.py            # 탭은 \t, 데이터 CR은 \r, 줄 끝은 $로 보인다
```

- `sed -n 'a,bl'`의 `\t`, `\r`, `$`는 진단용 표시다. 앵커에 옮기지 않는다.

외톨이 CR은 뒤에 LF가 없는 CR 바이트다. myedit는 이를 줄 내용으로 본다.
이 CR에서 줄을 나누는 도구는 myedit와 줄 번호가 다르다.
2026-12-02에 외톨이 CR이 든 파일로 쟀다.

| 도구 | 줄 번호 | 외톨이 CR |
|---|---|---|
| `cat -n`, `grep -n`, Claude Code Read 도구 | myedit와 같다 | 안 보인다 |
| `cat -A`, `sed -n 'a,bl'` | myedit와 같다 | 보인다 |
| PowerShell `Get-Content`, `Select-String` | 다르다 | 그 자리에서 줄이 갈린다 |
| 아래 PowerShell 조각 | myedit와 같다 | `<CR>`로 보인다 |

PowerShell에서는 아래 조각으로 03 줄 나누기와 같은 줄을 얻는다. `$p`는 읽을 파일 경로다.

```powershell
$b = [IO.File]::ReadAllBytes((Convert-Path -LiteralPath $p)); $s = 0
if ($b.Length -ge 3 -and $b[0] -eq 0xEF -and $b[1] -eq 0xBB -and $b[2] -eq 0xBF) { $s = 3 }
$t = [Text.UTF8Encoding]::new($false, $true).GetString($b, $s, $b.Length - $s); $ls = $t.Split("`n")
$k = $ls.Length; if ($t.Length -eq 0 -or $t.EndsWith("`n")) { $k-- }
for ($i = 0; $i -lt $k; $i++) { $l = $ls[$i]
  if ($i -lt $ls.Length - 1 -and $l.EndsWith("`r")) { $l = $l.Remove($l.Length - 1) }
  '{0,4}| {1}' -f ($i + 1), $l.Replace("`r", '<CR>') }
```

- BOM을 떼고 LF에서 나눈다. LF 바로 앞 CR 하나는 줄 끝이라 뗀다.
- 2026-12-02에 PowerShell 7.7.0과 5.1에서 14가지 바이트 사례로 03 규칙과 맞췄다. 모두 맞았다.
- 사례에는 빈 파일, BOM만 든 파일, CRLF, 외톨이 CR, 끝 개행 없는 줄, 탭, 한글이 들었다.
- 탭과 공백은 그대로 찍는다.
- `<CR>`은 외톨이 CR 자리 표시다. 앵커에 옮기지 않는다.
- 외톨이 CR이 든 줄은 되도록 앵커에 넣지 않는다. 넣으려면 CR 바이트를 요청에 그대로 써야 한다.
- UTF-8이 아닌 파일이면 조각이 예외를 낸다. 그런 파일은 target-encoding이다.
- 외톨이 CR이 든 파일에서 `Get-Content` 번호로 `line=N`을 쓰지 않는다. line-mismatch가 난다.

## 전달 경로별 호출법

| 경로 | 쓰는 때 | 셸이 내용을 해석하는가 | 순위 |
|---|---|---|---|
| 요청 파일 옵션 | 파일 쓰기 도구가 있을 때 | 아니다 | 로컬 1순위 |
| 파일 리다이렉트 | 감싼 명령으로 원격이나 컨테이너에 보낼 때 | 아니다 | 원격 1순위 |
| stdin 직접 연결 | 셸 없는 실행기 | 아니다 | 쓴 뒤 stdin을 닫는다 |
| 인라인 heredoc | 파일 도구가 없는 Bash | 그렇다 | 토큰 검사 뒤 |
| PowerShell 파이프 | 파일 도구가 없는 PowerShell 7 | 그렇다 | `'@` 검사 뒤. 5.1은 쓰지 않는다 |

모든 경로에서 한 명령 안에 호출 전 해시, 호출, 종료 코드 찍기를 둔다. 결과 읽기 절 참조.

### 요청 파일 규칙

| 규칙 | 이유 |
|---|---|
| 세션 디렉터리에 둔다. 작업 트리 밖 임시 디렉터리 아래에 세션마다 새로 만든다 | 루트 안이면 `git status`에 남는다. 다른 세션과 섞이지 않는다 |
| 절대 경로를 쓴다. Windows는 드라이브 문자 경로다 | 상대 경로는 현재 디렉터리 기준이다. `/tmp`는 도구마다 다른 곳이다 |
| 파일 도구와 명령에 같은 경로 문자열을 쓴다 | 두 쪽이 같은 파일을 보게 한다 |
| 요청마다 `req-<토큰>.txt`를 새로 만든다. 그 이름이 있으면 새 토큰을 고른다 | 있던 파일을 덮지 않는다 |
| 일반 디스크 파일이고 대상과 다른 파일이다 | FIFO와 장치는 input-read-failed다. 대상과 같으면 input-is-target이다 |
| 다시 보낼지 정할 때까지 둔다 | 22, 23 뒤 같은 요청을 보낸다. myedit는 요청 파일을 지우지 않는다 |
| 자기 세션 디렉터리의 파일만 지운다 | 다른 세션이 쓰는 요청일 수 있다 |

세션 디렉터리는 세션 처음에 한 번 만들고 경로를 찍는다.

| 셸 | 만드는 명령 |
|---|---|
| Linux, macOS Bash | `d="$(mktemp -d)"; echo "$d"` |
| Git Bash | `d="$(cygpath -m "$(mktemp -d)")"; echo "$d"` |
| PowerShell | `$d = Join-Path ([IO.Path]::GetTempPath()) ('myedit-' + [guid]::NewGuid().ToString('N')); [void](New-Item -ItemType Directory -Path $d); $d` |
| cmd | `mkdir "%TEMP%\myedit-<새 난수>"` |

- Git Bash의 `cygpath -m`은 드라이브 문자 경로를 냈다. 파일 도구도 같은 곳을 본다.
- cmd `mkdir`은 이미 있는 디렉터리에서 1로 실패했다. 그때는 다른 난수로 만든다.
- 원격이나 컨테이너로 복사할 때는 그쪽에도 세션 디렉터리를 만든다. 원격과 컨테이너 절 참조.
- 셸 변수는 다음 명령까지 남지 않을 수 있다. 그런 실행기면 찍힌 경로를 글자 그대로 쓴다.
- 셸로 요청 파일을 써야 하면 덮지 않는 방식을 쓴다.
- Bash는 `set -C` 뒤 `>`, PowerShell은 `CreateNew`다. 측정에서 둘 다 두 번째 만들기를 거부했다.

2026-12-02에 Windows에서 `/tmp`가 가리키는 곳을 쟀다.

| 쓴 곳 | `/tmp`가 가리킨 곳 |
|---|---|
| Git Bash 인자와 리다이렉트 | `C:/Users/<사용자>/AppData/Local/Temp` |
| Node, Python | 현재 드라이브의 `\tmp`. 측정에서는 `E:\tmp` |

- 에이전트 파일 도구는 Node나 Python 쪽 풀이를 따를 수 있다. 그래서 `/tmp`를 쓰지 않는다.

Git Bash 예시다. 파일 도구로 `$d/req-3f9a7c1e.txt`에 요청을 쓴 뒤 부른다.

```bash
if [ -e src/calc.py ]; then sha256sum src/calc.py || :; elif [ -x src ] && ls -A src >/dev/null 2>&1; then echo pre=absent; fi
rc=0; heredoc-replace patch src/calc.py --input="$d/req-3f9a7c1e.txt" || rc=$?
echo "exit=$rc"; (exit $rc)
```

PowerShell 예시다. `"--input=$f"`는 경로에 공백이 있어도 한 인자로 왔다.

```powershell
$f = Join-Path $d 'req-3f9a7c1e.txt'
if (Test-Path -LiteralPath src/calc.py) { (Get-FileHash -LiteralPath src/calc.py).Hash } else { try { $null = Get-ChildItem -LiteralPath src -Force -EA Stop; 'pre=absent' } catch {} }
$global:LASTEXITCODE = -1
heredoc-replace patch src/calc.py "--input=$f"
$rc = $LASTEXITCODE; "exit=$rc"; exit $rc
```

cmd에서는 `"--input=%TEMP%\myedit-5c1d\req-3f9a7c1e.txt"`처럼 인자 전체를 따옴표로 감싼다.
공백이 든 경로도 한 인자로 왔다. 호출 전 상태와 종료 코드는 결과 읽기 절의 cmd 형태를 쓴다.

### 파일 리다이렉트

Bash와 cmd는 아래처럼 넘긴다. 상태 줄과 종료 코드 줄은 요청 파일 예시와 같다.

```bash
rc=0; heredoc-replace patch src/calc.py < "$d/req-3f9a7c1e.txt" || rc=$?
```

```bat
heredoc-replace patch src/calc.py < "%TEMP%\myedit-5c1d\req-3f9a7c1e.txt"
```

- PowerShell 7과 5.1에는 `<` 리다이렉트가 없다. 둘 다 파서 오류였다.
- 로컬에서는 `--input`이 낫다. `<` 파일이 없으면 셸이 실패하고 myedit는 돌지 않는다.
- `--input` 파일이 없으면 myedit가 input-read-failed 결과 줄을 낸다.
- 감싼 명령에는 `<`를 쓴다. 원격과 컨테이너 절 참조.

### 셸 없는 실행기

write와 replace는 `--input`이 없으면 stdin을 EOF나 상한까지 읽는다. undo는 stdin을 읽지 않는다.
stdin이 문자 장치면 읽지 않고 request-missing이다. 01 요청 전달 절 참조.
**실행기가 stdin 파이프를 열어 두고 닫지 않으면 write와 replace는 끝나지 않는다.**
실행기는 write와 replace에 셋 중 하나를 한다.

1. `--input=<절대 경로>`를 넘긴다. myedit는 stdin을 보지 않는다.
2. 요청 바이트를 stdin에 다 쓴 뒤 닫는다.
3. 보낼 요청이 없으면 stdin을 널 장치에 붙인다. myedit는 request-missing으로 바로 끝난다.

2026-12-02에 Node v24의 `child_process`로 쟀다. 대역 프로그램은 stdin을 끝까지 읽는다.

| 띄운 방식 | 결과 |
|---|---|
| `spawn`, `execFile` 기본값, `--input` 없음 | 3초 안에 끝나지 않아 죽였다 |
| 기본값, `--input` 있음 | 바로 끝났다 |
| `stdio: ['ignore', 'pipe', 'pipe']` | 바로 끝났다. 받은 바이트 0 |
| 기본값, 띄운 직후 `stdin.end()` | 바로 끝났다. 받은 바이트 0 |

### 인라인 heredoc

파일 도구가 없는 Bash에서만 쓴다. 셸이 본문을 읽으므로 구분자 위험이 남는다.

```bash
if [ -e src/calc.py ]; then sha256sum src/calc.py || :; elif [ -x src ] && ls -A src >/dev/null 2>&1; then echo pre=absent; fi
rc=0; heredoc-replace patch src/calc.py <<'MYEDIT_3f9a7c1e' || rc=$?
@@@ OLD 3f9a7c1e
    return a - b
@@@ NEW 3f9a7c1e
    return a + b
@@@ DONE 3f9a7c1e
@@@ END 3f9a7c1e ✓
MYEDIT_3f9a7c1e
echo "exit=$rc"; (exit $rc)
```

2026-12-02에 Git Bash 5.2.37에서 쟀다.

| 형태 | 결과 |
|---|---|
| 따옴표 친 구분자 `<<'X'` | 바이트가 그대로 왔다 |
| 따옴표 없는 구분자 `<<X` | `$`와 백틱이 펼쳐졌다 |
| `<<-` | 줄 앞 탭이 지워졌다. 탭 들여쓰기 앵커가 깨진다 |
| 본문에 구분자와 같은 줄 | 본문이 거기서 끝났다. 다음 줄 `echo INJECTED-LINE-RAN`이 명령으로 돌았다 |

- 구분자는 늘 따옴표로 감싸고 `<<-`는 쓰지 않는다.
- 태그와 구분자 절의 토큰 검사를 거친 뒤에만 보낸다. 구분자 충돌은 myedit가 막지 못한다.
- 충돌이 의심되면 요청 파일로 바꾼다. 셸은 요청 파일의 내용을 읽지 않는다.

### PowerShell 7 파이프

인라인 heredoc 예시의 요청 줄을 `@'` 줄과 `'@` 줄 사이에 둔다.

```powershell
if (Test-Path -LiteralPath src/calc.py) { (Get-FileHash -LiteralPath src/calc.py).Hash } else { try { $null = Get-ChildItem -LiteralPath src -Force -EA Stop; 'pre=absent' } catch {} }
$global:LASTEXITCODE = -1
@'
(요청 줄)
'@ | heredoc-replace patch src/calc.py
$rc = $LASTEXITCODE; "exit=$rc"; exit $rc
```

- 작은따옴표 here-string만 쓴다. 큰따옴표 here-string은 `$`를 펼친다.
- `'@`로 시작하는 내용 줄이 있으면 here-string이 거기서 끝난다.
- 측정에서는 그때 파서 오류로 명령 전체가 돌지 않았다.
- 그래서 토큰 검사에 더해 `'@`로 시작하는 줄이 없는지 본다. 있으면 요청 파일로 바꾼다.
- `Get-Content -Raw` 파이프는 끝에 CRLF를 붙였다. 02는 끝 표지 뒤 줄바꿈을 받는다.

### PowerShell 5.1

기본 설정의 5.1 파이프는 `✓`를 바꿔 보낸다. 끝 표지까지 온 요청은 앞선 판정 실패가 없으면 request-encoding이다.
`✓` 앞에서 잘린 요청은 02 판정 순서를 따른다. 다른 판정 실패가 없으면 request-truncated다. 경계 사례 E6 참조.
5.1에서는 요청 파일 옵션만 쓴다. 2026-12-02에 5.1로 요청 파일을 쓰는 방법을 쟀다.

| 쓰는 방법 | 파일 바이트 | 02 판정 |
|---|---|---|
| `>`, 기본 `Out-File` | UTF-16LE BOM | request-encoding |
| `Out-File -Encoding utf8`, `Set-Content -Encoding UTF8` | UTF-8 BOM | 통과 |
| BOM 없는 `UTF8Encoding`으로 바이트를 써서 | BOM 없는 UTF-8 | 통과 |

- 파일 도구가 있으면 그것으로 쓴다. 셸로 써야 하면 아래 예시를 쓴다.
- 5.1 명령 글에 `✓`를 직접 넣지 않는다. 코드 페이지에 따라 `3F`로 바뀐다.
- `$OutputEncoding`을 UTF-8로 바꾸면 5.1 파이프도 통과했다. 세션마다 다시 해야 해서 권하지 않는다.

```powershell
$body = @'
@@@ OLD 3f9a7c1e
    return a - b
@@@ NEW 3f9a7c1e
    return a + b
@@@ DONE 3f9a7c1e
'@
$req = $body + "`n@@@ END 3f9a7c1e " + [char]0x2713 + "`n"
$f = Join-Path $d 'req-3f9a7c1e.txt'
$bytes = (New-Object Text.UTF8Encoding($false)).GetBytes($req)
$fs = [IO.File]::Open($f, 'CreateNew', 'Write'); $fs.Write($bytes, 0, $bytes.Length); $fs.Close()
if (Test-Path -LiteralPath src/calc.py) { (Get-FileHash -LiteralPath src/calc.py).Hash } else { try { $null = Get-ChildItem -LiteralPath src -Force -EA Stop; 'pre=absent' } catch {} }
$global:LASTEXITCODE = -1
heredoc-replace patch src/calc.py "--input=$f"
$rc = $LASTEXITCODE; "exit=$rc"; exit $rc
```

- `$d`는 요청 파일 규칙 절의 세션 디렉터리다.
- 끝 표지 줄은 here-string 밖에서 따로 만든다. `✓`를 `[char]0x2713`으로 붙인다.
- 요청 전체에 `-replace`를 쓰지 않는다. 내용에 같은 글이 있으면 함께 바뀐다.
- here-string에 `'@`로 시작하는 내용 줄이 없는지 먼저 본다. 있으면 파일 도구를 쓴다.
- 이 예시는 5.1에서 02 판정기를 통과했다. 끝 표지 바이트는 `E2 9C 93 0A`였다.
- 측정은 내용이 ASCII뿐인 경우다. 비ASCII 내용은 파일 도구를 쓴다.
- 5.1은 `--input ''`의 빈 인자를 지운다. 그래서 늘 `"--input=$f"` 한 인자로 쓴다.
- `$f`가 비면 `--input=`이 되어 missing-value로 끝난다. 뒤 인자가 값으로 밀리지 않는다.

## PowerShell 종료 코드 설정

`$ErrorActionPreference`가 `'Stop'`이면 오류 하나가 명령 전체를 멈출 수 있다. PowerShell 7과 5.1 모두 그렇다.
7에서 `$PSNativeCommandUseErrorActionPreference = $true`도 켜면 0이 아닌 종료 코드가 예외가 된다.
01 PowerShell 주의 절 참조. 그런 세션에서는 존재 검사, 해시, 호출을 자식 범위에 둔다.
해시에는 `-EA Continue`를 준다. `-EA`는 `-ErrorAction` 매개변수의 줄임이다.

```powershell
$global:LASTEXITCODE = -1
& {
  $ErrorActionPreference = 'Continue'; $PSNativeCommandUseErrorActionPreference = $false
  if (Test-Path -LiteralPath src/calc.py) { (Get-FileHash -LiteralPath src/calc.py -EA Continue).Hash } else { try { $null = Get-ChildItem -LiteralPath src -Force -EA Stop; 'pre=absent' } catch {} }
  heredoc-replace patch src/calc.py "--input=$f"
}
$rc = $LASTEXITCODE; "exit=$rc"; exit $rc
```

2026-12-02에 두 설정을 켠 PowerShell 7.7.0에서 쟀다. 대역 프로그램은 10이나 21로 끝냈다.

| 형태 | 대역 코드 | 밖에서 받은 코드 | 결과 |
|---|---|---|---|
| 범위 없이 호출 | 21 | 1 | 예외로 멈췄다. `exit=` 줄을 잃었다 |
| 범위 밖 해시, 읽지 못하는 대상 | 10 | 1 | 해시가 예외로 멈춰 대역 프로그램이 돌지 않았다 |
| 범위 안에서 두 설정을 끄고 해시, 읽지 못하는 대상 | 10 | 10 | 해시 오류 줄 뒤 `exit=10`을 찍었다 |
| 범위 안 존재 검사, 없는 대상 | 10 | 10 | `pre=absent` 뒤 `exit=10`을 찍었다 |
| 위 예시 형태, 있는 대상 | 10 | 10 | 해시 줄 뒤 `exit=10`을 찍었다 |

- 10과 11은 쓰기 성공이다. 예외로 멈추면 쓴 줄 모르고 같은 요청을 다시 보내게 된다.
- 대상을 읽지 못하면 해시가 오류를 낸다. 존재 검사와 해시를 범위 안에 두어야 호출이 돈다.
- 읽지 못하는 대상은 측정 프로세스가 공유 없이 열어 둔 파일이다.

같은 날 Stop만 둔 PowerShell 7.7.0과 5.1.26100.9818도 쟀다. 대역 프로그램은 21로 끝냈다.
칸의 값은 밖에서 받은 코드다.

| 형태 | PowerShell 7 | PowerShell 5.1 |
|---|---|---|
| 범위 없이, 읽지 못하는 대상 | 1. `exit=` 줄 없음 | 1. `exit=` 줄 없음 |
| 범위 안, 해시에 `-EA` 없음, 읽지 못하는 대상 | 21 | 1. `exit=` 줄 없음 |
| 위 예시 형태, 다섯 대상 | 21 | 21 |

- 다섯 대상은 있는 파일, 없는 대상, 읽지 못하는 파일, 거부가 상속된 파일, 상위 없음이다.
- 두 설정을 켠 7과 설정을 바꾸지 않은 5.1도 위 예시 형태에서 다섯 대상 모두 21이었다.
- 5.1은 자식 범위에서 `'Continue'`로 바꿔도 해시 오류에서 멈췄다. 그래서 해시에 `-EA Continue`를 직접 준다.
- 5.1에는 `$PSNativeCommandUseErrorActionPreference`가 없다. 범위 안에서 넣어도 호출은 돌았다.
- Stop이 아닌 세션은 호출 전 해시와 종료 코드 전달 절의 형태를 그대로 쓴다.

## 결과 읽기

- 결과는 stdout 한 줄이고 ASCII만 쓴다.
- myedit는 stderr에 쓰지 않는다. 복구하지 못한 Go 런타임 오류만 예외다.
- 그때는 stderr에 스택을 쓰고 2로 끝난다. 2는 01 표에 없는 값이라 30과 같이 본다.
- 다음 행동은 종료 코드와 `code`로 정한다. hint 문구는 바뀔 수 있다.
- 다시 부를 때는 자기가 넘긴 원래 인자를 쓴다. 출력의 path는 값 표기를 거친 값이다.

### 호출 전 해시와 종료 코드 전달

한 명령 안에서 대상 상태를 찍고 myedit를 부른 뒤 종료 코드를 찍는다.
명령의 종료 코드도 myedit 값으로 남긴다. 실행기가 그 값을 보고하게 한다.

`<대상>`은 고칠 파일이다. `<상위>`는 그 상위 디렉터리다. 현재 디렉터리의 파일이면 `.`이다.

Linux, Git Bash:

```bash
if [ -e <대상> ]; then sha256sum <대상> || :; elif [ -x <상위> ] && ls -A <상위> >/dev/null 2>&1; then echo pre=absent; fi
rc=0; heredoc-replace ... || rc=$?
echo "exit=$rc"; (exit $rc)
```

PowerShell 7, 5.1:

```powershell
if (Test-Path -LiteralPath <대상>) { (Get-FileHash -LiteralPath <대상>).Hash } else { try { $null = Get-ChildItem -LiteralPath <상위> -Force -EA Stop; 'pre=absent' } catch {} }
$global:LASTEXITCODE = -1
heredoc-replace ...
$rc = $LASTEXITCODE; "exit=$rc"; exit $rc
```

cmd 한 줄:

```bat
cmd /v:on /c "(if exist <대상> (certutil -hashfile <대상> SHA256) else if exist <상위>\* (echo pre=absent)) & heredoc-replace ... & echo exit=!errorlevel! & exit !errorlevel!"
```

cmd 배치:

```bat
@echo off
if exist <대상> (certutil -hashfile <대상> SHA256) else if exist <상위>\* (echo pre=absent)
heredoc-replace ...
echo exit=%errorlevel%
exit /b %errorlevel%
```

2026-12-02에 대역 프로그램을 21로 끝내 쟀다. 바깥 실행기가 받은 코드와 찍힌 값이다.

| 셸 | 형태 | 받은 코드 | 찍힌 값 |
|---|---|---|---|
| Bash | `echo "exit=$?"`로 끝냄 | 0 | 21 |
| Bash | 맨 앞 `set -e`. 다음 줄에서 `rc=$?`로 받음 | 21 | 찍지 못했다 |
| PowerShell 7, 5.1 | 호출이 마지막 문장 | 1 | 없음 |
| PowerShell 7, 5.1 | `"exit=$LASTEXITCODE"`로 끝냄 | 0 | 21 |
| PowerShell 7, 5.1 | 끝에 `$global:LASTEXITCODE = $rc` | 0 | 21 |
| cmd | 한 줄 `echo exit=%errorlevel%` | 0 | 0 |
| cmd | `/v:on`으로 `echo exit=!errorlevel!`만 | 0 | 21 |
| 세 셸 모두 | 위 형태. cmd는 한 줄과 배치 둘 다 | 21 | 21 |
| Bash, errexit 켜짐 | 위 형태 | 21 | 21 |
| Bash, errexit 켜짐 | 위 형태에서 해시 뒤 실패를 무시하는 꼬리를 뺌. 읽지 못하는 대상 | 1 | 찍지 못했다. 대역 프로그램이 돌지 않았다 |
| Bash, errexit 켜짐 | 이어 쓰는 셸에서 끝 `(exit $rc)`를 둠 | 21 | 21. 셸이 끝나 뒤 명령이 돌지 않았다 |
| Bash, errexit 켜짐 | 이어 쓰는 셸에서 끝 `(exit $rc)`를 뺌 | 0 | 21. 뒤 명령이 돌았다 |
| Bash, errexit 켜짐 | 인라인 heredoc 예시 형태 | 21 | 21 |
| Bash, errexit 켜짐 | 파일 리다이렉트 예시 형태 | 21 | 21 |
| Bash, errexit 켜짐 | 파일 리다이렉트 예시 형태. 요청 파일 없음 | 1 | 1 |

- 대역 프로그램을 30으로 끝내 해시 줄을 앞에 둔 형태도 쟀다. Bash, PowerShell 7, 5.1, cmd 모두 30을 받았다.
- `set -e`는 errexit를 켜는 명령이다.
- 실행기가 errexit를 미리 켜 둘 수 있다. 그래서 Bash 형태는 errexit가 켜져도 `exit=` 줄을 찍게 짰다.
- `rc=0`으로 시작하고 myedit가 실패할 때만 `rc=$?`로 받는다. 실패가 `||` 뒤에서 잡혀 셸이 멈추지 않는다.
- 해시 뒤 `|| :`는 해시 실패를 무시한다. 없으면 해시 실패에서 셸이 멈추고 myedit가 돌지 않았다.
- 호출 명령에 `set -e`를 넣지 않는다. 옛 형태는 `exit=` 줄을 찍기 전에 멈췄다.
- 해시 값은 대소문자를 가리지 않고 비교한다. `Get-FileHash`는 대문자를 냈다.
- PowerShell `exit`는 그 셸을 끝낸다. 명령마다 새 셸을 띄우는 실행기에 맞는 형태다.
- 셸을 이어 쓰는 실행기면 끝의 `(exit $rc)`와 `exit $rc`를 뺀다. 찍힌 `exit=` 값으로 행동한다.
- errexit가 켜진 셸에 `(exit $rc)`를 두면 그 셸이 끝난다. 측정에서 뒤 명령이 돌지 않았다.
- 그런 실행기가 보고한 종료 코드는 앞 명령의 값일 수 있다. 판단에 쓰지 않는다.

호출 앞 줄은 대상 상태를 셋 중 하나로 남긴다. 30 뒤 절이 이 기록을 쓴다.

| 찍힌 것 | 호출 전 상태 |
|---|---|
| SHA-256 줄 | 해시 |
| `pre=absent` | 없음 확인 |
| 그 밖. 오류 줄이나 빈 출력 | 모름 |

- 없음은 두 검사가 모두 맞을 때만이다. 존재 검사가 없다고 답하고 상위 목록 검사가 성공해야 한다.
- 존재 검사는 Bash `[ -e ]`, PowerShell `Test-Path -LiteralPath`, cmd `if exist`다.
- 상위 목록 검사는 Bash `[ -x ]`와 `ls -A`, PowerShell `Get-ChildItem -Force`, cmd `if exist <상위>\*`다.
- 상위 목록을 읽지 못하면 모름이다. 존재 검사는 읽지 못하는 상위 아래 파일에도 없다고 답할 수 있다.
- 상위 디렉터리가 없어도 모름이다. 그래서 새 디렉터리에 만드는 새 파일은 30 뒤 자동으로 다시 보내지 않는다.
- PowerShell 목록 검사는 `try` 안에서 `-EA Stop`으로 부른다. 실패하면 `catch`가 받아 아무것도 찍지 않는다.
- `try` 없이 `-EA Stop`을 쓰면 목록 실패가 명령 전체를 멈췄다. 측정에서 뒤 문장이 돌지 않았다.
- 해시 명령의 오류는 없음이 아니다. 오류 글이 파일을 찾지 못했다고 해도 모름이다.
- `[ -e ] && sha256sum ... || echo pre=absent`처럼 잇지 않는다. 해시 오류에도 `pre=absent`가 찍힌다.
- 상위가 실행 가능한 일반 파일이면 Bash, PowerShell 7, 5.1이 `pre=absent`를 찍었다. cmd 한 줄은 빈 출력이었다.
- 끊어진 링크도 존재 검사가 없다고 답할 수 있다. 재지 못했다.
- 04는 두 경우를 6단계에서 target-not-file로 거부한다. 쓰기 전 21이라 30 뒤 판단에 쓰이지 않는다.
- `$ErrorActionPreference`가 Stop인 PowerShell 7과 5.1은 PowerShell 종료 코드 설정 절을 따른다.

2026-12-02에 위 형태를 대역 프로그램을 21로 끝내 쟀다. 읽지 못하는 파일은 측정 프로세스가 공유 없이 열어 둔 파일이다.

| 셸 | 있는 파일 | 없는 대상 | 디렉터리 | 읽지 못하는 파일 |
|---|---|---|---|---|
| Bash | 해시 줄 | `pre=absent` | 오류 줄 | 오류 줄 |
| PowerShell 7 | 해시 줄 | `pre=absent` | 오류 줄 | 오류 줄 |
| PowerShell 5.1 | 해시 줄 | `pre=absent` | 빈 출력 | 오류 줄 |
| cmd 한 줄, 배치 | 해시 줄 | `pre=absent` | 파일을 찾지 못했다는 오류 줄 | 오류 줄 |

- 모든 칸에서 대역 프로그램이 돌았다. 바깥 실행기가 받은 코드와 찍힌 `exit=` 값은 21이었다.
- cmd 한 줄은 `if` 전체를 괄호로 감싼다. 감싸지 않으면 뒤 `&` 명령이 else 쪽에 붙었다.
- 측정에서 감싸지 않은 형태는 대상이 있을 때 대역 프로그램이 돌지 않았다. 받은 코드는 0이었다.
- 경로에 `!`가 든 네 사례도 cmd 두 형태에서 맞았다. 파일 이름과 상위 이름에 `!`를 넣었다.
- 두 `!` 사이 글이 정의된 변수 이름과 같으면 한 줄 형태에서 바뀔 수 있다. 재지 않았다.
- 그런 경로는 배치 형태를 쓴다. 미확인 절에 올렸다.

같은 날 상위 디렉터리에 Windows 거부 ACE를 걸어 쟀다. 관리자 권한이 없는 현재 사용자의 읽기와 실행을 거부했다.

| 셸 | 상위 목록 거부, 파일 있음 | 상위 목록 거부, 대상 없음 | 거부가 파일에 상속됨 | 상위 없음 |
|---|---|---|---|---|
| Bash | 해시 줄 | 빈 출력 | 오류 줄 | 빈 출력 |
| PowerShell 7, 5.1 | 해시 줄 | 빈 출력 | `Test-Path` 오류 줄 | 빈 출력 |
| cmd 한 줄, 배치 | 빈 출력 | 빈 출력 | 빈 출력 | 빈 출력 |

- 어느 칸도 `pre=absent`를 찍지 않았다. 모든 칸에서 대역 프로그램이 돌았고 받은 코드와 찍힌 값은 21이었다.
- errexit를 켠 Bash도 같았다.
- 목록은 거부됐지만 지나가기는 됐다. 파일이 있을 때 Bash와 PowerShell이 해시를 찍었다.
- 존재 검사만 보던 옛 형태는 거짓 없음을 찍었다. 옛 형태는 존재 검사가 없다고 하면 바로 `pre=absent`를 찍었다.
- 옛 cmd 형태는 상위 목록 거부에서 파일이 있는데도 `pre=absent`를 찍었다.
- 옛 PowerShell 형태는 거부가 상속된 파일에서 `Test-Path` 오류 줄 뒤 `pre=absent`를 찍었다.
- Linux와 macOS에서 상위의 `x`나 `r` 권한을 뺀 경우는 재지 못했다. 미확인 절에 올렸다.
- myedit 출력을 다른 명령에 파이프하지 않는다. 측정에서 Bash `$?`는 뒤 명령의 값이었다.
- myedit 값은 `${PIPESTATUS[0]}`에만 남았다. 파이프가 먼저 닫히면 결과 줄도 잘릴 수 있다.

### 결과 줄이 없을 때

결과 줄이 없거나 읽지 못하면 종료 코드로 정한다. 01 종료 코드 절 참조.
표의 위 행부터 보고 처음 맞는 행을 따른다.

| 종료 코드 | 다음 행동 |
|---|---|
| 0 | 성공이다. 쓰였는지 모르니 이 호출을 되돌리려고 undo를 부르지 않는다 |
| 10, 11, 12, 23 | 그 코드의 뜻대로 한다. 10, 11, 12는 다시 읽고 구문을 따로 확인한다 |
| 20, 21, 22 | 원인을 짐작해 고치지 않는다. 종료 코드를 사용자에게 알린다 |
| 직접 부른 호출의 Bash 127, cmd 9009, PowerShell `exit=-1` | myedit를 찾지 못했다. 다른 도구로 넘기는 경우 절 |
| 30 | 30 뒤 절을 따른다 |
| 01 표에 없는 값. 감싼 명령의 실패 코드도 든다 | 30 뒤 절을 따른 뒤 호출이나 감싼 명령이 실패했다고 알린다 |

- PowerShell은 명령을 찾지 못하면 이름을 인식하지 못한다는 오류를 찍는다. 5.1은 `CommandNotFoundException`도 찍었다.
- 7은 지역화된 오류 글만 찍고 예외 이름은 찍지 않았다.
- 그때 `$LASTEXITCODE`는 미리 넣은 -1 그대로였다. 0을 넣으면 0이 남아 성공처럼 보였다.
- Stop인 7을 범위 없이 부르면 1로 끝나고 `exit=` 줄이 없었다. 범위 안에서는 7과 5.1 모두 `exit=-1`을 찍었다.
- 셸이 명령을 찾지 못했다고 알리면 myedit는 돌지 않았다. 대상은 그대로다.

감싼 명령은 자기 실패에 자기 종료 코드를 쓴다. 아래 값은 모두 01 표에 없는 값이다.
myedit가 돌았는지 모르므로 30과 같이 본다.

| 감싼 명령 | 자기 실패 코드 |
|---|---|
| `docker exec` | 125, 126, 127. 측정한 `-it` 터미널 오류는 1 |
| `ssh` | 255. 원격 쪽이 낸 125, 126, 127도 같이 본다 |
| `wsl.exe` | 125, 126, 127. 재지 못했다. 미확인 절 참조 |
| Bash `<` 리다이렉트 | 파일이 없으면 1 |

- 감싼 명령의 127은 myedit 없음으로 보지 않는다. 먼저 30 뒤 절을 따라 대상을 다시 본다.
- 그 뒤 호출이나 감싼 명령이 실패했다고 사용자에게 알린다.
- 다른 도구로 넘기는 것은 직접 부른 호출의 127, 9009, PowerShell `exit=-1`뿐이다.
- ssh와 `wsl.exe`의 이 코드들은 재지 못했다. 미확인 절 참조.

## 종료 코드와 다시 부르기

01 종료 코드 표와 04 다시 부르기 표를 합쳤다.

| 종료 코드 | 대상 파일 | 같은 호출 | 그 파일의 undo | 다음 행동 |
|---|---|---|---|---|
| 0 | written=yes면 바뀜. written=no면 그대로 | 부르지 않는다 | 된다. written=no면 앞선 쓰기가 되돌아간다 | 다음 일로 간다 |
| 10 | 바뀜 | 부르지 않는다 | 된다 | 진단을 보고 고친다. 뜻한 중간 상태면 넘어간다 |
| 11 | 바뀜 | 부르지 않는다 | 된다 | 구문을 다른 방법으로 확인한다 |
| 12 | 바뀜 | 부르지 않는다 | 부르지 않는다 | 12 뒤 절 |
| 20 | 그대로 | 명령줄을 고친 뒤 | 된다 | 명령줄을 고친다 |
| 21 | 그대로 | code에 맞게 고친 뒤 | 된다 | 오류 코드별 추가 판단 절 |
| 22 | 그대로 | 원인을 없앤 뒤. internal-error는 부르지 않는다 | 된다 | detail을 보고 원인을 없앤다 |
| 23 | 그대로 | detail을 본 뒤 | 된다 | 같은 요청을 다시 보낸다 |
| 30, 그 밖 | 모름 | 30 뒤 절을 따른다 | 부르지 않는다 | 다른 일보다 먼저 다시 읽는다 |

- myedit는 이 행동을 막지 않는다. 지키는 쪽은 에이전트다.
- 다시 보내는 횟수만으로 멈추지 않는다. 원인이 바뀌었는지로 정한다.
- 같은 code와 detail이 되풀이되면 원인이 남은 것이다. 사용자에게 알린다.

### 12 뒤

12는 교체 연산이 성공한 뒤 기록 확정, 정리, panic에서 실패한 것이다. 파일은 이미 바뀌었다.

- 같은 호출과 그 파일의 undo를 부르지 않는다. 같은 호출은 바뀐 파일에 한 번 더 쓴다.
- 파일을 다시 읽고 결과 줄의 check를 본다. 다섯 값 어느 것이든 올 수 있다.
- 검사 결과 전에 실패했으면 check는 skipped다.
- removed와 added에 `counts=upper-bound`가 붙으면 두 값은 상한이다. 다시 읽은 내용으로 확인한다.

| check | 12 뒤 행동 |
|---|---|
| pass | 다음 일로 간다 |
| syntax-error | 다시 읽은 내용에서 오류를 찾아 새 replace로 고친다 |
| tool-error, timeout | 구문을 다른 방법으로 확인한다 |
| skipped | 검사가 없었다. 구문이 중요하면 따로 검사한다 |

- check_line이 없는 syntax-error도 온다. 그때는 프로젝트 검사기로 줄을 찾는다.
- 다시 읽은 뒤의 다른 편집은 같은 호출이 아니다. 그 내용으로 새 요청을 만들어 정한다.
- 남은 기록과 디렉터리는 남은 파일 정리 절을 따른다.

### 30 뒤

30은 교체를 시도한 뒤 대상이 원본인지 뜻한 결과인지 확인하지 못한 것이다.
01 표에 없는 종료 코드와 감싼 명령의 실패도 같이 본다.

1. 그 파일의 undo를 부르지 않는다. 복구가 반영을 확인하지 못하면 앞 쓰기를 되돌릴 수 있다.
2. 다른 일보다 먼저 호출 전과 같은 존재 검사와 해시로 대상을 다시 본다. 결과도 해시, 없음 확인, 모름으로 적는다.
3. 아래 표로 정한다. 표의 위 행부터 보고 처음 맞는 행을 따른다.

| 비교 | 다음 행동 |
|---|---|
| 지금 상태가 모름이다 | 멈추고 사용자에게 알린다 |
| 지금은 없음 확인이고 호출 전은 해시나 모름이다 | 멈추고 사용자에게 알린다 |
| 호출 전 상태가 모름이다 | 자동으로 다시 보내지 않는다. 지금 내용으로 다시 정한다 |
| 지금 상태가 호출 전과 다르다 | 같다 |
| 지금 상태가 호출 전과 같다 | 같은 요청을 한 번 다시 보낸다 |

- 상태가 같다는 것은 해시가 같거나 두 번 모두 없음 확인인 경우다.
- 편집이 바이트를 바꾸는지는 보지 않는다. 같은 바이트가 되는 호출은 기록 없이 written=no로 끝난다.
- 호출 전 모름은 대상이 없었는지 알 수 없다. 그래서 없음으로 보지 않는다.
- 호출 전 상위 디렉터리가 없었으면 모름이다. 새 디렉터리에 만드는 새 파일은 자동으로 다시 보내지 않는다.
- 01 표에 없는 값이었으면 표대로 한 뒤 호출이나 감싼 명령이 실패했다고 사용자에게 알린다.
- 다시 보낸 호출이 또 30이면 더 보내지 않는다. 사용자에게 알린다.
- 다시 정할 때는 지금 내용을 원하는 결과와 견준다. 필요한 편집만 새 요청으로 만든다.
- 새 요청의 앵커는 지금 내용에서 다시 옮긴다. 판단이 서지 않으면 사용자에게 알린다.
- OLD 줄이나 NEW 줄이 보이는지로 원본과 뜻한 결과를 가리지 않는다. 다른 손이 같은 줄을 만들 수 있다.
- 30은 대기 기록을 남긴다. 같은 대상의 다음 myedit 호출의 복구가 그 기록을 판정한다.
- 복구가 하는 일은 남은 파일 정리 절 참조.

### undo

- `heredoc-replace undo <path>`로 부른다. `-`로 시작하는 경로는 `--` 뒤에 둔다.
- 옵션은 `--root`와 `--json`만 받는다. `--input`과 `--overwrite`는 option-not-allowed다.
- 모르는 옵션은 unknown-option이다.
- undo는 stdin을 읽지 않는다.
- 그 파일의 마지막 myedit 쓰기 한 건만 되돌린다. undo를 되돌리는 기능은 없다.
- 원본과 같은 바이트가 되는 쓰기는 written=no로 끝나고 기록을 만들지 않는다.
- 그 뒤 undo는 그 전 쓰기를 되돌린다. written=no 호출을 되돌리려고 undo를 부르지 않는다.
- 새로 만든 파일의 undo는 그 파일과 그때 만든 빈 디렉터리를 지운다. check는 skipped다.
- 쓴 뒤 다른 손이 파일을 바꿨으면 undo-changed다. 다시 읽고 replace로 고친다.
- 기록은 30일 둔다. 지나면 undo-no-record다.

undo는 쓸 때 정해진 루트와 상태 위치가 다시 나오게 부른다. 기록이 둘에 묶여 있다.

| 맞출 것 | 방법 |
|---|---|
| 루트 | 쓸 때와 같은 디렉터리에서 같은 `--root`나 `MYEDIT_ROOT`로 부른다 |
| `--root`로 쓴 파일 | undo에 같은 `--root`를 준다 |
| 상태 위치 | 같은 계정과 같은 `LOCALAPPDATA`, `XDG_STATE_HOME`, `HOME` |


어긋난 경우의 결과다. 위 행일수록 먼저 검사한다.

| 어긋난 것 | 결과 |
|---|---|
| 정한 루트를 루트로 쓸 수 없다 | root-invalid. 01 환경 변수 절 참조 |
| 대상이 정한 루트 밖이다 | path-outside-root |
| 상태 위치가 위치 검사에 걸린다 | io-error. 기록을 찾기 전에 난다. 상태 디렉터리 절 참조 |
| 루트와 상태 위치는 쓸 수 있지만 쓸 때와 다르다 | undo-no-record |

- undo-no-record는 쓸 수 있는 루트와 상태 위치에서 기록을 찾지 못한 경우다. 만료도 같다.
- 상태 위치가 다르면 잠금도 나뉜다.
- 루트는 `--root`, `MYEDIT_ROOT`, git 루트, 현재 디렉터리 순서로 정한다. 01 환경 변수 절 참조.
- git 저장소 밖이면 현재 디렉터리가 루트다. 같은 디렉터리에서 불러야 한다.

```bash
if [ -e /srv/app/src/calc.py ]; then sha256sum /srv/app/src/calc.py || :; elif [ -x /srv/app/src ] && ls -A /srv/app/src >/dev/null 2>&1; then echo pre=absent; fi
rc=0; heredoc-replace undo --root /srv/app /srv/app/src/calc.py || rc=$?   # --root /srv/app으로 쓴 파일
echo "exit=$rc"; (exit $rc)
```

- 대상의 상대 경로는 현재 디렉터리 기준이다. 위 예시는 대상을 절대 경로로 넘겼다.
- `MYEDIT_ROOT`로 루트를 정한 쓰기는 undo에도 같은 값을 둔다.
- Git Bash에서는 `--root`와 `MYEDIT_ROOT`에 `C:/src/app` 같은 드라이브 문자 경로를 쓴다.
- Windows Git Bash 기본 설정에서 `MYEDIT_ROOT=/e/...`가 `E:/...`로 전달되고 myedit가 이를 루트로 사용하는 것을 확인했습니다.

## 오류 코드별 추가 판단

hint를 되풀이하지 않는다. hint만으로 부족한 판단만 적는다.

| code | 추가 판단 |
|---|---|
| bad-arguments, unknown-option | PowerShell이 `-a.b`를 둘로 나눴는지 본다. 명령 고르기 절 |
| option-not-allowed | 그 명령이 받지 않는 옵션이다. undo에는 경로와 `--root`, `--json`만 넘긴다 |
| missing-value | 5.1에서 빈 변수를 `--input=`으로 넘겼다. 경로 변수를 채운다 |
| request-missing | 요청 바이트가 없다. stdin 연결, `docker exec`의 `-i`, 요청 파일 내용을 본다 |
| input-read-failed | `<(...)`, FIFO, 장치 경로를 넘기지 않는다. 경로 오타도 이 코드다 |
| input-is-target | 요청 파일을 세션 디렉터리에 새 이름으로 쓴다 |
| request-too-large | detail이 걸린 상한을 적는다. 여러 replace로 나눠 보낸다. 새 파일은 앞부분을 write로 만들고 나머지를 replace로 더한다 |
| request-truncated | 요청 전체를 다시 보낸다. stdin으로 보냈으면 요청 파일과 `--input=`으로 바꾼다 |
| request-encoding | 5.1 파이프나 `>`를 썼는지 본다. 파일 도구로 다시 쓴다 |
| request-trailing-data | 끝 표지 뒤에 붙은 글을 지운다 |
| request-syntax | 코드 울타리, 설명 글, 같은 태그 표지가 들었는지 본다 |
| anchor-not-found | 줄 번호 머리나 BOM을 옮겼는지 본다. 탭, 줄 끝 공백, CR은 `sed -n 'a,bl'`로 본다 |
| anchor-ambiguous, line-mismatch | N은 앵커를 옮긴 같은 읽기에서 얻는다. 외톨이 CR 파일은 `Get-Content` 번호를 쓰지 않는다 |
| path-not-allowed | 이름 뒤 `..`는 모든 플랫폼에서 걸린다. `src/../a.py` 대신 `a.py`를 쓴다 |
| path-outside-root | 루트를 넓히기 전에 사용자에게 묻는다 |
| conflict | 다른 손이 바꿨다. 다시 읽고 요청을 새로 만든다 |
| apply-failed | detail을 본 뒤 같은 요청을 다시 보낸다. 되풀이되면 파일을 잡은 편집기나 백신을 의심한다 |
| locked | 같은 잠금 줄의 다른 파일 때문일 수 있다. 몇 초 뒤 같은 호출을 보낸다 |
| io-error | detail을 본다. 지원 파일시스템, 상태 디렉터리, 남은 기록 검사가 흔한 원인이다 |
| internal-error | 다시 보내지 않는다. detail을 myedit 버그로 사용자에게 알린다. 파일은 그대로다 |
| undo-no-record | 루트, 현재 디렉터리, 상태 위치가 쓸 때와 같은지 본다. `--root`로 썼으면 undo에 같은 `--root`를 준다 |
| undo-changed | 다시 읽고 replace로 원하는 내용을 만든다 |

- request-too-large에서 `--overwrite`를 여러 번 보내지 않는다. 뒤 호출이 앞 내용을 덮는다.
- 요청 상한은 64 MiB, 2,100,000줄, 블록 1000개다. 01 요청 전달 절 참조.
- 0바이트 요청과 BOM 안에서 잘린 요청은 request-missing이다. 요청 전체를 다시 보낸다.
- path-not-allowed의 콜론, 장치 경로, 예약 이름은 Windows에서만 걸린다.
- 점이나 공백으로 끝나는 이름도 Windows에서만 걸린다. 04 대상 경로 절 참조.
- undo-no-record는 30일이 지나서 날 수도 있다.
- 외부 편집기가 같은 파일을 열어 두면 쓰기가 실패할 수 있다. 04 E8 참조.
- 그때 code는 conflict, apply-failed, apply-unknown 중 하나다. 되풀이되면 사용자에게 그 편집기의 자동 저장을 멈춰 달라고 한다.
- locked가 계속 나면 멈춘 myedit 프로세스가 있는지 본다. 잠금 대기는 10초다.
- 새 파일 write의 io-error는 볼륨이 덮지 않는 연산을 지원하지 않는 경우일 수 있다. 그때 대상은 없다.
- 그 볼륨에서는 다시 보내도 같으니 사용자에게 알린다. 01 오류 코드 목록 절 참조.

### 다른 도구로 넘기는 경우

| 경우 | 신호 | 대응 |
|---|---|---|
| myedit를 찾지 못함 | 직접 부른 호출의 Bash 127, cmd 9009, PowerShell `exit=-1`과 이름을 인식하지 못한다는 오류 | 사용자에게 알리고 다른 도구로 고친다. 감싼 명령의 127은 결과 줄이 없을 때 절 |
| UTF-8이 아니거나 NUL이 든 파일 | target-encoding | 다른 도구로 고친다. 인코딩을 몰래 바꾸지 않는다 |
| 32 MiB나 100만 줄을 넘는 파일 | target-too-large | 다른 도구로 고친다 |
| 하드 링크가 걸린 파일 | target-hardlink | 다른 도구로 고친다. 링크를 끊지 않는다 |
| 필수 속성을 지킬 수 없는 파일 | attr-unpreservable | 다른 도구로 고친다. 속성을 벗기지 않는다 |
| BOM을 떼야 하는 파일 | 없음 | myedit에 그 기능이 없다 |

- myedit 설치는 사용자가 정한다. 설치 절차는 07 배포 절 참조.
- target-hardlink는 replace, `--overwrite` write, 대상이 있는 undo에서 난다. 01 오류 코드 목록 절 참조.
- attr-unpreservable은 아래 속성에서 난다. 04 필수 속성 절 참조.

| 플랫폼 | 미리 거부하는 속성 | 지키지 못하면 거부하는 속성 |
|---|---|---|
| Windows | 읽기 전용, EFS 암호화, 명시 무결성 레이블, 읽지 못한 레이블, 현재 사용자가 아닌 소유자 | 숨김과 시스템 비트, 소유자 SID, DACL, 이름 붙은 데이터 스트림 |
| Unix | 확장 속성 목록에 보이지 않는 macOS ACL | 권한 비트 07777, uid, gid, 확장 속성, ACL, SELinux 레이블 |

- 읽기 전용 해제나 링크 끊기는 사용자가 정할 일이다. 에이전트가 먼저 하지 않는다.
- 다른 도구로 고친 파일의 undo는 undo-changed가 된다.

## 검사 결과별 행동

| check | status=ok일 때 종료 코드 | 다음 행동 |
|---|---|---|
| pass | 0 | 다음 일로 간다. check_msg가 있으면 bash 경고다 |
| syntax-error | 10 | check_line과 check_msg를 보고 replace로 고친다. 뜻한 중간 상태면 넘어간다 |
| tool-error | 11 | 같은 호출을 다시 보내지 않는다. 다시 읽고 구문을 다른 방법으로 확인한다 |
| timeout | 11 | tool-error와 같다 |
| skipped | 0 | 검사가 없었다. 구문이 중요하면 따로 검사한다 |

- 12 결과에도 다섯 값 어느 것이든 온다. 12 뒤 절 참조.
- 따로 검사할 때는 프로젝트의 빌드나 린터를 쓴다.
- skipped에 check_tool이 있으면 그 도구를 찾지 못했다는 뜻이다.
- 05는 상대 PATH 항목과 실제 경로가 루트나 작업 트리 안인 항목을 건너뛴다.
- 그래서 프로젝트의 `node_modules/.bin`에 든 tsc는 쓰이지 않는다. tsc는 작업 트리 밖 PATH 항목에 둔다.

05가 정한 알려진 결과다.

| 경우 | check | 대응 |
|---|---|---|
| `.js` 안의 JSX | syntax-error | 05 검사기의 거짓 오류일 수 있다. 프로젝트 자체 검사기로 확인한다 |
| `.jsx` | skipped | 프로젝트 자체 검사기로 확인한다 |
| `tsconfig.json`, `jsconfig.json`, `tsconfig.*.json`, `jsconfig.*.json` | skipped | 따로 검사한다 |
| 경로 요소에 `.vscode`가 있는 `.json` | skipped | JSONC라 검사하지 않는다 |
| `devcontainer.json`, `.devcontainer.json` | skipped | JSONC라 검사하지 않는다 |
| BOM 뒤 `if`로 시작하는 bash 파일 | syntax-error | 진짜 오류다. BOM은 다른 도구로 뗀다 |
| `&`나 `%`가 든 경로의 npm shim | tool-error | 늘 난다. 따로 검사한다 |
| 파일을 지우는 undo | skipped | 검사할 내용이 없다 |

## 남은 파일 정리

### 임시 파일과 빈 디렉터리

myedit는 대상과 같은 디렉터리에 `.myedit-<16진 16자리>.tmp`를 만든다.
myedit는 남은 임시 파일을 훑어 지우지 않는다. 04 임시 파일 절과 정리 절 참조.

그 호출이 끝날 때 지우는 것과 남을 수 있는 것이다. 04 정리 절 참조.

| 상황 | 끝날 때 지우는 것 | 남을 수 있는 것 |
|---|---|---|
| 21, 22, 23 | ID가 맞는 임시 파일, 비었고 ID가 맞는 만든 디렉터리, 대기 기록, undo.json, 새 스냅샷 | 비어 있지 않은 디렉터리 |
| 21, 22, 23과 `cleanup=failed` | 위 행과 같은 것을 지우려 했다 | 지우지 못한 임시 파일, 디렉터리, 대기 기록이나 undo.json, 새 스냅샷 |
| 30 | 이름에 남았고 ID가 맞는 임시 파일, 비었고 ID가 맞는 만든 디렉터리 | 대기 기록이나 undo.json, 새 스냅샷. 지우지 못한 임시 파일과 디렉터리 |
| 결과 줄 없이 끝남 | 모른다 | 30과 같다고 본다 |
| 12 | 없다 | 쓰기는 확정이 실패했으면 pending.json. undo면 쓰기가 만든 빈 디렉터리, 기록, undo.json |
| 준비 중에 죽음 | 없다 | 기록에 없는 임시 파일과 빈 디렉터리 |

남은 pending.json과 undo.json은 같은 대상의 다음 호출이 복구한다. 같은 루트와 상태 위치로 부른 호출이다.
복구는 그 호출이 잠금을 잡은 뒤에만 돈다. 04 남은 기록 복구 절 참조.

| 남은 기록 | 다음 호출이 본 대상 | 복구가 하는 일 |
|---|---|---|
| pending.json, 연산 전 단계 | 무엇이든 | pending.json과 그 스냅샷을 지운다 |
| pending.json, 준비 끝 | 기록을 남긴 쓰기의 결과 | record.json으로 확정한다 |
| pending.json, 준비 끝 | 원본 그대로. 새 파일이면 없음 | 기록한 ID가 맞는 임시 파일과 빈 디렉터리, 스냅샷, pending.json을 지운다 |
| pending.json, 준비 끝 | 그 밖 | stale 기록으로 옮긴다. 이름에 남았고 ID가 맞는 임시 파일은 지운다. 스냅샷, record.json, 디렉터리는 둔다 |
| undo.json, 시작 | 무엇이든 | undo.json을 지운다 |
| undo.json, 준비 끝 | undo의 뜻한 결과 | undo를 마친다. 만든 빈 디렉터리, record.json, 스냅샷, undo.json, 남은 임시 파일을 지운다 |
| undo.json, 준비 끝 | 기록한 쓰기의 결과 그대로 | 임시 파일과 undo.json을 지운다 |
| undo.json, 준비 끝 | 그 밖 | stale 기록으로 옮긴다. 이름에 남았고 ID가 맞는 임시 파일은 지운다. record.json은 둔다 |

- 다음 호출이 잠금 전 단계에서 실패하거나 locked로 끝나면 복구는 돌지 않았다.
- 다음 호출이 쓰기를 마쳤으면 복구도 돌았다. 종료 코드 0, 10, 11, 12다.
- 복구도 임시 파일과 디렉터리는 기록한 ID가 맞을 때만 지운다.
- 남은 기록이 검사에 걸리면 io-error이고 아무것도 지우지 않는다. 검사에 걸린 기록 절 참조.
- 복구 입출력이 실패해도 io-error다. 남은 파일은 그대로다.
- 기록에 없는 임시 파일과 빈 디렉터리는 복구도 지우지 않는다. stale로 옮긴 기록의 스냅샷과 디렉터리도 남는다.

남은 파일은 아래처럼 다룬다.

- 에이전트는 남은 임시 파일과 디렉터리를 지우지 않는다. 다른 myedit 호출이 쓰는 중일 수 있다.
- `cleanup=failed`나 결과 줄 없는 종료 뒤에는 대상 디렉터리에서 남은 파일을 찾는다.
- 30이나 결과 줄 없는 종료 뒤면 같은 대상의 다음 호출이 쓰기를 마친 뒤에 찾는다.
- 작업 트리면 `git status`도 본다.
- 찾은 경로를 사용자에게 알린다. 복구가 치우지 않은 것은 myedit가 다시 지우지 않는다고 함께 알린다.
- 남은 파일이 myedit 것인지는 파일 ID로만 가린다. 04는 기록에 적는 ID 형식만 정했다.
- 사용자가 그 ID를 맞춰 볼 방법은 정하지 않았다.
- 그래서 사용자에게 지우라고 권하지 않는다. 지울지는 사용자가 정한다.
- 사용자가 지우기로 하면 도는 myedit가 없을 때 지운다. 디렉터리는 빈 것만 지우는 명령을 쓴다.

```bash
find src -maxdepth 1 -name '.myedit-*.tmp'
```

```powershell
Get-ChildItem -LiteralPath src -Force -Filter '.myedit-*.tmp'
```

| 셸 | 빈 디렉터리만 지우는 명령 |
|---|---|
| Bash | `rmdir <경로>` |
| cmd | `rd <경로>`. `/s`를 붙이지 않는다 |
| PowerShell | `[IO.Directory]::Delete(<경로>)` |

- 2026-12-02에 셋 모두 비어 있지 않은 디렉터리를 지우지 않고 실패했다. 빈 디렉터리는 지웠다.

### 검사에 걸린 기록

04 남은 기록 복구 절의 검사에 걸리면 그 대상의 모든 호출이 io-error다.
detail은 기록 디렉터리의 절대 경로로 시작한다.

- 에이전트는 상태 디렉터리 안의 파일을 지우지 않는다.
- detail의 기록 디렉터리를 사용자에게 알리고 지워 달라고 한다.
- detail은 200자에서 잘릴 수 있다. 잘렸으면 상태 디렉터리 위치도 함께 알린다.
- 지우면 그 파일의 undo 기록도 사라진다. 사용자에게 함께 알린다.
- 지운 뒤 같은 호출을 다시 보낸다.

### 요청 파일

- myedit는 요청 파일을 고치거나 지우지 않는다.
- 다시 보낼 일이 없으면 지운다. 세션 끝에는 자기 세션 디렉터리를 통째로 지운다.
- 다른 세션 디렉터리는 건드리지 않는다.

## 상태 디렉터리와 지원 파일시스템

### 상태 디렉터리

| 플랫폼 | 기본 위치 | 옮기는 변수 |
|---|---|---|
| Windows | `%LOCALAPPDATA%\myedit` | `LOCALAPPDATA` |
| Linux | `$XDG_STATE_HOME/myedit`. 변수가 없거나 상대 경로면 `$HOME/.local/state/myedit` | `XDG_STATE_HOME` |
| macOS | `$HOME/Library/Application Support/myedit` | `HOME` |

- 위치 검사에 걸리면 io-error다. detail에 위치, 덮는 `.git`, 옮기는 변수가 나온다.
- 위치 규칙은 04 상태 디렉터리 절 참조.
- 위치는 절대 경로이고 루트 밖이어야 한다. 위로 올라가도 `.git`이 없어야 한다.
- 소유자는 myedit를 부르는 계정이어야 한다. 컨테이너에서는 exec 사용자다.
- 홈이 git 저장소면 루트가 어디든 기본 위치가 걸린다. Linux는 `XDG_STATE_HOME`을 저장소 밖으로 옮긴다.
- macOS는 `HOME`으로만 옮긴다. 다른 도구도 영향을 받으므로 사용자에게 알린다.
- 변수는 셸 프로필이나 에이전트 설정에 둔다. 모든 호출이 같은 값을 보게 한다.
- 값이 호출마다 다르면 기록과 잠금이 나뉜다. 00 P8 참조.

### 지원 파일시스템

대상과 상태 디렉터리는 04 지원 파일시스템 목록의 볼륨에 있어야 한다. 밖이면 io-error다.

| 거부되는 볼륨 | 대응 |
|---|---|
| WSL에서 본 `/mnt/c` | Windows 쪽 myedit로 Windows 경로를 고친다 |
| SMB, NFS 공유 | 파일이 실제로 있는 기계에서 myedit를 부른다 |
| ReFS, Dev Drive, FAT, exFAT | 다른 도구로 고친다. 작업 트리를 옮길지는 사용자가 정한다 |
| 07 시험을 지나기 전의 컨테이너 overlayfs | 이름 붙은 볼륨이나 tmpfs로 옮긴다. Docker 절 참조 |
| Docker Desktop의 Windows 바인드 마운트 | Windows 쪽 myedit로 호스트 경로를 고친다 |

- overlayfs는 07 시험을 지나면 받는 후보다. 지나면 04 지원 파일시스템 목록에 오른다.

## 원격과 컨테이너

### stdin이 붙는 프로세스

| 호출 | 요청 바이트의 길 | `--input` 경로를 푸는 곳 |
|---|---|---|
| `ssh host 'heredoc-replace ...' < req` | 로컬 셸, ssh 클라이언트, 원격 셸, 원격 myedit | 원격 파일시스템 |
| `docker exec -i c heredoc-replace ... < req` | 로컬 셸, docker CLI, 컨테이너 안 myedit | 컨테이너 파일시스템 |
| `wsl.exe -e heredoc-replace ... < req` | 로컬 셸, wsl.exe, WSL 안 myedit | WSL 파일시스템 |

- `<` 리다이렉트는 로컬 셸이 로컬 파일을 연다. 요청 파일은 로컬에 둔다.
- `--input`은 원격 myedit가 푼다. 요청 파일을 원격 쪽에 먼저 옮겨야 한다.
- 그래서 원격과 컨테이너에서는 로컬 요청 파일과 `<`를 기본으로 쓴다.
- PowerShell 7은 `<` 대신 `Get-Content -Raw -LiteralPath $f`를 감싼 명령에 파이프한다.
- PowerShell 5.1은 원격 쪽에 세션 디렉터리를 만들고 요청 파일을 복사한 뒤 `--input`을 쓴다.
- 원격 쪽 세션 디렉터리도 세션마다 `mktemp -d`로 새로 만들고 자기 것만 지운다.
- 고정 경로에 복사하지 않는다. 두 세션이 서로의 요청을 덮거나 지울 수 있다.
- WSL은 예외다. 복사하지 않고 로컬 세션 디렉터리의 요청 파일을 `/mnt` 경로로 넘긴다.
- 대상 경로와 루트는 원격 쪽 경로다. 상태 디렉터리도 원격 계정의 것이다.
- 호출 전 해시는 같은 원격 쪽에서 존재 검사, 상위 목록 검사와 함께 구한다. Docker와 WSL에서는 `sh -c`로 감싼다.
- Git Bash의 Docker와 WSL 예시는 상태 줄 끝에 `|| :`를 둔다. errexit가 켜져도 감싼 명령 실패에서 멈추지 않는다.
- `$ErrorActionPreference`가 Stop인 PowerShell은 원격 상태 줄과 호출을 같은 자식 범위에 둔다. PowerShell 종료 코드 설정 절 참조.
- 원격 경로에서 이 형태는 재지 못했다. 미확인 절에 올렸다.

### Docker

2026-12-02에 Windows 호스트의 Docker Desktop 28.1.1로 쟀다. 컨테이너는 Linux다.

| 측정 | 결과 |
|---|---|
| `docker exec`에 `-i` 없음 | stdin이 문자 장치였다. request-missing이 된다 |
| 터미널 없는 실행기에서 `-it` | `the input device is not a TTY`를 내고 1로 끝났다 |
| Git Bash와 cmd의 `<`로 `exec -i` | 바이트가 그대로 왔다 |
| PowerShell 7 `Get-Content -Raw` 파이프로 `exec -i` | 끝에 `0D 0A`가 붙었다. 02는 받는다 |
| `docker cp` 뒤 컨테이너 안 `--input` | 바이트가 그대로 왔다 |
| 종료 코드 12, 21 | 그대로 왔다 |
| Git Bash에서 `/work/a.py` 인자 | MSYS가 `C:/Program Files/Git/work/a.py`로 바꿨다 |
| 같은 인자에 `MSYS_NO_PATHCONV=1` | 그대로 왔다 |

| 컨테이너 안 위치 | 파일시스템 | 지원 |
|---|---|---|
| 홈, `/tmp`, 이미지에 든 디렉터리 | overlay | 07 시험 전에는 아니다 |
| Windows 폴더 바인드 마운트 | 9p | 아니다 |
| 이름 붙은 볼륨 | ext4 | 그렇다 |
| `--tmpfs` | tmpfs | 그렇다 |

- 위 표는 Docker Desktop의 측정이다. Linux 호스트의 바인드 마운트는 04 지원 파일시스템 표로 판정한다.
- 루트 안에 바깥 디렉터리를 바인드 마운트하면 04가 가려내지 못한다. 04의 한계다.
- `docker exec -i`를 쓰고 `-t`는 붙이지 않는다. 작업 디렉터리는 `-w`로 준다.
- Git Bash에서는 `MSYS_NO_PATHCONV=1`을 붙인다. 컨테이너 경로가 바뀌지 않게 한다.
- 상태 디렉터리는 컨테이너를 만들 때 `XDG_STATE_HOME`으로 지원 볼륨에 둔다.
- 만들 때 두면 모든 exec가 같은 값을 받는다. exec마다 `-e`로 주면 값이 갈리기 쉽다.
- 상태 볼륨의 소유자는 exec 사용자여야 한다. `-u`로 사용자를 바꾸면 소유자도 맞춘다.
- tmpfs에 두면 컨테이너가 멈출 때 undo 기록이 사라진다.
- overlayfs가 07 시험을 지나도 상태는 볼륨에 둔다. 컨테이너를 지워도 기록이 남는다.
- Windows 폴더를 바인드 마운트한 파일은 호스트의 Windows myedit로 고친다.

```bash
# 컨테이너를 만들 때 한 번
docker run -d --name dev -v dev-src:/work -v myedit-state:/state -e XDG_STATE_HOME=/state <이미지>
# Git Bash에서 부른다. 요청 파일은 호스트 세션 디렉터리에 있다
MSYS_NO_PATHCONV=1 docker exec -w /work dev sh -c 'if [ -e src/calc.py ]; then sha256sum src/calc.py; elif [ -x src ] && ls -A src >/dev/null 2>&1; then echo pre=absent; fi' || :
rc=0; MSYS_NO_PATHCONV=1 docker exec -i -w /work dev heredoc-replace patch src/calc.py < "$d/req-3f9a7c1e.txt" || rc=$?
echo "exit=$rc"; (exit $rc)
```

PowerShell 7은 아래처럼 부른다. 존재 검사와 해시도 컨테이너 안에서 찍는다.

```powershell
docker exec -w /work dev sh -c 'if [ -e src/calc.py ]; then sha256sum src/calc.py; elif [ -x src ] && ls -A src >/dev/null 2>&1; then echo pre=absent; fi'
$global:LASTEXITCODE = -1
Get-Content -Raw -LiteralPath $f | docker exec -i -w /work dev heredoc-replace patch src/calc.py
$rc = $LASTEXITCODE; "exit=$rc"; exit $rc
```

PowerShell 5.1은 파이프를 쓰지 않는다. 요청 파일을 컨테이너 쪽 세션 디렉터리에 복사해 `--input`으로 넘긴다.

```powershell
# 세션 처음에 한 번. 찍힌 경로가 컨테이너 쪽 세션 디렉터리다
$rd = (docker exec dev mktemp -d).Trim(); $rd
```

```powershell
docker cp $f "dev:$rd/req-3f9a7c1e.txt"
docker exec -w /work dev sh -c 'if [ -e src/calc.py ]; then sha256sum src/calc.py; elif [ -x src ] && ls -A src >/dev/null 2>&1; then echo pre=absent; fi'
$global:LASTEXITCODE = -1
docker exec -w /work dev heredoc-replace patch src/calc.py "--input=$rd/req-3f9a7c1e.txt"
$rc = $LASTEXITCODE; "exit=$rc"; exit $rc
```

- `$rd`가 다음 명령까지 남지 않는 실행기면 찍힌 경로를 글자 그대로 쓴다.
- 세션 끝에는 `docker exec dev rm -r -- <찍힌 경로>`로 자기 디렉터리만 지운다.
- 존재 검사를 넣은 Docker 예시와 컨테이너 쪽 세션 디렉터리는 재지 못했다. 다시 잴 때 Docker 엔진이 꺼져 있었다.

### ssh

이 PC에 sshd가 없어 재지 못했다. 아래는 01, 02 규칙에서 끌어낸 안내다.

```bash
rc=0; ssh build-host 'cd /srv/app && { if [ -e src/calc.py ]; then sha256sum src/calc.py || :; elif [ -x src ] && ls -A src >/dev/null 2>&1; then echo pre=absent; fi; heredoc-replace patch src/calc.py; }' < "$d/req-3f9a7c1e.txt" || rc=$?
echo "exit=$rc"; (exit $rc)
```

- `[ -e ]`, `[ -x ]`, `ls -A`, `sha256sum`은 stdin을 읽지 않는다. 요청 바이트는 myedit가 받는다.
- 해시 뒤 `|| :`는 원격 셸에 errexit가 켜져 있어도 myedit 호출까지 가게 한다. 재지 못했다.
- 이 꼬리는 미확인 절에 올렸다.

PowerShell 7은 요청 파일을 파이프한다.

```powershell
$global:LASTEXITCODE = -1
Get-Content -Raw -LiteralPath $f | ssh build-host 'cd /srv/app && { if [ -e src/calc.py ]; then sha256sum src/calc.py || :; elif [ -x src ] && ls -A src >/dev/null 2>&1; then echo pre=absent; fi; heredoc-replace patch src/calc.py; }'
$rc = $LASTEXITCODE; "exit=$rc"; exit $rc
```

PowerShell 5.1은 원격 쪽 세션 디렉터리에 `scp`로 복사한 뒤 `--input`을 준다.

```powershell
# 세션 처음에 한 번. 찍힌 경로가 원격 쪽 세션 디렉터리다
$rd = (ssh -n build-host 'mktemp -d').Trim(); $rd
```

```powershell
scp $f "build-host:$rd/req-3f9a7c1e.txt"
$global:LASTEXITCODE = -1
ssh -n build-host "cd /srv/app && { if [ -e src/calc.py ]; then sha256sum src/calc.py || :; elif [ -x src ] && ls -A src >/dev/null 2>&1; then echo pre=absent; fi; heredoc-replace patch src/calc.py --input=$rd/req-3f9a7c1e.txt; }"
$rc = $LASTEXITCODE; "exit=$rc"; exit $rc
```

- 두 PowerShell 모두 존재 검사와 해시는 원격 명령 안에서 찍는다. Windows의 `Get-FileHash`는 원격 대상을 보지 못한다.
- `-n`은 ssh의 stdin을 널 장치에 붙인다. `--input`을 쓰는 호출이라 stdin으로 보낼 것이 없다.
- 세션 끝에는 `ssh -n build-host 'rm -r -- <찍힌 경로>'`로 자기 디렉터리만 지운다.
- `-t`, `-tt`를 붙이지 않는다. 원격 stdin이 가상 터미널이 되어 요청이 깨질 수 있다.
- 원격 명령 글은 원격 셸이 해석한다. 공백이 든 경로는 그 안에서 따옴표로 감싼다.
- 255는 ssh 자신의 실패다. 원격 쪽이 낸 125, 126, 127도 감싼 명령 실패로 본다.
- 감싼 명령이 실패했을 때 할 일은 결과 줄이 없을 때 절 참조.

### WSL

이 PC의 WSL에는 docker-desktop 배포판만 있어 재지 못했다.

| 대상 위치 | 부를 myedit | 이유 |
|---|---|---|
| Windows 드라이브. WSL에서는 `/mnt/c` | Windows myedit와 Windows 경로 | WSL 쪽에서는 지원 밖이다 |
| WSL 배포판 안 ext4 | WSL 안 myedit | Windows에서 본 `\\wsl.localhost` 경로는 원격으로 거부될 것으로 본다 |

Git Bash에서는 `MSYS_NO_PATHCONV=1`을 붙인다. `/home/me/app`이 Windows 경로로 바뀌지 않게 한다.

```bash
MSYS_NO_PATHCONV=1 wsl.exe --cd /home/me/app -e sh -c 'if [ -e src/calc.py ]; then sha256sum src/calc.py; elif [ -x src ] && ls -A src >/dev/null 2>&1; then echo pre=absent; fi' || :
rc=0; MSYS_NO_PATHCONV=1 wsl.exe --cd /home/me/app -e heredoc-replace patch src/calc.py < "$d/req-3f9a7c1e.txt" || rc=$?
echo "exit=$rc"; (exit $rc)
```

PowerShell 7은 요청 파일을 파이프한다.

```powershell
wsl.exe --cd /home/me/app -e sh -c 'if [ -e src/calc.py ]; then sha256sum src/calc.py; elif [ -x src ] && ls -A src >/dev/null 2>&1; then echo pre=absent; fi'
$global:LASTEXITCODE = -1
Get-Content -Raw -LiteralPath $f | wsl.exe --cd /home/me/app -e heredoc-replace patch src/calc.py
$rc = $LASTEXITCODE; "exit=$rc"; exit $rc
```

PowerShell 5.1은 복사하지 않는다. 로컬 세션 디렉터리의 요청 파일을 `/mnt` 경로로 넘긴다.

```powershell
$wf = (wsl.exe -e wslpath -u $f).Trim()
wsl.exe --cd /home/me/app -e sh -c 'if [ -e src/calc.py ]; then sha256sum src/calc.py; elif [ -x src ] && ls -A src >/dev/null 2>&1; then echo pre=absent; fi'
$global:LASTEXITCODE = -1
wsl.exe --cd /home/me/app -e heredoc-replace patch src/calc.py "--input=$wf"
$rc = $LASTEXITCODE; "exit=$rc"; exit $rc
```

- 지원 파일시스템 검사는 대상과 상태 디렉터리만 받는다. 요청 파일은 `/mnt`에 있어도 된다.
- 요청 파일 조건은 04 요청 파일 절 참조.
- 로컬 세션 디렉터리가 이미 세션마다 따로다. 그래서 WSL 쪽에 세션 디렉터리를 만들지 않는다.
- 상태 디렉터리는 WSL 계정의 `$HOME`이나 `XDG_STATE_HOME` 아래다.
- `wsl.exe`의 125, 126, 127도 감싼 명령 실패로 본다. 결과 줄이 없을 때 절 참조.

## 경계 사례

### E1 본문에 표지와 같은 줄이 있는 write

- 에이전트는 태그와 구분자 절의 토큰 검사로 막는다. 다른 태그의 표지 줄은 내용으로 남는다.
- 02 쪽 동작은 request-syntax, request-trailing-data, 조용한 통과 셋이다.
- 조용한 통과는 같은 태그 표지가 문법 순서대로 든 경우다. 본문 줄이 사라진 채 쓰인다.
- 그래서 검사를 건너뛰지 않는다. heredoc에서는 구분자 줄이 같은 문제를 낸다.

### E5 끝 표지 없이 잘린 요청

- `✓` 앞에서 잘린 요청은 request-missing이나 request-truncated다. 파일은 그대로다.
- request-missing은 요청 바이트가 없거나 BOM 조각뿐인 경우다. 전달 경로부터 본다.
- request-truncated는 끝 표지 전에 끊긴 경우다.
- 같은 태그 끝 표지와 같은 본문 줄 뒤에 줄이 더 있으면 request-syntax다. 02 E5 표 참조.
- 에이전트는 빠진 부분만이 아니라 요청 전체를 다시 보낸다.
- stdin으로 보냈으면 요청 파일과 `--input=`으로 바꾼다. heredoc, 파이프, `<` 리다이렉트가 모두 stdin이다.

| 02 알려진 오판 | 나오는 코드 | 에이전트 대응 |
|---|---|---|
| `✓` 대신 `✔` | request-encoding | 확인 문자를 U+2713으로 바꿔 다시 보낸다 |
| `✓` 뒤 CR과 LF 사이에서 잘림 | request-trailing-data | 요청 전체를 다시 보낸다 |
| DONE 빠짐과 다른 END 태그 | request-truncated | 요청 전체를 다시 만든다 |
| BOM 없는 ASCII UTF-16 | request-syntax | BOM 없는 UTF-8 파일로 다시 쓴다 |
| CR만 쓴 줄바꿈 | request-syntax | LF나 CRLF로 다시 쓴다 |

### E6 PowerShell 5.1 파이프로 넘긴 요청

- 02는 request-encoding을 낸다. 한글 요청도 같다.
- req_line은 끝 표지 줄이다.
- 에이전트는 파이프를 다시 시도하지 않는다. PowerShell 5.1 절을 따라 요청 파일과 `--input=`을 쓴다.
- `$OutputEncoding`을 바꿔 파이프를 살리지 않는다.
- `✓` 앞에서 잘린 요청은 E5다. 02 판정 순서를 따른다.

## 결정 목록

| 항목 | 결정 | 출처 | 근거 |
|---|---|---|---|
| 기본 전달 경로 | 파일 도구로 요청 파일을 쓰고 `--input=<절대 경로>` | 제안 | 셸이 내용을 해석하지 않는다. 모든 셸에서 같다 |
| 대체 경로 | 따옴표 친 heredoc, PowerShell 7 here-string | 00 전달 경로 | 파일 도구가 없는 에이전트 |
| PowerShell 5.1 | 요청 파일 옵션만. `$OutputEncoding`은 권하지 않음 | 00 전달 경로, 제안 | 세션마다 설정해야 한다 |
| 요청 토큰 | 16진 소문자 8자리 난수. 태그와 구분자에 같이 씀 | 제안 | 검사 한 번으로 두 충돌을 막는다 |
| 토큰 검사 | 대소문자 없이 찾음. here-string은 `'@` 줄도 봄 | 제안 | 도구마다 기본값이 달라도 안전하다 |
| 요청 파일 위치와 이름 | 세션 디렉터리의 `req-<토큰>.txt`. 있던 이름이면 새 토큰 | 제안 | `/tmp`가 도구마다 다르다. 있던 파일을 덮지 않는다 |
| 세션 디렉터리 | 세션마다 새로 만들고 자기 것만 지움 | 제안 | 다른 세션의 요청 파일을 지우지 않는다 |
| 요청 파일 지우기 | 다시 보낼지 정한 뒤. 세션 끝에 자기 세션 디렉터리째 | 제안 | 22, 23 뒤 같은 요청이 필요하다 |
| 호출 전 해시 | 같은 명령에서 호출 바로 앞에 대상 상태를 해시, 없음 확인, 모름으로 남김. 없음은 존재 검사가 없다고 답하고 상위 목록 검사가 성공할 때만 | 제안 | 30 뒤 대상이 원본 그대로인지 바이트로 가린다. 해시 오류를 없음으로 보면 사라진 파일에 다시 보낼 수 있다. 존재 검사만 본 옛 형태는 Windows 거부 ACE에서 거짓 없음을 찍었다 |
| 종료 코드 전달 | 찍은 뒤 명령의 종료 코드도 myedit 값으로 남김. Bash는 rc를 0으로 두고 실패할 때만 받음. 출력은 파이프하지 않고 `set -e`는 넣지 않음. 셸을 이어 쓰면 끝의 `(exit $rc)`와 `exit $rc`를 빼고 찍힌 `exit=` 값으로 행동 | 제안 | 측정에서 마지막 명령의 값이 실행기에 갔다. 파이프하면 Bash가 뒤 명령의 값을 냈다. 옛 형태는 errexit에서 `exit=` 줄 전에 멈췄고 이 형태는 찍었다 |
| 감싼 명령의 종료 코드 | 01 표에 없는 값은 30과 같이 본 뒤 호출이나 감싼 명령이 실패했다고 알림. 125, 126, 127, ssh 255, 측정한 1이 든다 | 01 종료 코드, 제안 | myedit가 돌았는지 모른다. 감싼 명령의 127은 myedit 없음과 다르다 |
| 같은 호출 반복 | 횟수 상한을 두지 않음. 같은 code와 detail이 되풀이되면 사용자에게 알림 | 01 종료 코드, 제안 | 01은 원인을 보고 다시 하라고 정했다 |
| 12 뒤 새 요청 | 같은 호출과 undo는 하지 않음. 다시 읽은 뒤의 다른 편집은 새 요청으로 정함 | 01 종료 코드, 04 다시 부르기 | 같은 호출은 바뀐 파일에 한 번 더 쓴다 |
| 30 뒤 판단 | 해시가 같거나 두 번 모두 없음 확인일 때만 한 번 다시 보냄. 지금 모름이거나 없음 확인 없이 사라졌으면 사용자에게 알림. 그 밖에는 지금 내용으로 다시 정함. 상위가 없던 새 파일은 모름이라 다시 보내지 않음 | 01 종료 코드, 위임 결정 | OLD와 NEW 줄로는 원본과 뜻한 결과를 가리지 못한다. 같은 바이트가 되는 재전송은 기록 없이 written=no로 끝난다 |
| 30 뒤 임시 파일 | 에이전트는 지우지 않음. 다음 호출이 쓰기를 마친 뒤 남은 경로를 사용자에게 알림 | 04 임시 파일, 04 남은 기록 복구, 제안 | 복구는 기록한 ID가 맞는 분기에서만 지운다. 사용자는 ID를 맞춰 볼 방법이 없다 |
| 검사에 걸린 기록 | 에이전트가 지우지 않고 detail 앞의 기록 디렉터리를 사용자에게 알림 | 04 남은 기록 복구, 제안 | 그 대상의 undo 기록이 사라진다 |
| 루트 | undo는 쓸 때와 같은 `--root`나 `MYEDIT_ROOT`로 부름 | 01 환경 변수, 04 스냅샷과 undo 기록, 위임 결정 | undo도 `--root`를 받는다. 옵션은 그 호출에만 걸려 뒤 호출의 루트를 바꾸지 않는다 |
| 같은 바이트 쓰기 뒤 undo | written=no 호출을 되돌리려고 undo를 부르지 않음 | 01 검사 순서, 위임 결정 | 그 undo는 그 전 쓰기를 되돌린다 |
| myedit를 찾지 못할 때 | 직접 부른 호출의 127, 9009, PowerShell `exit=-1`에서 사용자에게 알리고 다른 도구로 고침 | 07 배포, 제안 | 설치는 사용자가 정한다. 감싼 명령의 127은 감싼 명령 실패다. PowerShell 7은 예외 이름을 찍지 않았다 |
| PowerShell 종료 코드 설정 | `$ErrorActionPreference`가 Stop이면 자식 범위에서 두 설정을 끄고 존재 검사, 해시, 호출을 둠. 해시에 `-EA Continue` | 제안 | 측정에서 두 설정을 켠 7, Stop만 둔 7과 5.1 모두 읽지 못하는 대상에서도 호출이 돌고 종료 코드를 받았다 |
| 읽기 명령 | `cat -n`, `grep -n`, PowerShell 조각. 진단은 `sed -n 'a,bl'` | 제안 | 측정에서 03 줄 나누기와 같은 줄을 냈다 |
| Docker | `exec -i`, `-t` 없음. Git Bash는 `MSYS_NO_PATHCONV=1` | 제안 | 측정 결과 |
| 원격 쪽 요청 파일 | 5.1은 원격과 컨테이너에 세션 디렉터리를 만들어 복사. WSL은 로컬 파일을 `/mnt` 경로로 넘김 | 제안 | 고정 이름은 다른 세션의 요청을 덮거나 지운다 |
| 컨테이너 상태 위치 | 만들 때 `XDG_STATE_HOME`을 이름 붙은 볼륨에. 소유자는 exec 사용자 | 04 상태 디렉터리, 04 지원 파일시스템, 제안 | overlay는 07 시험 전까지 거부된다. 값이 갈리면 기록이 나뉜다. 시험을 지나도 볼륨이 기록을 지킨다 |
| 지침 블록 분량 | 덧붙임 줄 포함 53줄, 4328자 이하. 넘으면 필요 없어진 글, hint가 대신 알리는 설명 순으로 덜어냄 | 위임 결정 | 결정 전 측정값. 30 뒤 규칙, 종료 코드 전달, 호출 전 상태 셋, errexit 대응, 상위 목록 조건을 담았다 |
| 지침 블록 언어 | 영어 | 제안 | 에이전트가 함께 읽는 hint와 같은 언어다 |
| 지침 블록 시험 | 시험 기대 행동 표대로 | 제안 | 실행은 07 지침 블록 시험 절 참조 |

## 미확인

| 동작 | 이유 | 07 테스트 제안 |
|---|---|---|
| Linux, macOS Bash의 heredoc과 `mktemp -d` 경로 | Windows에서만 쟀다 | 두 플랫폼에서 대역 프로그램으로 바이트 비교 |
| `ssh`의 stdin 전달, `-t`의 영향, 255 | sshd가 없다 | 로컬 sshd로 `<` 전달 바이트와 종료 코드 확인 |
| WSL의 `/mnt/c`, `\\wsl.localhost`, `wsl.exe` stdin | 배포판이 없다 | 배포판을 두고 지원 파일시스템 판정과 바이트 비교 |
| CP949 코드 페이지의 5.1 | 시스템 코드 페이지가 65001이다 | CP949 계정에서 5.1 예시와 비ASCII 내용 |
| PowerShell 7 here-string 파이프의 줄바꿈 바이트 | `Get-Content -Raw` 파이프만 쟀다 | here-string 파이프 바이트를 02 판정기로 확인 |
| Linux 호스트 Docker의 바인드 마운트 | Windows 호스트만 쟀다 | 바인드 마운트의 파일시스템 종류와 대상 쓰기 |
| 루트가 아닌 컨테이너 사용자와 상태 볼륨 | root로만 쟀다 | 소유자 검사와 쓰기 권한 |
| Python, Go 같은 다른 실행기의 기본 stdin | Node만 쟀다 | 기본값으로 띄워 끝나는지 확인 |
| `<(...)`를 `--input`에 넘긴 결과 | myedit가 없다 | input-read-failed인지 확인 |
| 환경 변수 값의 MSYS 경로 변환 | Windows 시험에서 Git Bash가 `/드라이브/...`를 드라이브 문자 경로로 변환하는 것을 확인했습니다 | Git Bash가 전달한 `MYEDIT_ROOT`와 myedit 결과의 `root`를 기록합니다 |
| SELinux가 모든 파일에 붙이는 레이블 | Linux를 재지 못했다 | enforcing 호스트에서 replace가 레이블을 옮겨 통과하는지 본다. 04 Fedora SELinux 레이블 복사 행과 같은 시험이다 |
| 지침 블록만 준 에이전트의 실제 오류율 | myedit가 없다 | 07 지침 블록 시험 |
| ssh, WSL 경로의 호출 전 해시와 종료 코드 전달 | sshd와 배포판이 없다 | 각 경로에서 해시 줄과 대역 프로그램 종료 코드 확인 |
| ssh, WSL 경로의 PowerShell 7 파이프와 ssh 5.1 복사 뒤 `--input` | sshd와 배포판이 없다 | 받은 바이트를 02 판정기로 확인 |
| macOS의 호출 전 해시 | macOS가 없다. `sha256sum` 대신 `shasum -a 256`일 수 있다 | macOS에서 해시 줄과 종료 코드 전달 확인 |
| 셸을 이어 쓰는 실행기의 종료 코드 | `bash -c` 안에서 흉내 내 쟀다. 실제 실행기는 재지 못했다 | 실제 실행기에서 끝 `(exit $rc)` 없이 찍힌 값으로 행동하는지와 errexit가 켜진 셸 확인 |
| Linux, macOS의 상위 디렉터리 권한 | Windows ACL만 쟀다 | 상위의 `x`나 `r` 권한을 뺀 디렉터리에서 `[ -e ]`, `[ -x ]`, `ls -A`와 찍힌 줄 확인 |
| 컨테이너, 원격 쪽 세션 디렉터리와 `sh -c` 존재 검사 | Docker 엔진이 꺼져 있었다. sshd와 배포판이 없다 | `mktemp -d`, `docker cp`, `scp` 뒤 두 세션의 요청 파일이 보존되는지 확인 |
| ssh, `wsl.exe`의 125, 126, 127 | sshd와 배포판이 없다 | 원격에 myedit가 없을 때 받은 종료 코드 확인 |
| WSL 5.1의 `wslpath -u`와 `/mnt` 요청 파일 | 배포판이 없다 | `--input`으로 받은 바이트를 02 판정기로 확인 |
| 루트가 아닌 exec 사용자와 `docker cp` 요청 파일 | root로만 쟀다 | `-u` 사용자로 복사한 요청 파일을 읽는지 확인 |
| 끊어진 링크 대상의 호출 전 상태 | 측정에 넣지 않았다 | 끊어진 링크를 대상으로 찍힌 줄과 target-not-file 확인 |
| 원격 셸 errexit와 해시 뒤 실패 무시 꼬리 | sshd와 배포판이 없다 | errexit를 켠 원격 셸에서 읽지 못하는 대상의 해시 뒤 호출과 종료 코드 확인 |
| cmd 한 줄 형태에서 두 `!` 사이가 변수 이름인 경로 | 재지 않았다 | 정의된 변수 이름을 두 `!` 사이에 둔 경로로 두 형태의 찍힌 줄 확인 |
| Stop인 PowerShell의 원격 상태 줄 범위 | Docker 엔진이 꺼져 있었다. sshd와 배포판이 없다 | 자식 범위에 둔 docker, ssh, wsl 상태 줄과 종료 코드 전달 확인 |
