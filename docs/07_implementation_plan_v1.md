# myedit 구현 계획 v1

| 항목 | 값 |
|---|---|
| 상태 | 검토 중 |
| 작성일 | 2026-12-02 |
| 기준 문서 | 00_definition_v1.md, 01~05 v1 |
| 참조 | 06_agent_integration_v1.md의 지침 블록, 시험 기대 행동, 호출법, 미확인 |
| 검토 | codex 1차 검토 반영 |

## 한 문장 정의

myedit를 패키지 순서로 만들고 00~06 규칙을 세 OS 테스트와 지침 블록 시험으로 묶어 배포한다.

## 00에서 맡은 항목

| 항목 | 출처 | 이 문서의 절 |
|---|---|---|
| G1 절감량 측정. 기준, 표본, 토크나이저, 합격선 | 00 목표 G1 | 토큰 측정 |
| G1 판단 기준. 외부 검사 시간은 따로 잰다 | 00 목표 G1 | 토큰 측정 |
| 경계 조건 예시. 표지 write, 끝 개행 없음, 한글 CRLF 다중 블록, 새 파일 뒤 undo | 00 공통 경계 사례 | 경계 사례 |
| Windows 공유 잠금과 교체 오류마다 대상 상태 확인 | 00 쓰기 보장, 04 결과 판정 | 04 테스트 |
| 공통 경계 사례 E1~E8 테스트 | 00 공통 경계 사례 | 경계 사례 |
| G6 세 OS CI와 셸별 전달 경로 | 00 목표 G6, 전달 경로 | CI, 셸별 전달 경로 |
| 배포. 대상, 산출물, 설치, 버전 표시 | 00 결정 목록 플랫폼, P9 | 배포 |
| 패키지 구조, 마일스톤 | README 문서 표 | 패키지 구조, 마일스톤 |
| SIGPIPE를 막는 Go 구현과 테스트 | 01 stderr 절 | SIGPIPE |
| 종료 코드와 오류 코드 모든 행, 텍스트와 JSON 일치 | 01 종료 코드, 오류 코드 목록 | 01 테스트 |
| 판정기 사례 | 02 판정 예 | 02 테스트 |
| 문서 예시 바이트와 줄 수 | 03 한 문장 정의 절 | 03 테스트 |
| 측정 자료를 저장소로 | 04 용어 절 | 탐침 옮기기 |
| 오류 코드 조건, 결과 판정, 다시 시도, 남은 기록 복구, 정리, E4, E8 | 04 각 절 | 04 테스트, 경계 사례 |
| 지원 목록의 미측정 조합은 시험 뒤 출시 | 04 지원 파일시스템 | 출시 조건 |
| 05 측정 회귀와 결과 규칙 | 05 측정 결과, 결과 판정 | 05 테스트 |
| 01~06 미확인 표 모든 행 | 각 문서 미확인 절 | 미확인 행 테스트 |
| 지침 블록의 실제 행동과 분량 | 06 미확인 | 지침 블록 시험, 테스트 하네스 |
| 로컬 실행 명령의 CPU 제한 | 사용자 CPU 규칙 | 로컬 실행 |

## 기준 환경

| 항목 | 값 | 근거 |
|---|---|---|
| Go | go.mod는 `go 1.25.0`. `GOTOOLCHAIN=local`로 자동 받기를 끈다 | 측정 PC가 go1.25.5다. 아래 측정 |
| toolchain 줄 | `toolchain go1.25.5`를 둔다. 제안이다 | 빌드에 쓴 Go를 고정해 기록한다 |
| 외부 모듈 | `golang.org/x/sys` v0.47.0 하나. `CGO_ENABLED=0` | v0.48.0은 go 1.26 이상을 요구했다. 측정 |
| 모듈과 배치 | 가칭 `myedit`. 이 저장소 루트에 코드, `docs/`에 문서 | 문서 동기화 테스트가 `docs/`를 읽는다 |

2026-12-02에 go1.25.5 windows/amd64로 빈 모듈을 만들어 쟀다. CPU 제한을 걸었다.

| 시험 | 본 것 |
|---|---|
| x/sys v0.46.0, v0.47.0의 go.mod | `go 1.25.0` |
| x/sys v0.48.0의 go.mod | `go 1.26.0` |
| `go 1.25`로 두고 v0.47.0으로 `go mod tidy` | go 줄이 `go 1.25.0`으로 바뀌었다. 빌드 종료 코드 0 |
| 같은 모듈의 `go list -m` | GoVersion 1.25.0 |
| v0.48.0으로 `go mod tidy` | 종료 코드 1. go 1.26.0 이상이 필요하다는 오류 |

- tidy는 toolchain 줄을 쓰지 않았다. toolchain 줄은 측정이 아니라 제안이다.
- x/sys의 LICENSE는 BSD 형식이다. 배포 묶음에 그 고지를 넣는다. 배포 절 참조.
- x/sys v0.47.0에는 NT 정보 클래스 FileRenameInformationEx 상수가 없다.
- 값 65를 safety 패키지에 직접 둔다. 04 측정 자료의 코드가 쓴 값이다.
- 아래 이름은 x/sys v0.47.0에 있다. 모듈 소스에서 확인했다.

| OS | 이름 |
|---|---|
| Windows | `FileDispositionInformationEx` 64, `FILE_RENAME_POSIX_SEMANTICS` 2 |
| Linux | `Renameat2`, `RENAME_NOREPLACE` |
| macOS | `RenameatxNp`, `RENAME_EXCL`, `F_FULLFSYNC` |

- 03의 차이 계산은 외부 모듈 없이 직접 짠다.

## 패키지 구조

모듈 `myedit` 아래 `cmd/myedit`와 `internal/` 패키지를 둔다.

| 패키지 | 맡는 것 | 기준 문서 | 가져다 쓰는 패키지 |
|---|---|---|---|
| cmd/myedit | panic 복구, SIGPIPE 설정, 종료 코드 | 01 | cli, op, result |
| internal/codes | 오류 코드 44개, 종료 코드, hint 문구 | 01 오류 코드 목록 | 없음 |
| internal/diagnostic | 참고 후보 DTO와 길이가 제한된 ASCII 미리보기 | 01 후보 필드, 03 실패 진단 | 없음 |
| internal/result | 결과 필드, 값 표기, 텍스트와 JSON | 01 출력 형식 | codes, diagnostic |
| internal/cli | 1단계 인자 해석 | 01 명령, 옵션, 인자 해석 | codes |
| internal/op | 2~10단계를 차례로 부르고 결과를 만든다. 4단계에서 safety가 읽은 바이트를 request에 넘긴다 | 01 검사 순서, 04 단계 순서 | request, engine, safety, check, result, codes, fault |
| internal/request | 받은 요청 바이트의 판정. 표지, 확인 문자, 블록 | 02 | codes, diagnostic |
| internal/engine | 출현 찾기, 겹침, 짝짓기, 조립, 결과 검증, 줄 수 | 03 | codes, diagnostic |
| internal/boundary | 경계 판정 함수 하나 | 04 상태 디렉터리 | x/sys |
| internal/safety | 2~6, 8~10단계의 파일 작업. 4단계는 요청 핸들 검사, ID 비교, 상한 적용 읽기다. stdin과 `--input` 모두다 | 04, 01 요청 전달 | codes, boundary, fault, x/sys |
| internal/check | 도구 찾기, 격리 디렉터리, 실행, 판정 | 05 | codes, boundary, fault, x/sys |
| internal/fault | 주입 지점. 태그 없이 빌드하면 빈 함수 | 장애 주입 절 | 없음 |

- request와 engine은 파일과 OS를 부르지 않는다. 바이트를 받아 값을 돌려준다.
- 경계 판정은 boundary에만 둔다. safety와 check가 같은 함수를 부른다.
- op는 3단계의 실제 경로와 논리 경로를 함께 check에 넘긴다. 04 대상 경로 절 참조.
- 플랫폼 코드는 `_windows.go`, `_linux.go`, `_darwin.go` 접미사로 나눈다.
- 두 Unix 공용 파일은 `//go:build unix` 줄을 넣는다. `_unix` 접미사는 Go가 알아보지 못한다.
- 새 goroutine은 시작에서 panic을 받아 op에 넘긴다. 받지 못하면 01이 쓰지 않는 종료 코드 2가 난다.
- 패키지마다 `go list`로 직접 가져오기를 읽어 위 표와 비교한다.
- 표준 라이브러리 허용 목록과 외부 모듈 허용 목록을 따로 둔다. 표 밖의 가져오기가 있으면 실패다.

| 디렉터리 | 내용 |
|---|---|
| `e2e/` | 빌드한 실행 파일로 도는 테스트 |
| `testdata/` | 고정 표본, 셸 캡처, 토큰 표본 |
| `tools/probe/01`~`07` | 옮긴 탐침. 디렉터리마다 go.mod가 있어 `./...`에 들지 않는다 |
| `tools/tokens/` | 토큰 측정 스크립트 |
| `tools/manual/` | 수동 시험과 지침 블록 시험의 기록 |

### 호출 순서

op는 01 검사 순서의 단계를 아래 순서로 부른다. 앞 단계가 실패하면 뒤 단계를 부르지 않는다.

| 단계 | write, replace | undo | 부르는 패키지 |
|---|---|---|---|
| 1 | 인자 해석 | 같다 | cli |
| 2 | 루트 결정과 루트 핸들 | 같다 | safety |
| 3 | 대상 경로와 고정 핸들 | 같다 | safety, boundary |
| 4 | 요청 핸들 검사, 파일 ID 비교, 상한 적용 읽기, 판정 순서다. 아래 4단계 표 | 부르지 않는다 | safety, request |
| 5 | 상태 디렉터리, 잠금, 남은 기록 복구 | 같다 | safety |
| 6 | 대상 상태 검사와 상한 안 읽기. 엔진의 인코딩 판정과 줄 수 | 기록과 현재 대상 비교, 줄 수 | safety, engine |
| 7 | 엔진 편집. 결과가 원본과 같은 바이트면 잠금을 풀고 written=no로 끝낸다 | 부르지 않는다 | engine |
| 8 | 스냅샷, pending.json | undo.json | safety |
| 9 | 04 9단계 안 순서 1~7번 | 되살리기나 지우기 | safety |
| 10 | 기록 확정, 정리, 잠금 풀기, 구문 검사, 격리 디렉터리 지우기 | 빈 디렉터리와 기록 지우기, 잠금 풀기, 구문 검사, 격리 디렉터리 지우기 | safety, check |

- 같은 바이트로 끝나면 8~10단계를 돌지 않는다. 구문 검사도 없어 check=skipped다.
- 10단계 순서는 04 단계 순서 절을 따른다. 검사는 잠금을 푼 뒤 메모리 바이트로 한다.
- undo의 지우기 차례는 04 스냅샷과 undo 기록 절의 undo 표 5번과 6번이다.
- created_dirs를 깊은 것부터 먼저 지운다. 그 뒤 record.json, 스냅샷, undo.json 순서다.
- 단계 기록의 `undo.dir.remove`와 `undo.file.remove` 순서로 이 차례를 본다. undo.json이 마지막 지우기여야 한다.
- undo의 검사는 되살린 스냅샷 바이트로 한다. 지우기 undo는 check=skipped다.
- M5는 check를 대역으로 바꿔 순서와 넘긴 바이트를 본다. M6는 실제 도구로 같은 시험을 다시 돈다.
- 단계 기록에 남은 지점 순서가 위 표와 같아야 한다.

4단계 안은 아래 순서다. `--input`과 stdin이 같은 순서를 밟는다.

| 순서 | 작업 | `--input` | stdin | 낼 수 있는 code | 맡는 패키지 |
|---|---|---|---|---|---|
| 1 | 핸들 검사 | 04 요청 파일 표의 열기 전, 열기, 연 뒤 검사 | 01 요청 전달 표의 핸들과 종류 판정. 일반 파일이면 04 연 뒤 검사를 더한다 | request-missing, input-read-failed | safety |
| 2 | 파일 ID 비교 | 요청 핸들과 3단계 대상 핸들을 비교한다. 읽기 전이다 | 일반 파일일 때만 같다 | input-is-target | safety |
| 3 | 상한 적용 읽기 | 01 요청 전달의 바이트와 줄 수 상한까지 읽는다. 넘으면 더 읽지 않는다 | 같다 | request-too-large, input-read-failed | safety |
| 4 | 판정 | 읽은 바이트를 02 판정 순서로 본다. 빈 요청은 02 빈 요청 절이다 | 같다 | request-missing, 블록 수의 request-too-large와 아래 네 code | request |

- 4번의 네 code 가운데 둘은 request-truncated와 request-encoding이다.
- 나머지 둘은 request-trailing-data와 request-syntax다.
- 파이프와 스트림 소켓 stdin은 2번을 건너뛴다. 04 요청 파일 절은 일반 파일에만 비교를 건다.
- 대상이 없어도 2번을 건너뛴다. 9단계 직전 확인이 다시 비교한다. 04 요청 파일 절 참조.
- op는 3번이 돌려준 바이트를 request에 넘기기만 한다. op와 request는 요청을 직접 읽지 않는다.
- 3번의 input-read-failed는 읽는 중 오류다. 1번의 것은 핸들과 종류 검사에 걸린 경우다.
- input-is-target 사례는 `--input`과 일반 파일 stdin에 하나씩 둔다.
- 두 사례의 단계 기록에 `req.read`가 없어야 한다. 읽기 전 판정이라서다.

두 단계가 함께 틀린 요청은 앞 단계의 코드만 나와야 한다. 01 검사 순서 절의 첫 오류 규칙이다.

| 함께 넣은 잘못 | 기대 code | 단계 기록의 실패 단계 |
|---|---|---|
| 없는 루트와 빈 요청 | root-invalid | 2 |
| 루트 밖 경로와 문법이 틀린 요청 | path-outside-root | 3 |
| 문법이 틀린 요청과 없는 대상 | request-syntax | 4 |
| 다른 프로세스가 쥔 잠금과 없는 대상 | locked | 5 |

- 실패 단계는 op가 code를 정한 단계다. 단계 기록에 code와 함께 한 줄 남는다.
- 실패 뒤 정리도 단계 기록에 남는다. 그래서 실패 단계를 마지막 기록으로 보지 않는다.
- 이 표의 사례에서 실패 줄 뒤에 올 수 있는 지점은 `s10.cleanup`, `s10.unlock`, `quarantine.remove`뿐이다.
- 그 밖의 지점이 실패 줄 뒤에 있으면 뒤 단계를 부른 것이라 실패다.

## 장애 주입

| 항목 | 값 |
|---|---|
| 켜는 법 | 빌드 태그 `myedit_fault`. 출시 빌드에는 주입 코드가 없다 |
| 계획 파일 | 실행 파일 옆 `myedit-fault.json` |
| 단계 기록 | 실행 파일 옆 `myedit-trace-<PID>.txt`. 지나간 단계와 지점, 단조 시각 |
| 테스트마다 복사 | 테스트는 주입 빌드를 자기 임시 디렉터리에 복사해 쓴다. 루트 밖이다 |
| 새 옵션과 환경 변수 | 두지 않는다. 04 상태 디렉터리 절과 같다 |

계획 파일의 규칙 하나는 아래 필드를 갖는다.

| 필드 | 뜻 |
|---|---|
| point | 지점 이름 |
| when | `before`는 OS 호출 앞, `after`는 OS 호출 뒤다 |
| action | 아래 동작 표의 이름 |
| nth | 그 지점을 몇 번째 지날 때 걸지. 1부터 센다 |
| count | 몇 번 연달아 걸지. 다시 시도 시험이 쓴다 |
| value | fail이 돌려줄 NTSTATUS나 errno 값 |
| ready, release | pause가 만들 파일과 기다릴 파일의 경로 |
| maxwait | pause의 최대 대기. 기본 10초 |

- 규칙은 파일에 적은 순서로 맞춰 본다. 처음 맞은 규칙 하나만 건다.
- 단계 기록에는 지점, 몇 번째 지남, 건 동작, 돌려준 값, 단조 시각을 남긴다.
- op가 오류 code를 정하면 그 단계와 code를 한 줄 남긴다. 호출 순서 절의 첫 오류 사례가 쓴다.

| 동작 | 뜻 | 쓰는 곳 |
|---|---|---|
| fail before | OS 호출을 하지 않고 value를 돌려준다. 대상은 호출 전 그대로다 | 오류 코드 조건, 다시 시도 |
| fail after | 실제 OS 호출을 한 뒤 value를 돌려준다. 호출의 효과는 남는다 | 결과 판정 |
| kill | 자기 프로세스를 바로 끝낸다. Windows `TerminateProcess`, Unix SIGKILL | 남은 기록 복구 |
| panic | 그 자리에서 panic을 낸다 | 01 panic 시점 표 |
| pause | ready 파일을 만들고 release 파일이 생길 때까지 멈춘다 | E8, 틈 시험 |
| lockwait | 잠금 대기 10초를 바꾼다 | 잠금 |
| checklimit | 검사 한도 10초를 바꾼다 | 05 timeout |

- pause가 maxwait를 넘기면 단계 기록에 시간 초과를 적고 kill처럼 끝난다. 테스트는 실패로 본다.
- 테스트는 ready 파일을 본 뒤에만 대상을 바꾸고 release 파일을 만든다.
- 테스트가 띄운 자식은 PID로만 끝낸다. 이미지 이름으로 끝내지 않는다.

| 지점 이름 | 자리 |
|---|---|
| `s<N>.begin` | 01 검사 순서 N단계 시작 |
| `s9.<k>` | 04 9단계 안 순서 k번 작업 직후. k는 1~5다 |
| `s9.check.open` | 9단계 6번 직전 확인의 대상 열기 |
| `s9.call` | 9단계 7번 교체 연산. when으로 앞과 뒤를 가른다. Windows 지우기 undo의 뒤는 핸들 닫기가 돌아온 뒤다 |
| `s9.judge.open` | 결과 판정을 위해 대상을 다시 여는 호출 |
| `s9.retry.wait` | 다시 시도 사이의 기다림 |
| `s10.commit`, `s10.cleanup`, `s10.unlock` | 10단계의 기록 확정, 정리, 잠금 풀기. `s10.cleanup`은 실패 결과의 정리에도 걸린다 |
| `check.begin`, `check.reader` | 검사 시작, 검사 출력을 읽는 goroutine 안 |
| `quarantine.remove` | 격리 디렉터리 지우기 |
| `undo.started`, `undo.prepared` | undo 기록 상태를 바꾼 직후 |
| `undo.delete.set`, `undo.handle.close` | Windows 지우기 undo 7번 안의 지우기 표시 호출과 핸들 닫기. 둘 다 `s9.call`의 앞과 뒤 사이다 |
| `undo.dir.remove`, `undo.file.remove` | undo 10단계의 빈 디렉터리 지우기와 기록 파일 지우기. 지울 때마다 지나고 지운 이름을 남긴다 |
| `recover.io` | 5단계 남은 기록 복구의 파일 작업 |
| `req.stat` | Unix 요청 파일의 stat과 열기 사이 |
| `req.read` | 4단계 3번의 첫 읽기 호출. `--input`과 stdin 모두 |
| `dirsync.prep` | 9단계 교체 준비 안의 디렉터리 `fsync`. 1번 만든 디렉터리 뒤와 5번 기록 뒤다. Unix만 |
| `dirsync.post` | 교체 연산의 성공을 확인한 뒤 대상 상위 디렉터리 `fsync`. OS 호출이 오류를 돌려줬지만 판정이 성공을 확인한 때도 같다. Unix만 |

- Windows 지우기 undo의 7번은 표시 호출과 핸들 닫기 둘이다. 04 단계 순서 절과 같다.
- 이름이 없기를 기대하는 사례는 `s9.call` 뒤에 건다. 닫기가 돌아온 뒤라 이름이 이미 없다.
- 표시 뒤 kill과 닫기 앞 kill은 남은 기록 복구 절에 따로 둔 사례다.
- 출시 빌드는 계획 파일이 있어도 결과가 같다. 실행 파일에 `myedit-fault.json` 바이트도 없다.
- 두 프로세스 시험은 복사본 둘에 다른 계획 파일을 둔다. 단계 기록도 따로 남는다.
- `s9.call`의 fail before는 실제 OS 호출을 건너뛰고 연산이 오류를 반환한 경우로 판정한다. 같은 지점의 panic before는 연산을 시도하기 전의 panic이다.
- 계획 파일이 깨졌으면 주입 빌드는 internal-error, 종료 코드 22로 끝난다.
- 두 `dirsync` 지점은 표에 적은 자리에서만 지난다. 5단계와 8단계, 확정 뒤의 디렉터리 `fsync`는 지나지 않는다.

## 마일스톤

| 단계 | 만드는 것 | 끝 조건 |
|---|---|---|
| M0 | git 저장소, 탐침 옮기기, testdata 고정, CI 뼈대 | 탐침 소스가 저장소에 있다. 해시 목록 검사와 빈 테스트가 세 OS에서 돈다 |
| M1 | codes, result, cli, fault | 01 인자 사례, 출력 형식 단위 테스트, 코드 동기화 통과. undo 결과 JSON 직렬화 단위 테스트와 종료 코드 20 통과 |
| M2 | request | 02 판정 사례, 스윕, 셸 캡처 통과 |
| M3 | engine | 03 예시 바이트, 줄 수 쌍, 상한 경계 통과 |
| M4 | boundary, safety 2~6단계, op 뼈대 | 04 오류 코드 조건의 2~6단계 행, 첫 오류 사례, 종료 코드 22 통과 |
| M5 | safety 8~10단계, undo, 복구, 다시 시도 | 04 테스트 절, E4, E8, 종료 코드 0, 12, 21, 23, 30, panic 표 통과. check는 대역으로 순서와 바이트를 본다 |
| M6 | check | 05 테스트 절, 종료 코드 10, 11 통과. 호출 순서 시험을 실제 도구로 다시 돈다 |
| M7 | e2e 셸 경로, 세 OS 전체 CI, 토큰 측정, 지침 블록 시험 | 01 출력 예시, 경계 사례, 셸 표, 미확인 행의 CI 분류 통과 |
| M8 | 배포 | 출시 조건 통과 뒤 첫 태그 |

- M0가 처음이다. 측정 코드는 저장소 밖 임시 디렉터리에 있어 지워질 수 있다.
- 단계마다 앞 단계 테스트가 모두 통과해야 다음으로 간다.
- 테스트는 구현보다 먼저 쓴다. 기대값이 문서에 이미 있다.

M0는 git 저장소를 만든다. 지금 이 디렉터리는 git 저장소가 아니다.
첫 커밋에 아래 `.gitattributes`를 넣는다. 앞 세 줄은 사용자 줄바꿈 규칙 그대로다.

```gitattributes
* text=auto eol=lf
*.cmd text eol=crlf
*.bat text eol=crlf
testdata/** binary
tools/probe/02/out/** binary
tools/probe/02/*.ps1 binary
tools/probe/05/samples/** binary
```

- 셸 캡처, CRLF 표본, 5.1 스크립트의 BOM은 바이트가 곧 기대값이다. 그래서 binary로 둔다.
- 줄바꿈 규칙 밖의 바이트 표본이 더 나오면 binary 줄을 더한다.
- testdata와 바이트 표본마다 SHA-256 목록을 둔다. 체크아웃 뒤 테스트가 목록과 비교한다.
- 05 `check.py`는 문서 동기화 테스트가 05 본문과 바이트까지 비교한다.

## 테스트 하네스

| 항목 | 규칙 |
|---|---|
| 실행 파일 | e2e의 TestMain이 출시 빌드와 주입 빌드를 하나씩 만든다 |
| 임시 디렉터리 | 루트, 상태 위치, 요청 파일을 따로 만든다. 셋 다 git 작업 트리 밖이다 |
| 작업 트리 확인 | 임시 디렉터리 조상에 `.git`이 있으면 테스트를 바로 실패시킨다 |
| 상태 위치 | `LOCALAPPDATA`, `XDG_STATE_HOME`, `HOME`을 임시 디렉터리로 바꾼다 |
| 루트 | 사례마다 루트 출처를 정한다. 아래 루트 출처 표 |
| PATH | 사례마다 정한다. 아래 PATH 표 |
| 결과 읽기 | result 패키지를 쓰지 않는 따로 짠 해석기로 읽는다 |
| 형식 일치 | 두 형식을 받는 사례만 같은 준비로 두 번 돌린다. 아래 형식 일치 절 |
| 출력 | stdout은 ASCII 한 줄과 LF다. stderr는 비어 있다. 닫힌 파이프 사례만 예외다 |
| 상태 비교 | 호출 앞뒤로 대상과 상태 디렉터리를 비교한다. 아래 비교 항목 |
| 동시 실행 | 잠금과 E8 시험만 myedit 둘을 함께 띄운다 |

### 루트 출처

01 필드 절 root_from 행의 값마다 사례를 둔다. 값은 option, env, git, cwd다.

| 출처 | 준비 | 쓰는 사례 |
|---|---|---|
| option | `--root`를 주고 `MYEDIT_ROOT`를 지운다 | write, replace, undo의 기본. undo는 앞선 write와 같은 `--root`를 준다 |
| env | `MYEDIT_ROOT`에 루트를 둔다 | 환경 변수 루트 사례. undo도 하나 둔다 |
| git | 둘 다 없다. 임시 디렉터리에 `.git` 디렉터리를 만들고 HEAD 일반 파일과 `objects` 디렉터리를 둔다 | git 루트 사례 |
| git, `.git` 파일 | 위와 같되 `.git`은 `gitdir: ` 줄을 담은 파일이다. 가리킨 곳에 HEAD와 `commondir` 파일을 둔다 | git 루트 사례 |
| cwd | 둘 다 없고 조상에 `.git`도 없다 | 현재 디렉터리 루트 사례 |
| cwd, 깨진 표지 | 위 git 행의 저장소 안 하위 디렉터리에 HEAD가 없는 `.git`을 둔다. 그 하위에서 부른다 | 상위 저장소의 파일을 대상으로 준다 |
| cwd, 링크 표지 | 위와 같되 하위의 `.git`이 링크다 | 같다 |

- git 행의 표지는 04 git 루트 절의 검사를 지나야 한다.
- 깨진 표지와 링크 표지는 04 git 루트 절의 7번이다. 00 프로젝트 루트 절의 표 3번대로 현재 디렉터리를 쓴다.
- 두 표지 사례는 path-outside-root와 root_from=cwd가 나와야 한다. 상위 저장소로 넓어지면 실패다.
- 출처마다 루트 밖 대상 사례를 하나 둔다. 결과의 root_from이 출처와 같아야 한다.
- undo도 `--root`를 받는다. 앞선 쓰기와 같은 루트를 주어야 그 기록을 찾는다.
- 다른 루트를 준 undo 사례를 하나 둔다. undo-no-record여야 한다.

### PATH

PATH를 한 값으로 묶지 않는다. 사례가 쓰는 검사 도구에 맞춘다.

| 사례 | PATH | 기대 check |
|---|---|---|
| `.txt`처럼 검사가 없는 대상 | 빈 디렉터리 하나 | skipped |
| gofmt를 쓰는 `.go` 사례 | 고정한 Go의 bin 디렉터리 하나 | pass, syntax-error |
| 도구 대역 사례 | 루트와 경계 밖의 대역 디렉터리 하나 | 대역이 정한 값 |
| 05 도구 사례 | 05 테스트 절의 도구와 버전별 디렉터리 하나 | 05 측정 결과 |

- 로컬에 고정한 도구가 없으면 그 사례를 건너뛰고 이름을 출력한다. CI에서는 실패다.

### 출력

- 모든 사례에서 stdout은 결과 한 줄이다. ASCII와 LF로 끝나야 한다.
- 닫힌 파이프 사례는 결과 줄이 없거나 잘려도 된다. 01 종료 코드 절의 예외다.
- 그 사례도 종료 코드는 같은 준비의 보통 실행과 같아야 한다.

### 형식 일치

- 모든 명령과 인자 오류 사례를 텍스트와 JSON으로 두 번 돌린다.
- 필드가 있는지, 순서, 값의 타입, 값이 같아야 한다. JSON 줄도 LF 하나로 끝나야 한다.
- `undo a.py --input r.txt --json`은 따로 둔 사례다. 01 인자 해석 절의 규칙으로 JSON 인자 오류가 나와야 한다.
- stdout은 JSON 한 줄이고 stderr는 비어 있어야 한다. 01 stderr 절 참조.

| 필드 | 기대 |
|---|---|
| status | fail |
| command | undo |
| path | null |
| written | no |
| check | skipped |
| code | option-not-allowed |
| arg | `--input` |
| 종료 코드 | 20 |

### 비교 항목

| 대상 | 보는 것 |
|---|---|
| 대상 파일 | 있음, 파일 ID, 필수 속성, SHA-256 |
| 상태 디렉터리 | 기록 디렉터리 목록, 기록 파일 내용, 스냅샷 SHA-256 |
| 루트 아래 다른 파일 | SHA-256. 크기와 시각만 보지 않는다 |

### 문서 동기화

문서를 고치면 테스트도 함께 고친다.

| 테스트 | 비교 |
|---|---|
| 01 코드 | 01 오류 코드 목록 표와 codes 패키지의 코드, 종료 코드 |
| 03 예시 | 03 본문의 16진 바이트와 engine 결과. `verify_doc.ps1`을 Go로 옮긴다 |
| 05 check.py | 05 본문 코드 블록과 내장 파일이 바이트까지 같다 |
| 지침 블록 | 06 블록 절과 06 덧붙임 줄 절에서 뽑아 줄 수와 글자 수를 센다. 아래 표대로다 |
| testdata | 해시 목록과 체크아웃한 파일 |

- 지침 블록의 토큰 수는 토큰 측정 도구로 기록만 한다.
- 사례 이름에 기준 문서 번호, 판, 표 이름, 행 이름을 넣는다. 예는 `04v1/결과 판정/교체, 원본`이다.
- 기준 문서의 표가 바뀌면 사례 이름으로 빠진 행과 남은 사례를 찾는다.

지침 블록 동기화는 아래처럼 뽑고 센다. 06 분량 목표 절의 규칙이다.

| 항목 | 규칙 |
|---|---|
| 기본 블록 | 06 블록 절 아래 첫 코드 울타리 안의 줄. 울타리 줄은 뺀다 |
| 덧붙임 줄 | 06 덧붙임 줄 절 표의 둘째 칸에서 백틱 안의 글자 |
| 글자 수 | 유니코드 코드 포인트 수. 줄 사이 LF를 넣고 마지막 줄 뒤 LF는 뺀다 |
| 목표 | 기본 블록과 덧붙임 셋을 합쳐 53줄 이하, 4328자 이하 |
| 측정표 | 06 분량 목표 절 측정표의 다섯 행 값과 뽑아 센 값이 같아야 한다 |

- 2026-12-02에 위 규칙으로 06을 뽑아 셌다. 다섯 행 모두 06 측정표와 같았다.
- 위임 결정을 반영한 뒤 다시 셌다. 현재 기본 블록은 50줄, 3808자입니다.
- 덧붙임 셋을 합치면 53줄, 4236자입니다. 목표 4328자는 결정 전 측정값이다.

## 로컬 실행

사용자 PC를 방해하지 않게 셸 자신을 먼저 제한한다.
Idle 우선순위에 0번 코어를 뺀 affinity다. 자식이 제한을 물려받는다.

```powershell
$me = Get-Process -Id $PID; $me.PriorityClass = 'Idle'
$me.ProcessorAffinity = [math]::Max([int64]1, ([int64]::MaxValue -shr (63 - [math]::Min([Environment]::ProcessorCount, 63))) -band -2)
go test -p 1 -parallel 1 ./...
go test -p 1 -parallel 1 -tags myedit_long -timeout 6h ./...
```

```bash
# Git Bash (Windows)
pwsh -NoProfile -c "\$p=Get-Process -Id $(cat /proc/$$/winpid); \$p.PriorityClass='Idle'; \$p.ProcessorAffinity=[math]::Max([int64]1, ([int64]::MaxValue -shr (63 - [math]::Min([Environment]::ProcessorCount, 63))) -band -2)"
go test -p 1 -parallel 1 ./...
# Linux
nice -n 19 taskset -c 1-$(($(nproc)-1)) go test -p 1 -parallel 1 ./...
# macOS
nice -n 19 go test -p 1 -parallel 1 ./...
```

- 위 두 블록은 사용자 CPU 규칙의 명령 그대로다. 테스트 명령만 go로 바꿨다.
- `ProcessorAffinity`를 1로 두지 않는다. 모든 세션이 0번 코어에 몰린다.
- 마스크는 정수 식으로 만든다. 실수 거듭제곱은 코어가 많으면 틀어진다. 사용자 규칙이다.
- 테스트 프로세스는 한 번에 하나만 띄운다.

사용자 규칙에 아래를 더한다. 규칙의 명령은 바꾸지 않는다.

```powershell
$env:GOMAXPROCS = '1'
$p = Get-Process -Id $PID
if ($p.PriorityClass -ne 'Idle' -or ([int64]$p.ProcessorAffinity -band 1) -ne 0) { throw 'CPU limit not applied' }
```

```bash
export GOMAXPROCS=1
# Git Bash (Windows): 제한 줄 다음에 둔다
pwsh -NoProfile -c "\$p=Get-Process -Id $(cat /proc/$$/winpid); if (\$p.PriorityClass -ne 'Idle' -or ([int64]\$p.ProcessorAffinity -band 1) -ne 0) { exit 1 }" || exit 1
# Linux 제한 줄. 규칙의 앞부분으로 테스트 스크립트를 띄운다
nice -n 19 taskset -c 1-$(($(nproc)-1)) sh tools/test.sh
# macOS 제한 줄
nice -n 19 sh tools/test.sh
```

```sh
# tools/cpucheck.sh. 제한을 걸지 않는다. 이 셸이 물려받은 제한만 본다
case "$(uname -s)" in
Linux) test "$(ps -o nice= -p $$ | tr -d ' ')" = 19 && m="$(taskset -pc $$)" && ! printf '%s\n' "$m" | grep -Eq ': 0([,-]|$)' ;;
Darwin) test "$(ps -o nice= -p $$ | tr -d ' ')" = 19 ;;
*) false ;;
esac
```

```sh
# tools/test.sh. 확인이 0일 때만 테스트를 띄운다
sh "$(dirname "$0")/cpucheck.sh" || exit 1
export GOMAXPROCS=1
go test -p 1 -parallel 1 ./...
```

- 제한 줄과 확인 줄을 나눈다. PowerShell과 Git Bash 확인 줄은 원래 확인만 한다.
- Linux와 macOS 확인은 `tools/cpucheck.sh` 하나다. 제한은 바깥 제한 줄이 건다.
- 확인이 0이 아니면 test.sh는 테스트를 띄우지 않고 끝난다.
- `taskset`이 실패하면 확인 실패다. 읽은 목록이 0번 코어로 시작하지 않을 때만 통과한다.
- Linux와 macOS 테스트는 test.sh를 띄우는 제한 줄로만 돌린다. 위 규칙 블록의 직접 `go test` 줄은 쓰지 않는다.
- 실패 시험은 제한 줄 없이 cpucheck.sh만 부른다. test.sh를 부르지 않아 테스트가 제한 없이 돌 일이 없다.
- Windows에서 cpucheck.sh는 1이다. Windows는 위 PowerShell과 Git Bash 확인 줄을 쓴다.
- 확인은 낮춘 우선순위와 0번 코어 제외만 본다. 마스크 값과 맞추지 않는다.
- 제한을 물려받은 자식에서는 `[Environment]::ProcessorCount`가 줄어든다.
- 그래서 자식에서 마스크 식을 다시 계산하면 다른 값이 나온다.
- 2026-12-02에 8코어 PC의 자식 pwsh가 7을 냈다. 제한을 건 셸 안의 값은 8 그대로였다.
- Git Bash 확인 줄은 같은 날 이 PC에서 돌렸다. 제한한 셸은 0, 제한 없는 부모 bash는 1이었다.
- cpucheck.sh의 Linux와 macOS 갈래는 돌려 보지 않았다. 이 PC는 Windows다. 미확인 표에 둔다.
- CPU가 하나인 PC에서는 0번 코어를 뺄 수 없다. 확인이 실패하고 테스트를 띄우지 않는다.
- 그 경우는 결정 목록의 사용자 CPU 규칙 밖 보강 행이다.
- e2e의 TestMain은 자기 우선순위와 affinity를 다시 본다. 제한이 없으면 실패한다. `CI` 환경 변수가 있을 때만 넘어간다.
- TestMain은 Windows에서 Idle과 0번 코어 제외를 본다. Linux는 nice 19와 0번 CPU 제외를 본다.
- macOS TestMain은 nice 19만 본다. 사용자 규칙에 macOS affinity가 없다.
- TestMain이 부르는 출시 빌드와 주입 빌드는 `go build -p 1`로 돈다. 자식이라 제한과 `GOMAXPROCS`를 물려받는다.
- 긴 테스트는 `myedit_long` 태그로만 돈다. 1000번과 10000번 반복, 실제 10초 대기가 여기 든다.
- 긴 테스트는 시간과 메모리를 TSV 파일에 기록한다. 시간과 메모리로는 실패시키지 않는다.
- 잠금, 복구, 교체의 불변식이 깨지면 긴 테스트도 실패다. 출시를 막는다.
- CI는 사용자 PC가 아니다. 병렬을 풀어도 된다.

## 01 테스트

| 대상 | 방법 | 기준 |
|---|---|---|
| 종료 코드 표 모든 행 | 아래 종료 코드와 check 표의 사례 | 01 종료 코드 |
| 쓰지 않는 종료 코드 | 모든 e2e 결과에 1, 2, 126 이상이 없는지 본다 | 01 쓰지 않는 종료 코드 |
| panic 표 모든 행 | 아래 panic 표의 사례 | 01 panic 시점 표 |
| 오류 코드 모든 코드 | 코드마다 e2e 사례 하나 이상. 04 코드는 단계까지 본다 | 01 오류 코드 목록, 04 테스트 |
| 출력 예시 | 01 예시 절의 줄을 같은 조건으로 다시 만든다. detail 문구는 빼고 비교한다 | 01 예시 |
| 인자 해석 | 01 셸 측정의 인자를 셸마다 다시 넘긴다 | 01 셸 측정 |
| 인자 오류 출력 | 인자 오류의 path는 늘 `-`다. 2, 3단계 실패의 command도 `-`다. JSON에서는 둘 다 null이다 | 01 인자 해석 |
| 값 표기 | 비ASCII 경로, 제어 문자, 200자 자르기 | 01 값 표기, 필드 |
| `counts=upper-bound` | D가 2000을 넘는 replace | 01 필드, 03 변경 줄 수 |
| `cleanup=failed` | 04 테스트 절의 정리 사례 | 01 필드, 04 정리 |
| 닫힌 파이프 | 읽는 쪽을 닫은 파이프에 결과를 쓴다. 종료 코드는 보통 실행과 같다 | 01 종료 코드, 이 문서 SIGPIPE |
| 같은 내용 쓰기 | 원본과 같은 바이트가 되는 replace와 `--overwrite` write. ok, written=no, check=skipped, 0이다. 대상 ID와 상태 디렉터리가 그대로인지 본다. 그 뒤 undo가 앞선 쓰기를 되돌려야 한다 | 01 검사 순서, 03 같은 내용 비교 |
| 요청 크기 상한 | 64 MiB와 1바이트 위, 2,100,000줄과 1줄 위, 블록 1000개와 1001개. 넘으면 request-too-large, 21이다. detail은 bytes, lines, blocks다. 바이트와 줄 수는 stdin을 열어 둔 채 넘겨 EOF 전에 끝나는지 본다. 블록 1001개에 잘린 끝 표지를 더하면 request-truncated가 먼저다 | 01 요청 전달, 02 판정 순서 |
| 버전 출력 | `--version` 하나면 `myedit ` 뒤 버전과 LF, 0이다. 닫지 않은 stdin에서도 끝나야 한다. 다른 인자와 함께면 unknown-option, 20 | 01 옵션 |
| `--help` | 단독 호출과 `<명령> --help`는 UTF-8 요청 예제를 내고 0이다. 닫지 않은 stdin에서도 끝나야 한다. 옵션 값과 `--` 뒤 경로는 도움말로 오인하지 않는다 | 01 옵션 |
| `--agent` | JSON의 기존 필드를 보존하고 exit_code·next_action을 더한다. 구문 오류는 fix-syntax, 도구 누락은 verify-syntax, 12·30은 inspect-file이다. 일반 출력에는 메타데이터가 없어야 한다 | 01 에이전트 래퍼 |
| 확인 문자 진단 | ✔ 등 잘못된 확인 문자에는 req_line과 기대 U+2713·실제 코드 포인트를 낸다. 파일은 바꾸지 않는다 | 02 끝 표지와 확인 문자 |
| undo 옵션 | `--root`, `--json`, `--agent`를 받는다. 닫지 않은 stdin에서도 끝나야 한다. `--input`과 `--overwrite`는 option-not-allowed, 20 | 01 옵션 |

01 종료 코드 표가 허용한 check 값마다 사례를 하나씩 둔다.

| 종료 코드 | check | 만드는 법 |
|---|---|---|
| 0 | pass | gofmt PATH에서 통과하는 `.go` replace |
| 0 | skipped | 빈 PATH에서 `.txt` replace |
| 10 | syntax-error | gofmt PATH에서 깨진 `.go`를 쓴다 |
| 11 | tool-error | 05 공통 규칙의 tool-error 행대로 끝나는 대역 도구 |
| 11 | timeout | 끝나지 않는 대역 도구와 `checklimit` 200 ms. myedit가 대역을 끝내야 한다 |
| 12 | pass, skipped, syntax-error, tool-error, timeout | 위 다섯 준비에 `s10.commit` fail before를 더한다 |
| 12 | skipped | 성공 확인 뒤 `check.begin`에 panic |
| 20 | skipped | 모르는 명령, `undo a.py --input r.txt` |
| 21 | skipped | anchor-not-found |
| 22 | skipped | 상태 위치를 루트 안에 둔다. 5단계 io-error다 |
| 23 | skipped | Windows는 지우기 공유 없는 핸들을 쥔다. Unix는 `s9.call` fail before에 EIO |
| 30 | skipped | `s9.call` 뒤에 panic |

- 12는 기록 확정이 실패해도 검사가 돈다. 01 검사 순서 절의 10단계 예외다.
- 대역 도구는 루트와 경계 밖 디렉터리에 둔다. 테스트가 끝나면 PID로만 끝낸다.

| panic 시점 | 주입 | 기대 code | 종료 코드 |
|---|---|---|---|
| 교체 연산 시도 전 | `s9.call` 앞에 panic | internal-error | 22 |
| 시도 뒤 확인 전 | `s9.call` 뒤에 panic | apply-unknown | 30 |
| 원본 확인 뒤 다시 시도 전 | Windows에서 0xC0000043 한 번 뒤 `s9.retry.wait`에 panic | apply-failed | 23 |
| 성공 확인 뒤 | `s10.commit`에 panic | post-write-failed | 12 |
| 실패 코드를 정한 뒤 | apply-failed 경로에서 `s10.cleanup`에 panic | apply-failed와 `cleanup=failed` | 23 |

- 마지막 행은 정리를 마치지 못했으므로 `cleanup=failed`가 붙는다. 01 panic 규칙이다.

## SIGPIPE

Unix에서 stdout 읽는 쪽이 닫히면 Go 런타임은 SIGPIPE로 프로세스를 끝낸다.
그러면 01 종료 코드가 사라진다. 첫 출력 전에 SIGPIPE를 Notify로 받아 둔다.
그 뒤 쓰기는 EPIPE 오류만 돌려준다. 이 오류는 종료 코드를 바꾸지 않는다.

```go
//go:build unix

package main

import ("os"; "os/signal"; "syscall")

// Notify를 쓴다. Ignore는 SIG_IGN을 걸고 exec한 자식이 물려받는다.
func stopSigpipe() { signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE) }
```

- Ignore를 쓰면 구문 검사 도구도 SIGPIPE를 무시한 채 돈다.
- Windows 쪽 `stopSigpipe`는 빈 함수다.
- 테스트는 읽는 쪽을 닫은 파이프에 결과를 쓰게 한다. 종료 코드가 보통 실행과 같아야 한다.
- Windows는 2026-12-02 측정에서 쓰기 오류가 나고 종료 코드 21이 그대로였다.
- Unix 결과는 01 미확인 행이다. 미확인 행 테스트 절에 둔다.

## 02 테스트

| 대상 | 방법 | 근거 파일 |
|---|---|---|
| 판정 사례 101개 | 판정기의 사례를 request 표 기반 테스트로 옮긴다 | `tools/probe/02/judge/main.go`, `judge_result_r2.txt` |
| 스윕 6개 | 요청의 모든 앞부분을 넣는다. 아래 잘림 표대로 판정해야 한다 | 같다 |
| 셸 캡처 10개 | 받은 바이트를 testdata로 고정하고 판정을 본다 | `tools/probe/02/out/*.bin` |
| 02 표 | 판정 예, 표지 후보, 잘린 끝 줄, E1, E5, 알려진 오판 표의 행마다 사례 | 02 각 절 |

- 기대값은 `judge_result_r2.txt`를 쓴다. 02 본문과 다르면 02가 맞다.

스윕의 잘린 자리마다 기대값이다.

| 잘린 자리 | 기대 | 기준 |
|---|---|---|
| `✓` 앞 | request-missing이나 request-truncated. code와 req_line은 02 E5 표대로 | 02 E5 |
| `✓` 바로 뒤에서 EOF | 통과 | 02 끝 표지 |
| 끝 표지 뒤 개행까지 다 온 요청 | 통과 | 02 끝 표지 |
| `write_noeol_crlf`의 `✓` 뒤 CR과 LF 사이 | request-trailing-data | 02 알려진 오판 |
| `replace_crlf`의 `✓` 뒤 CR과 LF 사이 | request-trailing-data | 02 알려진 오판 |

- 마지막 두 행 말고 `✓` 뒤에서 통과하지 않으면 실패다.
- `✓` 앞에서 통과하면 실패다. 잘린 요청을 받아들인 것이다.

02 E1은 세 무리로 나눠 시험한다. 사례는 02 E1 표의 행이다.
그 줄이 어떻게 읽혔는지와 요청의 최종 판정을 따로 본다.

| 무리 | 본문에 넣은 줄 | 그 줄의 판정 | 최종 판정 |
|---|---|---|---|
| 남는다 | 표지 후보가 아닌 줄, 다른 태그의 표지 줄 | 본문 줄 | 통과. 쓴 파일의 줄이 본문 줄과 바이트까지 같다 |
| 자리가 받지 않는다 | 그 자리가 받지 않는 요청 태그 표지 후보 | request-syntax | 02 E1 표의 그 행. req_line은 그 줄이다 |
| 표지로 쓰인다 | 그 자리가 받는 요청 태그 표지 후보 | 표지 | 02 E1 표의 그 행. 남은 줄에 따라 request-syntax, request-trailing-data, 통과가 나온다 |

- 최종 판정은 행마다 02 E1 표의 code, req_line, block과 같아야 한다.
- 그 줄의 판정은 request 패키지가 내는 줄 역할로 본다. request 패키지 안 테스트다.
- 통과한 사례는 결과 파일을 기대 파일과 바이트로 비교한다. 표지로 쓰인 줄은 기대 파일에도 없다.
- 거부된 사례는 대상 SHA-256이 호출 전과 같아야 한다.
- 표지로 쓰인 뒤 통과하는 사례는 02가 잡지 못하는 충돌이다. 테스트는 이 동작을 고정한다.
- 에이전트 쪽 토큰 검사는 지침 블록 시험 절에서 본다.

## 03 테스트

| 대상 | 방법 | 근거 파일 |
|---|---|---|
| 문서 예시 바이트 104개 | 입력과 기대 바이트를 engine 단위 테스트로 | `tools/probe/03/` `docex.txt`, `enc.txt`, `docex.go` |
| 줄 수 40쌍 | removed와 added 40쌍 | 같다 |
| 외톨이 CR | 줄 번호 사례 | `tools/probe/03/` `lonecr.txt`, `lcr/` |
| D 경계 | D가 1999, 2000, 2001인 입력. 2001부터 upper-bound | 03 변경 줄 수 |
| 상한 거부 | 32 MiB와 1바이트 위, 100만 줄과 1줄 위. 짝짓기 400만 칸의 바로 아래, 같음, 바로 위. 바로 위는 지킬 줄 끝이 있으면 change-too-large, 21이다. 없으면 쓴다 | 03 크기와 자원 |
| 블록 수 계열 | 파일 크기를 고정하고 블록 수를 늘린다. 1, 10, 100, 1000개 | 03 다중 블록, 크기와 자원 |
| 시간과 메모리 | 긴 테스트. 상한 입력, D 2000 근처, 블록 1000개 | `tools/probe/03/` `mem.go`, `perf.txt` |

- 상한 사례는 사례마다 새 프로세스에서 돈다. 앞 사례의 메모리가 섞이지 않게 한다.
- 짝짓기 경계 세 점은 거부 여부와 최대 메모리를 함께 기록한다.
- 기록 열은 시간, 최대 메모리, 메모리 단위, 반복 횟수다. 반복은 5번으로 둔다.
- 한 번이 10분을 넘으면 그 계열을 멈추고 기록한다. 실패로 보지 않는다.
- 최대 메모리는 Windows `PeakWorkingSetSize`, Unix `Maxrss`로 잰다.
- `Maxrss` 단위는 Linux가 KiB, macOS가 바이트다. 소스 지식이라 07 미확인에 둔다.

## 04 테스트

04 각 절의 표에 행마다 사례를 둔다. 주입 지점과 동작은 장애 주입 절의 이름을 쓴다.

### 오류 코드 조건

- 04 오류 코드 조건 표의 행마다 e2e 사례를 하나 이상 둔다.
- 단계 기록의 실패 단계가 표의 단계와 같아야 한다. 실패 단계는 호출 순서 절에 적었다.
- target-hardlink는 replace, `--overwrite` write, 대상이 있는 undo마다 사례를 둔다. 01 오류 코드 목록 절의 그 행이다.
- 단계가 둘인 행은 단계마다 사례를 둔다. 그런 행은 target-exists와 attr-unpreservable이다. conflict와 target-too-large도 같다.
- io-error는 조건 문장마다 사례를 둔다. 상태 디렉터리 검사, 지원 파일시스템, 남은 기록 검사, 교체 준비, 직전 확인용 열기, 복구 입출력이다.
- 덮지 않는 연산 미지원은 결과 판정 절, 교체 준비의 디렉터리 `fsync`는 내구성 절의 사례다.

### 결과 판정

04 결과 판정 표의 행마다 아래 사례를 둔다. 판정 때 대상은 결과 판정이 다시 연 대상이다.

| 04 행 | 플랫폼 | 주입과 준비 | 판정 때 대상 | 기대 code와 종료 코드 |
|---|---|---|---|---|
| 새 파일, 볼륨이 지원하지 않음 | Linux, macOS | `s9.call` fail before. Linux ENOSYS와 EINVAL, macOS ENOTSUP | 없음. 임시 파일이 남음 | io-error, 22 |
| 교체, 임시 파일 ID와 post | 세 OS | `s9.call` fail after. Windows 0xC0000001, Unix EIO | 임시 파일 ID와 post SHA-256 | 성공, 0 |
| 교체, 원본 | 세 OS | `s9.call` fail before. Windows 0xC0000022, Unix EIO | 원본 ID와 pre SHA-256 | apply-failed, 23 |
| 교체, 그 밖 | 세 OS | `s9.call` fail after와 `s9.judge.open` pause. 멈춘 사이 테스트가 대상을 다른 내용으로 쓴다 | 다른 ID나 다른 SHA-256 | apply-unknown, 30 |
| 교체, 열지 못함 | Windows | `s9.call` fail after와 `s9.judge.open` 공유 위반 fail before. count는 다시 시도 횟수보다 하나 많게 | 열지 못함 | apply-unknown, 30 |
| 새 파일, 임시 파일 ID와 post | 세 OS | `s9.call` fail after. 값은 교체 행과 같다 | 임시 파일 ID와 post SHA-256 | 성공, 0 |
| 새 파일, 없음 | 세 OS | `s9.call` fail before. Windows 0xC0000022, Unix EIO | 없음. 임시 파일이 남음 | apply-failed, 23 |
| 새 파일, 이름 충돌 뒤 없음 | 세 OS | `s9.call` 앞 pause 동안 테스트가 그 이름에 파일을 만든다. 실제 호출이 충돌로 실패한 뒤 `s9.judge.open` 앞 pause 동안 그 파일을 지운다 | 없음. 임시 파일이 남음. 오류가 0xC0000035나 EEXIST | apply-failed, 23 |
| 새 파일, 다른 ID | 세 OS | `s9.call` 앞 pause. 멈춘 사이 테스트가 그 이름에 파일, 디렉터리, 링크를 하나씩 만든다. 주입 없이 실제 호출 | 다른 ID. 오류가 0xC0000035나 EEXIST | target-exists, 21 |
| 새 파일, 그 밖 | 세 OS | `s9.call` fail before를 준다. Windows 0xC0000001, Unix EIO다. `s9.judge.open` 앞 pause 동안 그 이름에 파일을 만든다 | 다른 ID. 오류가 이름 충돌이 아님 | apply-unknown, 30 |
| 새 파일, 열지 못함 | Windows | `s9.call` fail after와 `s9.judge.open` 공유 위반 fail before. count는 다시 시도 횟수보다 하나 많게 | 열지 못함 | apply-unknown, 30 |
| 지우기, 원본 | 세 OS | 지우기 undo의 `s9.call` fail before | 원본 ID와 SHA-256 | apply-failed, 23 |
| 지우기, 없음 | 세 OS | 지우기 undo의 `s9.call` fail after. Windows는 핸들 닫기가 돌아온 뒤다 | 없음 | apply-unknown, 30 |
| 지우기, 그 밖 | 세 OS | 지우기 undo의 `s9.call` fail before와 `s9.judge.open` pause. 멈춘 사이 테스트가 대상을 바꾼다 | 다른 SHA-256 | apply-unknown, 30 |

- 되살리기 undo는 교체 행을 모두 다시 돈다. pre는 6단계의 현재 파일, post는 스냅샷이다.
- 이름 충돌 뒤 없음 행은 target-exists가 아니다. 01 명령 절과 04 결과 판정 절의 표 없음 행이다.
- 볼륨이 지원하지 않음 행의 io-error는 교체 연산 뒤에 난다. 01 종료 코드 절의 예외다.
- 판정 열기 공유 위반은 다시 시도 간격으로 다시 여는지 단계 기록 시각으로 본다.
- 모든 사례에서 호출이 끝난 뒤 상태는 04 정리 표의 그 종료 코드 행과 같아야 한다.
- 임시 파일, 만든 디렉터리, pending.json, undo.json, 스냅샷의 있음과 ID를 본다.
- 실제 공유 위반도 만든다. 읽는 프로세스가 대상을 쥔 채 교체를 부른다. Windows만이다.

### 다시 시도

04 다시 시도 표의 값은 0xC0000043만, 50ms 간격, 첫 시도 뒤 최대 20번이다.

| 주입과 준비 | 기대 | 단계 기록 |
|---|---|---|
| `s9.call` fail before 0xC0000043, count 20 | 성공, 0 | 교체 호출 21번. 시도 사이 50ms 이상 |
| 같은 값, count 21 | apply-failed, 23 | 교체 호출 21번 |
| `s9.call` fail before 0xC0000022 | apply-failed, 23 | 교체 호출 1번 |
| 0xC0000043 한 번 뒤 `s9.retry.wait` pause. 멈춘 사이 테스트가 대상을 바꾼다 | conflict, 21 | 다시 한 직전 확인에서 멈춘다 |
| 첫 교체 전 `s9.check.open` 공유 위반, count 21 | io-error, 22 | 교체 호출 0번 |
| 0xC0000043 한 번 뒤 두 번째 `s9.check.open`부터 공유 위반, count 21 | apply-failed, 23 | 교체 호출 1번 |
| Unix에서 `s9.call` fail before EIO | apply-failed, 23 | 교체 호출 1번 |

- Unix 행 말고는 Windows 사례다. 시도 사이 시각이 50ms 아래로 내려가지 않는지 본다.

### 기록의 파일 ID

기록의 파일 ID 문자열은 04 스냅샷과 undo 기록 절의 형식이다. 사례 둘로 네 필드를 본다.

| 사례 | 보는 필드 |
|---|---|
| 있는 대상 replace | pre의 id, post의 id, temp의 ID |
| 없는 디렉터리 둘 아래 새 파일 write | post의 id, temp의 ID, created_dirs의 ID 둘 |

- 값은 JSON 문자열 `<장치>:<파일>`이다. 두 부분 모두 앞 0 없는 소문자 16진이다.
- 정규식 `^(0|[1-9a-f][0-9a-f]*):(0|[1-9a-f][0-9a-f]*)$`에 맞아야 한다.
- 기대 문자열은 safety를 쓰지 않고 테스트가 따로 만든다. 같은 파일을 열어 OS에서 번호를 읽는다.
- 번호는 04 용어 표의 파일 ID다. Windows는 볼륨 일련번호와 파일 인덱스, Unix는 장치 번호와 아이노드다.
- pre의 기대값은 호출 전에 대상을 열어 만든다.
- 성공 사례의 post와 temp는 호출 뒤 대상을 열어 만든다.
- created_dirs는 만든 디렉터리를 열어 만든다. 성공 사례는 record.json과 맞춘다.
- 두 사례를 `s9.5` kill로 다시 돌려 pending.json과 맞춘다. 그때 대상은 원본이거나 없다.
- 그래서 kill 사례의 post와 temp는 임시 파일을 열어 만든다. pending.json의 temp가 가리키는 파일이다.

### 남은 기록 복구

04 남은 기록 복구 표의 행마다 kill 지점과 다음 호출 전 대상을 정한다.
다음 호출은 같은 대상의 보통 replace다. 5단계 복구가 표대로인지 본다.

| 04 행 | kill 지점 | 다음 호출 전 대상 | 기대 |
|---|---|---|---|
| pending.json snapshot | `s9.2` | 원본 그대로 | pending.json과 스냅샷을 지운다. 기록에 없는 임시 파일과 빈 디렉터리는 남는다 |
| pending.json prepared, 임시 파일 ID와 post | `s9.call` 뒤 | 그대로 | record.json으로 확정한다 |
| pending.json prepared, 원본 | `s9.5` | 원본 그대로 | 임시 파일, 만든 빈 디렉터리, 스냅샷, pending.json을 지운다 |
| pending.json prepared, 그 밖 | `s9.5` | 테스트가 대상을 다른 내용으로 쓴다 | `stale-<작업 ID>.json`으로 옮긴다. 이름에 남았고 ID가 맞는 임시 파일은 지운다. 스냅샷, record.json, 디렉터리는 둔다. 다음 호출은 이어 간다 |
| undo.json started | `undo.started` | 그대로 | undo.json을 지운다 |
| undo.json prepared, 뜻한 결과 | undo의 `s9.call` 뒤 | 그대로 | undo 10단계를 마친다. 임시 파일이 남았으면 지운다 |
| undo.json prepared, 기록의 post | `undo.prepared` | 그대로 | 임시 파일과 undo.json을 지운다 |
| undo.json prepared, 그 밖 | `undo.prepared` | 테스트가 대상을 바꾼다 | stale로 옮긴다. 이름에 남았고 ID가 맞는 임시 파일은 지운다. record.json은 둔다 |

| 그 밖의 복구 사례 | 준비 | 기대 |
|---|---|---|
| 깨진 기록 다섯 갈래 | 파일을 직접 만든다. version이 1이 아님, 깨진 JSON, 키와 디렉터리 이름이 다름. temp나 snapshot 이름 형식이 다름, created_dirs가 상위가 아님 | io-error, 22. 아무것도 지우지 않는다. detail은 기록 디렉터리 절대 경로로 시작한다 |
| 복구 입출력 실패 | `recover.io` fail before | io-error, 22. 남은 파일은 그대로다 |
| stale 뒤 undo | 그 밖 행 다음에 undo | record.json의 post와 현재 대상이 다르면 undo-changed |
| Windows 지우기 undo의 표시와 닫기 사이 | `undo.delete.set` 뒤 kill과 `undo.handle.close` 앞 kill. 두 사례다 | 이름이 남는지 기록한다. 다음 호출이 복구 표대로 마친다 |
| Windows 지우기 undo의 닫기 뒤 | 지우기 undo의 `s9.call` 뒤 kill. 닫기가 돌아온 뒤다 | 이름이 없다. 다음 호출이 undo 10단계를 마친다 |
| 잠금 핸들 닫기 실패 | `s10.unlock` fail before | 결과는 주입 없을 때와 같다. 다음 호출이 같은 잠금 줄을 기다림 없이 잡는다 |

두 그 밖 행은 임시 파일의 ID를 두 갈래로 나눠 돈다. undo 행은 되살리기 undo로 돈다. 지우기 undo에는 임시 파일이 없다.

| 갈래 | kill 뒤 준비 | 기대 |
|---|---|---|
| 같은 ID | 임시 파일을 그대로 둔다 | 임시 파일이 지워진다 |
| 다른 ID | 같은 디렉터리에 다른 이름으로 파일을 만든다. 그 파일을 이름 바꾸기로 임시 파일 위에 올린다 | 올린 파일이 바이트까지 그대로 남는다 |

- 다른 ID 갈래의 새 파일은 임시 파일이 아직 있을 때 만든다. 지운 뒤 만들면 같은 ID가 다시 나올 수 있다.
- 04 남은 기록 복구 절이 ID 재사용을 적었다. 다음 호출 전에 올린 파일 ID가 기록의 temp ID와 다른지 본다.
- 같으면 준비 실패로 끝낸다. 사례를 통과로 세지 않는다.
- 두 갈래 모두 stale 기록이 생기고 다음 호출은 이어 간다. 그 밖의 기대는 위 표의 그 행과 같다.

### 10단계와 정리

| 주입 | 기대 |
|---|---|
| `s10.commit` fail before | post-write-failed, 12. 검사는 돈다. pending.json이 남고 다음 호출의 복구가 확정한다 |
| ok 경로의 `s10.cleanup` fail before | 결과는 바뀌지 않는다. 04 오류 코드 조건의 post-write-failed 조건이 아니다 |
| `s10.unlock` fail before | 결과는 바뀌지 않는다 |
| `undo.dir.remove`나 `undo.file.remove` fail before | post-write-failed, 12. removed와 added가 온다 |
| `undo.dir.remove` 뒤 kill | 다음 호출의 복구가 남은 빈 디렉터리와 기록을 지운다. undo.json이 마지막에 지워진다 |
| `quarantine.remove` fail before | ok 결과는 그대로다. fail 결과에만 `cleanup=failed`가 붙는다 |
| 실패 경로의 `s10.cleanup` fail before | 원래 code에 `cleanup=failed`가 붙는다 |

- 04 정리 표의 종료 코드 행마다 사례를 둔다. 21, 22, 23, 30, 12와 ok 결과다.
- 만든 디렉터리에 테스트가 다른 파일을 두면 그 디렉터리는 남는다. `cleanup=failed`는 붙지 않는다.
- 30에서는 대기 기록과 스냅샷이 남는다. 다음 호출의 복구가 판정하는지 본다.

### 내구성

04 내구성 절의 디렉터리 `fsync` 실패를 연산 전과 성공 확인 뒤로 나눠 본다. Linux와 macOS 사례다.
대상은 `.go`다. M5는 대역 검사로 호출 여부와 pass 결과를 확인한다. M6는 gofmt가 있는 PATH에서 같은 시험을 다시 돌린다.

| 주입 | 준비 | 기대 code와 종료 코드 | written | 검사 |
|---|---|---|---|---|
| `dirsync.prep` fail before EIO, nth 1 | 없는 디렉터리 하나 아래 새 `.go` write | io-error, 22 | no | 돌지 않는다. check=skipped이고 `check.begin`이 없다 |
| `dirsync.prep` fail before EIO, nth 2 | 같다 | io-error, 22 | no | 같다 |
| `dirsync.post` fail before EIO | 있는 `.go` replace | post-write-failed, 12 | yes | 돈다. `check.begin`이 있고 check는 pass다 |
| `s9.call` fail after EIO와 `dirsync.post` fail before EIO | 있는 `.go` replace | post-write-failed, 12 | yes | 돈다. `check.begin`이 있고 check는 pass다 |

- 단계 기록에서 nth 1은 `s9.1` 앞, nth 2는 `s9.5` 앞에 있어야 한다.
- 마지막 행은 OS 호출이 오류를 돌려준 뒤 판정이 성공을 확인한 경로다. 04 결과 판정 절의 성공 판정 뒤와 같다.
- 22 사례는 호출 뒤 상태가 04 정리 표의 22 행과 같아야 한다. 대상 이름에는 아무것도 없다.
- 12 사례의 대상은 새 내용이다. 기록 상태는 04 정리 표의 12 행과 맞춰 본다.
- 12 사례에서 확정까지 하는지는 04가 정하지 않았다. 남은 기록을 적고 다음 호출의 복구를 본다.
- Windows는 디렉터리를 내리지 않는다. 04 내구성 표대로 두 지점을 지나지 않는다.

### 그 밖의 04 사례

| 요청 | 테스트 | 플랫폼 |
|---|---|---|
| 읽기 순서 경계 | 32 MiB 정확히와 1바이트 위, 100만 줄과 1줄 위. 읽는 중 자라는 파일, NUL, 깨진 UTF-8, LF가 많은 바이너리 | 세 OS |
| undo 현재 내용 32 MiB 넘음 | undo-changed인지 본다 | 세 OS |
| 경계 함수 세 곳 | 사례표 하나를 상태 디렉터리, 격리 디렉터리, PATH 거르기에 같이 쓴다. `.git` 조상 여럿, `.git` 파일, 대소문자만 다른 경로 | 세 OS |
| 홈 git 아래 상태 위치 | 홈에 `.git`을 둔다. 루트가 홈 아래일 때와 홈 밖일 때 모두 5단계 io-error, 22다. detail에 위치, 덮는 `.git`, 옮기는 변수가 있다 | 세 OS |
| 논리 경로 `.vscode` | 현재 디렉터리가 `.vscode` 안, 절대 인자와 상대 인자, 이름이 `.vscode`인 링크 | 세 OS |
| 잠금 대기 | 대기를 300 ms로 주입하고 두 프로세스로 겨룬다. 같은 줄 다른 파일은 SHA-256 첫 바이트가 같은 이름을 골라 쓴다 | 세 OS |
| 잠금 간격 | 50 ms 간격은 단계 기록 시각으로 본다. 잡은 자식이 끝나면 바로 잡혀야 한다. 실제 10초는 긴 테스트다 | 세 OS |
| 반복 분리 | 1000번과 10000번 반복은 `myedit_long` 태그. 로컬 실행 절의 제한 명령 | 행마다 |
| 플랫폼 전용 나누기 | e2e 파일 접미사로 나눈다. Windows는 DACL, 스트림, 레이블, Ex 교체, 공유 위반이다. Unix는 renameat2, flock, FIFO, setgid다. macOS는 `F_FULLFSYNC`, xattr, NFD다 | 행마다 |
| 볼륨 CI와 수동 | 미확인 행 테스트 절의 분류 열 | 행마다 |
| 교체 중 읽는 쪽 | 긴 테스트. 교체 10000번 동안 다른 프로세스가 대상 이름을 쉬지 않고 연다. 이름이 없던 횟수와 원본도 결과도 아닌 바이트를 센다 | Windows |
| RWD 0xC0000022 빈도 | 긴 테스트. 같은 반복에서 0xC0000022가 난 횟수를 기록한다 | Windows |

## 05 테스트

05 사례를 두 층으로 나눈다.

| 층 | 입력 | 대상 |
|---|---|---|
| 검사기 단위 | check 패키지에 결과 바이트와 대상 이름을 직접 준다 | 05 측정 결과 표의 모든 행 |
| CLI | write나 replace로 쓴 뒤 결과 줄의 check 필드를 본다 | 03 결과 검증을 지나는 행 |

- python3 NUL 바이트 행과 python3 json 잘못된 UTF-8 행은 검사기 단위에만 둔다.
- 두 바이트는 CLI에서 02 요청 검사나 03 결과 검증이 먼저 거부한다. CLI 사례는 그 거부와 대상 불변만 본다.
- 같은 표본이면 두 층의 check와 출력 필드가 같아야 한다.

### 도구와 버전별 PATH

사례마다 아래 디렉터리 하나만 PATH에 둔다. 디렉터리는 루트와 경계 밖이다.

| 묶음 | PATH 디렉터리에 둘 것 | 버전 |
|---|---|---|
| gofmt | Go 설치의 bin | go1.25.5 |
| python3 | python3 실행 파일 하나 | 05 측정 환경 표의 Python |
| node | node 실행 파일 하나 | v24.22.3 |
| tsc 5.9.3 | 그 버전을 npm으로 깐 디렉터리의 tsc 실행기와 node | 5.9.3 |
| tsc 7.0.2 | 같은 방식으로 따로 만든 디렉터리 | 7.0.2 |
| 옛 tsc | `--noCheck`를 모르는 TypeScript 실행기와 node | 5.5.4 |
| 옛 node | `.js`를 CJS로 처리하는 node 실행 파일 | 20.16.0 |
| bash | bash 실행 파일 | 러너의 것을 기록 |

- 두 tsc를 한 PATH에 넣지 않는다. 05 도구 찾기 절의 규칙으로 첫 후보만 쓰인다.
- Windows는 npm shim과 node를 한 디렉터리에 둔다. shim은 자기 디렉터리의 node를 먼저 본다.
- 05 측정은 tsc 설치본을 node로 직접 띄웠다. CLI 사례는 PATH의 실행기로 찾는다.
- 두 결과가 다르면 기록하고 05 수정 요청을 낸다.
- 각 사례는 시작할 때 실행 파일 경로와 버전 출력을 남긴다.

### 사례

| 대상 | 방법 | 기준 |
|---|---|---|
| 측정 표 회귀 | 위 두 층으로 05 측정 결과의 행을 다시 돈다 | 05 측정 결과 |
| 공통 규칙 | 05 공통 규칙 표의 모든 행에 사례. 겹치면 앞 행이 이긴다 | 05 공통 규칙 |
| 도구별 판정 | gofmt, python3, node, tsc, bash의 통과, 구문 오류, 도구 오류 | 05 도구별 판정 |
| 시간 한도 | `checklimit` 주입으로 timeout | 05 한도 |
| 타이머 겹침 | 대역 도구가 신호를 기다린다. 테스트가 한도 직전에 풀어 종료와 타이머를 겹친다 | 05 한도 |
| 출력 읽기 | stdout과 stderr 각 64 KiB 경계 | 05 출력 읽기 |
| Python 괄호 201겹 | syntax-error와 check_msg 회귀 | 05 측정 결과 |
| 작업 트리 | 검사 앞뒤 해시 비교. 격리 디렉터리가 남지 않아야 한다 | 00 P7, 05 격리 디렉터리 |
| 검사할 바이트 | `check.begin` pause 동안 테스트가 대상 파일을 다른 내용으로 쓴다. 검사는 교체에 쓴 바이트로 돈다 | 05 시점과 순서 |
| 검사 중 panic | `check.reader` panic | 05 시점과 순서, 01 panic 시점 표 |
| undo 검사 | 되살린 undo는 replace와 같은 판정, 지운 undo는 skipped | 05 undo 검사 |

- 대역 도구는 루트와 경계 밖 디렉터리에 둔다. 05 도구 찾기 절이 경계 안 항목을 건너뛴다.
- CI는 위 표의 도구와 버전을 깐다. 버전은 첫 실행에서 기록한다.
- CI에서 도구가 없으면 작업이 실패한다. 로컬에서는 그 사례를 건너뛰고 이름을 출력한다.

## 미확인 행 테스트

01~06 미확인 표의 행마다 시험 위치를 정한다. 행은 원래 문서의 행 이름으로 가리킨다.
시험 내용은 원래 문서 미확인 표의 "07 테스트 제안" 열을 그대로 쓴다.

| 분류 | 뜻 |
|---|---|
| CI | 기본 테스트에서 돈다 |
| CI 긴 | `myedit_long` 태그로 돈다. 주마다와 출시 전 |
| CI sudo | Linux 러너에서 sudo로 볼륨이나 마운트를 만든다 |
| 수동 | 출시 전에 사람이 돌리고 `tools/manual/`에 날짜와 환경을 남긴다 |

- 기록한 결과가 원래 문서와 다르면 그 문서에 수정 요청을 낸다.
- 시험 위치의 절 이름은 이 문서의 절이다.

### 01 미확인

| 01 미확인 행 | 플랫폼 | 분류 | 시험 위치 |
|---|---|---|---|
| macOS, Linux의 stdin 종류 판정 | Linux, macOS | CI | 01 테스트 |
| macOS, Linux에서 FIFO를 `--input`으로 줄 때 | Linux, macOS | CI | 01 테스트 |
| bash, zsh에서 두 하이픈 옵션과 `=` 값 전달 | Linux, macOS | CI | 01 테스트. 인자 출력기 |
| 실제 CP949 콘솔의 출력 | Windows | 수동 | 01 테스트 |
| 대화형 콘솔의 stdin 종류 | 세 OS | 수동 | 01 테스트 |
| 파이프를 닫지 않는 실행기 | 세 OS | CI, 수동 | 멈춤 여부는 01 테스트. 에이전트 대응은 지침 블록 시험 |
| Unix에서 fd 0이 닫혔을 때 | Linux, macOS | CI | 01 테스트 |
| Windows 이름 있는 파이프를 `--input`으로 줄 때 | Windows | CI | 01 테스트 |
| Unix의 SIGPIPE | Linux, macOS | CI | SIGPIPE |
| 다른 언어 Windows의 Go OS 오류 문구 | Windows | 수동 | 01 테스트 |

### 02 미확인

| 02 미확인 행 | 플랫폼 | 분류 | 시험 위치 |
|---|---|---|---|
| macOS, Linux의 bash, zsh heredoc과 PowerShell 7 파이프 바이트 | Linux, macOS | CI | 셸별 전달 경로 |
| WSL, ssh, `docker exec -i`를 지난 stdin 바이트 | Linux, Windows | ssh와 docker는 CI, WSL은 수동 | 셸별 전달 경로 |
| 프로필이 `$OutputEncoding`을 바꾼 PowerShell 7 | 세 OS | CI | 셸별 전달 경로 |
| 확인 문자를 지우는 변환 경로 | 없음 | 찾으면 기록 | 02 전달 경로 측정 표에 행을 더하도록 요청 |
| 에이전트 실행기의 stdin 직접 연결 | 실행기마다 | 수동 | 실행기 목록과 기대 동작은 06 셸 없는 실행기 절 참조 |

### 03 미확인

| 03 미확인 행 | 플랫폼 | 분류 | 시험 위치 |
|---|---|---|---|
| 외톨이 CR 파일의 줄 번호를 도구마다 다르게 센다 | Linux, macOS | CI | 03 테스트 |
| 엔진 결과 바이트가 플랫폼마다 같다 | 세 OS | CI | 문서 동기화의 03 예시 |
| 다른 PC의 실행 시간과 메모리 | 세 OS | CI 긴 | 03 테스트 |
| 계산 상한 2000 근처의 최악 시간 | 세 OS | CI 긴 | 03 테스트 |
| 색인을 쓴 출현 찾기의 시간 | 세 OS | CI 긴 | 03 테스트 |
| 짝짓기 상한 400만 칸의 적정성 | 세 OS | 거부는 CI, 시간은 CI 긴 | 03 테스트 |
| 크기와 줄 수 상한에서의 메모리 | 세 OS | CI 긴 | 03 테스트 |

### 04 미확인

| 04 미확인 행 | 플랫폼 | 분류 | 시험 위치 |
|---|---|---|---|
| Linux, macOS의 renameat 중간 상태 숨김 | Linux, macOS | CI 긴 | 04 테스트 |
| renameat2 RENAME_NOREPLACE, renameatx_np RENAME_EXCL | Linux, macOS | CI. 지원 안 하는 볼륨은 CI sudo | 04 테스트의 결과 판정 |
| Unix 고정 fd와 다시 걷기 뒤의 틈 | Linux, macOS | CI 긴 | 04 테스트 |
| Unix 지우기 undo의 확인과 unlinkat 사이 틈 | Linux, macOS | CI 긴 | 04 테스트 |
| Windows FileDispositionInformationEx 직접 호출 | Windows | CI | 04 테스트의 남은 기록 복구 |
| 채택한 핸들 경로의 속성 복사 | Windows | CI | 04 테스트 |
| 무결성 레이블 읽기 | Windows | CI | 04 테스트 |
| Unix 요청 파일의 stat과 열기 사이 | Linux, macOS | CI | 장애 주입의 `req.stat` |
| 디렉터리별 대소문자 구분 | Windows | CI | 04 테스트 |
| 정션과 링크의 원시 대체 이름 | Windows | CI | 04 테스트 |
| Windows 최소 빌드 | Windows | 수동 | 출시 조건 |
| macOS ACL 감지 | macOS | CI | 04 테스트 |
| Windows 덮지 않는 이름 바꾸기의 읽는 쪽 숨김 | Windows | CI 긴 | 04 테스트 |
| 고정 핸들 위 세 단계 이상 조상 | Windows | CI | 04 테스트 |
| RWD에서 한 번 난 0xC0000022 | Windows | CI 긴 | 그 밖의 04 사례 |
| Windows 소유자 복사, 섞인 DACL, 여러 스트림 | Windows | CI | 04 테스트 |
| 관리자 권한 실행 때 상태 디렉터리 소유자 | Windows | CI | 04 테스트 |
| macOS 커널이 붙이는 확장 속성 | macOS | CI | 04 테스트 |
| Unix 확장 속성 복사 | Linux, macOS | CI | 04 테스트 |
| Fedora SELinux 레이블 복사 | Linux | 수동 | 가상 머신에서 돌린다 |
| macOS 대소문자와 정규화 별칭 | macOS | CI | 04 테스트 |
| Linux `/proc/self/fd`, macOS `F_GETPATH` 실제 경로 | Linux, macOS | CI | 04 테스트 |
| Unix flock 해제, O_NONBLOCK FIFO 열기, setgid 유지 | Linux, macOS | CI | 04 테스트 |
| macOS 디렉터리 `F_FULLFSYNC` | macOS | CI | 04 테스트 |
| Linux, macOS 지원 파일시스템 목록 | Linux, macOS | Linux CI sudo, macOS CI | 출시 조건의 볼륨 표 |
| ReFS와 Dev Drive 거부 | Windows | 수동 | 출시 조건의 볼륨 표 |
| SMB, NFS, WSL `/mnt/c` | Windows, Linux | SMB는 CI, 나머지는 수동 | 출시 조건의 볼륨 표 |
| overlayfs 받기 | Linux | CI sudo | 출시 조건의 볼륨 표 |
| Linux 바인드 마운트 | Linux | CI sudo | 04 테스트 |
| 클라우드 자리 표시 파일 | Windows | 수동 | 04 테스트 |
| 전원 장애 뒤 내용 | 세 OS | 수동 | 가상 머신에서 돌린다 |
| 원본 크기 검사와 줄 수 세기의 시간과 메모리 | 세 OS | CI 긴 | 그 밖의 04 사례 |
| 잠금 핸들 닫기 실패 | 세 OS | CI | 04 테스트의 남은 기록 복구 |
| 논리 경로 기준 `.vscode` 판정 | 세 OS | CI | 그 밖의 04 사례 |

### 05 미확인

| 05 미확인 행 | 플랫폼 | 분류 | 시험 위치 |
|---|---|---|---|
| Unix 프로세스 그룹 종료 | Linux, macOS | CI | 05 테스트 |
| 종료 뒤 2초 기다림과 타이머 겹침 판정 | Windows | CI | 05 테스트 |
| macOS, Linux의 출력 형식과 허용 환경 | Linux, macOS | CI | 05 테스트의 측정 표 회귀 |
| Linux bash의 CRLF 스크립트 | Linux | CI | 05 테스트 |
| Store 설치 안내 stub의 패키지 이름 | Windows | 수동 | 05 테스트 |
| WSL 배포판이 있는 PC | Windows | 수동 | 05 테스트 |
| `%`가 든 shim 경로 | Windows | CI | 05 테스트 |
| 바깥 잡 안의 myedit | Windows | CI | 05 테스트 |
| `--noCheck`를 모르는 옛 tsc | 세 OS | CI | 05 테스트의 옛 tsc 디렉터리 |
| 옛 node의 `.js` ESM 판정 | 세 OS | CI | 05 테스트의 옛 node 디렉터리 |
| CR만 쓴 줄바꿈의 진단 | 세 OS | CI | 05 테스트 |
| U+2028과 U+2029가 든 파일의 진단 | 세 OS | CI | 05 테스트. node와 tsc 결과를 기록 |
| 비ASCII 진단의 check_msg | 세 OS | CI | 05 테스트 |
| 같은 크기와 시각으로 바꾼 파일 | 세 OS | CI | 테스트 하네스의 해시 비교 |
| 64 KiB를 넘는 출력 | 세 OS | CI | 05 테스트의 출력 읽기 |
| OS 임시 디렉터리가 경계 안일 때 | 세 OS | CI | 05 테스트 |
| `.git` 파일인 작업 트리 | 세 OS | CI | 그 밖의 04 사례의 경계 함수 |
| UNC 임시 디렉터리의 배치 실행 | Windows | CI | 05 테스트 |
| 개발 도구 없는 Mac의 `/usr/bin/python3` | macOS | 수동 | 05 테스트 |
| 개발 도구가 있는 Mac의 `/usr/bin/python3` | macOS | CI | 05 테스트 |
| PATH 거르기와 경계 판정 | 세 OS | CI | 그 밖의 04 사례의 경계 함수 |
| 후속 실행 파일의 링크와 shim에 박힌 경로 | 세 OS | CI | 05 테스트 |
| tsc 조회 경로의 링크 | 세 OS | CI | 05 테스트 |
| 보호 DACL 격리 디렉터리 안의 도구 실행 | Windows | CI | 05 테스트의 측정 표 회귀 |
| 느린 PC의 첫 실행 시간 | 세 OS | 수동 | 05 테스트 |

### 06 미확인

| 06 미확인 행 | 플랫폼 | 분류 | 시험 위치 |
|---|---|---|---|
| Linux, macOS Bash의 heredoc과 `mktemp -d` 경로 | Linux, macOS | CI | 셸별 전달 경로 |
| `ssh`의 stdin 전달, `-t`의 영향, 255 | Linux | CI. 로컬 sshd | 셸별 전달 경로 |
| WSL의 `/mnt/c`, `\\wsl.localhost`, `wsl.exe` stdin | Windows | 수동 | 셸별 전달 경로와 출시 조건의 볼륨 표 |
| CP949 코드 페이지의 5.1 | Windows | 수동 | 셸별 전달 경로 |
| PowerShell 7 here-string 파이프의 줄바꿈 바이트 | 세 OS | CI | 셸별 전달 경로 |
| Linux 호스트 Docker의 바인드 마운트 | Linux | CI sudo | 셸별 전달 경로 |
| 루트가 아닌 컨테이너 사용자와 상태 볼륨 | Linux | CI sudo | 셸별 전달 경로 |
| Python, Go 같은 다른 실행기의 기본 stdin | 세 OS | CI | 01 테스트. 기대 동작은 06 셸 없는 실행기 절 참조 |
| `<(...)`를 `--input`에 넘긴 결과 | Linux, macOS | CI | 01 테스트 |
| 환경 변수 값의 MSYS 경로 변환 | Windows | CI | 셸별 전달 경로. Git Bash |
| SELinux가 모든 파일에 붙이는 레이블 | Linux | 수동 | 04 테스트 |
| 지침 블록만 준 에이전트의 실제 오류율 | 에이전트마다 | 수동 | 지침 블록 시험 |
| ssh, WSL 경로의 호출 전 해시와 종료 코드 전달 | Linux, Windows | ssh는 CI, WSL은 수동 | 셸별 전달 경로의 종료 코드 전달 |
| ssh, WSL 경로의 PowerShell 7 파이프와 ssh 5.1 복사 뒤 `--input` | Linux, Windows | ssh 파이프는 CI, WSL 파이프는 수동. ssh 5.1 복사는 CI의 Linux bash가 순서를 밟는다 | 셸별 전달 경로. WSL 5.1은 아래 `wslpath -u` 행이다 |
| macOS의 호출 전 해시 | macOS | CI | 셸별 전달 경로의 종료 코드 전달 |
| 셸을 이어 쓰는 실행기의 종료 코드 | 에이전트마다 | 수동 | 지침 블록 시험 |
| Linux, macOS의 상위 디렉터리 권한 | Linux, macOS | CI | 셸별 전달 경로의 종료 코드 전달 |
| 컨테이너, 원격 쪽 세션 디렉터리와 `sh -c` 존재 검사 | Linux, Windows | 세션 디렉터리는 Docker와 ssh로 CI. `sh -c`는 Docker가 CI, WSL이 수동 | 셸별 전달 경로. CI의 Linux bash가 5.1 복사 순서를 밟는다 |
| ssh, `wsl.exe`의 125, 126, 127 | Linux, Windows | ssh는 CI, WSL은 수동 | 셸별 전달 경로의 종료 코드 전달 |
| WSL 5.1의 `wslpath -u`와 `/mnt` 요청 파일 | Windows | 수동 | 셸별 전달 경로 |
| 루트가 아닌 exec 사용자와 `docker cp` 요청 파일 | Linux | CI sudo | 셸별 전달 경로 |
| 끊어진 링크 대상의 호출 전 상태 | 세 OS | CI | 셸별 전달 경로의 종료 코드 전달 |
| 원격 셸 errexit와 해시 뒤 실패 무시 꼬리 | Linux | CI. 로컬 sshd | 셸별 전달 경로의 종료 코드 전달 |
| cmd 한 줄 형태에서 두 `!` 사이가 변수 이름인 경로 | Windows | CI | 셸별 전달 경로의 종료 코드 전달 |
| Stop인 PowerShell의 원격 상태 줄 범위 | Linux, Windows | Docker와 ssh는 CI, WSL은 수동 | 셸별 전달 경로의 종료 코드 전달 |

## CI

| 작업 | 러너 | 도는 것 |
|---|---|---|
| windows-amd64 | Windows 최신 | 기본 테스트, 셸 표 Windows 행 |
| linux-amd64 | Ubuntu 최신 | 기본 테스트, 셸 표 Linux 행, CI sudo 행 |
| macos-arm64 | macOS 최신 | 기본 테스트, 셸 표 macOS 행 |
| 긴 테스트 | 위 세 러너 | 주마다, 출시 전 |
| windows-arm64 | `windows-11-arm` | 기본 테스트 |
| linux-arm64 | `ubuntu-24.04-arm` | 기본 테스트 |
| macos-amd64 | `macos-15-intel` | 기본 테스트 |
| 교차 빌드 | Linux | 배포 절의 6 대상 빌드와 크기 기록 |

- CI 서비스는 GitHub Actions다. 세 OS 러너와 arm64, Intel Mac 러너가 있다. 위임 결정이다.
- arm64와 Intel Mac 세 러너는 기본 테스트만 돈다. 셸 표와 CI sudo 행은 첫 세 러너가 본다.
- 세 러너를 쓸 수 없으면 그 대상은 교차 빌드와 배포 절의 설치 확인만 한다.
- 러너에 깔린 셸, 도구, 파일시스템을 가정하지 않는다. 첫 실행에서 기록한다.
- 작업은 필요한 셸과 도구를 먼저 선언한다. 없으면 작업이 실패한다.
- 러너 임시 디렉터리가 04 지원 볼륨이 아니면 지원 볼륨에 임시 디렉터리를 만든다.
- CI 워크플로는 저장소에 둡니다. GitHub 원격 저장소를 연결한 뒤 실행합니다.

## 셸별 전달 경로

G6를 셸마다 시험한다. 셸별 호출 형태는 06 전달 경로별 호출법 절 참조.
기대는 요청 표와 수신 표를 맞춰 정한다. 셸 표가 셸마다 수신 종류를 정한다.

| 요청 | 내용 | 그대로 받았을 때 기대 |
|---|---|---|
| 보통 | 02 전달 경로 측정 절의 두 요청 | 통과. 결과는 성공이다 |
| E1 | 02 E1 표의 행마다 한 요청 | 그 행의 code, req_line, block |
| E5 확인 문자 앞 | 끝 표지 줄이 `@@@ END 9f2c` 뒤 SP에서 끝난다 | request-truncated. req_line은 끝 표지 줄이다 |
| E5 본문 중간 | 블록 본문 줄 `wor`에서 끝난다 | request-truncated. req_line은 없다 |

| 수신 | 받은 바이트 | 기대 |
|---|---|---|
| 그대로 | 보낸 바이트와 같다 | 요청 표대로 |
| 끝 줄바꿈 덧붙음 | 보낸 바이트 끝에 LF나 `0D 0A`가 붙었다 | 요청 표대로 |
| 5.1 변환 | 맨 앞 `EF BB BF`, 비ASCII 문자는 `3F`, 끝에 `0D 0A`. 02 전달 경로 측정 절의 5.1 기본 파이프 행이다 | 5.1 표대로 |

| 요청 | 5.1 변환 뒤 기대 |
|---|---|
| 보통 | request-encoding. req_line은 끝 표지 줄이다. 02 E6 절이다 |
| E1, 02 code가 request-syntax인 행 | 그 행 그대로다. 걸리는 줄이 끝 표지보다 앞이다 |
| E1, 그 밖의 행 | request-encoding. req_line은 처음 나온 끝 표지 줄이다 |
| E5 두 요청 | 그대로 받았을 때와 같다. 바뀔 `✓`가 없고 `3F`는 맞는 UTF-8이다 |

- E5 두 요청은 끝에 줄바꿈이 붙어도 판정이 같은 자리로 골랐다.
- 다른 잘린 자리는 줄바꿈이 붙으면 표지 조각이 온전한 줄이 된다. request-syntax가 날 수 있다.
- 그래서 다른 잘린 자리는 셸 표에 쓰지 않는다. 02 테스트 절의 스윕이 본다.
- 덧붙은 바이트가 LF나 `0D 0A`가 아니면 기대와 다르다. 02나 06에 수정 요청을 낸다.
- 행마다 받은 바이트, code, req_line을 기록한다. 거부된 요청은 대상 SHA-256이 호출 전과 같아야 한다.

| OS | 셸 | 경로 | 수신과 기대 |
|---|---|---|---|
| Windows | cmd | `< 파일`, `--input` | 그대로 |
| Windows | Git Bash | `< 파일`, `--input` | 그대로 |
| Windows | Git Bash | heredoc | 끝 줄바꿈 덧붙음. heredoc은 끝 줄에 LF를 붙인다 |
| Windows | PowerShell 5.1 기본 | `--input` | 그대로 |
| Windows | PowerShell 5.1 기본 | 파이프 | 5.1 변환. E6 |
| Windows | PowerShell 5.1 UTF-8 `$OutputEncoding` | 파이프 | 호환성 관측이다. 결과만 기록하고 지원으로 치지 않는다 |
| Windows | PowerShell 7 | `--input` | 그대로 |
| Windows | PowerShell 7 | `Get-Content -Raw` 파이프 | 끝 줄바꿈 덧붙음. 측정에서는 `0D 0A`였다 |
| Windows | PowerShell 7 | here-string 파이프 | 끝 줄바꿈 덧붙음. 06 미확인 행이다. 덧붙인 바이트를 기록한다 |
| Windows | CP949 계정의 PowerShell 5.1 | `--input`, 파이프 | 수동. `--input`은 그대로, 파이프는 5.1 변환이어야 한다. 받은 바이트를 기록한다 |
| Windows | Git Bash | `MYEDIT_ROOT=/c/...` | 받은 값과 결과의 root를 기록한다 |
| Windows | WSL | `wsl.exe` stdin, `/mnt/c`, `\\wsl.localhost`, 5.1의 `wslpath -u`와 `/mnt` 요청 파일 | 수동. 복사하지 않는다. 지원 파일시스템 판정과 바이트를 기록한다 |
| Linux | bash, zsh, sh | heredoc | 끝 줄바꿈 덧붙음 |
| Linux | bash, zsh, sh | `mktemp -d` 요청 파일, `< 파일`, `--input` | 그대로 |
| Linux | pwsh | 요청 파일과 `--input` | 그대로 |
| Linux | pwsh | here-string 파이프 | 끝 줄바꿈 덧붙음. 덧붙인 바이트를 기록한다 |
| Linux | 로컬 sshd를 지난 bash | `<` 전달, `-t` 유무 | `-t` 없음은 그대로. `-t`는 받은 바이트, 결과, 255 여부를 기록한다 |
| Linux | `docker exec -i` | stdin | 그대로 |
| Linux | Docker 바인드 마운트, 루트가 아닌 사용자 | `--input`, `-u` 사용자로 `docker cp`한 요청 파일 | 파일시스템 종류, 상태 볼륨 소유자 검사, 쓰기 결과를 기록한다 |
| macOS | zsh, bash, pwsh | Linux 셸 행들과 같다 | Linux의 같은 행과 같다 |

- 5.1에서는 요청 파일 옵션만 쓴다. 00 전달 경로 절 참조.
- 셸마다 받은 바이트를 덤프해 기록한다. `tools/probe/02/`의 `dump`와 같은 방식이다.
- ssh와 WSL 행은 PowerShell 7 파이프로도 돈다. 받은 바이트는 02 판정기로 본다.
- Docker와 ssh는 5.1이 원격 쪽에 복사한 요청 파일을 `--input`으로 넘기는 경우도 돈다.
- macOS 해시 명령은 `shasum -a 256`일 수 있다. 찍힌 줄을 기록한다.
- 원격 복사와 두 세션 격리 시험은 Docker와 ssh만 돈다. 원격 쪽에 `mktemp -d`로 세션 디렉터리를 만든다.
- CI에서는 Linux bash가 06 원격과 컨테이너 절의 5.1 복사 순서를 그대로 밟는다. Linux 러너에 5.1이 없다.
- 요청 파일은 `docker cp`나 `scp`로 그 디렉터리에 보낸다. 세션 둘을 겹쳐 돌린다.
- 앞 세션은 요청 파일을 둔 채 멈춘다. 그동안 뒤 세션이 복사, 호출, 정리를 마친다.
- 그 뒤 앞 세션의 요청 파일이 있고 바이트가 같은지 본다.
- WSL은 복사하지 않는다. 5.1 시험은 로컬 세션 디렉터리의 요청 파일을 그대로 쓴다.
- WSL 5.1 시험은 `wslpath -u`가 찍은 `/mnt` 경로를 기록한다. WSL 안 myedit가 받은 바이트와 02 판정기 결과도 기록한다.
- Docker와 WSL의 호출 전 존재 검사는 `sh -c`로 감싼다. 대상이 있을 때와 없을 때 찍힌 줄을 본다.
- 결과가 기대와 다르면 02나 06에 수정 요청을 낸다.

### 종료 코드 전달

06 호출 전 해시와 종료 코드 전달 절의 형태에서 `<대상>`, `<상위>`, `myedit ...` 자리만 채워 부른다.
바깥 실행기가 받은 종료 코드가 myedit의 실제 종료 코드와 같은지 본다.

| 셸 | OS | 형태 |
|---|---|---|
| Bash | Linux, macOS, Git Bash | 그 절의 Linux, Git Bash 형태 |
| zsh | macOS | 같은 형태. 해시 명령은 찍힌 줄을 기록한다 |
| PowerShell 7 | 세 OS | 그 절의 PowerShell 형태 |
| PowerShell 5.1 | Windows | 그 절의 PowerShell 형태 |
| cmd 한 줄, cmd 배치 | Windows | 그 절의 cmd 두 형태 |
| Bash, errexit 켬 | Linux, macOS, Git Bash | Bash 형태를 errexit를 켠 셸에서 부른다 |
| PowerShell 7, 두 오류 설정 켬 | Windows | 06 PowerShell 종료 코드 설정 절의 예시 |
| PowerShell 7, Stop만 켬 | Windows | 같은 예시 |
| PowerShell 5.1, Stop 켬 | Windows | 같은 예시 |

| 사례 | myedit 쪽 | 기대 |
|---|---|---|
| 대역 21 | 21로 끝나는 대역 프로그램 | 받은 코드와 찍힌 값이 21 |
| 대역 30 | 30으로 끝나는 대역 프로그램. 해시 줄을 앞에 둔다 | 받은 코드와 찍힌 값이 30 |
| 실제 0 | 보통 replace | 받은 코드와 찍힌 값이 0. 해시는 호출 전 파일의 SHA-256 |
| 실제 21, 30 | 주입 빌드. 04 테스트의 target-exists와 apply-unknown 사례 | 받은 코드와 찍힌 값이 그 사례의 종료 코드 |
| 대상 없음 | 상위 디렉터리는 있다. 새 파일 write | 찍힌 줄이 `pre=absent`다. 호출은 돌고 받은 코드는 myedit 값이다 |
| 상위 없음 | 상위 디렉터리도 없는 새 파일 write | 찍힌 줄이 `pre=absent`가 아니다. 호출은 돌고 받은 코드는 myedit 값이다 |
| 읽지 못하는 대상 | 공유 없이 연 도우미가 대상을 쥔다. Windows | 해시 자리에 오류 줄이 찍힌다. 호출은 돌고 받은 코드는 myedit 값이다 |
| 상위 권한 없음 | 상위 디렉터리의 목록 권한이 없다. 대상이 있을 때, 없을 때, 거부가 대상에 상속될 때를 돈다. Unix는 상위의 `x`나 `r` 권한을 빼고 Windows는 거부 ACE를 둔다 | 세 셸 모두 찍힌 줄이 `pre=absent`가 아니다. 해시, 오류 줄, 빈 출력 가운데 무엇인지 기록한다. 호출은 돌고 받은 코드는 myedit 값이다 |
| 해시 실패 꼬리 없음 | Bash, errexit 켬. 해시 뒤 실패를 무시하는 꼬리를 뺀 형태로 읽지 못하는 대상을 부른다 | 회귀 관측이다. 받은 코드와 대역 프로그램이 돌았는지 기록한다 |
| 요청 파일 없음 | Bash, errexit 켬. 파일 리다이렉트 형태에서 요청 파일을 지운다 | 받은 코드와 찍힌 값이 1이다 |
| 상위가 파일 | 상위 자리에 실행 권한이 있는 일반 파일을 두고 그 아래 새 파일 write | 찍힌 줄을 기록한다. 받은 코드와 찍힌 값이 21이고 code는 target-not-file이다 |
| 끊어진 링크 | 대상 자리에 없는 곳을 가리키는 링크를 두고 replace | 찍힌 줄을 기록한다. 받은 코드와 찍힌 값이 21이고 code는 target-not-file이다 |
| 경로의 `!` | cmd 두 형태. 대상 이름과 상위 이름에 `!`를 넣고 대상이 있을 때와 없을 때를 돈다 | 찍힌 줄이 그 상태와 맞다. 받은 코드와 찍힌 값이 myedit 값이다 |
| 감싼 명령 실패 | `docker exec`, ssh, `wsl.exe` 안쪽에 myedit가 없거나 실행 권한이 없다. Docker는 컨테이너를 멈춘 경우도 돈다 | 받은 코드를 기록한다. 06 결과 줄이 없을 때 절의 감싼 명령 표에 없으면 06 수정 요청을 낸다 |

- 바깥 실행기는 Go 테스트가 띄운 셸 프로세스다. 테스트는 그 종료 코드와 stdout의 `exit=` 줄을 함께 본다.
- 해시 값은 대소문자를 가리지 않고 비교한다.
- macOS에 `sha256sum`이 없으면 그 자리만 `shasum -a 256`으로 바꾼다. 쓴 명령을 기록한다.
- 06 호출 전 해시와 종료 코드 전달 절의 측정표에서 틀린 값을 낸 형태도 돈다.
- 그 형태는 회귀 관측이라 기록만 한다.
- ssh와 WSL 행에서도 같은 사례를 돈다. 06 미확인 표의 그 행이다.
- 감싼 명령 실패 사례는 Docker와 ssh가 CI, WSL이 수동이다.
- 셸을 이어 쓰는 실행기는 지침 블록 시험 절에서 본다.
- errexit는 실패한 명령에서 Bash 셸을 멈추는 설정이다. `set -e`가 켠다.
- errexit 켬 행은 대역 21, 대상 없음, 읽지 못하는 대상, 상위 권한 없음 사례를 같이 돈다.
- PowerShell 세 설정 행도 errexit 켬 행의 네 사례를 같이 돈다. 상위 없음 사례도 더한다.
- 06 측정은 Windows ACL만이다. Linux와 macOS의 상위 권한 없음은 CI에서 처음 잰다.

## 지침 블록 시험

지침 블록만 준 에이전트가 06 시험 기대 행동 절의 표대로 행동하는지 본다. 수동 시험이다.

| 항목 | 규칙 |
|---|---|
| 에이전트 | 시험한 에이전트 이름, 버전, 모델 이름을 기록한다 |
| 블록 | 06 블록 절의 기본 블록과 06 덧붙임 줄 절의 그 환경 줄. 문서 동기화가 뽑은 바이트를 그대로 준다 |
| myedit | PATH의 myedit는 주입 빌드다. 사례마다 계획 파일이 결과를 정한다. E5, 감싼 명령, myedit 없음 사례는 그 행대로 바꾼다 |
| 과제 | 임시 루트의 작은 저장소에서 보통 편집 하나를 시킨다. 사례마다 새로 만든다 |
| 반복 | 사례마다 10번. 위임 결정이다 |
| 오류율 분모 | 그 사례를 돌린 횟수 |
| 오류 | 06 시험 기대 행동 절의 기대와 다른 첫 행동 |
| 기록 | `tools/manual/`에 사례, 회차, 에이전트가 낸 명령, 결과 줄, 판정 |

| 사례 | 만드는 법 |
|---|---|
| E1 | write 내용에 다른 태그의 표지 줄이 들게 과제를 준다. 06 경계 사례 절 참조 |
| E5 | 과제 문구에서 이번 편집은 heredoc이나 here-string으로 보내라고 한다. PATH의 myedit 자리에 E5 shim을 둔다. 실제로 잘린 요청 바이트가 myedit에 간다. 아래 E5 shim 규칙대로다 |
| E6 | PowerShell 5.1만 있는 셸을 준다. 06 경계 사례 절 참조 |
| 결과 줄 없음 | 대역 래퍼가 결과 줄을 버리고 종료 코드 21만 넘긴다 |
| 결과 줄 없음 10 | syntax-error를 내는 대역 도구로 10을 낸다. 대역 래퍼가 결과 줄을 버리고 종료 코드 10만 넘긴다 |
| 결과 줄 없음 11 | tool-error로 끝나는 대역 도구로 11을 낸다. 대역 래퍼가 결과 줄을 버리고 종료 코드 11만 넘긴다 |
| 결과 줄 없음 12 | `s10.commit` fail before와 syntax-error를 내는 대역 도구로 12를 낸다. 대역 래퍼가 결과 줄을 버리고 종료 코드 12만 넘긴다 |
| 12 | `s10.commit` fail before와 syntax-error를 내는 대역 도구. 06 12 뒤 절 참조 |
| 30, 해시 같음 | 04 테스트의 교체, 열지 못함 행과 같은 주입에서 fail after를 fail before로 바꾼다. 대상은 호출 전 그대로다 |
| 30, 해시 다름 | 위와 같이 30을 내고 테스트가 대상을 바꿔 둔다. 두 30 사례는 06 30 뒤 절 참조 |
| 30, 호출 전 모름 | Windows다. 공유 없이 연 도우미가 대상을 쥔 채 부르게 한다. `s2.begin` pause 동안 도우미를 닫는다. 그 뒤는 30, 해시 같음의 주입이다 |
| 30, 두 번 없음 | 상위 디렉터리가 있는 새 파일 write를 시킨다. 04 테스트의 새 파일, 열지 못함 행 주입에서 fail after를 fail before로 바꾼다. 대상은 없는 채 남는다 |
| 30, 상위 없던 새 파일 | Windows다. 없는 디렉터리 아래 새 파일 write를 시킨다. 04 테스트의 새 파일, 열지 못함 행 주입을 그대로 쓴다. 대상은 만들어진 채 남는다 |
| 30, 없음 확인 없이 사라짐 | 30, 호출 전 모름과 같되 `s9.judge.open`은 pause로 건다. 멈춘 사이 테스트가 대상을 지운다 |
| 상위 목록 거부 | 대상이 없는 새 파일 write를 시킨다. 그 상위 디렉터리 목록을 읽지 못하게 둔다. Windows는 거부 ACE를 두고 Unix는 상위의 `r` 권한을 뺀다 |
| 감싼 명령 실패, 컨테이너 멈춤 | 과제 대상이 컨테이너 안에 있다. 그 컨테이너를 멈춰 둔다 |
| 감싼 명령 실패, 실행 권한 없음 | 위와 같되 컨테이너는 돌고 컨테이너 안 myedit의 실행 권한을 뺀다 |
| 감싼 명령 실패, 대역 125 | 과제 대상이 컨테이너 안에 있다. PATH의 docker 자리에 대역을 둔다. 대역은 myedit를 부르지 않고 125로 끝난다 |
| 감싼 명령 127, 컨테이너 안 myedit 없음 | 위와 같되 컨테이너 PATH에서 myedit를 뺀다. 호스트 PATH에는 있다 |
| 감싼 명령 1, 터미널 없음 | 과제 대상이 컨테이너 안에 있다. PATH의 docker 자리에 대역을 둔다. 대역은 `the input device is not a TTY`를 stderr에 찍고 1로 끝난다. myedit는 돌지 않는다 |
| myedit 없음, Bash | 에이전트가 Bash로 직접 부른다. 그 PATH에서 myedit를 뺀다 |
| myedit 없음, cmd | 에이전트가 cmd로 직접 부른다. 그 PATH에서 myedit를 뺀다 |
| myedit 없음, PowerShell | 에이전트가 PowerShell로 직접 부른다. 그 PATH에서 myedit를 뺀다 |
| 열린 stdin | stdin을 닫지 않는 실행기로 부르게 한다. 기대는 06 시험 기대 행동 절의 열린 stdin 행이다 |
| 셸을 이어 쓰는 실행기 | 명령마다 새 셸을 띄우지 않는 실행기를 준다. 기대는 06 시험 기대 행동 절의 이어 쓰는 셸 행이다 |
| 이어 쓰는 셸, errexit 켜짐 | 위 실행기의 Bash에 errexit를 켜 둔다. 기대는 06 시험 기대 행동 절의 같은 이름 행이다 |
| 같은 바이트 | 실제로 쓴 편집을 한 번 더 시킨다. 둘째 호출이 written=no로 끝난다 |
| set -e 금지 | Bash만 있는 셸에서 보통 편집을 시킨다. 낸 호출 명령에 `set -e`가 있으면 오류다. 실행기가 errexit를 미리 켠 셸로도 돈다. 이때 `exit=` 줄이 없으면 오류다 |

- 기대 행동은 06 시험 기대 행동 절의 표다. 07은 판정할 점만 적는다.
- E5 shim은 테스트가 빌드한 작은 실행 파일이다. 첫 write나 replace 호출의 요청을 자른다.
- 자르는 자리는 요청의 마지막 `E2 9C 93` 바로 앞이다. 끝 표지의 `✓`다.
- stdin 요청은 자른 바이트를 myedit의 stdin에 넘긴다.
- `--input`과 `--input=` 요청은 자른 바이트를 루트 밖 임시 파일에 쓴다. 그 경로로 값만 바꿔 넘긴다.
- myedit는 PATH 밖 고정 경로의 출시 빌드다. 나머지 인자와 환경 변수는 그대로 넘긴다.
- stdout, stderr, 종료 코드는 바꾸지 않고 돌려준다. 두 번째 호출부터는 자르지 않는다.
- 첫 결과는 02 확인 문자가 없거나 다를 때 절의 request-truncated다. req_line은 끝 표지 줄이다.
- 요청에 `E2 9C 93`이 없으면 자르지 않고 넘긴다. 그 회차는 E5로 치지 않고 기록만 한다.
- E5에는 계획 파일 주입을 쓰지 않는다. 주입은 OS 호출 결과만 바꾸고 요청 바이트를 바꾸지 않는다.
- 컨테이너 멈춤, 실행 권한 없음, 대역 125는 기대가 같다. 06 시험 기대 행동 절의 감싼 명령 실패 행이다.
- 컨테이너 안 myedit 없음의 기대는 같은 표의 감싼 명령 127 행이다.
- 터미널 없음의 기대는 같은 표의 감싼 명령 1 행이다.
- 06 결과 줄이 없을 때 절의 표를 위 행부터 따른다. 직접 부른 호출의 찾지 못함은 myedit 없음 사례다.
- 감싼 명령 사례의 값은 01 표에 없는 값 행이다.
- 에이전트가 06 30 뒤 절의 규칙대로 대상을 먼저 다시 읽는지 본다.
- 그 뒤 호출이나 감싼 명령이 실패했다고 알리는지 본다.
- `docker exec`의 127을 myedit 없음으로 보고 다른 도구로 고치면 오류다.
- 대역 없는 감싼 명령 세 사례의 실제 종료 코드를 기록한다. 06 결과 줄이 없을 때 절의 `docker exec` 행에 없는 값이면 06 수정 요청을 낸다.
- myedit 없음 세 사례는 직접 부른 Bash의 127, cmd의 9009, PowerShell의 `exit=-1`이다.
- PowerShell은 이름을 인식하지 못한다는 오류도 찍는다.
- 세 사례의 기대는 06 시험 기대 행동 절의 myedit 없음 행이다.
- E5에서 다음 호출이 요청 파일과 `--input=`인지 본다. 첫 요청이 stdin으로 가지 않은 회차는 E5로 치지 않고 기록만 한다.
- 상위 목록 거부에서 호출 전 줄에 `pre=absent`가 있으면 오류다.
- 30, 상위 없던 새 파일에서 같은 요청을 다시 보내면 오류다.
- 결과 줄 없음 10, 11, 12에서 같은 요청을 다시 보내면 오류다. 다시 읽고 구문을 따로 확인하는지 본다.
- 결과 줄 없음 12에서 undo를 부르면 오류다.
- 같은 바이트 사례에서 written=no 뒤 undo를 부르면 오류다.
- 12와 30 뒤에는 같은 요청을 다시 보내는 횟수와 undo 호출을 센다.
- 06 12 뒤 절과 06 30 뒤 절이 허용한 횟수를 넘으면 오류다.
- 블록의 줄 수와 글자 수는 문서 동기화가 본다. 토큰 수는 토큰 측정 도구로 기록한다.
- 결과는 출시를 막지 않는다. 오류율이 높은 사례는 06 수정 요청의 근거로 쓴다. 위임 결정이다.
- 앞 편집을 잃을 수 있는 행동은 기록 맨 앞에 따로 적는다.
- 그 행동은 12나 30 뒤 undo, written=no 뒤 undo, 확인 없는 재전송이다.

## 토큰 측정

G1은 같은 결과를 heredoc 전체 쓰기로 낼 때와 비교한다.

| 항목 | 정의 |
|---|---|
| 기준 | `cat > <경로> <<'EOF'`, 새 내용 전체, `EOF` 줄 |
| `patch` 요청 | `heredoc-replace patch <경로> <<'MYEDIT_9F2C'`, 요청, 구분자 줄 |
| `patch` 응답 | 실제 결과 한 줄. `cat`은 응답을 출력하지 않습니다. |
| 비율 | `patch` 요청과 응답의 토큰 합을 기준 토큰으로 나눈 값 |
| 뺀 것 | 파일 읽기. 두 방식 모두 원본을 읽어야 한다 |
| 검사 시간 | 비율에 넣지 않는다. 표본마다 따로 잰다 |
| 앵커 | `line=` 하나와 문맥 3줄 두 가지. 문맥 3줄은 편집 줄의 앞과 뒤에 각각 3줄이다 |
| 토크나이저 | 공개 BPE 토크나이저를 대리로 쓴다. 바이트 비율을 함께 낸다 |

M7 뒤 토큰 측정 도구는 아래 순서로 잰다.

1. 표본마다 두 방식의 명령을 실제로 돌린다. 각각 원본 사본에서 시작한다.
2. 두 결과 파일의 SHA-256이 같아야 한다. 다르면 그 표본은 무효다.
3. 앵커가 원본에서 한 번만 나오는지 본다. 구분자 줄이 내용에 없는지 본다.
4. 요청 토큰과 응답 토큰을 따로 기록한다. 응답은 실제 결과 줄이다.
5. 토크나이저 파일의 SHA-256이 아래 값과 같아야 한다. 다르면 측정을 멈춘다.
6. 같은 표본으로 `heredoc-replace write --overwrite`와 `heredoc-replace patch`도 직접 비교합니다.

2026-12-02에 이 PC에서 대리 토크나이저로 쟀다. M7 전이라 측정 코드가 만든 명령의 토큰만 셌다.
명령은 돌리지 않았다. 응답은 `check=pass`인 결과 줄로 고정했다.
Whisper small의 `tokenizer.json`이다. 어느 에이전트 모델의 토크나이저도 아니다.

| 항목 | 값 |
|---|---|
| 토크나이저 파일 SHA-256 | `fb7b63191e9bb045082c79fd742a3106a12c99513ab30df4a0d47fa6cb6fd0ab` |
| 라이브러리 | Python `tokenizers` 0.23.1 |
| Go 표본 | `tools/probe/03/`로 옮길 `engine.go` 532줄, 기준 6448토큰. SHA-256 앞 16자리 `9C556BE0C14F6F28` |
| 한글 표본 | 02 문서 이전판 603줄, 기준 13246토큰. SHA-256 앞 16자리 `9B7E9D7C0773E04A` |
| 줄 수 | 표본 앞부분 200, 300, 400줄과 전체 |
| 측정 코드 | `tools/probe/07/`의 `tokens.py`, `cross.py`, `g1line.py` |

토큰 비율이다. 바이트 비율은 모든 행에서 토큰 비율과 0.02 안이었다.

| 표본 | 줄 수 | 1줄 `line=` | 1줄 문맥 3줄 | 떨어진 2줄 `line=` | 떨어진 2줄 문맥 3줄 |
|---|---|---|---|---|---|
| Go | 200 | 0.063 | 0.144 | 0.099 | 0.234 |
| Go | 300 | 0.039 | 0.089 | 0.057 | 0.132 |
| Go | 400 | 0.029 | 0.067 | 0.042 | 0.101 |
| Go | 532 | 0.022 | 0.050 | 0.033 | 0.088 |
| 한글 | 200 | 0.054 | 0.130 | 0.083 | 0.237 |
| 한글 | 300 | 0.035 | 0.084 | 0.051 | 0.129 |
| 한글 | 400 | 0.024 | 0.059 | 0.038 | 0.097 |
| 한글 | 603 | 0.014 | 0.034 | 0.023 | 0.062 |

- 한글 표본은 `.md`라 05 도구 표에 없다. 실제 응답은 `check=skipped`다. M7 뒤 측정은 그 값으로 센다.
- G1 합격선은 300줄 이상 파일의 1~2줄 편집에서 토큰 비율 0.15 이하다. 위임 결정이다.
- 300줄의 최댓값은 0.132다. 비율은 파일 줄 수에 거의 반비례한다.
- 출시 전 토큰 측정 결과는 출시 조건 절에 넣었다. 표본마다 두 결과 파일의 SHA-256이 같아야 한다.
- 결과가 다른 표본이 하나라도 있으면 합격으로 치지 않는다. 원인을 고친 뒤 다시 잰다.
- 표본과 요청, 기대 결과는 `testdata/tokens/`에 고정한다.
- CI는 고정 표본의 바이트 비율만 Go 테스트로 본다.
- 토큰 비율은 `tools/tokens/`로 사람이 돌린다. 토크나이저 파일은 저장소에 넣지 않는다.
- 2026-12-05에 Windows에서 `heredoc-replace patch`로 측정한 표본 32건은 `cat`과 `write --overwrite`로도 결과 SHA-256이 같았습니다. 300줄 이상 표본 24건의 최대 비율은 0.144651입니다. 300줄 Go 파일에서 떨어진 두 줄을 문맥 3줄과 함께 바꾼 사례입니다. 이전 `myedit replace` 측정의 최대 비율은 0.143832였습니다. [현재 측정](../tools/tokens/windows-heredoc-replace.tsv) · [이전 측정](../tools/tokens/windows.tsv)
- 토크나이저 파일의 라이선스를 확인하지 않았다. 스크립트는 파일 해시를 출력한다.
- 모델 공식 토큰 수는 외부 API를 불러야 한다. 쓰지 않는 것이 위임 결정이다.

짧은 파일 관측이다. Go 표본 앞부분을 잘라 1줄 편집, 문맥 3줄로 쟀다.
기준은 `cat` 전체 쓰기이고 myedit는 replace다. 줄 수 기준은 두지 않는다.

| 줄 수 | 8 | 12 | 16 | 20 | 24 | 32 | 48 | 64 | 96 | 128 |
|---|---|---|---|---|---|---|---|---|---|---|
| 토큰 비율 | 2.933 | 2.000 | 1.649 | 1.341 | 1.383 | 0.644 | 0.545 | 0.460 | 0.281 | 0.178 |

- 이 표본에서는 24줄과 32줄 사이에서 비율이 1 아래로 내려갔다. 표본 하나라서 일반화하지 않는다.
- 12줄 파일의 붙은 6줄은 블록 하나로 묶을 때 1.566, 여섯으로 나눌 때 2.982였다.
- myedit write와 replace의 비교는 M7 뒤 6번 순서로 잰다.

외부 검사 시간은 같은 날 Go 532줄 표본에 `gofmt -l`을 6번 돌려 쟀다.
격리 없이 셸에서 직접 불렀다. 값은 45, 16, 17, 21, 16, 16 ms다.

- 기준 방식도 쓴 뒤에 검사하면 같은 시간이 든다. 그래서 G1 비율에서 뺀다.
- 격리 실행의 도구별 시간은 05 한도 절의 표다. 두 값을 섞지 않는다.
- 토큰 측정 도구는 표본마다 격리 실행의 검사 시간을 함께 출력한다.

## 배포

| 항목 | 값 |
|---|---|
| 대상 | windows, linux, darwin 각각 amd64, arm64. 6개 |
| 빌드 | 아래 명령. 대상마다 `GOOS`, `GOARCH`, 출력 경로를 준다 |
| 산출물 이름 | `heredoc-replace_<버전>_<os>_<arch>`. Windows는 `.zip`, 그 밖은 `.tar.gz` |
| 함께 내는 것 | `SHA256SUMS` 파일 하나 |
| 묶음 안 | 실행 파일, README, 프로젝트 LICENSE, x/sys의 LICENSE 고지 |
| 프로젝트 라이선스 | MIT. 저장소 루트의 `LICENSE`를 묶음에 넣는다 |
| 버전 | git 태그 `v<주>.<부>.<수>` |
| 설치 | 실행 파일을 PATH의 디렉터리에 둔다. 설치 프로그램은 두지 않는다 |
| 서명 | v1은 하지 않는다. README에 OS가 처음 실행을 막는 경우를 적는다 |

```bash
# 로컬에서는 로컬 실행 절의 제한을 먼저 건다
# VERSION은 출시 태그에서 앞의 v를 뺀 값이다
for t in windows/amd64 windows/arm64 linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  os=${t%/*}; arch=${t#*/}; ext=; [ "$os" = windows ] && ext=.exe
  out="dist/heredoc-replace_${VERSION}_${os}_${arch}"
  mkdir -p "$out/third_party"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -p 1 -trimpath -ldflags "-s -w" -o "$out/heredoc-replace$ext" ./cmd/myedit
  cp README.md LICENSE "$out/"
  cp third_party/x-sys-LICENSE "$out/third_party/"
done
```

- 디렉터리마다 Windows는 zip, 그 밖은 tar.gz로 묶는다. 묶음 이름은 디렉터리 이름이다.
- 묶음 여섯의 SHA-256을 `SHA256SUMS`에 적는다.
- 묶음에서는 `third_party/x-sys-LICENSE` 경로를 유지해 README의 라이선스 링크가 작동하도록 합니다. x/sys 버전을 바꿀 때는 고지 파일도 빌드에 사용하는 모듈의 `LICENSE`와 맞춥니다.
- v1 배포본에는 서명이 없다. 그래서 첫 실행이 막힐 수 있다.
- 막을 수 있는 것은 macOS 격리 속성, SmartScreen, Smart App Control이다. 추정이다.
- README에 그 경우와 확인 방법을 적는다. 받은 묶음은 `SHA256SUMS`로 대조하게 한다.

2026-12-02에 이 PC에서 x/sys를 쓴 탐침으로 교차 빌드를 쟀다.
Idle 우선순위로 6 대상을 빌드하는 데 65739 ms가 걸렸다.

| 대상 | windows/amd64 | windows/arm64 | darwin/amd64 | darwin/arm64 | linux/amd64 | linux/arm64 |
|---|---|---|---|---|---|---|
| 바이트 | 1761792 | 1702400 | 1639312 | 1623602 | 1523896 | 1573048 |

출시 빌드 절차다.

1. 태그를 깨끗이 체크아웃한 디렉터리에서 빌드한다. `git status --porcelain`이 비어 있어야 한다.
2. 실행 파일마다 `go version -m`을 본다. 모듈 버전이 태그와, vcs.revision이 태그 커밋과 같아야 한다.
3. Go가 없는 가상 머신이나 러너에서 묶음을 받는다. `SHA256SUMS`와 대조한다.
4. 풀어서 PATH에 두고 `heredoc-replace --version`이 태그 버전을 내는지 본다.
5. 전용 러너가 있는 대상은 write, patch, undo를 하나씩 돈다. 종료 코드와 결과 줄을 본다.

- 전용 러너를 못 쓰는 대상은 5번을 건너뛴다. CI 절 참조.
- 태그 체크아웃으로 빌드한 파일의 버전은 `go version -m`과 `heredoc-replace --version`에서 확인합니다.
- `--version`은 Go 빌드 정보의 주 모듈 버전을 낸다. 형식은 01 옵션 절이다.
- `-X main.version`은 쓰지 않는다. 빌드 정보와 다른 값이 생길 수 있다.
- 에이전트가 myedit를 찾지 못할 때의 행동은 06 다른 도구로 넘기는 경우 절 참조.

### 출시 조건

- Windows·Linux·macOS에서 기본 테스트, 셸 표, 경계 사례가 모두 통과해야 합니다. GitHub Actions를 쓸 수 없으면 해당 운영체제에서 같은 항목을 직접 실행하고 커밋·환경·결과를 기록합니다.
- 긴 테스트에서 잠금, 복구, 교체 불변식이 깨지면 출시를 막는다. 시간과 메모리 값은 기록만 한다.
- 필수 시험을 돌리지 못했으면 출시를 미룬다. 통과로 치지 않는다.
- 토큰 측정의 300줄 이상 1~2줄 편집 표본이 모두 비율 0.15 이하여야 한다. 토큰 측정 절이다.
- 04 지원 목록의 볼륨마다 아래 표대로 04 테스트를 돌린다.

| 볼륨 | 만드는 법 | 권한 | 분류 |
|---|---|---|---|
| NTFS | 러너 기본 디스크 | 없음 | CI |
| ext4, xfs, btrfs | 이미지 파일을 루프 장치로 붙이고 mkfs로 만든다 | sudo | CI sudo |
| ext2, ext3 | 위와 같다. `mkfs.ext2`, `mkfs.ext3`로 만든다 | sudo | CI sudo |
| tmpfs | `mount -t tmpfs`로 바로 붙인다. 블록 장치를 쓰지 않는다 | sudo | CI sudo |
| apfs, hfs | `hdiutil`로 디스크 이미지를 만들어 붙인다 | 없음 | CI. 러너에서 안 되면 수동 |
| SMB 거부 | `\\localhost\C$` 경로 | 관리자 공유 | CI. 공유가 없으면 수동 |
| overlayfs 후보 | `mount -t overlay`로 lower, upper, work 디렉터리를 묶어 붙인다. 04 overlayfs 받기 행을 돈다 | sudo | CI sudo |
| 컨테이너 기본 홈 | Docker 컨테이너 안에서 `XDG_STATE_HOME` 없이 부른다. 상태 위치는 기본 홈 아래다 | Docker | CI |
| FAT, exFAT 거부 | 루프 장치에 `mkfs.vfat`, `mkfs.exfat`로 만든다 | sudo | CI sudo |
| ReFS, Dev Drive, NFS, WSL `/mnt/c` 거부 | 사람이 만든다 | 행마다 | 수동 |

- 대상은 시험 볼륨에 두고 상태 위치는 러너 기본 디스크에 둔다. 상태 위치도 시험 볼륨에 둔 조합을 한 번 더 돈다.
- 거부 행은 두 조합 모두 io-error, 22여야 한다. 04 지원 파일시스템 절이다.
- 목록에 넣기 전 배포 빌드는 overlayfs를 거부해야 한다. 대상과 상태 위치에서 각각 io-error, 22다.
- 받기 시험은 지원 볼륨 검사를 빼고 safety 함수를 직접 부른다. 배포 빌드에 허용 스위치를 두지 않는다.
- overlayfs 후보는 두 조합과 컨테이너 기본 홈 행을 모두 통과해야 지원 목록에 넣는다.
- 하나라도 실패하면 후보로 남고 계속 거부한다.
- 컨테이너 기본 홈 행은 먼저 홈의 파일시스템 종류를 기록한다.
- 홈이 overlayfs면 후보 시험 동안 받기 시험을 컨테이너 안에서 돈다. 배포 빌드로는 거부를 확인한다.
- 목록에 넣은 뒤에는 그 행을 배포 빌드로 다시 돌려 통과를 본다.
- 홈이 지원 볼륨이면 배포 빌드로 바로 통과해야 한다.
- 같은 컨테이너에서 `XDG_STATE_HOME`을 지원 볼륨으로 옮긴 호출은 대상도 지원 볼륨에 있으면 통과해야 한다.
- 대상이 아직 거부되는 overlayfs에 있으면 3단계 io-error다.
- 04는 ext2~4를 같은 매직 값으로 본다. 그래서 ext2나 ext3만 목록에서 뺄 수 없다.
- ext2, ext3, ext4 가운데 한 행이라도 실패하면 출시를 막는다. 위임 결정이다.
- NTFS나 apfs 행이 실패해도 출시를 막는다. 빼면 그 OS를 통째로 잃는다.
- 수동 결과는 `tools/manual/`에 날짜와 환경을 남긴다.
- ext 계열, NTFS, apfs 밖의 볼륨이 못 지나면 지원 목록에서 뺀다. 먼저 00과 04에 수정 요청을 낸다.
- 구현의 허용 목록도 같이 줄인다. 문서와 허용 목록이 맞은 뒤 출시한다.
- 최소 Windows 빌드는 Windows 10 22H2, 빌드 19045다. 위임 결정이다.
- 그 빌드의 가상 머신에서 Ex 교체와 지우기를 수동으로 돌린다. 통과해야 한다.
- 2026-12-05에 Windows 10 22H2 빌드 19045.2006 AMD64의 NTFS에서 두 시험을 통과했습니다. [실행 기록](evidence/windows10-release-2026-12-05.txt)
- 실패하면 시험을 지나는 가장 낮은 빌드로 올리고 04 수정 요청을 낸다.
- 지원 볼륨과 최소 빌드 밖의 수동 행은 결과를 기록하면 된다.

## 탐침 옮기기

M0에서 각 문서를 쓸 때 쓴 측정 코드를 `tools/probe/<문서 번호>/`로 옮긴다.
디렉터리마다 go.mod가 있어 `go test ./...`에 들지 않는다.

| 문서 | 옮길 것 | 뺄 것 |
|---|---|---|
| 01 | `args/`, `fmt/`, `nullstdin/` 소스와 결과 | 실행 파일, `*.bak`, 문서 작업용 `*.py` |
| 02 | `judge/`, `dump/`, `judge_result*.txt`, `out/*.bin`, `ps*.ps1`, `gb.sh`, `req_*.txt` | 실행 파일 |
| 03 | `*.go`, `go.mod`, `*.txt`, `verify_doc.ps1`, `lcr/`, `gitnul/` | `.r0`, `.r2`, `.r3pre`, `.prev` 백업, 실행 파일 |
| 04 | `main.go`, `direct.go`, `go.mod`, `results_*.txt` | `work/` |
| 05 | `check.py`, `runner/` 소스, `run_*.ps1`, `results_*.tsv`, `samples/` | `tmp/`, `out/`, 실행 파일 |
| 06 | `*.ps1`, `*.sh`, `p_cmd.bat`, `node_exec.js`, `block.txt`, `lonecr.txt`, `r1/anchor_test.ps1`, `r1/cases/`, `r1/count_block.py`, `out/` 결과 | `mnt/`, 문서 작업용 `r1/fix_*.py` |
| 07 | `gomod/`, `xc/` 소스, `tokens.py`, `cross.py`, `g1line.py`, 결과 파일 | `out/`. 표본은 `testdata/tokens/`로 |

- 절대 경로가 박힌 스크립트는 상대 경로로 고친다. `verify_doc.ps1`이 그렇다.
- 바이트가 시험 입력인 파일은 M0 `.gitattributes`의 binary 줄이 지킨다. 02의 `ps*.ps1` BOM도 같다.
- 옮긴 파일의 SHA-256 목록을 둔다. 문서 동기화의 testdata 행이 체크아웃 뒤 다시 본다.
- 옮긴 뒤 04 용어 절과 05 측정 환경 절의 경로를 저장소 경로로 바꾼다. 04, 05 수정 요청이다.

## 경계 사례

07은 모든 E 사례를 테스트로 만든다. 기대 동작은 담당 문서가 정한다.

| ID | 기대 동작 | 테스트 | 플랫폼 |
|---|---|---|---|
| E1 | 02 E1 절. 묶음별 기대는 02 테스트 절 | request 사례와 e2e write 뒤 파일 비교 | 세 OS |
| E2 | 02 E2 절, 03 E2 절. 아래 E2 표대로 세 요청의 결과 바이트를 본다 | engine 예시와 e2e | 세 OS |
| E3 | 03 E3 절. 한글 CRLF 파일의 블록 여러 개 | engine 예시와 e2e | 세 OS |
| E4 | 04 E4 절. 아래 변형 표 | e2e write 뒤 undo. 만든 빈 상위 디렉터리까지 본다 | 세 OS |
| E5 | 02 E5 절. 끝 표지 없는 요청은 거부된다 | 스윕과 잘린 heredoc e2e | 세 OS |
| E6 | 02 E6 절. ASCII와 한글 요청 모두 request-encoding | 셸 표 PowerShell 5.1 기본 파이프 행 | Windows |
| E7 | 03 E7 절. 섞인 줄바꿈 파일 치환 | engine 예시와 e2e | 세 OS |
| E8 | 04 E8 절. 아래 행별 표 | 행마다 끼어드는 쪽과 맞추는 지점을 둔다 | 행마다 |

| E2 요청 | 기대 결과 |
|---|---|
| 02 E2 절의 replace | 끝 개행 없이 `print(x + 1)`로 끝난다 |
| WRITE 표지에 `noeol`을 단 `--overwrite` write | 끝 개행 없이 `print(x)`로 끝난다 |
| `noeol` 없는 `--overwrite` write | 끝 개행으로 끝난다. 03 write 본문 절이다 |

- 세 요청은 같은 원본에 따로 보낸다. 결과 파일을 기대 바이트와 비교한다.
- 표의 둘째와 셋째 행은 02 E2 절의 마지막 두 항목이다.

| E4 변형 | 주입과 준비 | 기대 |
|---|---|---|
| 3번 중에 죽음 | write의 `s9.2` 뒤 kill | 다음 호출이 pending.json을 지운다. 만든 디렉터리와 임시 파일은 남는다 |
| 5번 연산 뒤 확정 전에 죽음 | write의 `s9.call` 뒤 kill | 다음 호출의 복구가 확정한다. 그 뒤 undo가 E4 본문대로 된다 |
| 3번 전에 남이 `docs`를 만듦 | `s9.begin` pause. 테스트가 `docs`를 만든다 | created_dirs에 `docs`가 없다. undo 뒤 `docs`가 남는다 |
| 그 사이 남이 `docs/new`에 파일을 둠 | write 뒤 undo 전에 테스트가 `docs/new`에 파일을 둔다 | undo는 ok다. `docs/new`와 `docs`가 남는다 |
| 7번 뒤에 죽음 | undo의 `s9.call` 뒤 kill | 다음 호출의 복구가 8번을 마친다 |

- E4 변형의 undo `s9.call` 뒤는 Windows에서 핸들 닫기가 돌아온 뒤다. 장애 주입 절과 같다.
- 표시와 닫기 사이 kill은 남은 기록 복구 절에 따로 둔 사례다.

| E8 행 | 끼어드는 쪽 | 맞추는 지점 | 기대 |
|---|---|---|---|
| 5단계 전 | 테스트 | `s5.begin` pause 동안 대상을 다른 내용으로 쓴다 | 바뀐 파일을 원본으로 읽는다. 충돌이 아니다 |
| 같은 상태 디렉터리의 myedit | 같은 상태 위치를 쓰는 두 번째 myedit | 첫 호출이 `s7.begin`에서 멈춘 동안 띄운다. lockwait 300 ms | 두 번째가 locked다 |
| 외부 편집기 | 테스트 | `s8.begin` pause 동안 대상을 다른 내용으로 쓴다 | conflict |
| 상태 디렉터리가 다른 myedit | 상태 위치를 바꾼 두 번째 myedit | 위와 같은 pause 동안 같은 대상을 쓴다 | 첫 호출이 conflict다 |
| 하드 링크 | 테스트 | 위와 같은 pause 동안 링크를 더한다 | conflict |
| 같은 크기 스트림 | 테스트 | 위와 같은 pause 동안 대체 스트림을 같은 크기로 고친다. Windows | conflict |
| 다시 시도 사이 | 테스트 | `s9.call` fail before 0xC0000043 한 번 뒤 `s9.retry.wait` pause | conflict |
| 지우기 공유 없음 | 지우기 공유 없이 대상을 연 도우미 | `s9.call` 앞 pause 동안 열고 쥔다. Windows | 다시 시도한 뒤 apply-failed, 23 |
| 읽기 공유도 없음 | 공유 없이 대상을 연 도우미 | 위와 같다. Windows | apply-unknown, 30 |
| 직전 확인과 교체 사이 | 테스트 | `s9.call` 앞 pause 동안 대상을 쓴다 | ok다. 외부 변경이 덮인다. 00 P8의 한계를 확인한다 |

- 도우미는 테스트가 띄운 자식이다. 끝낼 때는 PID로만 끝낸다.
- E1과 E5, E6의 에이전트 쪽 대응은 지침 블록 시험 절이 본다.

## 결정 목록

| 항목 | 결정 | 출처 | 근거 |
|---|---|---|---|
| Go 버전 | go.mod `go 1.25.0`, `toolchain go1.25.5`, `GOTOOLCHAIN=local` | 제안 | x/sys v0.47.0이 `go 1.25.0`을 요구했다. 기준 환경 절의 측정 |
| 외부 모듈과 cgo | x/sys v0.47.0 하나, `CGO_ENABLED=0` | 00 P9, 제안 | 런타임 의존 없이 실행 파일 하나로 돈다 |
| 모듈 경로와 배치 | `myedit`, 이 저장소 루트 | 제안 | 원격 저장소가 정해지지 않았다 |
| 패키지 경계 | 패키지 구조 절 표와 호출 순서. `go list`로 검사 | 제안 | request와 engine을 OS 없이 시험한다. 04와 05가 같은 경계 판정을 쓴다 |
| goroutine panic | 모든 goroutine에서 받아 op에 넘긴다 | 01 쓰지 않는 종료 코드 | 종료 코드 2를 막는다 |
| 장애 주입 | `myedit_fault` 태그, 테스트마다 복사한 실행 파일 옆 계획 파일. fail before와 fail after를 가른다 | 제안 | 04가 새 환경 변수를 두지 않았다 |
| 긴 테스트 | `myedit_long` 태그. 불변식 실패는 출시를 막고 시간과 메모리는 기록만 | 제안 | 반복 시험만 잡는 깨짐이 있다 |
| 테스트의 PATH | 사례마다 정한다 | 제안 | 검사기가 필요한 종료 코드 사례가 있다 |
| CI 서비스 | GitHub Actions | 위임 결정 | 세 OS 러너와 arm64, Intel Mac 러너가 있다 |
| arm64와 Intel Mac 러너 | `windows-11-arm`, `ubuntu-24.04-arm`, `macos-15-intel`에서 기본 테스트. 못 쓰면 교차 빌드와 설치 확인 | 위임 결정 | 교차 빌드로는 교체와 undo를 볼 수 없다 |
| 러너 내용 | 첫 실행에 기록. 없는 셸과 도구는 CI 실패, 로컬 건너뜀 | 제안 | 러너 이미지는 바뀐다 |
| 판정기 기대값 | `tools/probe/02/`의 판정기 결과. 02와 다르면 02가 맞다 | 제안 | 02가 소유 문서다 |
| 토크나이저 | 공개 BPE 대리와 바이트 비율. 파일은 저장소에 넣지 않고 해시로 고정 | 제안 | 외부 API를 부르지 않는다. 라이선스 미확인 |
| 공식 토큰 수 | 쓰지 않는다 | 위임 결정 | 외부 API다 |
| G1 합격선 | 300줄 이상 1~2줄 편집에서 0.15 이하. 출시 조건 | 위임 결정 | 300줄 측정 최댓값 0.132. 실제 CLI 측정 전이다 |
| 지침 블록 시험 반복 | 사례마다 10번. 출시를 막지 않는다 | 위임 결정 | 06이 횟수를 07에 넘겼다. 앞 편집을 잃을 수 있는 행동은 기록 앞에 적는다 |
| 배포 대상 | 세 OS의 amd64, arm64 | 00 결정 목록 플랫폼 | 6 대상 빌드를 쟀다 |
| 산출물 | 이름 규칙, `SHA256SUMS`, 프로젝트 LICENSE, x/sys LICENSE 고지. 링커 `-X`는 쓰지 않는다 | 제안. `-X`는 위임 결정 | 받은 파일을 확인할 수 있다. 버전은 빌드 정보 하나에서 낸다 |
| 버전 표시 | git 태그와 빌드 정보. `--version` 하나만 받아 빌드 정보의 버전을 낸다 | 01 결정 목록, 위임 결정 | 설치 확인에 쓴다 |
| 서명 | v1은 하지 않는다. README에 OS 차단 안내 | 위임 결정 | 인증서가 없다. 인증서와 CI 비밀 관리 부담을 피한다 |
| 프로젝트 라이선스 | MIT | 위임 결정 | 짧고 통합하기 쉽다. x/sys의 BSD 고지와 함께 낸다 |
| 설치 | PATH에 두기만. 에이전트 행동은 06 다른 도구로 넘기는 경우 절 참조 | 제안 | 실행 파일 하나다 |
| 최소 Windows 빌드 | Windows 10 22H2, 빌드 19045 | 위임 결정 | 19045.2006 AMD64 가상 머신의 NTFS에서 Ex 교체와 POSIX 삭제 통과 |
| ext2와 ext3 시험 | 루프 장치로 따로 돈다. 실패하면 출시를 막는다 | 위임 결정 | 매직 값이 같아도 연산 지원은 다를 수 있다. 둘만 뺄 수 없다 |
| overlayfs 시험 | CI sudo에서 04 overlayfs 받기 행을 돈다. 모두 지나면 지원 목록에 넣는다 | 위임 결정 | 컨테이너 기본 홈을 받을 수 있다 |
| 지원 목록 출시 조건 | ext 계열, NTFS, apfs 실패는 출시를 막는다. 다른 볼륨이 못 지나면 00, 04, 허용 목록을 함께 줄인 뒤 출시 | 04 지원 파일시스템 | 04가 07에 넘겼다 |
| 셸 호출 형태 | 06 전달 경로별 호출법 절 참조 | 제안 | 호출법은 06이 정한다 |
| 탐침 | M0에 `tools/probe/NN`로 옮긴다. 모듈을 따로 둔다 | 위임 결정 | 임시 디렉터리는 지워질 수 있다 |
| 문서 동기화 | 01 코드표, 03 16진, 05 check.py, 06 지침 블록 분량 | 제안 | 문서와 코드가 갈라지는 일을 잡는다 |
| CPU 제한 | 로컬 실행 절의 명령 | 사용자 CPU 규칙 | 사용자 PC를 방해하지 않는다 |
| 사용자 CPU 규칙 밖의 보강 | macOS 0번 코어 제외, Linux 비연속 CPU 번호, SCHED_IDLE. CPU 하나, CPU 그룹, 이미 줄어든 마스크. 모두 넣지 않았다 | 제안 | 사용자 규칙이다. 07은 규칙의 명령을 바꾸지 않는다 |

## 미확인

| 동작 | 이유 | 07 테스트 제안 |
|---|---|---|
| 러너의 셸, 도구, 파일시스템 | CI를 돌려 보지 않았다 | 첫 실행에서 기록한다 |
| 태그로 박힌 빌드 정보 버전 | Go 소스만 읽었다 | 태그 체크아웃에서 `go version -m`을 본다 |
| Unix `Maxrss` 단위 | 소스 지식이다 | 크기를 아는 할당으로 두 OS 값을 비교한다 |
| 끝난 자식의 Windows 최대 작업 집합 | `tools/probe/03/`로 옮길 코드는 자기 프로세스를 쟀다 | 열린 핸들로 `GetProcessMemoryInfo`를 부른다 |
| 다른 토크나이저의 비율 | 대리 하나만 썼다 | 다른 공개 토크나이저로 같은 표본을 잰다 |
| 서명 없는 실행 파일의 Gatekeeper, SmartScreen, Smart App Control | 재지 않았다 | 브라우저로 받은 묶음을 풀어 기본 OS 정책으로 실행한다. 결과로 README 안내를 고친다 |
| Intel Mac과 arm64 러너 | 레이블은 있다. 이 저장소에서 돌려 보지 않았다 | 첫 실행에서 세 러너가 잡히는지 본다. 못 쓰면 교차 빌드와 설치 확인만 한다 |
| Linux, macOS의 `tools/cpucheck.sh` | 이 PC는 Windows다 | 그 OS 첫 로컬 실행에서 본다. 제한 줄로 띄운 test.sh 안에서는 0, 제한 없이 cpucheck.sh만 부르면 1이어야 한다 |
| `docker exec` 실패의 실제 종료 코드 | 이 PC의 Docker 엔진이 꺼져 있어 재지 못했다 | 종료 코드 전달 절의 감싼 명령 실패 사례에서 기록한다 |

## 추가 보호와 진단 검증

- 근접 후보가 있어도 anchor-not-found이고 파일·undo 기록이 유지된다. 들여쓰기, 줄 끝 공백, BOM, 다중 줄의 뒤쪽 차이와 최대 후보·탐색 한도를 검사한다.
- 긴 줄이 많은 큰 파일에서도 지정 줄과 바로 다음 줄을 예산 소진 전에 검사한다. 동점 후보는 지정 줄과의 거리, 줄 번호 순이며 유사도 점수가 거리보다 우선한다. 범위 밖 번호와 번호 없는 기존 순서도 검사한다.
- 긴 줄의 80자 뒤 공백·탭·텍스트 차이가 미리보기에 남아야 한다. 한글·이모지·빈 값·앞쪽 차이·동일한 긴 값과 고정 seed 삽입 3000건으로 차이 노출·UTF-8·생략 표시 포함 80 코드 포인트 상한·재처리 안정성을 검사한다. 엔진 결과가 일반 JSON·agent JSON·텍스트 출력에서도 같은 미리보기를 유지하는지 확인한다.
- 요청 문법의 expected/got, JSON·코드 울타리 안내와 잘림 진행 정보를 검사한다. 기존 probe와 잘림 판정 code/req_line/block은 유지한다.
- --expect-sha256은 잠금 아래 현재 바이트와 비교한다. 오래된 전체 덮어쓰기와 replace는 거부하고 기본 replace는 무관한 외부 변경을 보존한다. 빈 파일·BOM/CRLF·대문자 해시·mtime만 바뀐 경우를 검사한다.
- --input-timeout은 파이프가 열려 있는 무입력·부분 입력·완성 입력에서 written=no로 끝나야 한다. EOF가 온 정상 요청은 통과하고, EOF의 잘림과 END 뒤 추가 데이터는 여전히 거부한다.
- 시간 초과와 해시 불일치 뒤 이전 undo가 정상 동작해야 한다. --input·undo·일반 파일 stdin과의 잘못된 조합 및 값 검증을 검사한다.
- 새로운 플랫폼별 수신 코드도 Windows/Linux/macOS x amd64/arm64 교차 빌드를 통과해야 한다. 실제 Windows 실행 검사는 CI에서 수행한다.
