# myedit 명령줄 인터페이스 v1

| 항목 | 값 |
|---|---|
| 상태 | 검토 중 |
| 작성일 | 2026-12-01 |
| 기준 문서 | 00_definition_v1.md |
| 검토 | codex 3차 검토 반영 |

## 한 문장 정의

myedit는 명령 하나와 대상 경로 하나를 받아 결과 한 줄과 종료 코드를 돌려준다.

## 00에서 맡은 항목

| 항목 | 출처 | 이 문서의 절 |
|---|---|---|
| 명령 이름 확정 | 00 v1 범위 | 명령 |
| 요청 파일, 덮어쓰기, 루트, JSON 옵션 이름 | 00 전달 경로, v1 범위, 프로젝트 루트, 결정 목록 출력 행 | 옵션 |
| 환경 변수 이름 | 00 프로젝트 루트 | 환경 변수 |
| 인자에 두는 것 | 00 P4 | 인자 해석 |
| 요청 파일과 stdin이 둘 다 있거나 둘 다 없을 때 | 00 P4 | 요청 전달 |
| undo가 받는 인자 | 00 v1 범위 되돌리기 행 | 명령 |
| 쓰기 여부와 검사 결과를 따로 보이는 종료 코드 | 00 P6, codex 1차 검토 High | 종료 코드 |
| stdout 결과 한 건, 텍스트와 JSON의 같은 정보 | 00 P6, G5, codex 1차 검토 Medium | 출력 형식 |
| 변경 줄 수의 정확한 뜻 | codex 1차 검토 Medium | 변경 줄 수 |
| 근거 있는 줄 위치 | codex 1차 검토 Medium | 줄 위치 |
| 경로와 도구 진단이 한 줄 경계를 깨지 않는 규칙 | codex 1차 검토 Medium | 값 표기 |
| 안정된 오류 코드와 다음 행동 | 00 P6 | 오류 코드 목록 |
| 구문 검사 다섯 결과의 출력 값 | 00 구문 검사 규칙 | 필드 |
| stderr 사용 범위 | 00 P6 | stderr |
| 사용 모습의 `--input` 줄과 출력 예 | 00 사용 모습 | 00 사용 모습과 맞출 곳 |

stdout은 프로세스의 표준 출력이다. stderr는 표준 오류 출력이다.
JSON은 키와 값으로 된 텍스트 데이터 형식이다.

## 명령

공개 실행 파일 이름은 `heredoc-replace`입니다.

| 명령 | 위치 인자 | 동작 | 요청 |
|---|---|---|---|
| `write` | 대상 경로 | 새 파일을 만든다. `--overwrite`가 있으면 기존 파일을 통째로 바꾼다 | 읽는다 |
| `patch` | 대상 경로 | 블록마다 앵커를 찾아 그 부분만 바꾼다 | 읽는다 |
| `undo` | 대상 경로 | 그 파일의 마지막 쓰기 한 건을 되돌린다 | 읽지 않는다 |

- `replace`는 `patch`와 같은 입력 형식과 동작을 지원하는 호환 별칭입니다. 결과의 `command`에는 호출에 사용한 명령이 들어갑니다. 아래의 기존 `replace` 결과 예시는 별칭으로 재현할 수 있습니다.
- 명령 이름은 소문자로만 받는다. `Write`는 bad-command다.
- `--overwrite` 없는 write는 대상 파일이 없을 때만 쓴다. 있으면 target-exists다.
- 확인한 뒤 교체 전에 파일이 생겨도 덮어쓰지 않는다. 다시 볼 때 그 이름에 무언가 남았으면 target-exists다.
- 교체 연산이 이름 충돌로 실패한 뒤 다시 볼 때 이름이 비었으면 apply-failed다. 04 결과 판정 절 참조.
- 교체 연산이 기존 파일을 덮어쓰지 않게 하는 방법은 04_safety_v1.md에서 정한다.
- `--overwrite`가 있는 write는 대상 파일이 있을 때만 쓴다. 없으면 target-not-found다.
- write는 `--overwrite` 유무로 대상이 있어야 하는지를 받는다. 경로 오타로 새 파일이 생기는 일을 막는다.
- 에이전트가 대상이 있는지 확인하는 지침은 06_agent_integration_v1.md에서 정한다.

undo는 대상 경로와 `--root`, `--json`, `--agent`를 받는다. 00 v1 범위 되돌리기 행이다.

- undo에 `--input`이나 `--overwrite`를 주면 option-not-allowed다. 모르는 옵션은 unknown-option이다.
- `--`는 옵션이 아니다. 하이픈으로 시작하는 경로 앞에 쓸 수 있다.
- undo는 stdin이 열려 있어도 읽지 않는다.
- undo의 루트는 쓰기와 같은 순서로 정한다. `--root`, `MYEDIT_ROOT`, git 루트, 현재 디렉터리 순이다.
- `--root`로 쓴 파일은 같은 `--root`로 되돌린다. 00은 기록을 루트와 대상 경로로 찾는다.
- `--json`을 주면 결과를 JSON 한 줄로 낸다. 쓰기와 같은 필드다.

## 옵션

옵션은 두 하이픈으로 시작하는 긴 이름만 둔다.

| 옵션 | 값 | write | patch | undo | 뜻 |
|---|---|---|---|---|---|
| `--input <파일>` | 요청 파일 경로 | 받음 | 받음 | 거부 | stdin 대신 이 파일에서 요청을 읽는다 |
| `--overwrite` | 없음 | 받음 | 거부 | 거부 | 기존 파일을 통째로 바꾼다 |
| `--root <디렉터리>` | 루트 경로 | 받음 | 받음 | 받음 | 00 루트 결정 순서의 1번 값이다 |
| `--json` | 없음 | 받음 | 받음 | 받음 | 결과를 JSON 한 줄로 낸다 |
| `--agent` | 없음 | 받음 | 받음 | 받음 | JSON에 `exit_code`, `next_action`을 더한다. `--json`을 포함한다 |
| `--expect-sha256 <해시>` | 64자리 16진수 | --overwrite 때만 | 받음 | 거부 | 잠금 아래 읽은 원본의 바이트 해시 조건 |
| `--input-timeout <기간>` | 양수 기간 | stdin 때만 | stdin 때만 | 거부 | 파이프·스트림 소켓 stdin의 총 수신 시간 제한 |

- 짧은 옵션은 없다. 하이픈 하나로 시작하는 인자는 unknown-option이다.
- PowerShell은 하이픈 하나와 점이 든 인자를 둘로 가른다. 셸 측정 절 참조.
- `-` 한 글자 인자는 옵션이 아니고 위치 인자다.
- 옵션 이름은 대소문자를 구분한다. 줄인 이름은 받지 않는다.
- `--help` 단독 호출과 `write --help`, `patch --help`, `replace --help`, `undo --help`는 요청 예제를 포함한 UTF-8 도움말을 내고 0으로 끝납니다. stdin은 읽지 않습니다.
- 도움말은 별도 호출이다. 그 밖의 인자와 섞은 `--help`는 unknown-option이다. `--input=--help` 같은 옵션 값이나 `--` 뒤의 경로는 도움말로 취급하지 않는다.
- 인자가 정확히 `--version` 하나면 인자 해석을 하지 않는다. 00 P6의 예외다.
- 그때 stdout에 `heredoc-replace <버전>`과 LF 하나를 내고 0으로 끝납니다. stdin은 읽지 않습니다.
- 버전은 Go 빌드 정보의 주 모듈 버전이다. 비어 있으면 `(devel)`을 낸다.
- `--version`이 다른 인자와 함께 오면 unknown-option이다.
- 값은 `--input req.txt`와 `--input=req.txt` 두 형태로 받는다.
- 옵션은 명령과 대상 경로의 앞, 뒤, 사이 어디에 와도 된다.
- `--` 뒤의 인자는 모두 위치 인자다. 하이픈으로 시작하는 경로는 `--` 뒤에 둔다.
- `--root` 값의 상대 경로는 현재 디렉터리를 기준으로 푼다.
- `--root` 값을 루트로 쓸 수 없으면 root-invalid다. 환경 변수 절 참조.

### 선택적 원본 해시와 입력 시간 제한

두 옵션은 지정하지 않으면 기존 동작을 유지한다.

- `--expect-sha256`은 원문을 읽을 때 얻은 SHA-256이다. BOM과 줄바꿈을 포함한 바이트 전체를 기준으로 하며 대소문자 16진수를 받는다.
- `replace`와 `write --overwrite`에서만 받는다. undo와 새 파일 write에서는 option-not-allowed다.
- 상태 잠금을 얻은 뒤 6단계에서 읽은 원본과 대조한다. 다른 경우 conflict, 21, written=no이고 detail에 expected_sha256과 actual_sha256을 낸다. 같은 내용 판정보다 먼저 검사한다.
- mtime만 다르고 내용이 같으면 이 조건은 통과한다. 기존 교체 직전 동시 변경 검사는 계속 수행한다.
- `--input-timeout`은 `500ms`, `30s`, `2m`처럼 Go duration 문법의 양수다. 기본값은 시간 제한 없음이다.
- stdin 파이프·스트림 소켓을 읽기 시작할 때부터 EOF까지의 총 시간이다. 데이터가 계속 와도 기간을 갱신하지 않는다.
- --input과 함께 주거나 undo에 주면 option-not-allowed다. 일반 파일 stdin에는 input-read-failed와 설명을 낸다.
- 기간 안에 EOF를 받지 못하면 input-timeout, 21, written=no다. detail에 received_bytes를 낸다. 상태 잠금과 쓰기 전이므로 대상과 이전 undo 기록을 바꾸지 않는다.
- END에서 조기 적용하지 않는다. 기간 안에 EOF가 오면 기존 문법·잘림·끝 표지 뒤 데이터 검사를 그대로 수행한다.
- 이 시간 제한은 잠금 대기·실제 쓰기·구문 검사에는 적용하지 않는다.
- 잘못된 해시나 기간은 invalid-value, 20이다. detail이 해당 옵션의 요구 형식을 설명한다.

## 에이전트 래퍼 (--agent)

별도 프로그램이나 런타임 없이 같은 실행 파일에 `--agent`를 붙인다.
일반 JSON 결과를 그대로 유지하고 맨 뒤에 두 필드를 더한다.

| 필드 | 형식 | 뜻 |
|---|---|---|
| `exit_code` | 정수 | 실제 프로세스의 기존 종료 코드 |
| `next_action` | 문자열 | 아래 표에 따른 다음 행동 |

`--agent`와 `--json`은 함께 받아도 된다. 일반 텍스트 출력과 `--json`에는 이 두 필드를 더하지 않는다.
인자 오류도 `--` 앞에 정확한 `--agent`가 있으면 이 JSON 형식으로 낸다.
새 입력 형식이나 쓰기 단계를 추가하지 않으며 자동 재전송·자동 undo를 하지 않는다.

| next_action | 조건 | 다음 행동 |
|---|---|---|
| `done` | 오류 코드가 없고 검사 통과·같은 내용·해당 확장자 검사 없음 | 다음 작업으로 간다 |
| `fix-syntax` | 오류 코드 없이 check=syntax-error | 파일은 써졌다. 새 수정 요청으로 고친다 |
| `verify-syntax` | 오류 코드 없이 check=tool-error/timeout, 또는 도구를 못 찾아 check=skipped이고 check_tool이 있음 | 이미 쓴 파일을 다른 검사기로 확인한다 |
| `inspect-file` | apply-unknown, post-write-failed, conflict, undo-changed, target-exists, anchor-not-found, line-mismatch | 파일을 다시 읽고 새 행동을 정한다. 실패한 호출을 무작정 재전송하거나 undo하지 않는다 |
| `fix-command` | 종료 코드 20의 명령·옵션 오류 | 명령줄을 고친다 |
| `fix-request` | 나머지 요청·경로·앵커 검증 오류, undo-no-record | detail과 hint에 따라 원인을 고친다 |
| `fix-environment` | io-error, snapshot-failed, locked | 환경·권한·잠금 원인을 처리한다 |
| `resend-file` | request-truncated, input-timeout | 완전한 UTF-8 요청 파일을 --input으로 보낸다 |
| `retry` | apply-failed | 이 호출은 파일을 바꾸지 않았다. detail의 원인을 처리하고 필요하면 재시도한다 |
| `use-other-tool` | target-encoding, target-too-large, target-hardlink, attr-unpreservable | 다른 도구로 편집한다 |
| `report-error` | internal-error | 사용자에게 알리고 같은 호출을 반복하지 않는다 |

- 오류 코드가 검사 결과보다 우선한다. 예를 들어 post-write-failed와 syntax-error가 함께 있어도 `inspect-file`이다.
- 알려지지 않은 오류 코드나 검사 결과의 기본 행동도 `inspect-file`이다.
- 종료 코드 0에서도 검사 도구가 없으면 `verify-syntax`일 수 있다. 종료 코드와 무관하게 next_action을 읽는다.
- JSON 결과가 오지 않거나 전송 계층이 실패하면 next_action을 추정하지 않고 현재 파일부터 확인한다. 자동으로 다시 보내지 않는다.
- 일반 출력에 필요한 세부 규칙과 호출 전 상태 기록은 06의 기존 지침에 둔다. --agent용 짧은 지침도 06에 있다.

## 셸 측정

옵션 이름이 네 셸에서 그대로 넘어가는지 이 PC에서 확인했다.
측정 프로그램은 Go로 짠 인자 출력기다. 받은 인자를 16진 바이트로 찍는다.

| 항목 | 값 |
|---|---|
| 날짜 | 2026-12-01 |
| OS | Windows 11 Home 10.0.26200 |
| Go | go1.25.5 |
| PowerShell 7.7 | `& $exe <인자>` |
| PowerShell 5.1 | PowerShell 7.7에서 `powershell.exe -NoProfile -Command`로 띄움 |
| cmd | `cmd /c` |
| Git Bash | `bash.exe -c` |

| 넘긴 인자 | 셸 | 받은 인자 |
|---|---|---|
| `--input`, `--overwrite`, `--root`, `--json`, `--` | PowerShell 7.7, 5.1, cmd, Git Bash | 넘긴 바이트 그대로 |
| `--input=C:\tmp\req.v1.txt` | PowerShell 7.7, 5.1, cmd | 한 인자로 그대로 |
| `--root:C:\x`, `--x.y=1` | PowerShell 7.7, 5.1 | 한 인자로 그대로 |
| `-Dfoo.bar=1` | PowerShell 7.7, 5.1 | `-Dfoo`와 `.bar=1` 두 인자 |
| `-Dfoo.bar=1` | cmd | 한 인자로 그대로 |
| `-input=a.b` | PowerShell 7.7, 5.1 | `-input=a`와 `.b` 두 인자 |
| `--input ''`, `--input ""` | PowerShell 7.7 | 빈 인자로 옴 |
| `--input ''`, `--input ""` | PowerShell 5.1 | 빈 인자가 사라짐 |
| `--input=` | PowerShell 7.7, 5.1 | `--input=` 그대로 |
| `--input /tmp/r.txt` | Git Bash | 값이 `C:/Users/<사용자>/AppData/Local/Temp/r.txt`로 바뀜 |
| `--input=/tmp/r.txt`, `--root=/c/x` | Git Bash | `=` 뒤 경로도 Windows 경로로 바뀜 |
| `한글.py` | PowerShell 7.7, 5.1, Git Bash | UTF-8 바이트 그대로 |
| `'it''s "x".py'` | PowerShell 7.7 | `it's "x".py` 그대로 |

- 두 하이픈 옵션은 따옴표 없이 네 셸에서 그대로 넘어갔다.
- 짧은 옵션을 두지 않는 근거는 PowerShell의 점 분리다.
- PowerShell 5.1의 빈 인자 삭제는 인자 해석 절에서 다룬다.
- Git Bash의 경로 변환은 MSYS가 한다. MSYS는 Git Bash 아래에서 POSIX 경로를 바꾸는 층이다.
- myedit는 받은 경로를 그대로 쓴다. 변환을 되돌리지 않는다.

## 환경 변수

| 이름 | 뜻 | 00 루트 결정 순서 |
|---|---|---|
| `MYEDIT_ROOT` | 프로젝트 루트 | 2번 |

- 이름은 00의 가칭을 그대로 확정한다.
- `--root`가 있으면 이 변수를 읽지 않는다. 값이 틀려도 오류가 나지 않는다.
- 빈 값은 설정하지 않은 것으로 본다.
- 상대 경로는 현재 디렉터리를 기준으로 푼다.
- 값을 루트로 쓸 수 없으면 root-invalid다.
- 루트로 쓸 수 없는 값은 없는 곳, 디렉터리가 아닌 곳, 열 수 없는 곳이다.
- 그때 git 루트로 넘어가지 않는다. 틀린 설정이 조용히 다른 루트를 쓰게 두지 않는다.
- 열 수 없다는 판정은 04_safety_v1.md 루트 결정 절 참조.
- Windows의 `C:foo`, `\foo` 같은 형태는 루트로 받지 않는다. root-invalid다. 04 루트 결정 절 참조.
- git 저장소 루트를 찾는 방법은 04 git 루트 절 참조.
- 다른 문서가 환경 변수를 더하면 이 표에 행을 더한다. 이름은 `MYEDIT_`로 시작한다.
- 도구 이름이 바뀌면 접두사도 같이 바꾼다.

## 요청 전달

| 명령 | `--input` | stdin 종류 | 동작 |
|---|---|---|---|
| write, replace | 있음 | 상관없음 | 요청 파일을 읽는다. stdin은 읽지 않는다 |
| write, replace | 없음 | 핸들 없음 | 읽지 않고 request-missing |
| write, replace | 없음 | 문자 장치 | 읽지 않고 request-missing |
| write, replace | 없음 | 일반 파일, 파이프, 스트림 소켓 | stdin을 EOF나 상한까지 읽는다 |
| write, replace | 없음 | 그 밖의 종류 | 읽지 않고 input-read-failed |
| write, replace | 없음 | 종류 확인 실패 | 읽지 않고 input-read-failed |
| undo | 거부 | 상관없음 | stdin을 읽지 않는다 |

- 핸들 없음은 stdin이 아예 연결되지 않은 상태다. 아래 핸들 없음 표로 가린다.
- 종류는 `os.Stdin.Stat()`이 돌려준 파일 모드로 가린다.
- 문자 장치는 터미널과 널 장치다. 널 장치는 Windows의 `NUL`과 Unix의 `/dev/null`이다.
- 파이프는 `os.ModeNamedPipe`다. 이 PC의 Windows 파이프도 `os.ModeNamedPipe`로 보였다.
- 소켓은 `os.ModeSocket`이다. 그중 스트림 소켓만 읽는다.
- 스트림 소켓은 Unix `getsockopt`의 SO_TYPE이 SOCK_STREAM인 소켓이다.
- 다른 소켓은 보낸 쪽이 닫아도 끝이 오지 않을 수 있다. 그 밖의 종류로 본다.
- 그 밖의 종류는 디렉터리와 블록 장치 같은 것이다. 요청을 읽을 곳이 아니다.
- 핸들 없음 판정을 종류 판정보다 먼저 한다.
- 종류 확인 실패는 핸들 없음이 아닌데 `Stat`이 오류를 돌려준 경우다. 오류 문구를 detail에 담는다.
- stdin을 읽다가 오류가 나면 input-read-failed다.
- 요청이 크기 상한을 넘으면 더 읽지 않고 request-too-large다. 요청 파일과 stdin에 같은 상한을 쓴다.
- 상한은 64 MiB와 2,100,000줄이다. 줄 수는 읽으면서 센다.
- 세는 법은 02 요청 바이트 읽기 절과 같다. 마지막 LF 뒤에 바이트가 남으면 그것도 한 줄이다.
- 블록 1000개 상한은 다 읽은 뒤 02 판정 순서 5단계에서 본다.
- detail은 `bytes`, `lines`, `blocks` 가운데 걸린 상한 이름이다.
- 읽은 요청이 0바이트면 request-missing이다.
- 그 밖의 빈 요청 판정은 02_input_format_v1.md에서 정한다.
- `--input`과 stdin을 같이 주면 `--input`만 쓴다. stdin에 무엇이 있는지 보지 않는다.
- stdin을 확인하려면 읽어야 한다. 실행기가 파이프를 닫지 않으면 거기서 멈춘다.

**`--input` 없이 파이프를 열어 두고 닫지 않는 실행기에서는 myedit가 끝나지 않는다.**
실행기별 대응은 06_agent_integration_v1.md에서 정한다.

요청 파일은 아래 규칙으로 읽는다.

- `--input` 경로는 루트 제한을 받지 않는다. 루트 안과 밖 어디든 된다.
- 요청 파일을 둘 곳의 지침은 06_agent_integration_v1.md에서 정한다.
- `--input`의 상대 경로는 현재 디렉터리를 기준으로 푼다.
- 요청 파일은 일반 파일만 받는다. 링크는 따라간 끝의 파일로 본다.
- 일반 파일이 아니면 내용을 읽지 않고 input-read-failed다.
- FIFO를 주어도 기다리지 않고 끝낸다. FIFO는 파일처럼 이름이 있는 파이프다.
- 기다리지 않고 종류를 확인하는 방법은 04 요청 파일 절 참조.
- 확인과 열기 사이에 종류가 바뀌는 경우도 그 절이 다룬다.
- 요청 파일을 열거나 읽지 못하면 input-read-failed다.
- 요청 파일이 대상 파일과 같은 파일이면 input-is-target이다. stdin이 일반 파일일 때도 같다.
- 이 판정은 요청을 연 뒤 읽기 전에 한다. 그래서 요청 해석 오류보다 먼저 난다.
- 대상 파일이 없으면 이 판정을 건너뛴다.
- 같은 파일인지는 두 핸들의 파일 ID로 가린다. 04 요청 파일 절 참조.
- 경로 문자열만으로는 링크와 대소문자 별칭을 가리지 못한다.
- myedit는 요청 파일을 고치거나 지우지 않는다.
- 요청 바이트를 해석하는 규칙은 02_input_format_v1.md 참조.

2026-12-01에 이 PC에서 stdin 종류를 측정했다.
도구 세션은 이 측정을 돌린 에이전트 도구의 셸이다. stdin이 널 장치에 붙어 있었다.

| 셸과 연결 | Go가 본 종류 | 읽은 바이트 |
|---|---|---|
| PowerShell 7.7, 연결 없음, 도구 세션 | 문자 장치 | 0 |
| PowerShell 7.7, `'abc' \|` | 파이프 | 5 |
| PowerShell 7.7, `$null \|` | 파이프 | 0 |
| cmd, `< NUL` | 문자 장치 | 0 |
| cmd, `< 파일` | 일반 파일 | 파일 크기 |
| cmd, `echo hi \|` | 파이프 | 5 |
| Git Bash, `< /dev/null` | 문자 장치 | 0 |
| Git Bash, heredoc | 파이프 | 4 |
| Git Bash, `< 파일` | 일반 파일 | 파일 크기 |
| Git Bash, 연결 없음, 도구 세션 | 문자 장치 | 0 |

핸들 없음은 아래 셋 중 하나다. Fd는 Go가 쥔 OS 핸들 값이다.

| OS | 핸들 없음으로 보는 상태 |
|---|---|
| 모두 | Go의 `os.Stdin`이 nil이다 |
| Windows | `os.Stdin.Fd()`가 0이다 |
| Unix | `os.Stdin.Stat()`이 EBADF를 돌려준다 |

- Windows에서 표준 입력 핸들이 `INVALID_HANDLE_VALUE`면 Go가 nil을 둔다.
- 핸들 값이 0이면 Go는 nil을 두지 않는다. 그래서 Fd 값을 따로 본다.
- EBADF는 fd 0이 닫혔다는 Unix 오류다. 이 PC에서는 재지 못했다.

2026-12-01에 이 PC의 Go 1.25.5로 표준 입력 핸들을 바꿔 띄웠다.

| 띄운 방법 | Go가 본 것 | 이 문서의 판정 |
|---|---|---|
| 핸들 `INVALID_HANDLE_VALUE` | `os.Stdin`이 nil | request-missing |
| 핸들 0, 콘솔 없이 띄움 | Fd 0. `Stat`이 핸들 오류 | request-missing |
| 핸들 0, 숨은 콘솔과 띄움 | Fd 120. 문자 장치 | request-missing |

- 숨은 콘솔과 띄우면 Windows가 핸들 0 대신 다른 핸들을 넣었다.

## 인자 해석

00 P4에 따라 인자에는 대상 경로, 요청 파일 경로, 옵션만 둔다.
요청 내용을 인자로 받는 옵션은 없다.
아래 규칙은 myedit가 실제로 받은 인자에 적용한다.
인자가 `--version` 하나뿐이거나 도움말 전용 호출이면 이 절을 거치지 않는다. 옵션 절 참조.

| 순서 | 단계 | 실패 코드 |
|---|---|---|
| 1 | `--` 앞에서 정확히 `--json`, `--agent`인 인자를 먼저 찾는다 | 없음 |
| 2 | 인자를 왼쪽부터 옵션과 위치 인자로 나눈다 | unknown-option, option-repeated, missing-value, unexpected-value |
| 3 | 첫 위치 인자를 명령으로 본다 | bad-command |
| 4 | 명령이 받지 않는 옵션을 찾는다 | option-not-allowed |
| 5 | 둘째 위치 인자를 대상 경로로 본다 | bad-arguments |

- 1단계에서 `--json`이나 `--agent`를 찾으면 인자 오류도 JSON으로 낸다. --agent에는 에이전트 메타데이터도 붙는다.
- `--json=true` 같은 인자는 1단계에서 찾지 않는다. 2단계에서 unexpected-value다.

2단계는 인자를 왼쪽부터 하나씩 아래 순서로 본다.
한 인자에서 먼저 걸린 오류 하나를 내고 멈춘다.

| 판정 순서 | 인자 모양 | 판정 |
|---|---|---|
| 2-1 | 정확히 `--` | 뒤의 인자를 모두 위치 인자로 넘긴다 |
| 2-2 | `--`로 시작 | `=` 앞을 옵션 이름으로 본다. 옵션 표에 없으면 unknown-option |
| 2-3 | `-`로 시작하고 `-` 한 글자가 아님 | unknown-option |
| 2-4 | 앞에서 이미 나온 옵션 이름 | option-repeated. 값이 같아도 같다 |
| 2-5 | 값을 받는 옵션 | 값을 가져온다. 값이 없거나 비면 missing-value다. 다음 인자의 값이 `--`로 시작해도 missing-value다 |
| 2-6 | 값을 받지 않는 옵션에 `=`가 붙음 | unexpected-value. `--overwrite=`처럼 값이 비어도 같다 |
| 2-7 | 그 밖의 인자 | 위치 인자 |

- 2-5에서 `=` 없는 옵션은 다음 인자를 값으로 가져온다. 마지막 인자면 값이 없다.
- 값 자리의 인자는 하이픈 하나로 시작해도 값이다. `-req`도 파일 이름이 된다.
- 값이 `--`로 시작하는 파일은 `--input=--name.txt`처럼 `=` 형태로 넘긴다.
- `=` 형태의 값은 `--`로 시작해도 받는다.
- 4단계는 2단계에서 해석을 마친 옵션에만 적용한다. 걸리는 옵션이 여럿이면 가장 왼쪽 것을 낸다.
- 모르는 옵션은 명령과 상관없이 unknown-option이다.

| 받은 인자 | code | arg |
|---|---|---|
| `write a.py --input r.txt --input=` | option-repeated | `--input=` |
| `undo a.py --bogus` | unknown-option | `--bogus` |
| `undo a.py --input r.txt` | option-not-allowed | `--input` |
| `undo a.py --input` | missing-value | `--input` |
| `edit a.py --bogus` | unknown-option | `--bogus` |
| `write --input -req a.py` | 인자 오류 없음 | `-req`가 요청 파일이다 |
| `write --input --json a.py` | missing-value | `--input` |
| `write a.py --json=1` | unexpected-value | `--json=1` |

- 위치 인자가 없으면 bad-command다.
- 대상 경로가 없거나 빈 문자열이면 bad-arguments다. 위치 인자가 셋 이상이어도 같다.
- 인자 오류 출력의 path는 늘 `-`다.
- 2단계와 3단계의 실패에서 command는 `-`다. 4단계와 5단계에서는 받은 명령을 낸다.

| 코드 | arg 값 |
|---|---|
| bad-command | 첫 위치 인자. 위치 인자가 없으면 arg를 내지 않는다 |
| unknown-option, unexpected-value, option-not-allowed | 문제가 된 인자 그대로. `--json=true`면 그 전체다 |
| option-repeated | 두 번째로 나온 인자 그대로 |
| missing-value | 값을 받지 못한 옵션 인자 그대로. `--input=`이면 그 전체다 |
| bad-arguments | 대상 경로가 없으면 arg를 내지 않는다. 대상 경로가 빈 문자열이면 셋째 위치 인자가 있어도 `""`다. 그 밖에는 셋째 위치 인자다 |

2026-12-01에 이 PC에서 빈 값을 넘겨 받은 인자를 떴다.

| 셸과 명령줄 | myedit가 받은 인자 | 이 문서 규칙의 결과 |
|---|---|---|
| PowerShell 7.7, `write --input '' a.py` | `write`, `--input`, 빈 값, `a.py` | missing-value |
| PowerShell 5.1, `write --input '' a.py` | `write`, `--input`, `a.py` | `a.py`가 값이 되고 대상이 없어 bad-arguments |
| PowerShell 5.1, `write --input= a.py` | `write`, `--input=`, `a.py` | missing-value |
| PowerShell 5.1, `write --input '' a.py b.py` | `write`, `--input`, `a.py`, `b.py` | `a.py`를 요청 파일로, `b.py`를 대상으로 읽는 호출 |

- 앞의 세 경우는 종료 코드 20이고 쓰지 않는다.
- 넷째 경우는 뜻과 다른 호출이 성립한다. myedit는 받은 인자만 보므로 가려낼 수 없다.
- 빈 값을 일부러 넘기려면 `--input=`처럼 `=` 형태를 쓴다.
- PowerShell 5.1에서 빈 값을 넘기지 않는 지침은 06에서 정한다.

## 검사 순서

호출은 아래 단계를 차례로 검사하고 첫 실패 하나만 낸다.
실패하면 뒤 단계를 돌리지 않는다. 예외는 10단계의 구문 검사다.

| 순서 | 단계 | 오류 코드 | 단계 사이 순서 | 단계 안 순서 |
|---|---|---|---|---|
| 1 | 인자 해석 | 종료 코드 20의 코드 전부 | 확정 | 이 문서 |
| 2 | 루트 결정 | root-invalid | 확정 | 이 문서, 04 |
| 3 | 대상 경로 검사 | path-outside-root, path-not-allowed | 확정 | 04 |
| 4 | 요청 읽기와 해석 | request-missing, input-read-failed, input-is-target, request-too-large, request-truncated, request-encoding, request-trailing-data, request-syntax | 확정 | 이 문서, 02 |
| 5 | 잠금 | locked | 확정 | 04 |
| 6 | 대상 상태 | target-not-found, target-exists, target-not-file, target-hardlink, target-encoding, target-too-large, attr-unpreservable, undo-no-record, undo-changed, conflict | 확정 | 03, 04 |
| 7 | 앵커와 새 내용 계산 | anchor-empty, anchor-not-found, anchor-ambiguous, line-mismatch, blocks-overlap, change-too-large, target-too-large, content-unrepresentable | 확정 | 03 |
| 8 | 스냅샷 | snapshot-failed. undo는 io-error | 확정 | 04 |
| 9 | 교체 준비와 교체 연산 | conflict, target-exists, attr-unpreservable, apply-failed, apply-unknown | 확정 | 04 |
| 10 | 교체 뒤 | post-write-failed, 구문 검사 | 확정 | 04, 05 |

- 1단계부터 4단계의 순서는 이 문서와 02가 정한다.
- 4단계 안에서 input-is-target은 요청을 읽기 전에 판정한다. 크기와 줄 수의 request-too-large는 읽는 중에 판정한다.
- 블록 수의 request-too-large는 해석을 마친 뒤 02 판정 순서 5단계에서 판정한다.
- 4단계의 나머지 순서는 02가 정한다.
- 6단계의 target-too-large는 원본 크기다. 7단계의 target-too-large는 결과 크기다. 03 참조.
- 5단계부터 10단계 안의 순서는 04_safety_v1.md 단계 순서 절이 정한다.
- 04는 이 표의 단계를 그대로 쓴다. conflict만 6단계에 더했다.
- 6단계의 conflict는 디스크의 대상 이름이 3단계와 달라진 경우다.
- 이 문서는 단계마다 어느 코드와 종료 코드를 내는지만 정한다.
- undo는 4단계와 7단계를 건너뛴다.
- io-error는 3단계부터 교체 연산 전까지 날 수 있다. 2단계 루트 검사의 실패는 모두 root-invalid다.
- 예외로 볼륨이 덮지 않는 연산을 지원하지 않는다는 오류는 교체 연산 뒤에도 io-error다. 04 결과 판정 절 참조.
- internal-error는 2단계부터 교체 연산 전까지 어디서나 날 수 있다.
- locked는 기다린 뒤에도 잠금을 얻지 못했다는 뜻이다. 기다리는 방식은 04 잠금 절 참조.
- 잠금 하나를 여러 대상이 나눠 쓴다. 다른 파일을 쓰는 호출 때문에도 locked가 날 수 있다.
- 요청을 잠금보다 먼저 다 읽는다. 느린 stdin이 잠금을 오래 잡지 않게 한다.
- 교체 연산의 성공을 확인하면 구문 검사는 꼭 돌린다. 기록 갱신이나 정리가 먼저 실패해도 돌린다.
- 검사 결과를 정하기 전에 panic이 나면 check는 skipped다. 검사 중 panic도 같다.
- 검사할 내용은 교체에 쓴 메모리의 바이트다. 디스크를 다시 읽지 않는다. 04 단계 순서 절 참조.

새 내용이 원본과 바이트까지 같으면 쓰지 않는다. 00 P2의 위임 결정이다.

- replace와 `--overwrite` write에 적용한다. 7단계 끝에서 새 내용과 원본을 비교한다.
- 6단계의 거부가 먼저다. 속성을 보존할 수 없는 파일이면 그대로 attr-unpreservable이다.
- 같으면 8단계부터 10단계를 건너뛴다. 스냅샷, 교체, 기록 갱신, 구문 검사를 하지 않는다.
- 결과는 status=ok, written=no, check=skipped다. 종료 코드는 0이다.
- written=no라서 change, removed, added가 없다. 검사 도구를 고르지 않아 check_tool도 없다.
- 그 전 undo 기록은 그대로 남는다. undo는 그 전 쓰기를 되돌린다.
- written=no는 구문에 대해 아무것도 말하지 않는다. 원본의 구문은 확인하지 않았다.

```text
ok replace src/calc.py written=no check=skipped
```

## 종료 코드

종료 코드는 출력의 status, written, check, code로 정해진다.
아래 표에 없는 조합은 내지 않는다.

00 용어의 교체는 대상 파일을 실제로 바꾸는 단계다.
이 문서는 그 앞의 준비를 교체에 넣지 않는다.

| 구간 | 뜻 |
|---|---|
| 교체 준비 | 교체 연산 전 작업이다. 임시 파일 쓰기와 상위 디렉터리 만들기가 여기 든다 |
| 교체 연산 | 대상 파일 이름에 새 내용을 올리거나 파일을 지우는 연산 하나다. 00의 교체가 이것이다 |

- 교체 준비의 실패는 대상 파일을 건드리기 전이다.
- 그 실패에 따로 정한 코드가 있으면 그 코드의 종료 코드를 쓴다. attr-unpreservable이면 21이다.
- 따로 정한 코드가 없는 입출력 실패는 io-error이고 22다.
- 덮지 않는 연산을 볼륨이 지원하지 않는다는 오류도 io-error다. 대상이 없고 임시 파일이 남은 때만이다.
- 이 경우 연산은 대상을 건드리지 못했다. 04 교체 연산 절 참조.
- 두 구간에 드는 작업은 04 단계 순서 절 참조. 플랫폼별 연산은 04 교체 연산 절 참조.
- 교체 연산이 오류를 냈어도 뜻한 결과가 올라갔음을 확인하면 연산 성공으로 본다.
- 그 뒤는 정상 쓰기와 같다. 이번 호출의 결과인지 가리는 근거는 04 결과 판정 절 참조.

written은 이번 호출이 대상 파일을 바꿨는지를 알린다.
호출이 끝날 때 파일이 어떤 상태인지는 보장하지 않는다. 다른 프로세스가 그 뒤에 바꿀 수 있다.

| written | 뜻 |
|---|---|
| yes | 이번 호출이 뜻한 변경을 대상 파일에 올렸다 |
| no | 이번 호출의 변경이 대상 파일에 남지 않았다. 바꿀 내용이 없어 쓰지 않은 경우도 든다 |
| unknown | 교체 연산을 시도했지만 대상이 원본인지 뜻한 결과인지 확인하지 못했다 |

- 교체 연산이 실패한 뒤 대상이 원본임을 확인하면 no다.
- 새 파일 쓰기의 원본은 파일이 없는 상태다.
- 대상이 원본도 뜻한 결과도 아님을 확인한 때도 unknown이다. 기존 파일이 사라진 경우가 그 예다.
- 실패 뒤 대상 상태를 판정하는 근거는 04 결과 판정 절 참조.

| 종료 코드 | status | written | check | 뜻 | 에이전트 행동 |
|---|---|---|---|---|---|
| 0 | ok | yes | pass, skipped | 썼고 검사가 통과했거나 건너뛰었다 | 다음 작업으로 간다 |
| 0 | ok | no | skipped | 새 내용이 원본과 같아 쓰지 않았다 | 다음 작업으로 간다 |
| 10 | ok | yes | syntax-error | 썼고 구문 오류가 나왔다 | 진단을 보고 고친다. 뜻한 중간 상태면 넘어간다 |
| 11 | ok | yes | tool-error, timeout | 썼고 검사 도구가 결과를 내지 못했다 | 구문은 다른 방법으로 확인한다 |
| 12 | fail | yes | 다섯 값 모두 | 교체 연산은 성공했고 그 뒤 기록 확정, 정리, panic에서 실패했다 | 같은 호출과 그 파일의 undo를 부르지 않는다. 파일을 다시 읽고 check를 본다 |
| 20 | fail | no | skipped | 명령줄 인자가 틀렸다 | 명령줄을 고친다 |
| 21 | fail | no | skipped | 쓰기 전 검증에서 거부됐다 | code에 맞게 요청이나 경로를 고친다 |
| 22 | fail | no | skipped | 교체 연산 전에 환경이나 입출력이 실패했다. 볼륨이 덮지 않는 연산을 지원하지 않는 경우도 든다 | detail을 보고 원인을 없앤 뒤 다시 한다. internal-error면 다시 보내지 않고 사용자에게 알린다 |
| 23 | fail | no | skipped | 교체 연산이 실패했고 대상 파일이 원본임을 확인했다 | detail을 보고 같은 요청을 다시 보낸다 |
| 30 | fail | unknown | skipped | 교체 연산을 시도한 뒤 대상이 원본도 뜻한 결과도 아니거나 확인하지 못했다 | 다른 일보다 먼저 파일을 다시 읽고 다음 쓰기를 정한다. 그 파일의 undo는 부르지 않는다 |

- 종료 코드는 쓰기 여부와 검사 결과의 범주를 가른다. 다섯 검사 결과는 check로 가린다.
- 10과 11은 쓰기 성공이다. 대상 파일은 이미 바뀌었다.
- 12의 check는 구문 검사 결과다. 검사 결과를 정하기 전에 panic이 나면 skipped다.
- 기록 확정, 정리, 잠금 풀기를 먼저 시도하고 검사한다. 04 단계 순서 절 참조.
- 그 셋 가운데 하나가 실패해도 검사는 돌린다.
- 00 P2의 여섯 검증에서 난 실패는 언제 잡아도 21이다. 교체 연산에서 잡아도 같다.
- 교체 연산 때 그 이름에 무언가가 있어 난 target-exists도 21이다. 디렉터리나 링크여도 같다.
- 교체 연산 뒤 target-exists로 판정하는 조건은 04 결과 판정 절의 표가 정한다. 오류 값과 관측 상태를 함께 본다.
- 그 밖도 같은 표를 따른다. 이름이 비었고 임시 파일이 남았으면 apply-failed다.
- 예외는 덮지 않는 연산을 볼륨이 지원하지 않는다는 오류다. 그때는 io-error다.
- 대상 파일이 원본인지 확인하는 법은 04 결과 판정 절 참조.
- myedit는 실패 뒤 원본으로 되돌리는 연산을 하지 않는다.
- 교체 연산 뒤 기록 확정이나 디렉터리 내리기가 실패하면 post-write-failed다.
- undo가 기록과 빈 디렉터리를 지우지 못해도 post-write-failed다. 04 오류 코드 조건 절 참조.
- 잠금 풀기 실패와 status=ok 호출의 격리 디렉터리 삭제 실패는 결과를 바꾸지 않는다.
- 확정하지 못한 기록은 다음 호출의 복구가 판정한다. 04 남은 기록 복구 절 참조.
- post-write-failed 뒤에는 같은 호출과 그 파일의 undo를 부르지 않는다. undo 기록이 망가졌을 수 있다.
- 종료 코드별로 다시 불러도 되는지는 04 다시 부르기 절의 표를 따른다.
- 에이전트 안내는 06_agent_integration_v1.md 참조.

실패하면 이번 호출이 만든 임시 파일과 디렉터리를 지운다. 이 일을 정리라고 한다.

- 구문 검사의 격리 디렉터리는 성공한 호출에서도 지운다. 이 삭제도 정리에 넣는다.
- 격리 디렉터리는 05_syntax_check_v1.md 참조.

- 00 P7의 정리를 교체 준비에서 난 실패에도 적용한다. P7의 디렉터리는 교체 준비 때 생기기 때문이다.
- 종료 코드 23과 30에도 P7의 정리를 한다.
- 30에서 대상 상태를 모르면 그 디렉터리 안에 이번 호출이 쓴 파일이 있을 수 있다.
- 그래서 비어 있고 만들 때 얻은 ID가 그대로인 디렉터리만 지운다. 00 P7 참조.
- 종료 코드별로 지울 것은 04 정리 절 참조.
- 30에서는 대기 기록과 스냅샷을 남긴다. 다음 호출의 복구가 판정한다.
- 12에서는 지울 임시 파일이 없다. 확정하지 못한 기록은 남긴다.

실패한 뒤 정리까지 실패할 수 있다.

- 그때는 원래 실패의 코드와 종료 코드를 그대로 낸다.
- 거기에 `cleanup=failed` 필드를 더한다.
- 정리 실패가 원래 실패를 가리지 않게 한다.
- cleanup은 status=fail인 결과에만 낸다.
- status=ok인 호출에서 격리 디렉터리 삭제가 실패해도 결과는 그대로다.

결과 줄이 없는 경우도 있다.

- 결과 한 줄은 stdout에 쓸 수 있을 때만 온다.
- 닫힌 파이프, 쓰기 오류, 복구하지 못한 런타임 오류에서는 결과 줄이 없거나 잘린다.
- 결과 줄이 없어도 표에 있는 종료 코드는 그 뜻대로 읽는다.
- 표에 없는 종료 코드는 30과 같이 본다.
- 결과 줄이 없을 때의 에이전트 대응은 06에서 정한다.

### 쓰지 않는 종료 코드

| 종료 코드 | 이유 |
|---|---|
| 1 | 다른 도구의 일반 실패와 섞이지 않게 비워 둔다 |
| 2 | 복구하지 못한 Go panic이 2로 끝난다. 2026-12-01 이 PC에서 확인했다 |
| 126 이상 | 셸이 실행 실패와 신호 종료에 쓴다 |

Go의 panic은 프로그램이 스스로 멈추는 런타임 오류다.
myedit는 panic을 복구해 결과 한 줄로 낸다.
고루틴은 Go의 가벼운 실행 단위다.
panic은 그 panic이 난 고루틴 안에서만 복구할 수 있다. 복구하지 못하면 2로 끝난다.

| panic 시점 | 코드 | 종료 코드 |
|---|---|---|
| 교체 연산을 시도하기 전 | internal-error | 22 |
| 교체 연산을 시도한 뒤 결과를 확인하기 전 | apply-unknown | 30 |
| 연산 실패 뒤 원본을 확인했고 다시 시도할 OS 호출 전 | apply-failed | 23 |
| 교체 연산의 성공을 확인한 뒤 | post-write-failed | 12 |
| 실패 코드가 정해진 뒤 | 그 실패의 코드 | 그 실패의 종료 코드 |

- 교체 준비 중의 panic도 대상 파일을 건드리기 전이므로 22다.
- 실패 코드가 정해진 뒤의 panic은 그 실패를 가리지 않는다. apply-failed로 정해졌으면 23이다.
- 그 panic으로 정리를 마치지 못하면 `cleanup=failed`를 더한다.
- panic 문구는 detail에 담는다. detail이 이미 있으면 원래 detail을 둔다.

### PowerShell 주의

2026-12-01에 이 PC의 PowerShell 7.7에서 종료 코드를 측정했다.
10부터 30까지 쓰는 종료 코드가 `$LASTEXITCODE`에 그대로 왔다.
아래 두 설정을 같이 켜면 0이 아닌 종료 코드가 예외가 된다.

| 설정 | 기본값 | 켠 값 |
|---|---|---|
| `$PSNativeCommandUseErrorActionPreference` | `$false` | `$true` |
| `$ErrorActionPreference` | `Continue` | `Stop` |

두 설정을 켜자 종료 코드 10이 `NativeCommandExitException`이 됐다.
이 설정에서는 쓰기에 성공한 10과 11도 스크립트를 멈춘다.
에이전트 지침의 대응은 06에서 정한다.

## 출력 형식

### 공통 규칙

- 호출 한 번에 결과 한 줄을 stdout에 낸다. 줄 끝은 LF 하나다.
- 결과 줄을 낼 수 없는 경우는 종료 코드 절을 따른다.
- 출력은 ASCII 바이트만 쓴다. 0x20부터 0x7E까지와 줄 끝 LF뿐이다.
- 사람용 로그, 경고, 요약 줄은 내지 않는다.
- 텍스트와 JSON은 같은 필드를 같은 순서와 같은 값으로 담는다.
- ok 결과의 written은 yes거나 no다. no는 같은 내용 쓰기뿐이다.
- `--version` 호출은 결과 줄 대신 버전 한 줄을 낸다. 도움말 전용 호출은 UTF-8 여러 줄을 내며 위 ASCII 한 줄 규칙의 예외다. 옵션 절 참조.
- 결과는 늘 written과 check를 함께 담는다. 00 P6의 쓰기 여부와 구문 검사 결과다.

ASCII로 제한하는 근거는 아래 측정이다.
2026-12-01에 이 PC에서 콘솔 인코딩을 CP949로 바꿔 UTF-8 출력을 받았다.
CP949는 한국어 Windows의 기본 코드 페이지다.

| 보낸 바이트 | PowerShell 7.7이 받은 결과 |
|---|---|
| `A한"B="한"`와 LF | `A??B="??` |
| 한글 바이트로 끝나는 줄 3개와 `D` 한 줄 | 줄 2개 |

- 비ASCII 바이트 바로 뒤의 `"`와 LF가 사라졌다.
- 따옴표가 사라지면 값 경계가 깨진다. LF가 사라지면 줄 경계가 깨진다.
- 이 PC의 기본 콘솔은 UTF-8이라 실제 CP949 콘솔은 측정하지 못했다. 미확인 절 참조.

### 텍스트 문법

```text
<status> <command> <path> <키>=<값> <키>=<값> ...
```

- 칸 사이는 공백 한 개다. 줄 앞뒤에 공백이 없다.
- 앞 세 칸은 키 없이 자리로 읽는다.
- 넷째 칸부터는 `키=값`이다. 키는 첫 `=` 앞까지다.
- command나 path를 정하지 못했으면 맨 `-`로 낸다. JSON에서는 null이다.
- 실제 인자 `-`는 텍스트와 JSON 모두 `"-"`로 낸다. 정하지 못한 값과 겹치지 않는다.

### 값 표기

값은 맨 값과 따옴표 값 두 가지로 낸다.
맨 값은 아래 조건을 모두 만족하는 값이다.

- 비어 있지 않다.
- `-` 한 글자가 아니다.
- 모든 바이트가 0x21부터 0x7E 사이다.
- `"`가 없다.

그 밖의 값은 따옴표 값으로 낸다. 따옴표 값은 ASCII만 쓰는 JSON 문자열이다.

| 원래 글자 | 따옴표 값 안의 표기 |
|---|---|
| `"` | `\"` |
| `\` | `\\` |
| LF, CR, 탭 | `\n`, `\r`, `\t` |
| 나머지 U+0000부터 U+001F, U+007F | `\u00XX` |
| U+0080부터 U+FFFF | `\uXXXX` |
| U+10000 이상 | 서로게이트 쌍 `\uXXXX\uXXXX` |
| 잘못된 UTF-8 바이트 | 이어진 묶음마다 U+FFFD 하나로 바꾼 뒤 `\ufffd` |

- 16진수는 소문자 4자리다.
- 서로게이트 쌍은 U+FFFF 위 글자를 UTF-16 두 단위로 적는 방식이다.
- 잘못된 UTF-8은 Go의 `strings.ToValidUTF8`과 같은 단위로 바꾼다.
- 바꾼 바이트는 되살릴 수 없다. 다른 두 경로가 같은 값으로 보일 수 있다.
- 에이전트는 다시 부를 때 자기가 넘긴 원래 인자를 쓴다. 06 참조.
- 맨 값에서는 `\`를 그대로 둔다. Windows 경로가 짧게 나온다.
- 공백, 줄바꿈, 비ASCII는 맨 값이 될 수 없다. 그래서 값이 칸과 줄 경계를 깨지 않는다.
- 읽는 쪽은 `"`로 시작하는 값을 JSON 문자열로 푼다. 아니면 그대로 쓴다.

| 원래 값 | 출력 |
|---|---|
| `src/calc.py` | `src/calc.py` |
| `C:\src\a.py` | `C:\src\a.py` |
| `a b.py` | `"a b.py"` |
| `it's "x".py` | `"it's \"x\".py"` |
| `-` | `"-"` |
| 빈 값 | `""` |
| `한글 메모.md` | `"\ud55c\uae00 \uba54\ubaa8.md"` |
| `line1`, LF, `line2` | `"line1\nline2"` |
| U+1F600 한 글자 | `"\ud83d\ude00"` |
| 바이트 `FF` 하나 | `"\ufffd"` |

### 필드

| 순서 | 키 | 값 | JSON 형 | 나오는 때 | 뜻 |
|---|---|---|---|---|---|
| 1 | status | `ok`, `fail` | 문자열 | 늘 | 호출이 실패 없이 끝났는지. 구문 검사 결과는 실패로 치지 않는다 |
| 2 | command | `write`, `patch`, `replace`, `undo`, `-` | 문자열, null | 늘 | 받은 명령 |
| 3 | path | 대상 경로 인자, `-` | 문자열, null | 늘 | 받은 대상 경로 인자. 값 표기를 거친다 |
| 4 | written | `yes`, `no`, `unknown` | 문자열 | 늘 | 이번 호출이 대상 파일을 바꿨는지 |
| 5 | change | `created`, `modified`, `deleted` | 문자열 | written=yes | 바뀐 종류 |
| 6 | removed | 0 이상 정수 | 수 | change와 같다 | 지운 줄 수 |
| 7 | added | 0 이상 정수 | 수 | change와 같다 | 더한 줄 수 |
| 8 | check | `pass`, `syntax-error`, `tool-error`, `timeout`, `skipped` | 문자열 | 늘 | 구문 검사 결과. 검사를 돌리지 않았으면 skipped |
| 9 | check_tool | 도구 이름 | 문자열 | check가 pass가 아니고 쓸 도구가 정해졌을 때 | 검사에 쓰려던 도구 |
| 10 | check_line | 1 이상 정수 | 수 | syntax-error에서 도구가 대상 파일의 줄을 알릴 때 | 오류 줄 |
| 11 | check_msg | 진단 한 줄 | 문자열 | 도구가 진단을 냈을 때 | 도구 진단 |
| 12 | code | 오류 코드 | 문자열 | status=fail | 오류 코드 목록 참조 |
| 13 | block | 1 이상 정수 | 수 | 실패가 블록 하나에 걸릴 때 | 요청 안 블록 순번 |
| 14 | count | 1 이상 정수 | 수 | anchor-ambiguous, line-mismatch | 앵커가 원본에 나온 횟수 |
| 15 | line | 1 이상 정수 | 수 | line-mismatch | 요청이 지정한 줄 |
| 16 | lines | 쉼표로 이은 정수 | 수 배열 | anchor-ambiguous, line-mismatch | 앵커가 원본에서 시작한 줄 |
| 17 | candidates | 최대 3개 후보 객체 | 객체 배열 | anchor-not-found 진단 후보가 있을 때 | 실제 일치가 아닌 참고 위치. line, anchor_line, reason, expected, actual |
| 18 | req_line | 1 이상 정수 | 수 | 요청 해석 실패가 줄을 짚을 때 | 요청 안의 줄 |
| 19 | arg | 인자 하나 | 문자열 | 인자 해석 절의 arg 표 | 문제가 된 인자 |
| 20 | root | 절대 경로 | 문자열 | root-invalid, path-outside-root에서 절대 경로를 얻었을 때 | 이번 호출이 고른 루트를 절대 경로로 푼 값 |
| 21 | root_from | `option`, `env`, `git`, `cwd` | 문자열 | root-invalid, path-outside-root에서 출처를 알 때 | 루트를 정한 출처 |
| 22 | cleanup | `failed` | 문자열 | 실패한 뒤 정리도 실패했을 때 | 정리 결과 |
| 23 | detail | 원인 문구 | 문자열 | OS 오류나 panic 문구가 있을 때. 코드 규칙이 정한 때 | 원인과 진단. 요청 문법은 expected/got, 잘림은 수신 진행, 해시 불일치는 두 해시, 입력 시간 초과는 수신 바이트 수. request-too-large는 걸린 상한, io-error는 04의 값 |
| 24 | counts | `upper-bound` | 문자열 | removed와 added가 상한값일 때 | 변경 줄 수가 정확값이 아니다 |
| 25 | hint | 영문 한 줄 | 문자열 | status=fail | 다음 행동 |

- 키는 영문 소문자와 밑줄만 쓴다. JSON 키도 같은 이름이다.
- 오류 코드와 상태 값은 영문 소문자와 하이픈만 쓴다.
- 해당하지 않는 필드는 텍스트와 JSON 모두에서 뺀다.
- 필드는 표 순서로 낸다. 읽는 쪽은 키 순서에 기대지 않는다.
- 일반 결과의 새 필드는 hint 앞에 넣는다. --agent의 메타데이터는 그 일반 결과 뒤에 덧붙인다.
- candidates는 진단 순위로 최대 3개다. expected와 actual은 원문의 첫 차이 주변을 같은 시작 위치에서 자른 미리보기이며 각각 생략 표시를 포함해 최대 80 코드 포인트다. 두 값이 모두 80 코드 포인트 이하면 그대로 둔다. 탭·제어 문자·비ASCII는 기존 값 표기로 이스케이프한다. JSON 출력은 객체 배열이다. 텍스트 출력은 그 배열을 이스케이프한 큰따옴표 문자열로 감싸 기존 key=value 문법을 유지한다.
- lines는 오름차순으로 최대 5개다. 더 많으면 앞 5개만 내고 count에 전체 수를 둔다.
- check_msg와 detail은 최대 200자다. 넘으면 앞 197자 뒤에 `...`을 붙인다.
- 글자 수는 표기 전 유니코드 코드 포인트로 센다.
- 순서는 잘못된 UTF-8 바꾸기, 200자 자르기, 값 표기다.
- check_msg로 고를 진단 줄은 05_syntax_check_v1.md에서 정한다.
- check=pass에서도 bash 경고가 있으면 check_msg를 낸다. 그때 check_tool은 없다.
- 요청 해석 오류의 block은 02 블록 번호 절을 따른다.
- request-truncated, request-trailing-data, request-too-large에는 block이 없다.
- change-too-large의 block은 replace에서만 낸다.
- detail 문구는 OS와 언어 설정에 따라 다르다. 스크립트는 detail로 판단하지 않는다.
- root와 root_from은 따로 낸다. 상대 루트를 절대 경로로 풀지 못하면 root만 뺀다.

check 값은 00의 구문 검사 결과 다섯 가지와 하나씩 맞는다.

| 00의 검사 결과 | check 값 | status=ok일 때 종료 코드 |
|---|---|---|
| 통과 | `pass` | 0 |
| 구문 오류 | `syntax-error` | 10 |
| 도구 실행 실패 | `tool-error` | 11 |
| 시간 초과 | `timeout` | 11 |
| 건너뜀 | `skipped` | 0 |

- 각 결과의 판정 기준은 05에서 정한다.
- 도구가 설치되지 않아 건너뛰면 check_tool에 그 도구 이름을 낸다.
- 검사할 도구가 없는 확장자면 check_tool을 내지 않는다.
- 내용을 되살린 undo도 교체다. 00 구문 검사 규칙대로 되살린 내용을 검사한다.
- 파일을 지운 undo는 검사할 내용이 없다. check=skipped다.
- undo 검사에 쓸 도구와 판정 기준도 05에서 정한다.
- status=fail이면 종료 코드는 code를 따른다. 12에서도 check는 검사 결과를 담는다.
- 검사 전에 끝난 실패는 check=skipped다.

### 변경 줄 수

- removed와 added는 앞 내용과 뒤 내용을 줄 단위로 비교한 값이다.
- 앞 내용은 이 호출이 잠금 아래 읽은 원본이다.
- 뒤 내용은 이 호출이 교체 연산으로 올린 결과다.
- 대상 파일이 없었으면 앞 내용은 빈 내용이다. 파일을 지웠으면 뒤 내용이 빈 내용이다.
- removed는 앞 내용에만 있는 줄 수다. added는 뒤 내용에만 있는 줄 수다.
- 블록별 값을 더하지 않는다. 요청 전체를 적용한 최종 결과를 한 번 비교한다.
- 바뀌지 않은 앵커 줄은 세지 않는다.
- 빈 파일을 만들면 removed=0, added=0이다. 파일이 생긴 것은 change=created로 안다.
- 두 값은 교체 연산 전에 계산해 둔다. 그래서 종료 코드 12의 결과에도 나온다.
- 03의 계산 상한을 넘으면 앞뒤에서 같은 줄을 뗀 나머지의 줄 수를 낸다.
- removed는 남은 앞 내용 줄 수, added는 남은 뒤 내용 줄 수다. 산식은 03 변경 줄 수 절 참조.
- 그 값은 상한값이다. 그때 counts=upper-bound를 함께 낸다.
- 줄을 나누는 법과 비교 알고리즘은 03_edit_engine_v1.md에서 정한다.
- 끝 개행, 중복 줄, 줄바꿈 문자만 바뀐 줄을 세는 법도 03에서 정한다.
- 00의 E2, E3, E7이 그 사례다.

### 줄 위치

- 줄 번호는 1부터 센다.
- 근거가 있는 줄만 낸다. 필드마다 근거와 기준이 다르다.

| 필드 | 근거 | 기준 |
|---|---|---|
| line | 요청의 줄 번호 지정 | 요청에 적힌 값 |
| lines | 원본에서 앵커가 실제로 시작한 줄 | 이 호출이 잠금 아래 읽고 앵커를 찾은 원본 |
| check_line | 검사 도구의 보고 | 교체한 대상 파일의 줄. 도구가 알린 값 그대로 |
| req_line | 요청 해석기의 판정 | 요청 안의 줄 |

- 짐작한 위치는 내지 않는다. 00 검토에 나온 `near=L12` 같은 필드는 없다.
- 성공 출력에는 편집 위치를 내지 않는다. 구문 오류 위치인 check_line만 예외다.
- check_line은 도구가 대상 파일의 1 이상인 줄을 알릴 때만 낸다.
- 도구가 0이나 다른 파일의 줄을 알리면 check_line을 내지 않는다.
- 도구 보고가 대상 파일의 줄인지 가리는 법은 05에서 정한다.
- req_line의 줄 세는 법은 02_input_format_v1.md에서 정한다.

### JSON

- `--json`이 있으면 같은 필드를 JSON 객체 한 줄로 낸다.
- 공백 없이 쓰고 줄 끝은 LF 하나다.
- 키 순서는 필드 표 순서다.
- 문자열은 값 표기 절의 따옴표 값 규칙을 쓴다. 출력은 ASCII만이다.
- `<`, `>`, `&`는 이스케이프하지 않는다.
- 수 필드는 JSON 수로 낸다. lines는 수 배열이다.
- command와 path를 정하지 못했으면 null이다. 그 밖의 필드는 null을 쓰지 않는다.

Go의 `encoding/json`은 이 규칙과 두 곳이 다르다. 2026-12-01에 이 PC에서 확인했다.

| 입력 | `encoding/json` 출력 | 이 규칙의 출력 |
|---|---|---|
| `한` | `한` 그대로 | `\ud55c` |
| `<>&` | `\u003c\u003e\u0026` | `<>&` |

- 그래서 JSON 문자열은 직접 쓴 인코더로 낸다.
- `strconv.QuoteToASCII`도 쓰지 않는다. `\x01`, `\U0001f600` 같은 Go 표기를 낸다.

### stderr

- myedit는 stderr에 쓰지 않는다.
- 예외는 복구하지 못한 Go 런타임 오류다. 런타임이 stderr에 스택을 쓰고 2로 끝낸다.
- 복구한 panic은 스택 없이 결과 한 줄로 낸다. panic 문구는 detail에 담는다.
- 구문 검사 도구의 stdout과 stderr는 모두 받아 둔다. 그대로 흘려보내지 않는다.
- 그래서 에이전트가 `2>&1`로 합쳐 받아도 결과는 한 줄이다.
- stdout 쓰기가 실패해도 파일 결과와 종료 코드는 바뀌지 않는다.
- Unix에서는 SIGPIPE로 죽지 않게 한다. SIGPIPE는 닫힌 파이프에 쓸 때 오는 신호다.
- SIGPIPE를 막는 Go 구현은 07에서 정하고 테스트한다.

### 예시

아래 줄은 참고 구현이 2026-12-01에 실제로 낸 출력이다.
참고 구현은 이 절의 규칙대로 짠 Go 출력기다.
detail과 check_msg의 문구는 OS와 도구에 따라 다르다. 형식은 그대로다.

```text
ok replace src/calc.py written=yes change=modified removed=1 added=1 check=pass
ok write src/util/new.py written=yes change=created removed=0 added=12 check=pass
ok replace cmd/main.go written=yes change=modified removed=2 added=1 check=syntax-error check_tool=gofmt check_line=5 check_msg="input.go:5:3: expected ';', found 'EOF'"
ok write "docs/\ud55c\uae00 \uba54\ubaa8.md" written=yes change=created removed=0 added=3 check=skipped
ok undo src/util/new.py written=yes change=deleted removed=12 added=0 check=skipped
ok replace cmd/server.go written=yes change=modified removed=4 added=9 check=timeout check_tool=gofmt
fail replace src/calc.py written=no check=skipped code=anchor-not-found block=1 hint="re-read the file and copy the anchor text exactly"
fail replace src/calc.py written=no check=skipped code=anchor-ambiguous block=2 count=3 lines=12,40,77 hint="add context lines or a line number to pick one"
fail replace src/calc.py written=no check=skipped code=line-mismatch block=1 count=1 line=12 lines=14 hint="re-read the file and fix the line number"
fail write src/calc.py written=no check=skipped code=target-exists hint="use patch to edit, or add --overwrite to replace the whole file"
fail replace src/calc.py written=no check=skipped code=request-syntax req_line=4 hint="check the block markers against the request format and resend"
fail replace src/calc.py written=no check=skipped code=input-read-failed detail="GetFileAttributesEx req.txt: The system cannot find the file specified." hint="check the --input path or the stdin source, then retry"
fail - - written=no check=skipped code=bad-command arg=edit hint="use write, patch, or undo; run heredoc-replace --help for request examples"
fail undo - written=no check=skipped code=option-not-allowed arg=--input hint="remove the option; it does not apply to this command"
fail replace ../other/x.py written=no check=skipped code=path-outside-root root=C:\example\app root_from=git hint="use a path inside the project root; to change the root, pass --root or set MYEDIT_ROOT"
fail replace src/calc.py written=no check=skipped code=conflict hint="the file changed during this call; re-read it and resend"
fail replace src/calc.py written=no check=skipped code=apply-failed cleanup=failed detail="Access is denied." hint="this call left the file unchanged; read detail and retry"
fail replace src/calc.py written=unknown check=skipped code=apply-unknown detail="Access is denied." hint="re-read the file before anything else; do not assume its content"
fail undo src/util/new.py written=yes change=deleted removed=12 added=0 check=skipped code=post-write-failed detail="Access is denied." hint="the file was written but a later step failed; re-read it; do not resend this call or undo this file"
fail replace cmd/main.go written=yes change=modified removed=2 added=1 check=syntax-error check_tool=gofmt check_line=5 check_msg="input.go:5:3: expected ';', found 'EOF'" code=post-write-failed detail="Access is denied." hint="the file was written but a later step failed; re-read it; do not resend this call or undo this file"
```

| 줄 | 상황 | 종료 코드 |
|---|---|---|
| 1 | replace 성공, 검사 통과 | 0 |
| 2 | write로 새 파일 생성, 검사 통과 | 0 |
| 3 | replace 성공, gofmt가 구문 오류 보고 | 10 |
| 4 | 한글과 공백이 든 경로에 write, 검사 건너뜀 | 0 |
| 5 | 새 파일을 만든 쓰기의 undo | 0 |
| 6 | replace 성공, gofmt가 시간 안에 끝나지 않음 | 11 |
| 7 | 1번 블록의 앵커가 원본에 없음 | 21 |
| 8 | 2번 블록의 앵커가 세 곳에 있음 | 21 |
| 9 | 지정한 줄 12와 실제 시작 줄 14가 다름 | 21 |
| 10 | `--overwrite` 없이 기존 파일에 write | 21 |
| 11 | 요청 4번째 줄의 표지 오류 | 21 |
| 12 | `--input` 파일이 없음 | 21 |
| 13 | 모르는 명령 `edit` | 20 |
| 14 | undo에 `--input` | 20 |
| 15 | 루트 밖 경로 | 21 |
| 16 | 읽은 뒤 교체 전에 원본이 바뀜 | 21 |
| 17 | 교체 연산이 실패했고 대상이 원본임. 임시 파일 정리도 실패함 | 23 |
| 18 | 교체 연산을 시도한 뒤 대상 상태를 확인하지 못함 | 30 |
| 19 | 파일을 지운 undo 뒤 빈 디렉터리 정리가 실패함 | 12 |
| 20 | replace 성공 뒤 undo 기록 갱신이 실패함. 구문 검사는 오류를 보고함 | 12 |

- 3번 줄의 진단은 이 PC의 gofmt에 stdin으로 깨진 Go 코드를 넣어 받은 첫 줄이다.
- 받은 접두어는 `<standard input>:`이었다. 05의 파일 방식에 맞춰 `input.go:`로 바꿨다.
- 도구 선택과 진단 줄 선택은 05에서 정한다.
- 12번 줄의 detail은 이 PC의 Go `os.Stat`이 낸 OS 오류 문구다.
- 한국어 Windows에서도 영문으로 나왔다.

같은 결과의 JSON 출력은 아래와 같다. 위 표의 1, 3, 4, 6, 8, 13, 18, 20번 줄이다.

```json
{"status":"ok","command":"replace","path":"src/calc.py","written":"yes","change":"modified","removed":1,"added":1,"check":"pass"}
{"status":"ok","command":"replace","path":"cmd/main.go","written":"yes","change":"modified","removed":2,"added":1,"check":"syntax-error","check_tool":"gofmt","check_line":5,"check_msg":"input.go:5:3: expected ';', found 'EOF'"}
{"status":"ok","command":"write","path":"docs/\ud55c\uae00 \uba54\ubaa8.md","written":"yes","change":"created","removed":0,"added":3,"check":"skipped"}
{"status":"ok","command":"replace","path":"cmd/server.go","written":"yes","change":"modified","removed":4,"added":9,"check":"timeout","check_tool":"gofmt"}
{"status":"fail","command":"replace","path":"src/calc.py","written":"no","check":"skipped","code":"anchor-ambiguous","block":2,"count":3,"lines":[12,40,77],"hint":"add context lines or a line number to pick one"}
{"status":"fail","command":null,"path":null,"written":"no","check":"skipped","code":"bad-command","arg":"edit","hint":"use write, patch, or undo; run heredoc-replace --help for request examples"}
{"status":"fail","command":"replace","path":"src/calc.py","written":"unknown","check":"skipped","code":"apply-unknown","detail":"Access is denied.","hint":"re-read the file before anything else; do not assume its content"}
{"status":"fail","command":"replace","path":"cmd/main.go","written":"yes","change":"modified","removed":2,"added":1,"check":"syntax-error","check_tool":"gofmt","check_line":5,"check_msg":"input.go:5:3: expected ';', found 'EOF'","code":"post-write-failed","detail":"Access is denied.","hint":"the file was written but a later step failed; re-read it; do not resend this call or undo this file"}
```

## 오류 코드 목록

표의 코드, 종료 코드, written, 명령, 뜻, hint는 이 문서가 정한다.
조건 열은 정확한 발생 조건을 정하는 문서를 가리킨다.

| 코드 | 종료 코드 | written | 명령 | 뜻 | 조건 | hint |
|---|---|---|---|---|---|---|
| bad-command | 20 | no | 모두 | 명령이 없거나 모르는 명령이다 | 이 문서 | use write, patch, or undo; run heredoc-replace --help for request examples |
| unknown-option | 20 | no | 모두 | 모르는 옵션이거나 하이픈 하나로 시작한다 | 이 문서 | valid options are --input, --overwrite, --root, --json, --agent, --expect-sha256, --input-timeout; run heredoc-replace --help for examples |
| option-not-allowed | 20 | no | 모두 | 그 명령이 받지 않는 옵션이다 | 이 문서 | remove the option; it does not apply to this command |
| option-repeated | 20 | no | 모두 | 같은 옵션이 두 번 왔다 | 이 문서 | give each option only once |
| missing-value | 20 | no | 모두 | 값을 받는 옵션에 값이 없다 | 이 문서 | put a value after the option, as --name value or --name=value |
| unexpected-value | 20 | no | 모두 | 값을 받지 않는 옵션에 `=`가 붙었다 | 이 문서 | this option takes no value; remove the =value part |
| invalid-value | 20 | no | write, replace | 해시 또는 입력 제한 값의 형식이 잘못됐다 | 이 문서 | fix the option value shown in detail; see heredoc-replace --help |
| bad-arguments | 20 | no | 모두 | 대상 경로가 없거나 비었거나 위치 인자가 남는다 | 이 문서 | give exactly one target path after the command |
| request-missing | 21 | no | write, replace | 요청이 없다 | 이 문서, 02 | send the request on stdin or with --input <file> |
| input-read-failed | 21 | no | write, replace | 요청 파일이나 stdin을 읽지 못했다. 요청 파일이 일반 파일이 아니다 | 이 문서 | check the --input path or the stdin source, then retry |
| input-is-target | 21 | no | write, replace | 요청 파일이나 일반 파일 stdin이 대상 파일과 같은 파일이다 | 이 문서, 04 | write the request to a separate file and pass that with --input |
| input-timeout | 21 | no | write, replace | 지정한 stdin 수신 시간이 EOF 전에 지났다 | 이 문서, 04 | close stdin after the complete request, increase --input-timeout, or use --input <file> |
| request-too-large | 21 | no | write, replace | 요청이 크기, 줄 수, 블록 수 상한 가운데 하나를 넘는다 | 이 문서, 02 | the request is too large; split the edit into several smaller calls |
| request-truncated | 21 | no | write, replace | 앞 줄에 인코딩이나 문법 오류 없이 끝 표지 전에 요청이 끝났거나 확인 문자 앞이나 중간에서 끊겼다 | 02에서 정한다 | the request was cut off; resend all of it with the end marker |
| request-encoding | 21 | no | write, replace | 확인 문자가 깨졌거나 요청이 UTF-8이 아니다 | 02에서 정한다 | use UTF-8 and the exact U+2713 confirmation; see detail or heredoc-replace --help |
| request-trailing-data | 21 | no | write, replace | 확인 문자 뒤에 LF, CRLF 말고 다른 바이트가 있다. 홀로 있는 CR도 든다 | 02에서 정한다 | remove everything after the end marker |
| request-syntax | 21 | no | write, replace | 표지나 블록 문법이 틀렸다 | 02에서 정한다 | check the block markers against the request format and resend |
| root-invalid | 21 | no | 모두 | 고른 루트가 없거나 디렉터리가 아니거나 열 수 없다. `C:foo`, `\foo`, `\\?\`, `\\.\`, `\??\` 형태도 든다 | 이 문서, 04 | the project root must be an existing directory; fix --root or MYEDIT_ROOT, or run from another directory |
| path-outside-root | 21 | no | 모두 | 대상이 루트 밖이거나 루트 밖을 가리키는 링크를 지난다 | 04에서 정한다 | use a path inside the project root; to change the root, pass --root or set MYEDIT_ROOT |
| path-not-allowed | 21 | no | 모두 | 장치 경로, 대체 데이터 스트림, 이름 뒤 `..`처럼 허용하지 않는 경로나 링크 대상이다 | 04에서 정한다 | use a plain file path inside root without .. after a name |
| target-not-file | 21 | no | 모두 | 대상이 일반 파일이 아니다. 끊긴 링크, 도는 링크, 파일인 상위, 따르지 않는 재분석 지점도 든다 | 04에서 정한다 | the target must be a regular file |
| target-hardlink | 21 | no | replace, `--overwrite` write, 대상이 있는 undo | 대상에 하드 링크가 걸려 있다 | 04에서 정한다 | hard-linked files are not supported; edit it with another tool |
| target-not-found | 21 | no | write, replace | replace나 `--overwrite` write의 대상이 없다 | 이 문서 | check the path; to create a file use write without --overwrite |
| target-exists | 21 | no | write | `--overwrite` 없는 write의 대상이 이미 있다. 교체 연산 때 그 이름에 생겨 다시 볼 때 남은 파일, 디렉터리, 링크도 같다 | 이 문서, 04 | use patch to edit, or add --overwrite to replace the whole file |
| target-encoding | 21 | no | write, replace | 기존 대상이 UTF-8이 아니거나 잘못된 UTF-8이거나 NUL 바이트가 있다 | 03에서 정한다 | only UTF-8 text without NUL bytes is supported; edit it with another tool |
| target-too-large | 21 | no | write, replace | 원본이나 결과가 크기나 줄 수 상한을 넘는다 | 03에서 정한다 | the file is too large for heredoc-replace; edit it with another tool |
| attr-unpreservable | 21 | no | 모두 | 필수 속성을 보존할 수 없다 | 04에서 정한다 | file attributes cannot be kept; edit it with another tool |
| anchor-empty | 21 | no | replace | 앵커가 0줄이다 | 03에서 정한다 | anchor on an existing neighboring line and repeat it in the replacement |
| anchor-not-found | 21 | no | replace | 앵커가 원본에 없다 | 03에서 정한다 | re-read the file and copy the anchor text exactly |
| anchor-ambiguous | 21 | no | replace | 앵커가 여러 번 나와 하나를 고르지 못했다 | 03에서 정한다 | add context lines or a line number to pick one |
| line-mismatch | 21 | no | replace | 앵커가 한 번 이상 나오지만 지정한 줄에서 시작하는 출현이 없다 | 03에서 정한다 | re-read the file and fix the line number |
| blocks-overlap | 21 | no | replace | 블록끼리 원본 범위가 겹친다 | 03에서 정한다 | merge the overlapping blocks into one block |
| change-too-large | 21 | no | write, replace | 줄바꿈이 섞인 파일에서 짝짓기 상한을 넘어 줄 끝을 지킬 수 없다 | 03에서 정한다 | send a separate patch block for each changed region |
| content-unrepresentable | 21 | no | write, replace | 결과를 다시 읽으면 같은 내용이 나오지 않는다 | 03에서 정한다 | check for U+FEFF at the start and CR at line ends |
| conflict | 21 | no | 모두 | 경로 검사나 원본 읽기 뒤 교체 전에 대상이나 경로가 바뀌거나 사라졌다 | 04에서 정한다 | the file changed during this call; re-read it and resend |
| undo-no-record | 21 | no | undo | 이 루트와 대상 경로로 찾은 기록이 없다 | 04에서 정한다 | no recorded write for this file; if it was written with --root, pass the same --root |
| undo-changed | 21 | no | undo | 현재 파일이 기록된 쓰기 직후 상태와 다르다 | 04에서 정한다 | the file changed after the last write; undo refused |
| io-error | 22 | no | 모두 | 교체 연산 전에 입출력이 실패했고 따로 정한 코드가 없다. 교체 준비, 상태 디렉터리 검사, 지원 파일시스템 검사, 남은 기록 검사의 실패도 든다. 덮지 않는 연산을 볼륨이 지원하지 않아 대상이 없고 임시 파일이 남은 채 끝난 경우도 든다. 04 결과 판정 표 첫 행이다 | 이 문서, 04 | read detail, fix the cause, and retry |
| snapshot-failed | 22 | no | write, replace | 8단계에서 스냅샷이나 첫 대기 기록을 저장하지 못했다. 9단계의 대기 기록 갱신 실패와 undo의 기록 실패는 io-error다 | 04에서 정한다 | the snapshot could not be saved; read detail and retry |
| locked | 22 | no | 모두 | 기다린 뒤에도 그 파일의 잠금을 얻지 못했다. 잠금을 나눠 쓰는 다른 파일 때문일 수 있다 | 04에서 정한다 | another heredoc-replace call holds the lock; retry shortly |
| internal-error | 22 | no | 모두 | 교체 연산 전에 myedit 내부 오류가 났다 | 이 문서 | this call left the file unchanged; report detail as a heredoc-replace bug |
| apply-failed | 23 | no | 모두 | 교체 연산이 실패했고 대상이 원본임을 확인했다 | 04에서 정한다 | this call left the file unchanged; read detail and retry |
| apply-unknown | 30 | unknown | 모두 | 교체 연산을 시도한 뒤 대상이 원본도 뜻한 결과도 아니거나 어느 쪽인지 확인하지 못했다 | 04에서 정한다 | re-read the file before anything else; do not assume its content |
| post-write-failed | 12 | yes | 모두 | 교체 연산의 성공을 확인한 뒤 기록 갱신이나 정리 같은 뒤 단계가 실패했다 | 04에서 정한다 | the file was written but a later step failed; re-read it; do not resend this call or undo this file |

- 앵커가 여러 번 나오고 지정한 줄에는 없으면 line-mismatch다. 03에서 정했다.
- 끝 표지는 있고 확인 문자만 없으면 request-truncated다. 02에서 정했다.
- 03에서 더한 네 코드는 anchor-empty, target-too-large, change-too-large, content-unrepresentable이다.

코드 목록은 아래 규칙으로 관리한다.

- 한 번 정한 코드는 이름, 뜻, 종료 코드를 바꾸지 않는다.
- 코드를 지우지 않는다. 더 쓰지 않는 코드도 표에 남긴다.
- 새 코드는 이 표에 행을 더해 만든다. 02부터 07까지 어느 문서든 더할 수 있다.
- 더하는 문서는 이 절의 형식 규칙과 종료 코드 표를 따른다.
- 새 코드는 기존 종료 코드 하나에 넣는다. 새 종료 코드가 필요하면 종료 코드 표에 행을 더한다.
- 코드는 ASCII 소문자와 하이픈만 쓴다.
- hint 문구는 바뀔 수 있다. 스크립트와 에이전트 지침은 code로 판단한다.
- hint는 ASCII만 쓰고 `"`를 넣지 않는다.

## 00 조항과 오류 코드

00이 정한 실패마다 오류 코드 하나가 있다.

| 00 조항 | 실패 | 오류 코드 |
|---|---|---|
| P2 요청 | 표지가 틀렸다 | request-syntax |
| P2 요청, P3 | 앞 줄에 인코딩이나 문법 오류 없이 끝 표지 전에 요청이 끝났다 | request-truncated |
| P2 요청, P3 | 확인 문자가 깨졌다 | request-encoding |
| P2 요청, P3 | 끝 표지는 있고 확인 문자가 없다 | request-truncated |
| P3 | 확인 문자 뒤에 LF, CRLF 말고 다른 바이트가 있다 | request-trailing-data |
| P4 | 요청이 UTF-8로 읽히지 않는다 | request-encoding |
| P4 | 요청이 없다 | request-missing |
| P4 | 요청 파일을 읽지 못했다 | input-read-failed |
| P2 경로, 프로젝트 루트 | 대상이 루트 밖이다 | path-outside-root |
| 프로젝트 루트 | 루트 밖을 가리키는 심볼릭 링크나 정션을 지난다 | path-outside-root |
| 프로젝트 루트 | Windows 장치 경로나 대체 데이터 스트림 경로다 | path-not-allowed |
| 프로젝트 루트 | 일반 파일이 아니다 | target-not-file |
| 프로젝트 루트 | 루트 옵션이나 환경 변수 값을 루트로 쓸 수 없다 | root-invalid |
| P2 대상 상태 | 덮어쓰기 옵션 없이 기존 파일에 write 했다 | target-exists |
| v1 범위 앵커 치환 행 | replace 대상이 없다 | target-not-found |
| v1 범위 되돌리기 행 | undo에 요청 파일 옵션이나 덮어쓰기 옵션을 주었다 | option-not-allowed |
| P2 대상 상태, P5 | 대상이 UTF-8이 아니거나 잘못된 UTF-8이거나 NUL이 있다 | target-encoding |
| P2 대상 상태 | 원본이 크기나 줄 수 상한을 넘는다 | target-too-large |
| P5 | 하드 링크가 걸린 파일이다 | target-hardlink |
| P5 | 필수 속성을 보존할 수 없다 | attr-unpreservable |
| P1, P2 앵커 | 앵커가 없다 | anchor-not-found |
| P1, P2 앵커 | 앵커가 여러 번 나와 하나를 고르지 못했다 | anchor-ambiguous |
| P1 | 앵커가 지정한 줄에서 시작하지 않는다 | line-mismatch |
| P1 | 앵커가 여러 번 나오고 지정한 줄에는 없다 | line-mismatch |
| P1 | 앵커가 0줄이라 위치가 하나로 정해지지 않는다 | anchor-empty |
| P2 앵커 | 블록끼리 겹친다 | blocks-overlap |
| P2 결과 | 결과가 크기나 줄 수 상한을 넘는다 | target-too-large |
| P2 결과 | 짝짓기 상한을 넘어 줄 끝을 지킬 수 없다 | change-too-large |
| P2 결과, P5 | 다시 읽으면 같은 내용이 나오지 않는다. BOM 없는 결과 맨 앞의 U+FEFF가 그 예다 | content-unrepresentable |
| P2 원본 변화, P8 | 읽은 뒤 교체 전에 원본이 바뀌었다 | conflict |
| P8 | 다른 myedit 호출이 같은 파일을 쓰고 있어 잠금을 얻지 못했다 | locked |
| undo 규칙 | 되돌릴 기록이 없다 | undo-no-record |
| undo 규칙 | 현재 파일이 기록된 쓰기 직후 상태와 다르다 | undo-changed |
| undo 규칙 | 스냅샷을 저장하지 못했다 | snapshot-failed |
| P7 | 교체에 실패했고 대상이 그대로다 | apply-failed |
| P7, 쓰기 보장 | 교체가 끝났는지 알 수 없거나 대상이 원본도 결과도 아니다 | apply-unknown |

아래 실패는 00 조항에 없다. 이 문서가 더했다.

| 실패 | 오류 코드 | 더한 까닭 |
|---|---|---|
| `--overwrite` write의 대상이 없다 | target-not-found | 덮어쓰기를 뜻한 호출이 새 파일을 만들지 않게 한다 |
| 요청 파일이나 일반 파일 stdin이 대상 파일과 같다 | input-is-target | 요청 파일을 고치지 않는다는 규칙을 지킨다 |
| 요청이 크기, 줄 수, 블록 수 상한을 넘는다 | request-too-large | 큰 입력에서 결과 없이 끝나지 않게 한다. 02 요청 크기 행 |
| 교체 연산 전 입출력 실패 | io-error | 대상을 건드리기 전 환경 문제를 알린다 |
| 교체 연산 전 panic | internal-error | myedit 결함을 알린다 |
| 교체 연산 뒤 단계 실패 | post-write-failed | 쓴 뒤의 실패를 쓰기 전 실패와 가른다 |
| 명령줄 인자 오류 | 종료 코드 20의 여덟 코드 | 인자 해석 절의 규칙에서 나온다 |

## 00 사용 모습과 맞출 곳

00은 이 문서가 고치지 않는다. 아래 표는 00에 보낸 수정 요청과 그 상태다.

| 00 위치 | 요청 | 상태 |
|---|---|---|
| 사용 모습 `--input` 줄 | 그대로 둔다 | 이 문서의 명령과 옵션 이름과 같다 |
| 사용 모습 출력 예 | 이 문서 형식의 두 줄로 바꾼다 | 반영됐다 |
| 프로젝트 루트 표 2행 | 환경 변수 이름을 `MYEDIT_ROOT`로 확정한다 | 반영됐다 |
| v1 범위 첫 문장 | 명령 이름을 이 문서에서 확정했다고 적는다 | 반영됐다 |
| v1 범위 되돌리기 행 | undo가 루트와 JSON 옵션도 받게 한다 | 반영됐다. 2026-12-02 위임 결정 |
| P6 | 사용법과 버전을 내는 호출을 예외로 둘지 정한다 | 반영됐다. `--version` 단독 호출과 도움말 전용 호출이 예외다 |
| undo 규칙 | 같은 내용 쓰기의 동작을 정한다 | 반영됐다. 쓰지 않고 그 전 기록을 둔다 |
| P7 | 결과를 모르는 30에서 지울 디렉터리를 정한다 | 반영됐다. 비어 있고 ID가 같은 디렉터리만 지운다 |
| 알려진 한계 cmd 문단 | cmd에서도 `< 파일`로 넘길 수 있다고 적는다 | 반영됐다 |

## 결정 목록

| 항목 | 결정 | 출처 | 근거 |
|---|---|---|---|
| 명령 이름 | `write`, `patch`, `undo` | 00 v1 범위 | `replace`는 `patch`의 호환 별칭입니다 |
| 요청 파일 옵션 | `--input <파일>` | 00 전달 경로 | 00 예시와 같다. 네 셸에서 그대로 넘어갔다 |
| 덮어쓰기 옵션 | `--overwrite` | 제안 | 값 없는 플래그다. 네 셸에서 그대로 넘어갔다 |
| 루트 옵션 | `--root <디렉터리>` | 제안 | 00 루트 결정 순서 1번이다 |
| JSON 옵션 | `--json` | 제안 | 00 결정 목록의 JSON 옵션이다 |
| 사용법과 버전 옵션 | `--help`, `<명령> --help`는 도움말을, `--version` 단독 호출은 버전 한 줄을 낸다 | 00 P6, 사용자 사용성 개선 요청 | 설치 확인과 요청 예제 조회. stdin을 읽지 않는다 |
| 에이전트 옵션 | `--agent`가 기존 JSON에 `exit_code`, `next_action`을 더한다 | 00 P6, 사용자 사용성 개선 요청 | 쓰기 여부와 검사 결과를 함께 해석하고 다음 행동을 알린다 |
| 짧은 옵션 | 두지 않는다 | 제안 | PowerShell이 점이 든 단일 하이픈 인자를 가른다 |
| 옵션 값 형태 | `--name 값`과 `--name=값` | 제안 | 셸과 사용자마다 익숙한 형태가 다르다 |
| 빈 옵션 값 | 받은 인자의 값이 비면 missing-value | 제안 | 값 없는 호출을 거부한다. PowerShell 5.1의 빈 인자 삭제는 06이 다룬다 |
| 환경 변수 | `MYEDIT_ROOT` | 00 프로젝트 루트 | 00의 가칭을 그대로 확정했다 |
| 틀린 루트 설정 | root-invalid. 다음 순서로 넘어가지 않는다 | 제안 | 틀린 설정이 조용히 다른 루트를 쓰게 두지 않는다 |
| `--input`과 stdin | `--input`이 있으면 stdin을 읽지 않는다 | 제안 | stdin을 확인하려면 읽어야 하고 열린 파이프에서 멈춘다 |
| 요청 없음 | 핸들 없는 stdin, 문자 장치 stdin, 0바이트 요청은 request-missing이다. 핸들 없음은 nil, Windows 핸들 0, Unix EBADF다 | 제안 | 터미널에서 입력을 기다리며 멈추지 않는다 |
| stdin 종류 | 일반 파일, 파이프, 스트림 소켓만 읽는다. 그 밖의 종류와 종류 확인 실패는 input-read-failed | 제안 | 요청을 받을 곳만 읽고 연결 문제는 따로 알린다. 끝이 오지 않을 수 있는 소켓은 읽지 않는다 |
| 요청 파일 종류 | 일반 파일만 받는다 | 제안 | FIFO에서 기다리지 않는다. 기다리지 않고 확인하는 법은 04 요청 파일 절 |
| 요청 파일 위치 | 루트 안과 밖 어디든 된다 | 제안 | 루트 밖 임시 파일을 쓸 수 있다. 둘 곳의 지침은 06이 정한다 |
| 요청 파일과 대상 | 요청 파일이나 일반 파일 stdin이 대상과 같으면 input-is-target. 요청을 읽기 전에 판정한다 | 제안 | 요청 파일을 고치지 않는다. 요청 해석 오류와 순서가 늘 같다 |
| undo 입력 | 대상 경로, `--root`, `--json`만 받고 stdin을 읽지 않는다 | 00 v1 범위, 위임 결정 | 쓸 때와 같은 루트 옵션으로 되돌린다 |
| `--overwrite` 대상 | 기존 파일이 있을 때만 쓴다 | 제안 | 경로 오타로 새 파일이 생기는 일을 막는다 |
| 새 파일 쓰기 | 교체 연산 때 생긴 파일도 덮어쓰지 않는다 | 00 결정 목록 덮어쓰기 행 | 덮어쓰기는 옵션이 있어야 한다 |
| 종료 코드 체계 | 0, 10, 11, 12, 20, 21, 22, 23, 30 | 제안 | 쓰기 여부와 검사 결과의 범주를 가른다. 세부 결과는 check로 읽는다 |
| written 값 | 이번 호출이 대상을 바꿨는지. yes, no, unknown | 제안 | 다른 프로세스의 쓰기와 섞지 않는다. 원본도 결과도 아닌 상태는 unknown이다 |
| 교체 구간 | 교체 준비와 교체 연산. 00의 교체는 교체 연산이다 | 제안 | 00 용어를 따른다. 연산 전 실패는 따로 정한 코드가 없으면 22다. 연산 뒤 코드는 04 결과 판정 표가 정한다 |
| 연산 오류 뒤 반영 확인 | 뜻한 결과를 확인하면 연산 성공으로 본다 | 제안 | 파일은 이미 바뀌었다. 같은 쓰기를 다시 보내지 않게 한다 |
| check 필드 | 늘 낸다. 검사를 돌리지 않았으면 skipped | 00 P6 | 결과에 쓰기 여부와 구문 검사 결과를 따로 담는다 |
| undo 뒤 검사 | 되살린 내용은 검사한다. 파일을 지우면 skipped | 00 구문 검사 규칙 | 되살리는 undo도 교체다 |
| 뒤 단계 실패와 검사 | 교체 연산이 성공하면 뒤 단계가 실패해도 검사한다 | 00 구문 검사 규칙 | 검사는 교체 뒤에 한다. 순서는 04 단계 순서 절 |
| 쓰기 성공과 구문 오류 | 종료 코드 10 | 제안 | 쓰기 성공과 구문 오류를 함께 알린다 |
| 종료 코드 1, 2 | 쓰지 않는다 | 제안 | 2는 Go 런타임 오류 종료와 겹친다 |
| P2 실패의 종료 코드 | 감지 시점과 상관없이 21 | 제안 | 같은 원인이 시점에 따라 다른 코드가 되지 않는다 |
| 실패 보고 수 | 첫 실패 하나만 낸다 | 제안 | 결과 한 줄을 지킨다 |
| 정리 실패 | 원래 코드를 두고 `cleanup=failed`를 더한다 | 위임 결정 | 정리 실패가 원래 실패를 가리지 않는다 |
| 정해진 뒤의 panic | 원래 실패의 코드와 종료 코드를 둔다 | 제안 | panic이 원래 실패를 가리지 않는다 |
| 같은 내용 쓰기 | 쓰지 않고 written=no로 0을 낸다. 그 전 기록을 둔다 | 00 undo 규칙, 위임 결정 | 쓰기와 스냅샷을 건너뛴다. 되돌릴 원본을 잃지 않는다 |
| 출력 문자 | ASCII만 | 제안 | CP949 콘솔에서 비ASCII 뒤 따옴표와 LF가 사라졌다 |
| 값 표기 | 맨 값 또는 ASCII JSON 문자열 | 00 P6 | 경로와 진단이 줄 경계를 깨지 않는다. codex 1차 검토 Medium |
| 긴 문구 순서 | 잘못된 UTF-8 바꾸기, 200자 자르기, 값 표기 | 위임 결정 | 구현마다 자르는 위치가 같다 |
| 필드 키 | 영문 소문자와 밑줄 | 제안 | JSON 도구에서 하이픈 키는 따옴표가 필요하다 |
| 오류 코드 형식 | ASCII 소문자와 하이픈. 한 번 정하면 바꾸지 않는다 | 00 P6 | 안정된 오류 코드 |
| 검사 결과 값 | `pass`, `syntax-error`, `tool-error`, `timeout`, `skipped` | 제안 | 00의 다섯 결과와 하나씩 맞는다. status의 ok와 겹치지 않는다 |
| 변경 줄 수 | 이 호출이 읽은 원본과 올린 결과의 줄 비교 | 00 G5 | 블록별 합계와 헷갈리지 않는다. codex 1차 검토 Medium |
| 줄 위치 | 근거가 있는 네 필드만 | 00 G5 | 짐작한 위치는 에이전트를 틀린 곳으로 보낸다. codex 1차 검토 Medium |
| hint | 코드마다 고정 영문 한 줄 | 00 P6 | 다음에 할 일을 알린다 |
| stderr | 쓰지 않는다 | 제안 | `2>&1`로 합쳐도 결과가 한 줄이다 |
| Diff 요약 | 내지 않는다 | 제안 | 원래 제안의 Diff 요약 대신 변경 줄 수만 낸다. 토큰을 아낀다 |
| 인자 오류의 path | 늘 `-` | 제안 | 해석이 끝나지 않은 인자에서 경로를 짐작하지 않는다 |
| 인자 오류 순서 | 왼쪽 인자부터, 한 인자 안에서는 2단계 표 순서. 4단계도 가장 왼쪽 옵션 | 제안 | 같은 인자줄이 늘 같은 code와 arg를 낸다 |
| root와 root_from | 따로 낸다. 절대 경로를 얻지 못하면 root만 뺀다 | 제안 | 출처만 알아도 고칠 설정을 알린다 |
| 요청 크기 상한 | 64 MiB, 2,100,000줄, 블록 1000개. 넘으면 request-too-large | 02 요청 크기 행, 위임 결정 | 큰 입력에서 결과 없이 끝나지 않는다. 03 대상 상한의 두 배다 |
| 03의 새 코드 | anchor-empty, target-too-large, change-too-large, content-unrepresentable. 모두 21 | 03 결정 목록, 제안 | 쓰기 전 검증의 거부라서 21이다 |
| 상한값 표시 | 변경 줄 수가 상한값이면 counts=upper-bound | 03 계산 상한, 제안 | 정확값과 상한값을 가른다. 새 필드라 hint 앞에 둔다 |
| 결과 전 panic의 check | skipped | 05 요청, 제안 | 정하지 못한 검사 결과를 짐작하지 않는다 |
| pass의 bash 경고 | check_msg로 낸다. check_tool은 없다 | 05 check_msg 절, 제안 | 진단이 있으면 낸다는 규칙을 따른다 |
| 격리 디렉터리 삭제 | 정리에 넣는다. cleanup=failed는 실패 결과에만 | 05, 위임 결정 | 성공한 쓰기를 실패로 보이게 하지 않는다 |

## 미확인

| 동작 | 이유 | 07 테스트 제안 |
|---|---|---|
| macOS, Linux의 stdin 종류 판정 | 이 PC는 Windows다 | 터미널, `/dev/null`, 파이프, 파일, 두 종류 소켓을 넣어 본다. 판정이 종류 표와 같은지 본다 |
| macOS, Linux에서 FIFO를 `--input`으로 줄 때 | 이 PC는 Windows다 | 기다리지 않고 내용을 읽지 않은 채 input-read-failed로 끝나는지 본다 |
| bash, zsh에서 두 하이픈 옵션과 `=` 값 전달 | 이 PC에서는 Git Bash만 쟀다 | 인자 출력기로 받은 바이트를 비교한다 |
| 실제 CP949 콘솔의 출력 | 이 PC 콘솔은 UTF-8이라 인코딩을 바꿔 흉내 냈다 | CP949 콘솔에서 ASCII 출력이 그대로 오는지 본다 |
| 대화형 콘솔의 stdin 종류 | 측정 세션의 stdin은 널 장치였다 | 콘솔에서 인자만 주고 띄워 request-missing으로 끝나는지 본다 |
| 파이프를 닫지 않는 실행기 | 실행기마다 다르다 | 열린 파이프에서 멈추는지 보고 06의 대응을 시험한다 |
| Unix에서 fd 0이 닫혔을 때 | 이 PC는 Windows다 | fd 0을 닫고 띄워 request-missing으로 끝나는지 본다 |
| Windows 이름 있는 파이프를 `--input`으로 줄 때 | 이 PC에서 재지 않았다 | 기다리지 않고 내용을 읽지 않은 채 input-read-failed로 끝나는지 본다 |
| Unix의 SIGPIPE | 이 PC는 Windows다 | 읽는 쪽을 닫은 파이프로 출력해 종료 코드가 유지되는지 본다 |
| 다른 언어 Windows의 Go OS 오류 문구 | 이 PC 한 대에서만 쟀다 | 다른 언어 Windows에서 detail이 ASCII 규칙을 지키는지 본다 |
