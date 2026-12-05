# macOS 출시 전 재검증 — 2026-12-05

**이름 변경과 `patch` 명령이 반영된 `51f0c1c`에서 macOS ARM64 로컬 검증을 통과했다.** 테스트 캐시를 사용하지 않고 전체 기본 시험, 장시간 시험, 파일시스템 시험을 다시 실행했다. 제품 소스 수정은 필요하지 않았다. 세부 실행 명령·버전·측정값·바이너리 해시는 [검증 JSON](evidence/macos-release-2026-12-05.json)에 기록했다.

실행 환경은 macOS 26.4(25E246), ARM64, Go 1.25.5다. Python 3.13.14, Node 24.22.3·20.16.0, TypeScript 5.9.3·7.0.2·5.5.4, PowerShell 7.7.0을 저장소의 ignored `build/` 아래에 준비했다. Node와 PowerShell 배포 파일의 SHA-256을 공식 배포 체크섬과 대조했다. 기존 전역 실행 파일은 교체하지 않았다. bash는 3.2.57, zsh는 5.9다.

| 검사 | 결과 |
|---|---|
| 전체 빌드·Go 타입 검사 | 통과 |
| `go vet -p 1 ./...` | 통과 |
| 루트 모듈 Go 파일 113개의 `gofmt` | 통과 |
| 전체 기본 테스트, `-count=1` | 테스트가 있는 12개 패키지 통과, 113.393초 |
| 셸 입력 전달 | zsh·bash·PowerShell의 입력 파일·리디렉션·heredoc/here-string 경로, 112개 말단 사례 통과 |
| 셸 종료 코드 전달 | 0·21·30의 12개 말단 사례 통과 |
| 검사기 버전별 분류 | TS 7 정상·구문 오류, 구형 TS의 tool-error, 구형 Node ESM 오류 4개 통과 |
| 이름 변경 회귀 | `patch`와 `replace` 별칭 2개 통과 |
| 고정 편집 표본 | 32개 결과 파일의 기대 SHA-256과 일치 |
| `myedit_long` 장시간 시험 | 잠금 대기·엔진 경계/자원·동시 교체 가시성 모두 통과, 37.773초 |
| APFS·HFS+ 디스크 이미지 | 각 파일시스템의 대상/상태 위치 조합 4개 모두 write·undo 통과 |
| 새 실행 파일 직접 사용 | 도움말·버전·`write → patch → undo → replace → undo` 및 JSON 결과·파일 바이트 확인 |
| 6개 OS/아키텍처 교차 빌드 | Darwin·Linux·Windows × ARM64·AMD64 통과 |
| Intel 바이너리 보조 확인 | Rosetta에서 `--version` 실행 통과 |

기본 시험의 최상위 테스트는 83개 통과, 1개 건너뜀이었다. 부모와 하위 테스트를 함께 세면 통과 노드는 1,021개이며, 독립 표본 1,021개라는 뜻은 아니다. 건너뛴 노드는 `TestWindowsSharingRetries`와 `TestPanicOutcome/retry` 두 개로 모두 Windows 전용이다. 이전에 준비되지 않았던 검사기 버전별 시험과 PowerShell 전달 시험은 이번에는 실제 도구로 실행했다. `internal/fault`, `internal/op`에는 테스트 파일이 없으며 별도 테스트 통과로 세지 않았다.

장시간 동시 교체 시험은 1,000회 교체 중 읽기 21,279회를 관측했고, 파일 부재 0회·잘못된 내용 0회였다. 기본 잠금 대기는 10,427ms를 기록했다. 엔진 자원 시험은 6개 사례를 각 5회 실행했다. 시간·메모리 측정값은 JSON에 보관했으며, 문서의 정책대로 성능 합격선을 새로 만들지 않았다.

APFS와 HFS+는 각각 128MB 디스크 이미지를 만들고 대상 위치와 상태 위치를 바꾸어 실행했다. 이미지 해제와 임시 파일 정리까지 성공했고 `manual_required`는 없었다. 이 결과의 범위는 저장소 CI 볼륨 스크립트가 수행하는 write와 undo 삭제 검사다. 각 이미지 위에서 안전성 명세의 모든 사례를 반복한 결과로 확대 해석하지 않는다.

검증은 `nice=19`, `GOMAXPROCS=1`, `CGO_ENABLED=0`, `GOTOOLCHAIN=local`로 실행했다. 짧은 실제 경로 `/private/tmp/me.*`를 사용하고 임시 상위 디렉터리의 그룹을 현재 기본 그룹으로 맞췄다. CPU 제한 검사는 제한을 적용한 실행에서는 0, 적용하지 않은 실행에서는 예상대로 1이었다. 핵심 실행 명령은 다음과 같다. 검사기 격리 디렉터리는 `.github/workflows/ci.yml`과 `tools/ci/checkers.ps1`의 버전·환경 변수 구성을 따른다.

```sh
go build -p 1 ./...
go vet -p 1 ./...
go test -p 1 -parallel 1 -count=1 -v ./...
go test -p 1 -parallel 1 -count=1 -tags myedit_long -timeout 6h -run '^TestLong' -v ./...
bash tools/ci/volumes-macos.sh
go build -p 1 -trimpath -ldflags '-s -w' -o build/heredoc-replace ./cmd/myedit
```

**전체 플랫폼 정식 출시는 아직 보류한다.** [07 출시 조건](07_implementation_plan_v1.md#출시-조건)은 세 OS의 필수 시험을 실행하지 못하면 통과로 치지 않도록 정한다. 같은 소스의 [GitHub CI 실행](https://github.com/vp-k/heredoc-replace/actions/runs/47506646602)은 결제 실패 또는 지출 한도 문제라는 GitHub annotation을 남기고 테스트 단계 시작 전에 실패했다. macOS ARM64 러너 용량 관련 안내도 함께 있었지만, 시험 실패나 제품 결함으로 판정할 실행 로그는 없었다.

macOS 실행 시점에 다른 환경과 함께 확인할 항목을 아래에 기록했습니다. 이후 실행 결과와 현재 출시 판단은 종합 기록에서 확인할 수 있습니다. [출시 전 검증](10_release_verification_2026-12-05.md)

1. Intel Mac의 네이티브 기본 테스트는 미실행입니다. 07은 보조 아키텍처 러너를 쓸 수 없을 때 교차 빌드와 설치 확인으로 대체하도록 정합니다. 이 환경에서는 Rosetta로 Intel 바이너리의 버전을 확인했습니다.
2. 이 소스의 Windows·Linux 필수 기본/셸/경계·장시간·파일시스템 시험 결과. GitHub 결제·한도를 해결하거나 해당 환경에서 직접 실행해야 한다.
3. 최소 지원 Windows 빌드 등 07의 필수 수동 출시 사례. 이번 Mac 실행은 새 수동 결과를 만들지 않았다.
4. 공개 명령 `heredoc-replace patch` 기준의 새 G1 토큰 측정. 이번 32개 표본은 결과 바이트를 확인했고 토큰 비율은 다시 측정하지 않았다. 과거 Windows의 `myedit replace` 측정이나 에이전트 파일럿 결과를 이번 측정값으로 바꾸지 않는다.

로컬 원본 로그는 `build/macos-release-2026-12-05/`에 두고 파일별 해시를 공개 JSON에 남겼다. 로컬 경로가 포함된 원본 로그는 커밋하지 않았다. 검증 보고서와 JSON은 공개할 변경 범위에서 자격 증명 패턴과 로컬 사용자 경로를 검사했다. 이 기록은 위 소스 커밋과 명시한 환경·범위에 대한 결과다.
