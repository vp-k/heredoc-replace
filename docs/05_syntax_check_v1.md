# myedit 구문 검사 v1

| 항목 | 값 |
|---|---|
| 상태 | 검토 중 |
| 작성일 | 2026-12-01 |
| 기준 문서 | 00_definition_v1.md, 01_cli_interface_v1.md |
| 검토 | codex 2차 검토 반영 |

## 한 문장 정의

myedit는 교체에 쓴 새 내용의 사본을 작업 트리 밖에서 외부 도구로 파싱해 check 값을 정한다.

## 00에서 맡은 항목

| 항목 | 출처 | 이 문서의 절 |
|---|---|---|
| 검사 도구와 명령 | 00 구문 검사 규칙, P9 | 도구 표 |
| 작업 트리에 파일을 남기지 않음 | 00 P7, 구문 검사 규칙 | 격리 디렉터리 |
| 코드를 실행하지 않음, `py_compile` 금지 | 00 구문 검사 규칙 | 도구 표 |
| 결과 다섯 가지의 판정 | 00 구문 검사 규칙, 01 필드 절 | 결과 판정 |
| 막 교체한 내용을 검사 | 00 구문 검사 규칙 | 흐름 |
| 도구가 없으면 건너뜀 | 00 P9 | 도구 찾기 |
| 검사할 내용을 얻는 법 | 01 검사 순서 절 | 흐름 |
| 검사와 undo 기록 갱신의 순서 | 01 종료 코드 절 | 흐름 |
| check_msg로 고를 진단 줄 | 01 필드 절 | 출력 필드 |
| undo 검사의 도구와 판정 | 01 필드 절 | undo 검사 |
| 도구 보고가 대상 파일 줄인지 가리기 | 01 줄 위치 절 | 출력 필드 |
| 도구 선택과 진단 줄 선택 | 01 예시 절 | 도구 표, 출력 필드 |

## 용어

| 용어 | 뜻 |
|---|---|
| 경계 | 프로젝트 루트와 그 루트를 담은 git 작업 트리. 검사가 파일을 두거나 실행 파일을 고르면 안 되는 범위다 |
| 격리 디렉터리 | 검사 한 번에 쓰는 임시 디렉터리. OS 임시 디렉터리 아래에 만들고 검사 뒤 지운다 |
| 입력 파일 | 격리 디렉터리에 쓰는 검사할 내용의 사본. 이름은 `input`에 접미사를 붙인다 |
| 보조 파일 | 입력 파일 옆에 두는 파일. `check.py`와 `package.json` 두 가지다 |
| 도구 항목 | 확장자 하나에 맞는 후보, 명령줄, 판정 규칙의 묶음 |
| 후보 | PATH에서 찾을 실행 파일 이름. 앞의 것부터 찾는다 |
| 표지 줄 | 도구 출력에서 구문 오류를 알리는 줄. 도구마다 정규식이 있다 |
| 실제 경로 | 링크를 모두 푼 경로. Go `filepath.EvalSymlinks`의 결과다 |

## 측정 환경

| 항목 | 값 |
|---|---|
| OS | Windows 11 Home 10.0.26200 |
| 측정일 | 2026-12-01. 2차 검토 반영 측정은 2026-12-02 |
| gofmt | go1.25.5 windows/amd64 |
| Python | 3.13.14. `python3`은 WindowsApps 앱 별칭이고 Store판 Python 3.13을 가리킨다 |
| node | v24.22.3 |
| tsc | 5.9.3과 7.0.2. PATH에 없어 다른 프로젝트의 설치본을 node로 띄웠다 |
| bash | GNU bash 5.2.37, Git for Windows |
| 실행 조건 | 우선순위 Idle, 0번 코어 제외, 한 번에 하나 |
| 측정 코드 | `tools/probe/05/` |

- 측정기는 Go로 짠 실행기다. 이 문서의 격리 디렉터리, 자식 환경, 종료 방식을 따른다.
- 측정기에 없는 규칙은 보호 DACL, 64 KiB 상한, 타이머 겹침 판정, 종료 뒤 2초 기다림이다.
- PATH 거르기도 측정기에 없다. 도구는 직접 경로로 띄웠다.
- 권한은 따로 쟀다. 측정기는 잡을 닫고 200 ms 뒤 격리 디렉터리를 지웠다.
- 실행마다 작업 트리 사본과 임시 루트를 앞뒤로 비교했다. 파일마다 크기와 수정 시각을 봤다.
- 이 비교는 생성, 삭제, 크기나 시각이 바뀐 변경을 잡는다.

| 도구 | 작업 트리 사본 | 격리 디렉터리 |
|---|---|---|
| gofmt, python3, node, bash, tsc 7.0.2 | 생성, 변경, 삭제 없음 | 입력 파일과 보조 파일만 |
| tsc 5.9.3 | 생성, 변경, 삭제 없음 | 아래 자식 환경에서 입력 파일만. 그 설정이 없으면 `node-compile-cache\` 캐시가 생겼다 |

- 마지막 측정 뒤 임시 루트와 작업 트리 사본은 비어 있었다.

## 흐름

### 시점과 순서

- 구문 검사는 01 검사 순서의 10단계에서 잠금을 푼 뒤 돈다.
- 검사 뒤에는 격리 디렉터리 삭제만 남는다. 이 삭제도 정리에 든다.
- 04가 undo 기록 갱신, 정리, 잠금 풀기를 먼저 시도한다. 04 단계 순서 절 참조.
- 그 시도가 실패해도 검사는 돈다. 01 규칙이다.
- 검사에는 교체 연산에 쓴 바이트를 넘긴다. 쓰기 결과는 교체 연산에서 이미 정해졌다.
- 검사 결과는 undo 기록에 쓰지 않는다. 검사 순서가 기록 내용을 바꾸지 않는다.
- 검사는 잠금 밖에서 돈다. 느린 도구가 다른 호출을 막지 않는다.

| 경우 | 결과 |
|---|---|
| 기록 갱신이나 정리가 실패했다 | 검사를 돌린다. code와 종료 코드는 01과 04가 정한다 |
| 내용을 되살린 undo | replace와 같은 검사를 돌린다 |
| 검사 전에 panic이 났다 | check=skipped. 01 규칙이다 |
| 검사 중 panic이 났다 | 01 panic 표를 따른다. 앞선 실패가 없으면 post-write-failed, 종료 코드 12 |
| 검사 결과를 정한 뒤 panic이 났다 | 위와 같다. check는 정한 값을 둔다 |

- 실패 코드가 먼저 정해졌으면 그 code와 종료 코드를 둔다. 01 panic 표의 마지막 행이다.
- detail이 이미 있으면 panic 문구로 덮지 않는다. 01 규칙이다.
- 결과를 정하기 전 panic의 check는 skipped다. 01 검사 순서 절에 반영됐다.
- 검사 중 panic에도 잡을 끝내고 격리 디렉터리를 지운다.

### 검사할 내용

- 검사할 내용은 교체 연산에 쓴 메모리의 새 내용 바이트다. 04 단계 순서 절과 같다.
- 디스크의 대상 파일을 다시 읽지 않는다. 잠금을 푼 뒤라 다른 프로세스의 내용일 수 있다.
- 바이트는 하나도 바꾸지 않는다. BOM과 줄바꿈 문자도 그대로다.
- BOM이 붙은 바른 파일은 다섯 도구 모두 pass였다. 측정 결과 표에 있다.
- bash는 BOM 뒤 첫 줄이 `if`면 syntax-error를 냈다. 실행해도 같은 오류라 거짓 오류가 아니다.

## 격리 디렉터리

### 위치와 내용

- 위치는 Go `os.TempDir()`이 돌려주는 OS 임시 디렉터리다.
- 그 실제 경로가 경계 안이면 만들지 않는다. 결과는 tool-error다.
- 그 밖이면 `myedit-check-` 접두어와 무작위 접미사로 디렉터리를 만든다.
- 이름이 이미 있으면 새 접미사로 다시 만든다. 그 밖의 실패는 tool-error다.

| OS | 만드는 법 |
|---|---|
| Windows | `CreateDirectoryW`에 보호 DACL을 준다. SDDL은 `D:P(A;OICI;FA;;;<현재 사용자 SID>)`다 |
| Unix | `os.MkdirTemp`. 권한은 0700이다 |

- 다른 사용자는 검사 사본을 읽지 못한다. 공유 임시 디렉터리에서도 같다. 제안.
- Users 읽기를 준 부모 아래에서 `os.Mkdir` 파일은 그 권한을 물려받았다. 측정.
- 같은 부모 아래 보호 DACL 파일은 현재 사용자 전체 권한 하나만 가졌다. 측정.
- git 작업 트리는 루트에서 위로 올라가며 `.git` 항목이 있는 모든 디렉터리다. 04 상태 디렉터리 절의 경계 판정이다.
- git을 실행하지 않는다. `.git`이 없으면 경계는 루트 하나다.
- 루트가 저장소를 담으면 루트가 그 저장소를 이미 덮는다. 루트 아래 중첩 저장소도 같다.
- 경계에 git 작업 트리를 넣는 것은 제안이다. 경계 정의는 00 P7에 반영됐다.
- 경로 비교는 04 경계 판정과 같은 함수를 쓴다.

| 파일 | 언제 쓰나 | 내용 |
|---|---|---|
| `input<접미사>` | 늘 | 검사할 내용 |
| `check.py` | `.py`, `.json` | 아래 Python 검사 스크립트. myedit 실행 파일에 넣어 둔다 |
| `package.json` | `.js`, `.mjs`, `.cjs` | `{}` 두 바이트 |

- 입력 파일 이름을 고정하면 대상 경로가 도구 출력에 섞이지 않는다. 표지 줄 정규식도 고정된다.
- stdin은 쓰지 않는다. 이유는 아래 표다.

| 도구 | stdin의 문제 | 측정 |
|---|---|---|
| gofmt | package 절 없는 조각도 통과시킨다 | `func f() {}` 한 줄이 stdin은 exit 0, 파일은 exit 2 |
| node | `--input-type`으로 CJS와 ESM 중 하나를 미리 골라야 한다 | import 문이 commonjs에서 exit 1 |
| tsc | stdin 입력이 없다 | 해당 없음 |

### 자식 환경

- 자식의 작업 디렉터리는 격리 디렉터리다.
- 환경 변수는 아래 허용 목록만 준다. 그 밖의 변수는 모두 뺀다. 제안.

| 변수 | 값 | 대상 |
|---|---|---|
| `PATH` | 도구 찾기 절의 규칙으로 거른 PATH | 모든 OS |
| `PATHEXT`, `SystemRoot`, `SystemDrive`, `windir`, `ComSpec` | 물려받은 값 | Windows |
| `TEMP`, `TMP`, `TMPDIR` | 격리 디렉터리 경로 | 모든 OS |
| `LC_ALL` | `C` | 모든 OS |
| `NODE_DISABLE_COMPILE_CACHE` | `1` | 모든 OS |

물려받은 변수가 결과를 바꾼 측정이다.

| 물려준 변수 | 영향 | 허용 목록 아래 |
|---|---|---|
| `NODE_COMPILE_CACHE=<작업 트리 사본>\ncc` | TS 5.9.3이 작업 트리 사본에 캐시 항목 4개를 만들었다 | 작업 트리 사본에 생성 없음 |
| `NODE_V8_COVERAGE=<작업 트리 사본>\cov` | node와 TS 5.9.3이 작업 트리 사본에 커버리지 JSON을 하나씩 만들었다 | 작업 트리 사본에 생성 없음 |
| `BASHOPTS=extglob` | `@(a|b)` 패턴 스크립트가 pass였다 | syntax-error |

- 허용 목록 아래에서 다섯 도구가 모두 돌았다. Store판 python3 별칭과 npm shim도 돌았다.
- 도구 동작을 바꾸는 변수도 빠진다. `NODE_OPTIONS`와 `BASH_ENV`가 그 예다.
- Unix에서 이 목록으로 도구가 모두 도는지는 미확인이다.
- 도구와 자손을 끝내고 종료 확인을 기다린 뒤 `os.RemoveAll`로 격리 디렉터리를 지운다.
- 종료 확인 시간이 지나도 지우기를 시도한다. 확인 방법과 시간은 시간 한도와 종료 절을 따른다.
- 이 삭제는 01의 정리에 든다. 자리는 04 단계 순서 표의 10단계 마지막이다. 구문 검사 뒤이고 잠금 밖이다.
- 호출이 실패로 끝나고 삭제도 실패하면 `cleanup=failed`를 더한다. 원래 code와 detail은 01 정리 규칙대로 둔다.
- 호출이 ok면 삭제가 실패해도 결과는 그대로다. 01의 cleanup은 실패 결과에만 있다.
- 남은 디렉터리는 경계 밖이다.

## 도구 찾기

### 순서

- 첫 후보로 PATH 전체를 본 뒤 다음 후보를 본다. PATH 항목은 앞에서부터 본다.
- 상대 경로 항목과 실제 경로가 경계 안인 항목은 건너뛴다.
- 자식에게 주는 PATH도 같은 규칙으로 거른다. shim이 PATH로 다시 찾는 `node`는 거른 PATH에서 나온다.
- 후속 실행은 거른 PATH로만 막는다. 실행 파일의 링크와 shim에 박힌 경로는 보지 않는다.
- npm shim은 자기 디렉터리의 `node.exe`를 먼저 본다. 그 디렉터리는 이미 거른 PATH 항목이다.
- 후속 실행의 두 빈틈은 v1의 한계다. 미확인 표에 있다.
- `npm run`은 `<루트>/node_modules/.bin`을 PATH 앞에 넣는다. 위 규칙이 이를 거른다.
- 프로젝트의 `node_modules/.bin`은 따로 찾지 않는다. 제안.
- 도구 버전은 묻지 않는다. 버전 차이는 판정 규칙이 받는다.

| 찾은 것 | 처리 |
|---|---|
| 없음, 디렉터리 | 다음 항목을 본다 |
| 실제 경로가 경계 안이거나 실제 경로를 얻지 못함 | 다음 항목을 본다 |
| Windows에서 지원하지 않는 확장자 | 다음 항목을 본다 |
| Unix에서 실행 권한이 없는 파일 | 다음 항목을 본다 |
| 빼는 후보 절의 파일, 재분석 데이터를 읽지 못한 앱 별칭 | 다음 항목을 본다 |
| 그 밖의 파일 | 이 후보를 쓴다. 더 찾지 않는다 |

- 모든 후보에서 쓸 파일이 없으면 skipped다. 00 P9.
- 쓰기로 한 파일이 시작에 실패하면 tool-error다. 다음 후보로 넘어가지 않는다.
- nvm의 `node.exe` 링크는 실제 경로가 nvm 설치 디렉터리로 풀렸다. 측정.
- Store판 `python3.exe` 별칭의 실제 경로는 오류 없이 자기 경로였다. 측정.

### Windows 실행 형식

- PATHEXT 확장자를 차례로 붙여 본다. PATHEXT가 비었으면 `.COM;.EXE;.BAT;.CMD`를 쓴다.
- `.com`, `.exe`, `.bat`, `.cmd`만 지원한다. `.com`과 `.exe`는 직접 띄운다.
- `.bat`과 `.cmd`는 아래 명령줄로 띄운다. 명령줄 문자열을 Go `SysProcAttr.CmdLine`에 그대로 넣는다.

```text
<시스템 디렉터리>\cmd.exe /d /e:on /v:off /s /c ""<shim 절대 경로>" <고정 인자>"
```

| 부분 | 이유 |
|---|---|
| `<시스템 디렉터리>` | `GetSystemDirectoryW`로 얻는다. 환경 변수 `SystemRoot`에 기대지 않는다 |
| `/d` | 레지스트리 AutoRun 명령을 돌리지 않는다 |
| `/e:on` | 명령 확장을 켠다. npm shim의 `%~dp0`가 확장을 쓴다. 레지스트리 설정에 기대지 않는다 |
| `/v:off` | `!` 지연 확장을 끈다 |
| `/s /c` | 바깥 따옴표 한 쌍만 벗기고 나머지를 그대로 실행한다 |

- shim 경로에 `%`가 있으면 띄우지 않고 tool-error로 정한다. cmd가 따옴표 안의 `%`도 펼친다.
- 격리 경로가 `X:\` 꼴 드라이브 경로가 아니면 배치를 띄우지 않는다. 결과는 tool-error다.
- cmd는 UNC 현재 디렉터리를 쓰지 못한다고 알려져 있다. 그러면 상대 인자 `input.ts`가 어긋난다. 미확인.
- cmd는 현재 디렉터리를 PATH보다 먼저 본다. 현재 디렉터리는 격리 디렉터리라 실행 파일이 없다.
- 명령줄 인자는 모두 고정 ASCII다. 대상 경로나 사용자 값을 인자에 넣지 않는다.

| shim 위치 | 결과 |
|---|---|
| 일반 경로의 npm `tsc.cmd` | 바른 파일 exit 0, 오류 파일 exit 2와 T 줄. 종료 코드가 그대로 왔다 |
| 공백, 한글, 괄호가 든 경로의 npm `tsc.cmd` | 위와 같다. `/e:on` 유무 모두 같았다 |
| `0xC0000005`로 끝나는 실행 파일을 부른 시험 `.cmd` | 직접 띄운 때와 같은 exit `0xC0000005`가 왔다 |
| `&`, `^`, `!`, 괄호가 든 경로의 시험 `.cmd` | 인자 `--noEmit`, `input.ts`가 그대로 왔다 |
| `&`가 든 경로의 npm `tsc.cmd` | exit 1과 `The system cannot find the path specified.`로 tool-error |

- 마지막 줄은 npm shim 안의 `SET dp0=%~dp0`이 `&`에서 끊긴 탓이다. shim 자체의 한계다.

### 빼는 후보

| 찾은 파일 | 처리 |
|---|---|
| `%SystemRoot%\System32\bash.exe` | WSL 실행기라 뺀다. 배포판이 없으면 exit 1을 냈다. 측정 |
| `%LOCALAPPDATA%\Microsoft\WindowsApps\bash.exe` | 같은 WSL 앱 별칭이라 뺀다 |
| 패키지 이름이 `Microsoft.DesktopAppInstaller_`로 시작하는 앱 별칭 | Store 설치 안내 stub으로 보고 뺀다. 제안 |
| 이 PC의 `python3.exe` 별칭 | 패키지 `PythonSoftwareFoundation.Python.3.13_qbz5n2kfra8p0`라 쓴다 |
| macOS의 `/usr/bin/python3` | `/usr/bin/xcode-select -p`가 한도 안에 exit 0으로 끝날 때만 쓴다. 제안 |

- 이 PC에서는 PowerShell에서 `bash`가 WSL 실행기로 풀렸다. 셸마다 PATH 순서가 달랐다.
- 앱 별칭의 재분석 태그 값은 `0x8000001B`다. 이름은 `IO_REPARSE_TAG_APPEXECLINK`다.
- 그 데이터는 버전 4바이트 뒤 NUL로 끝나는 UTF-16 문자열들이다. 첫 문자열이 패키지 이름이다.
- 개발 도구가 없는 Mac에서 `/usr/bin/python3`를 띄우면 설치 창이 뜬다. Python 문서의 설명이다.
- `xcode-select -p`는 활성 개발 도구 경로만 알린다. 설치 창을 띄우지 않는지는 미확인이다.

## 도구 표

| 확장자 | 후보 | 명령줄 | 보조 파일 |
|---|---|---|---|
| `.go` | `gofmt` | `gofmt -l input.go` | 없음 |
| `.py` | `python3`, `python` | `<후보> -I -S -B check.py py input.py` | `check.py` |
| `.json` | `python3`, `python` | `<후보> -I -S -B check.py json input.json` | `check.py` |
| `.js`, `.mjs`, `.cjs` | `node` | `node --check input.js` | `package.json` |
| `.ts`, `.mts`, `.cts`, `.tsx` | `tsc` | `tsc --noEmit --noCheck --pretty false --noResolve --skipLibCheck --typeRoots ./no-types input.ts` | 없음 |
| `.sh`, `.bash` | `bash` | `bash -n input.sh` | 없음 |

- 확장자는 마지막 `.` 뒤를 ASCII 소문자로 바꿔 비교한다.
- 접미사는 `.`과 소문자 확장자다. 명령줄의 `input.js`, `input.ts`, `input.sh`는 이 이름으로 바뀐다.
- 대상 이름이 `.d.ts`, `.d.mts`, `.d.cts`로 끝나면 그 복합 접미사를 소문자로 쓴다.
- 복합 접미사를 지키면 tsc가 선언 파일로 읽는다. 측정 결과 표의 `.d.mts`, `.d.cts` 행이다.

아래는 검사하지 않는다. 결과는 skipped이고 check_tool은 없다.

| 대상 | 이유 |
|---|---|
| `.jsx` | node는 JSX를 모른다. 측정에서 exit 1이 났다 |
| `tsconfig.json`, `jsconfig.json` | 주석과 끝 쉼표를 허용하는 JSONC다 |
| `tsconfig.*.json`, `jsconfig.*.json` | 같은 이유 |
| 경로 요소에 `.vscode`가 있는 `.json` | 같은 이유 |
| `devcontainer.json`, `.devcontainer.json` | 같은 이유 |
| 그 밖의 확장자, 확장자 없는 파일 | 도구 항목이 없다 |

- 이름은 대상 경로의 마지막 요소를 ASCII 대소문자 구분 없이 비교한다. `*`는 한 글자 이상이다.
- `.vscode`는 대상 경로의 어느 디렉터리 요소여도 맞는다.
- 확장자, 이름, `.vscode`는 04 대상 경로 절의 논리 경로로 본다. 링크의 실제 대상 이름은 보지 않는다.
- 논리 경로는 현재 디렉터리를 붙인 절대 경로다. 그래서 루트 위 디렉터리 이름이 `.vscode`여도 걸린다.

### gofmt

- `-l`은 형식이 다른 파일의 이름만 stdout에 낸다. 파일을 고치지 않는다.
- 형식 차이는 구문 오류가 아니다. 이름이 나와도 exit 0이면 통과다.
- `go vet`과 `go build`는 쓰지 않는다. go.mod와 패키지를 읽고 빌드 캐시에 쓴다.
- Go의 `//line`과 `/*line` 지시문은 진단의 파일 이름, 줄, 열을 바꾼다. 측정 결과 표 참조.
- 그래서 구문 오류는 파일 이름을 보지 않는 GA 줄로 가린다. check_line은 지시문이 없을 때만 낸다.

### Python과 JSON

- `py_compile`은 `.pyc`를 쓴다. 00이 금지했다.
- `check.py`는 내장 `compile()`로 파싱만 한다. 코드를 실행하지 않는다.
- `-I`는 사용자 site와 `PYTHON` 변수를 무시한다. 격리 디렉터리에는 import될 모듈 이름의 파일이 없다.
- `-S`는 site 모듈을 읽지 않는다. site-packages의 `.pth` 파일을 실행하지 않는다.
- `-B`는 `.pyc`를 쓰지 않는다.
- JSON은 같은 스크립트의 `json` 모드로 본다. jq와 node는 쓰지 않는다.
- 맨 앞 BOM 하나는 받는다. RFC 8259 8.1절은 파서가 BOM을 무시해도 된다고 한다.
- `NaN`, `Infinity`, `-Infinity`는 RFC 8259에 없는 값이라 오류로 바꾼다.
- 정수는 `parse_int=str`로 받는다. Python의 4300자리 정수 변환 한도에 걸리지 않는다.
- 겹친 키와 최상위 스칼라는 통과다.

```python
import sys
import warnings
def out(line):
    sys.stdout.buffer.write(line.encode("utf-8", "backslashreplace") + b"\n")
    sys.stdout.flush()
def report(name, lineno, col, msg):
    if isinstance(lineno, int) and lineno > 0:
        col = col if isinstance(col, int) and col > 0 else 0
        out("%s:%d:%d: %s" % (name, lineno, col, msg))
    else:
        out("%s: %s" % (name, msg))
    return 3
def check_py(name, src):
    warnings.simplefilter("ignore")
    try:
        compile(src, name, "exec", dont_inherit=True)
    except SyntaxError as e:
        return report(name, e.lineno, e.offset, e.msg)
    except ValueError as e:
        return report(name, 0, 0, str(e))
    return 0
class BadConstant(Exception):
    pass
def bad_constant(c):
    raise BadConstant("invalid constant " + c)
def check_json(name, src):
    import json
    try:
        text = src.decode("utf-8-sig")
    except UnicodeDecodeError as e:
        line = src.count(b"\n", 0, e.start) + 1
        return report(name, line, 0, "invalid UTF-8: " + e.reason)
    try:
        json.loads(text, parse_constant=bad_constant, parse_int=str)
    except json.JSONDecodeError as e:
        return report(name, e.lineno, e.colno, e.msg)
    except BadConstant as e:
        return report(name, 0, 0, str(e))
    return 0
def main():
    if len(sys.argv) != 3 or sys.argv[1] not in ("py", "json"):
        sys.stderr.write("usage: check.py py|json FILE\n")
        return 4
    with open(sys.argv[2], "rb") as f:
        src = f.read()
    check = check_py if sys.argv[1] == "py" else check_json
    return check(sys.argv[2], src)
try:
    sys.exit(main())
except SystemExit:
    raise
except BaseException as e:
    sys.stderr.write("internal: %s: %s\n" % (type(e).__name__, e))
    sys.exit(4)
```

- 종료 코드 3은 구문 오류, 4는 스크립트 자체의 실패다.
- 경고는 끈다. `"\d"` 같은 SyntaxWarning은 통과로 본다.
- UTF-8이 아닌 JSON은 그 바이트가 있는 줄 번호와 함께 구문 오류다.
- 파서의 자원 한계는 exit 4라 tool-error다. 문법상 맞는 입력도 한계에 걸릴 수 있다. 제안.

### node

- `--check`는 파싱만 하고 실행하지 않는다.
- 격리 디렉터리의 `{}` package.json이 바깥 package.json 탐색을 막는다.
- `.js`는 node가 문법을 보고 CJS와 ESM을 가린다. v24에서 둘 중 하나로 맞으면 통과였다.
- 자동 판정이 없는 Node v20.16.0은 `.js`를 CJS로 처리합니다. Windows에서 import 문에 `syntax-error`가 나오는 것을 확인했습니다.
- `.mjs`는 ESM으로, `.cjs`는 CJS로만 본다.

### tsc

| 옵션 | 이유 |
|---|---|
| `--noEmit` | 출력 파일을 쓰지 않는다 |
| `--noCheck` | 타입 검사를 끈다. 파서와 문법 진단이 남는다 |
| `--pretty false` | 색과 꾸밈 없이 진단 한 줄 형식으로 낸다 |
| `--noResolve` | import한 파일을 프로그램에 넣지 않는다 |
| `--skipLibCheck` | 기본 lib 파일을 검사하지 않는다 |
| `--typeRoots ./no-types` | 없는 디렉터리다. 상위 `node_modules/@types` 자동 포함을 막는다 |

- `--noResolve`가 있어도 모듈 해석은 한다. `--traceResolution`으로 조회한 경로를 봤다.
- 측정 표본의 조회 경로는 두 가지뿐이었다. 상위 `node_modules`들과 tsc 설치본이다.
- 상위 `node_modules`는 격리 디렉터리에서 드라이브 루트까지 올라가며 봤다.
- TS 5.9.3은 `@typescript/lib-*` 대체 lib도 같은 경로로 찾았다. 못 찾아 설치본 lib를 썼다.
- `--listFiles`로 본 프로그램 파일은 설치본 lib와 입력 파일뿐이었다. 두 버전 모두 같았다.
- myedit는 프로젝트 설정 파일을 tsc에 넘기지 않는다. tsc가 스스로 하는 경로 조회는 막지 못한다.
- 상위 `node_modules`가 링크로 프로젝트에 이어지면 조회가 닿을 수 있다. 재지 않아 미확인이다.
- 명령줄에 파일을 주면 tsc는 tsconfig.json을 읽지 않는다. 격리 디렉터리에는 tsconfig도 없다.
- `--noCheck`가 없으면 데코레이터와 최상위 await가 설정에 따라 오류가 된다.
- `--noCheck` 아래 진단 범위는 측정한 표본의 것이다. TS1xxx와 TS17xxx만 나왔다.
- `--jsx`는 주지 않는다. `.tsx`의 JSX 파싱과 JSX 구문 오류가 `--jsx` 없이도 같았다. 측정.
- `--noLib`는 쓰지 않는다. 좋은 파일에도 TS2318 전역 타입 오류가 8줄 넘게 나왔다.
- `--typeRoots .`는 쓰지 않는다. TS 5.9.3이 격리 디렉터리의 node 캐시를 타입 라이브러리로 읽었다.

### bash

- `-n`은 읽기만 하고 실행하지 않는다.
- `sh -n`은 쓰지 않는다. dash가 sh인 시스템은 bash 문법을 오류로 본다.
- POSIX sh 스크립트도 bash로 본다. bash 전용 문법이 섞여도 통과다.

## 결과 판정

### 공통 규칙

위에서부터 처음 맞는 규칙을 쓴다.

| 순서 | 조건 | check |
|---|---|---|
| 1 | 확장자에 도구 항목이 없다 | `skipped` |
| 2 | 후보를 하나도 찾지 못했다 | `skipped` |
| 3 | 격리 디렉터리, 입력 파일, 잡 객체, 배치 실행 조건, 프로세스 시작이나 재개 중 하나가 실패했다 | `tool-error` |
| 4 | 한도가 지났을 때 도구 프로세스의 종료가 보이지 않았다 | `timeout` |
| 5 | 비정상 종료나 출력 수집 실패다 | `tool-error` |
| 6 | 도구별 표의 구문 오류 조건이 맞는다 | `syntax-error` |
| 7 | 도구별 표의 통과 조건이 맞는다 | `pass` |
| 8 | 그 밖 | `tool-error` |

| 5번 조건 | 뜻 |
|---|---|
| Windows 비정상 종료 | 종료 코드가 `0xC0000000` 이상이다. 접근 위반 같은 NTSTATUS 오류다. cmd를 거친 배치도 같았다 |
| Unix 비정상 종료 | 신호로 끝났다 |
| 출력 수집 실패 | 파이프 읽기 오류. 도구가 끝난 뒤 2초 안에 EOF가 오지 않은 경우 |

### 출력 읽기

- stdout과 stderr를 따로 받는다. 스트림마다 64 KiB까지 모은다.
- 모으면 64 KiB를 넘기는 줄부터 넘친 줄이다. 넘친 줄은 모으지 않고 읽어서 버린다.
- tsc는 넘친 줄도 하나씩 분류한다. 64 KiB 경계에 걸친 줄도 여기에 든다.
- 줄은 LF로 나눈다. 줄 끝 CR 하나는 뗀다.
- LF 없이 끝난 마지막 조각은 정상 EOF일 때만 줄로 친다. 강제로 끝낸 스트림의 조각은 버린다.
- TS 5.9.3과 node는 CRLF로, TS 7.0.2와 bash는 LF로 냈다. 측정.
- 아래 두 줄은 무시 줄이다. node 경고다.

```text
^\(node:[0-9]+\) 
^\(Use `node(?:\.(?i:exe))? --trace-warnings
```

- Windows의 Node v20.16.0은 경고 안내에 `node.EXE`를 사용합니다.

### 표지 줄 정규식

```text
G   ^input\.go:([0-9]+):([0-9]+): .+$
GA  ^.+:[0-9]+(:[0-9]+)?: .+$
P1  ^input\.(py|json):([0-9]+):([0-9]+): .+$
P2  ^input\.(py|json): .+$
NL  ^(.+)[\\/]input\.(js|mjs|cjs):([0-9]+)$
NS  ^SyntaxError: .+$
T   ^input\.(ts|mts|cts|tsx|d\.ts|d\.mts|d\.cts)\(([0-9]+),([0-9]+)\): error TS[0-9]+: .+$
TG  ^error TS[0-9]+: .+$
B   ^input\.(sh|bash): line ([0-9]+): .+$
```

- NL의 첫 묶음은 격리 디렉터리 경로와 같아야 한다. Windows에서는 대소문자를 가리지 않는다.
- node는 이 경로를 작업 디렉터리 경로 그대로 냈다. 측정.
- B 줄 중 `line N: ` 뒤가 `warning:`으로 시작하면 경고 줄이다. 판정에 쓰지 않는다.
- 구문 B 줄은 `line N: ` 뒤가 아래 두 문구 중 하나로 시작하는 B 줄이다.
- 두 문구는 `syntax error`와 `unexpected EOF`다.

### 도구별 판정

| 도구 | 통과 | 구문 오류 |
|---|---|---|
| gofmt | exit 0 | exit 2이고 stderr에 GA 줄이 있다 |
| python | exit 0 | exit 3이고 stdout 첫 줄이 P1이나 P2다 |
| node | exit 0 | exit 1, stderr 첫 줄이 NL, stderr에 NS 줄이 있다 |
| tsc | exit 0이고 진단 줄이 없다 | exit 1이나 2이고 진단 줄이 T 줄뿐이며 하나 이상이다 |
| bash | exit 0 | exit 2이고 stderr에 구문 B 줄이 있다 |

- node의 stderr 첫 줄은 무시 줄과 빈 줄을 뺀 첫 줄이다.
- 측정한 bash 구문 오류는 모두 구문 B 줄을 냈다. `LC_ALL=C`라 문구가 영어로 고정된다.
- `[[ a b ]]`의 첫 B 줄은 구문 B 줄이 아니었다. 둘째 줄 `syntax error near ...`가 구문 B 줄이다.
- 닫히지 않은 따옴표는 `unexpected EOF ...` 한 줄만 냈다. 측정.
- tsc 종료 코드는 버전과 파일마다 달랐다. TS 5.9.3은 2, TS 7.0.2는 `.ts`에 1, `.d.mts`와 `.d.cts`에 2였다.
- tsc는 stdout 줄 뒤에 stderr 줄을 이어서 본다. 빈 줄은 건너뛴다.
- 공백으로 시작하는 줄은 앞 진단에 이어진 줄이다. 나머지 줄은 모두 진단 줄이다.
- TG 줄과 다른 파일의 진단은 T 줄이 아니다. 옵션 오류와 lib 오류가 이렇게 나온다.
- 스트림이 64 KiB를 넘은 tsc는 pass가 아니다. 버린 줄까지 진단 줄이 모두 T 줄이어야 syntax-error다.
- 버리는 줄도 64 KiB까지만 담아 분류한다. 그보다 긴 줄은 T 줄이 아닌 진단 줄로 친다.
- TypeScript 5.5.4는 `--noCheck`에 TG 옵션 오류를 냅니다. Windows에서 `tool-error`로 판정하는 것을 확인했습니다.
- T 줄의 오류 번호는 보지 않는다.

## 출력 필드

### check_tool

| 경우 | check_tool |
|---|---|
| check=pass | 내지 않는다 |
| 후보를 찾았다. 그 뒤의 준비 실패와 검사 중 panic도 포함 | 찾은 후보 이름. 예: `python3` |
| 후보를 하나도 찾지 못했다 | 첫 후보 이름 |
| 도구 항목이 없는 대상, 파일을 지운 undo, 같은 내용이라 쓰지 않은 호출 | 내지 않는다 |

- 순서는 도구 항목 고르기, 후보 찾기, 격리 디렉터리 만들기다. 준비가 실패해도 도구는 정해져 있다.
- 후보 이름은 경로와 실행 확장자를 뺀 이름이다. `tsc.cmd`를 찾았어도 `tsc`다.

### check_line

| 도구 | 근거 줄 | 값 |
|---|---|---|
| gofmt | stderr의 첫 G 줄. 지시문이 없을 때만 | 첫 숫자 |
| python | stdout 첫 줄이 P1일 때 | 첫 숫자 |
| node | 판정에 쓴 NL 줄 | 끝 숫자 |
| tsc | 첫 T 줄 | 괄호 안 첫 숫자 |
| bash | 첫 구문 B 줄 | 숫자 |

- check=syntax-error일 때만 낸다. 값이 0이거나 근거 줄이 없으면 내지 않는다.
- P2 줄은 줄 번호가 없다. NUL 바이트와 `NaN` 같은 경우다.
- gofmt 지시문은 `//line `으로 시작하는 줄이나 `/*line ` 문자열로 본다.
- 새 내용에 LF가 뒤따르지 않는 CR이 있으면 check_line을 내지 않는다. 제안.
- node와 tsc로 검사하는 새 내용에 U+2028이나 U+2029가 있어도 내지 않는다. JavaScript는 두 글자를 줄 끝으로 센다. 제안.

대상 파일 줄인지는 아래로 가린다.

- 도구에 넘기는 파일은 입력 파일 하나뿐이다. 내용은 새 내용과 바이트까지 같다.
- G, P1, T, B는 입력 파일 이름에 묶여 있다. NL은 격리 경로에 묶여 있다.
- 다른 파일을 가리킨 줄은 맞지 않는다. tsc가 lib를 가리킨 줄은 T가 아니라서 tool-error다.
- 줄바꿈이 LF와 CRLF뿐이면 도구의 줄 번호가 대상 파일 줄 번호다. U+2028과 U+2029의 예외는 check_line 절을 따른다.

### check_msg

| check | 고르는 줄 |
|---|---|
| `syntax-error`, gofmt | 첫 GA 줄 |
| `syntax-error`, python | stdout 첫 줄 |
| `syntax-error`, node | 첫 NS 줄 |
| `syntax-error`, tsc | 첫 T 줄 |
| `syntax-error`, bash | 첫 구문 B 줄 |
| `tool-error`, `timeout` | stderr에서 무시 줄과 빈 줄을 뺀 첫 줄. 없으면 stdout의 같은 줄 |
| `pass`, bash | stderr의 첫 경고 줄. 없으면 내지 않는다 |
| `pass`의 다른 도구, `skipped` | 내지 않는다 |

- 고른 줄이 없으면 check_msg를 내지 않는다. 3번 규칙의 tool-error는 도구 출력이 없다.
- bash는 끝 표지 없는 here-document에 exit 0과 경고 줄을 냈다. 측정.
- 01은 도구가 진단을 내면 check_msg를 내라고 한다. 그래서 pass에도 경고를 낸다. 제안.
- 다른 도구는 pass에서 진단 줄을 내지 않았다. gofmt `-l`의 파일 이름은 진단이 아니다.
- timeout은 잡을 끝내기 전까지 모은 완전한 줄에서 고른다. 01은 진단이 있으면 내라고 한다.
- node의 NL 줄은 check_msg로 쓰지 않는다. 격리 디렉터리 절대 경로가 들어 있다.
- 고른 줄에는 01의 처리 순서를 쓴다. 잘못된 UTF-8 바꾸기, 200자 자르기, 값 표기 순서다.
- 도구 출력은 UTF-8로 본다. 한글 진단에서 gofmt와 node가 UTF-8 바이트를 냈다. 측정.
- check.py는 UTF-8 바이트를 직접 쓴다. Windows 콘솔 코드 페이지를 타지 않는다.

### 예시

모두 이 PC에서 받은 줄이다.

```text
check=syntax-error check_tool=gofmt check_line=4 check_msg="input.go:4:13: expected '}', found 'EOF'"
check=syntax-error check_tool=gofmt check_msg="other.go:100: expected '}', found 'EOF'"
check=syntax-error check_tool=python3 check_line=3 check_msg="input.py:3:9: expected ':'"
check=syntax-error check_tool=python3 check_msg="input.json: invalid constant NaN"
check=syntax-error check_tool=node check_line=4 check_msg="SyntaxError: Unexpected end of input"
check=syntax-error check_tool=tsc check_line=2 check_msg="input.ts(2,13): error TS1109: Expression expected."
check=syntax-error check_tool=bash check_line=4 check_msg="input.sh: line 4: syntax error: unexpected end of file"
check=tool-error check_tool=tsc check_msg="error TS5023: Unknown compiler option '--zzBogus'."
check=skipped check_tool=tsc
```

- 01 예시의 접두어도 파일 방식인 `input.go:5:3:`으로 맞췄다. stdin 방식이면 `<standard input>:`이다.

## undo 검사

- 내용을 되살린 undo는 replace와 같은 도구 표와 판정을 쓴다.
- 검사할 내용은 undo가 교체 연산에 쓴 되살린 내용이다. 도구는 undo 대상 경로의 확장자로 고른다.
- 파일을 지운 undo는 check=skipped다. check_tool은 내지 않는다.
- write로 새 파일을 만든 경우도 같은 표를 쓴다.

## 시간 한도와 종료

### 한도

- 한도는 10초다. v1은 고정값이고 옵션과 환경 변수는 두지 않는다.
- 시작점은 Windows에서 도구의 스레드를 깨운 때다. Unix에서는 `cmd.Start`가 돌아온 때다.
- 도구 종료와 타이머를 함께 기다린다. 타이머가 울리면 종료 소식을 막힘 없이 한 번 더 본다.
- 그때 종료가 와 있으면 timeout이 아니다. 둘이 겹치면 종료 쪽으로 정한다.
- 도구가 끝나면 두 파이프의 EOF를 2초 더 기다린다. 그 뒤 잡을 끝내 남은 자손을 정리한다.
- 10초가 지나도 도구가 살아 있으면 잡을 끝낸다. 파이프를 2초 더 읽은 뒤 timeout으로 정한다.
- 격리 디렉터리는 잡이 끝나고 파이프를 닫은 뒤 지운다.
- 아래 시간은 Idle 우선순위에서 잰 검사 실행의 값이다. 첫 실행과 옵션 시험 실행도 넣었다.

| 도구 | 실행 수 | 중앙값 | 90% 값 | 가장 느린 값 |
|---|---|---|---|---|
| gofmt | 15 | 146 ms | 544 ms | 688 ms |
| python3 | 44 | 236 ms | 502 ms | 1961 ms |
| node | 19 | 159 ms | 378 ms | 490 ms |
| bash | 15 | 211 ms | 1359 ms | 5883 ms |
| tsc 5.9.3 | 32 | 567 ms | 2006 ms | 6608 ms |
| tsc 7.0.2 | 30 | 309 ms | 1065 ms | 2594 ms |
| npm shim의 tsc 5.9.3 | 6 | 1119 ms | 1558 ms | 1886 ms |

- 10초를 넘긴 실행은 TS 7.0.2의 `--version` 조회 한 번이었다. 검사 명령이 아니다.
- 같은 조회를 다시 돌리니 243 ms였다. 느린 실행의 원인은 재지 않았다.
- timeout과 tool-error에서는 같은 myedit 호출을 다시 보내지 않는다. 06 안내에 넣는다.
- 대신 파일을 다시 읽고 다른 방법으로 구문을 확인한다. 01 종료 코드 11의 안내와 같다.
- 같은 도구를 따로 돌려도 되고 프로젝트 빌드나 린터를 써도 된다. 06 검사 결과별 행동 절 참조.

### Windows 종료

```text
1. CreateJobObjectW로 잡을 만들고 JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE를 건다
2. os/exec로 도구를 CREATE_SUSPENDED로 띄운다
3. OpenProcess로 PROCESS_SET_QUOTA와 PROCESS_TERMINATE 권한 핸들을 연다
4. AssignProcessToJobObject로 잡에 넣는다
5. Toolhelp32 스냅샷에서 도구의 스레드를 찾아 ResumeThread로 깨운다
6. 한도가 지나면 TerminateJobObject를 부른다
7. 도구가 끝나고 파이프 유예가 지나면 TerminateJobObject 뒤 잡 핸들을 닫는다
```

- Go os/exec는 주 스레드 핸들을 닫고 돌려준다. 그래서 5단계에서 스레드를 다시 찾는다.
- 측정기가 이 순서로 모든 표본을 돌렸다.
- 3, 4단계가 실패하면 TerminateProcess로 멈춘 도구를 끝내고 종료를 기다린다. 결과는 tool-error다.
- 5단계 실패는 스냅샷, 스레드 열기, ResumeThread의 실패다. 깨운 스레드가 없을 때도 같다.
- 5단계가 실패하면 TerminateJobObject를 부르고 기다린다. 결과는 tool-error다.
- 잡을 끝낸 뒤 잡 계정 정보의 `ActiveProcesses`가 0이 되기를 2초까지 기다린다.
- 그다음 격리 디렉터리를 지운다. 0이 되지 않았어도 지우기를 시도한다.
- 멈춘 채 띄우는 이유는 잡에 넣기 전에 자손이 생기지 않게 하려는 것이다.
- myedit가 죽어도 잡 핸들이 닫히며 자손이 끝난다.
- 프로세스 이름으로 끝내지 않는다. taskkill도 부르지 않는다.
- `exec.Cmd.WaitDelay`에 기대지 않는다. 파이프 기다림만 끊고 자손은 끝내지 않는다.

측정은 3초 한도로 했다. 트리는 `.cmd`, node, 자식 node의 세 단계다.

| 방식 | 기다림이 끝난 때 | 자손 | 격리 디렉터리 |
|---|---|---|---|
| 잡 객체 | 3205 ms | 모두 끝남 | 지워짐 |
| 도구 PID만 끝냄 | 5045 ms | 둘 다 살아 있음 | "being used by another process"로 실패 |
| `taskkill /PID <pid> /T /F` | 3616 ms | 모두 끝남 | 지워짐 |

### Unix 종료

- 도구를 `Setpgid`로 새 프로세스 그룹에 띄운다.
- 한도가 지나면 `kill(-pgid, SIGKILL)`로 그룹 전체를 끝낸다. 도구가 끝난 뒤에도 같은 신호를 보낸다.
- 신호 뒤 `kill(-pgid, 0)`이 ESRCH를 내기를 2초까지 기다린다. 그다음 격리 디렉터리를 지운다.
- `setsid`나 `setpgid`로 그룹을 떠난 자손은 끝내지 못한다. v1의 한계다.
- 이 PC에서 재지 못했다. 미확인.

## 프로젝트 설정의 영향

검사는 설치된 도구의 문법 하나로 본다. myedit는 프로젝트 설정 파일을 도구에 넘기지 않는다.
tsc가 스스로 하는 경로 조회는 tsc 절에 적었다.

| 설정 | 사례 | v1 판정 |
|---|---|---|
| tsconfig.json | `experimentalDecorators` 없이 매개변수 데코레이터 | pass. 측정 |
| tsconfig.json | 낮은 target에서 최상위 await | pass. 측정 |
| tsconfig.json | `paths`로 연결한 import | pass. import한 파일을 읽지 않는다 |
| tsconfig.json | `jsx` 설정 | 읽지 않는다. `--jsx` 없이 JSX를 파싱한다. 측정 |
| tsconfig.json | 타입 오류 `const x: number = "s"` | pass. 측정 |
| go.mod | `go 1.21`에서 1.22 문법 사용 | 설치된 gofmt 문법으로 본다 |
| package.json `"type": "module"` | `.js`에 `with` 문 | pass. node v24가 CJS로 읽는다. 측정 |
| package.json `"type": "commonjs"` | `.js`에 import 문 | pass. node v24가 ESM으로 읽는다. 측정 |
| package.json, 없음 | `.js`에 JSX | syntax-error. 측정 |
| shebang | `.sh`에 `#!/bin/zsh` | bash 문법으로 본다 |
| shebang | 확장자 없는 스크립트 | skipped |
| Python 버전 | 프로젝트는 3.8, 설치는 3.13 | 설치된 Python 문법으로 본다 |
| 셸 환경 | `BASHOPTS=extglob` | 물려주지 않는다. 측정 |
| `.gitattributes`, `.editorconfig` | 줄바꿈 규칙 | 읽지 않는다 |

- `.js`의 JSX는 거짓 구문 오류다. 06의 에이전트 안내에 넣는다.

## 측정 결과

모두 격리 디렉터리의 입력 파일 방식으로 쟀다.

| 도구 | 표본 | exit | out/err 바이트 | 판정 | 첫 진단 줄 |
|---|---|---|---|---|---|
| gofmt | 닫는 괄호 없음 | 2 | 0/41 | syntax-error | `input.go:4:13: expected '}', found 'EOF'` |
| gofmt | package 절 없음, 빈 파일 | 2 | 0/47, 0/46 | syntax-error | `input.go:1:1: expected 'package', found 'func'` |
| gofmt | 한글 토큰 | 2 | 0/42 | syntax-error | `input.go:3:16: expected ';', found 한글` |
| gofmt | `//line other.go:100` 지시문 | 2 | 0/40 | syntax-error, 줄 없음 | `other.go:100: expected '}', found 'EOF'` |
| gofmt | `/*line other.go:7:3*/` 지시문 | 2 | 0/41 | syntax-error, 줄 없음 | `other.go:7:14: expected '}', found 'EOF'` |
| gofmt | 바른 Go, CRLF Go, BOM | 0 | 0/0, 9/0, 9/0 | pass | CRLF와 BOM은 stdout에 `input.go` |
| python3 | 콜론 없음 | 3 | 27/0 | syntax-error | `input.py:3:9: expected ':'` |
| python3 | 괄호 201겹 | 3 | 44/0 | syntax-error | `input.py:1:201: too many nested parentheses` |
| python3 | NUL 바이트 | 3 | 55/0 | syntax-error | `input.py: source code string cannot contain null bytes` |
| python3 | BOM과 latin-1 선언 | 3 | 48/0 | syntax-error | `input.py: encoding problem: iso-8859-1 with BOM` |
| python3 | `-` 10만 개를 이은 식 | 4 | 0/85 | tool-error | stderr `internal: MemoryError: Parser stack overflowed ...` |
| python3 | 바른 Python, BOM, `"\d"` 경고, 빈 파일 | 0 | 0/0 | pass | 없음 |
| python3 json | 바른 JSON, CRLF, BOM, 4300자리 넘는 정수 | 0 | 0/0 | pass | 없음 |
| python3 json | 쉼표 없음 | 3 | 40/0 | syntax-error | `input.json:4:1: Expecting ',' delimiter` |
| python3 json | `NaN` | 3 | 33/0 | syntax-error | `input.json: invalid constant NaN` |
| python3 json | 잘못된 UTF-8 | 3 | 50/0 | syntax-error | `input.json:2:0: invalid UTF-8: invalid start byte` |
| python3 json | 빈 파일 | 3 | 32/0 | syntax-error | `input.json:1:1: Expecting value` |
| python3 json | 대괄호 10만 겹 | 4 | 0/110 | tool-error | stderr `internal: RecursionError: maximum recursion depth ...` |
| node | 바른 CJS와 ESM, BOM, 최상위 await, sloppy 모드 `with` | 0 | 0/0 | pass | 없음 |
| node | 닫히지 않은 함수 | 1 | 0/318 | syntax-error | `SyntaxError: Unexpected end of input` |
| node | 한글 식별자 | 1 | 0/360 | syntax-error | `SyntaxError: Unexpected identifier '한글'` |
| node | `.js` 안의 JSX | 1 | 0/352 | syntax-error | `SyntaxError: Unexpected token '<'` |
| node | `.cjs` 안의 import | 1 | 0/721 | syntax-error | `SyntaxError: Cannot use import statement outside a module` |
| tsc 5.9.3, 7.0.2 | 바른 TS, BOM, 빈 파일, `.d.ts`, `.d.mts`, `.d.cts`, `.mts`, `.cts` | 0 | 0/0 | pass | 없음 |
| tsc 5.9.3, 7.0.2 | 타입 오류, 중복 선언, 데코레이터, 최상위 await, enum | 0 | 0/0 | pass | 없음 |
| tsc 5.9.3, 7.0.2 | 식 없음 | 2, 1 | 52/0, 51/0 | syntax-error | `input.ts(2,13): error TS1109: Expression expected.` |
| tsc 5.9.3, 7.0.2 | `.d.mts`, `.d.cts` 매개변수 오류 | 2, 2 | 286/0, 282/0 | syntax-error | `input.d.mts(1,27): error TS1138: Parameter declaration expected.` `.d.cts`도 같다 |
| tsc 5.9.3, 7.0.2 | 8진 리터럴 `010` | 2, 1 | 86/0, 85/0 | syntax-error | `input.ts(1,18): error TS1121: Octal literals are not allowed. Use the syntax '0o10'.` |
| tsc 5.9.3, 7.0.2 | 닫히지 않은 문자열 | 2, 1 | 60/0, 59/0 | syntax-error | `input.ts(1,32): error TS1002: Unterminated string literal.` |
| tsc 5.9.3, 7.0.2 | 짝 없는 JSX 태그, `--jsx` 유무 모두 | 2, 1 | 83/0, 82/0 | syntax-error | `input.tsx(1,33): error TS17002: ...` |
| tsc 5.9.3, 7.0.2 | 모르는 옵션 | 1, 1 | 52/0, 51/0 | tool-error | `error TS5023: Unknown compiler option '--zzBogus'.` |
| bash | 바른 스크립트, CRLF, 빈 파일, BOM 뒤 셔뱅 | 0 | 0/0 | pass | 없음 |
| bash | 끝 표지 없는 here-document | 0 | 0/91 | pass, check_msg 있음 | ``input.sh: line 2: warning: here-document at line 1 delimited by end-of-file (wanted `EOF')`` |
| bash | 닫히지 않은 if | 2 | 0/55 | syntax-error | `input.sh: line 4: syntax error: unexpected end of file` |
| bash | BOM 뒤 `if` 첫 줄 | 2 | 0/97 | syntax-error | ``input.sh: line 1: syntax error near unexpected token `then'`` |
| bash | extglob 패턴 | 2 | 0/98 | syntax-error | ``input.sh: line 2: syntax error near unexpected token `('`` |
| bash | 닫히지 않은 따옴표 | 2 | 0/64 | syntax-error | ``input.sh: line 2: unexpected EOF while looking for matching `"'`` |
| bash | `[[ a b ]]` | 2 | 0/134 | syntax-error | `input.sh: line 2: conditional binary operator expected` |
| bash | 닫히지 않은 `$(` | 2 | 0/64 | syntax-error | ``input.sh: line 4: unexpected EOF while looking for matching `)'`` |
| bash | 닫히지 않은 `${` | 2 | 0/64 | syntax-error | ``input.sh: line 2: unexpected EOF while looking for matching `}'`` |

- out/err 바이트는 stdout과 stderr의 크기다. 값이 여럿이면 표본 순서나 tsc 버전 순서다.
- node 오류 출력은 격리 디렉터리 절대 경로를 담는다. 그 바이트 수는 PC마다 다르다.
- 원래 기록은 측정 코드 디렉터리의 `results_*.tsv`다.
- 이 PC의 TS 5.9.3은 상위 `node_modules/@types`의 깨진 파일을 자동으로 읽었다. `--typeRoots`로 막았다.
- 위 tsc 결과는 node로 설치본을 직접 띄운 것이다. npm shim 결과는 Windows 실행 형식 절에 따로 적었다.

## 결정 목록

| 항목 | 결정 | 출처 | 근거 |
|---|---|---|---|
| 검사 시점 | 기록 갱신, 정리, 잠금 풀기를 시도한 뒤 | 01 검사 순서 절, 종료 코드 절 | 실패해도 검사한다. 04 단계 순서 절과 같다 |
| 검사할 내용 | 교체에 쓴 메모리의 새 내용 바이트 그대로 | 제안 | BOM을 떼면 Python 판정이 바뀐다. 04 단계 순서 절과 같다 |
| 입력 방식 | 격리 디렉터리의 입력 파일 | 제안 | stdin은 gofmt 조각을 통과시키고 node 모듈 판정을 고정한다 |
| 경계 | 프로젝트 루트와 루트에서 위로 `.git`이 있는 모든 조상. 루트 아래 저장소는 루트가 덮는다 | 제안 | 00 P7에 반영됐다. 04 경계 판정 행과 같다 |
| 격리 디렉터리 | OS 임시 디렉터리 아래. 경계 안이면 tool-error. 현재 사용자 전용 권한 | 00 P7, 제안 | 작업 트리에 파일을 남기지 않는다. 공유 부모 측정 |
| 격리 디렉터리 삭제 | 01의 정리에 넣는다. ok 호출의 삭제 실패는 결과를 바꾸지 않는다 | 제안, 01 종료 코드 절 | 04 단계 순서 표 10단계 마지막, 잠금 밖 |
| 자식 환경 | 허용 목록만 준다 | 제안 | `NODE_COMPILE_CACHE`, `NODE_V8_COVERAGE`, `BASHOPTS` 측정 |
| 도구 찾기 | PATH만. 상대 항목, 경계 안 항목과 실제 경로, WSL 실행기는 뺀다. 후속 실행은 거른 PATH로만 막는다 | 00 P9, 제안 | 측정. 경계는 04 경계 판정 |
| Windows 실행 형식 | `.com`, `.exe`, `.bat`, `.cmd`. 배치는 시스템 디렉터리의 `cmd /d /e:on /v:off /s /c`. 드라이브 경로에서만 | 제안 | 측정 |
| Store 설치 안내 stub, 개발 도구 없는 macOS python3 | 없는 것으로 보고 다음 항목을 본다 | 제안 | P9의 skipped를 지킨다 |
| 프로젝트 node_modules | 찾지 않는다 | 제안 | 작업 트리의 실행 파일을 띄우지 않는다 |
| 확장자별 도구 | 도구 표 | 제안 | 코드 실행과 파일 생성이 없는 명령만 골랐다 |
| JSON 검사 | Python json. BOM 하나 허용, `NaN`류 거부, 정수는 문자열 | 제안 | RFC 8259. 측정 |
| 파서 자원 한계 | tool-error | 제안 | 문법상 맞는 입력도 걸린다 |
| `.tsx` | `.ts`와 같은 tsc 명령 | 제안 | 측정 |
| `.jsx`, JSONC 이름 | skipped | 제안 | 거짓 구문 오류를 막는다 |
| `.js` 모듈 판정 | node 문법 판정 | 제안 | v24 측정 |
| 결과 판정 | 공통 규칙, 종료 코드, 표지 줄 | 01 필드 절 | 측정 |
| tsc 판정 | exit 1이나 2이고 버린 줄까지 T 줄만 | 제안 | 버전마다 종료 코드가 다르다 |
| check_msg | 도구별 첫 표지 줄. timeout과 bash pass의 경고도 낸다 | 01 필드 절, 제안 | 01은 진단이 있으면 낸다 |
| check_line | 입력 파일 이름에 묶인 정규식. 지시문과 CR만 쓴 줄바꿈, node와 tsc의 U+2028과 U+2029면 뺀다 | 01 줄 위치 절 | 측정 |
| 시간 한도 | 10초 고정. 파이프 유예 2초. 겹치면 종료 쪽 | 제안 | 검사 명령 최대 6608 ms |
| 종료 방법 | Windows 잡 객체, Unix 프로세스 그룹. 자손이 끝나기를 2초까지 기다린다 | 제안 | 잡 종료는 측정. 2초 기다림과 Unix는 미확인 |
| 프로젝트 설정 | 도구에 넘기지 않는다. tsc의 경로 조회는 막지 못한다 | 제안 | 설정이 도구 동작을 바꾼다 |
| undo 검사 | replace와 같은 표. 지운 undo는 skipped | 01 필드 절 | 01 규칙 |
| 출력 상한 | 스트림마다 64 KiB. 넘친 tsc 줄도 분류한다 | 제안 | 메모리 보호 |
| 검사 중 panic | 01 panic 표. 먼저 정한 실패와 check 값은 둔다 | 01 panic 표 | 결과 전 panic의 check=skipped는 01 검사 순서 절에 더했다 |

## 미확인

| 동작 | 이유 | 07 테스트 제안 |
|---|---|---|
| Unix 프로세스 그룹 종료 | 이 PC는 Windows다 | 자손을 띄우는 스크립트로 한도를 넘긴다. 자손과 격리 디렉터리가 남지 않는지 본다 |
| 종료 뒤 2초 기다림과 타이머 겹침 판정 | 측정기에 없다 | 늦게 끝나는 자손을 둔 트리로 `ActiveProcesses`가 0이 된 뒤 지우는지 본다 |
| macOS, Linux의 출력 형식과 허용 환경 | 이 PC는 Windows다 | 측정 표를 허용 목록 아래에서 그대로 돌려 판정이 같은지 본다 |
| Linux bash의 CRLF 스크립트 | Git bash만 쟀다 | CRLF `.sh`로 `bash -n` 결과를 본다 |
| Store 설치 안내 stub의 패키지 이름 | 이 PC 별칭은 실제 Python을 가리킨다 | Python 없는 Windows에서 재분석 데이터와 check=skipped를 본다 |
| WSL 배포판이 있는 PC | 이 PC에는 배포판이 없다 | WSL 실행기가 후보에서 빠지는지 본다 |
| `%`가 든 shim 경로 | 재지 않았다 | 띄우지 않고 tool-error인지 본다 |
| 바깥 잡 안의 myedit | 이 PC의 바깥 잡 여부를 보지 않았다 | 잡에 든 셸에서 myedit를 띄워 배정과 종료를 본다 |
| `--noCheck`를 모르는 옛 tsc | Windows에서 5.5.4의 `tool-error`를 확인했습니다 | 세 OS에서 TS5023 옵션 오류를 `tool-error`로 판정하는지 확인합니다 |
| 옛 node의 `.js` ESM 판정 | Windows에서 v20.16.0의 `syntax-error`를 확인했습니다 | 세 OS에서 import 문이 든 `.js`의 판정을 확인합니다 |
| CR만 쓴 줄바꿈의 진단 | check_line은 빼지만 메시지는 재지 않았다 | CR만 쓴 파일로 각 도구의 판정을 본다 |
| U+2028과 U+2029가 든 파일의 진단 | 재지 않았다 | 두 글자 뒤에 구문 오류를 둔 `.js`, `.ts`로 node와 tsc의 줄 번호와 판정을 본다 |
| 비ASCII 진단의 check_msg | 재지 않았다 | 한글 식별자 오류를 내는 입력으로 다섯 도구의 check_msg 값 표기를 본다 |
| 같은 크기와 시각으로 바꾼 파일 | 재지 않았다 | 크기와 수정 시각을 되돌린 변경을 해시 비교가 잡는지 본다 |
| 64 KiB를 넘는 출력 | 재지 않았다 | 큰 진단을 내는 입력으로 멈추지 않는지 본다 |
| OS 임시 디렉터리가 경계 안일 때 | 재지 않았다 | `TMP`를 루트 안으로 두고 tool-error인지 본다 |
| `.git` 파일인 작업 트리 | git worktree와 submodule을 재지 않았다 | 두 경우에 경계가 맞게 잡히는지 본다 |
| UNC 임시 디렉터리의 배치 실행 | 재지 않았다 | `TEMP`를 UNC 경로로 두고 tool-error인지 본다 |
| 개발 도구 없는 Mac의 `/usr/bin/python3` | Mac이 없다 | 설치 창 없이 다음 후보나 skipped로 가는지 본다 |
| 개발 도구가 있는 Mac의 `/usr/bin/python3` | Mac이 없다 | `xcode-select -p`가 exit 0이고 검사가 도는지 본다 |
| PATH 거르기와 경계 판정 | 측정기는 도구를 직접 경로로 띄웠다 | 경계 안 PATH 항목과 경계로 이은 링크를 두고 다음 항목으로 가는지 본다 |
| 후속 실행 파일의 링크와 shim에 박힌 경로 | 재지 않았다 | 거른 PATH의 `node`를 경계 안으로 잇는다. 경계 안 경로를 박은 shim도 돌려 본다 |
| tsc 조회 경로의 링크 | 재지 않았다 | 임시 디렉터리 상위 `node_modules`를 프로젝트로 잇고 조회를 본다 |
| 보호 DACL 격리 디렉터리 안의 도구 실행 | 측정기는 일반 디렉터리를 썼다 | 보호 DACL 디렉터리에서 측정 표를 다시 돌린다 |
| 느린 PC의 첫 실행 시간 | 재지 않았다 | 캐시를 비운 첫 실행 시간을 잰다 |
