# 실제 에이전트 연동 검증 실행기

macOS에서 실제 인증된 Codex·Claude CLI를 실행하는 파일 편집 비교 파일럿이다.
실제 모델 계정 사용량을 소비한다. 내장 편집, heredoc, myedit CLI, 검증용 MCP를 같은 네 과제로 비교한다.

제품 코드는 수정하지 않는다. 별도의 임시 작업 공간과 상태 디렉터리를 사용하며 결과는 ignored build 아래에 저장한다.
서버와 launcher는 created.txt, settings.txt, services.txt, large.txt를 사용하는 고정 검증용 도구다.
MCP 서버는 네 파일만 편집할 수 있다. CLI launcher는 요청 바이트를 그대로 제품 실행 파일에 전달하면서 상태 위치·root·감사 기록을 분리한다.

## 요구 환경

- macOS, Python 3.9 이상
- 로그인된 Codex와 Claude Code CLI. 측정한 버전은 각각 0.172.0과 2.1.331이다.
- build/myedit 실행 파일
- 이 실행기는 first-party 인증 계정용이다. Codex 사용자 config와 Claude 개인 설정을 격리하며 모델은 CLI 기본값이다.
- Claude 자식 프로세스의 상속된 호스트 세션·로컬 프록시 환경을 제거한다. 사용자 전역 설정이나 인증 파일은 변경하지 않는다. 별도 Anthropic API provider용 실행기로 사용하지 않는다.

## 새 결과 디렉터리에서 실행

저장소 루트에서 실행한다. 기존 결과를 덮지 않도록 새 출력 디렉터리를 지정한다.

    CGO_ENABLED=0 go build -trimpath -o build/myedit ./cmd/myedit
    MYEDIT_EVAL_OUTPUT=build/agent-evaluation-rerun python3 tools/agent-evaluation/run.py
    python3 tools/agent-evaluation/summarize.py --source build/agent-evaluation-rerun --output build/agent-evaluation-rerun/summary.json

MYEDIT_EVAL_CLIENTS에 codex 또는 claude, MYEDIT_EVAL_MODES에 native,myedit-cli,myedit-mcp,heredoc 중 쉼표로 구분한 경로를 지정할 수 있다.
출력 디렉터리가 같으면 이미 결과가 있는 조합은 건너뛴다. MYEDIT_EVAL_RETRY=1은 기존 기록을 보존하며 새 attempt를 추가한다.
배치는 180초 제한이다. 모델의 성공 메시지가 아니라 독립적인 예상 바이트와 결과 파일을 비교한다.

Codex는 workspace-write 샌드박스를 유지하고, 배치의 작업·상태·감사 기록 부모 디렉터리만 추가 쓰기 허용한다.
MCP 경로에서는 고정 파일만 허용하는 검증 서버의 write·replace 두 도구만 호출별로 명시적 승인한다.
기존 사용자 설정이나 모든 MCP 도구의 승인 정책을 바꾸는 설치 스크립트가 아니다.

## 파일

| 파일 | 역할 |
|---|---|
| run.py | 과제·fixture·oracle, CLI 실행, timeout과 원본 측정 기록 |
| mcp_adapter.py | 제품 CLI 요청 프레이밍과 stdin/EOF를 처리하는 제한된 MCP 시제품 |
| cli_launcher.py | 상태·root·감사를 분리하고 CLI 입력을 그대로 전달하는 계측 launcher |
| summarize.py | 계정·대화 원문 없이 결과·해시·사용량·도구 호출을 정리한 JSON 생성 |

토큰은 클라이언트가 보고한 누적값이다. Codex의 입력 합계에는 캐시가 포함되어 있고, Claude는 일반 입력·캐시 작성·캐시 읽기를 합친다.
Claude의 금액은 CLI가 보고한 list-price 환산액이며 청구 금액 검증값이 아니다.
완료된 최종 배치를 고르는 기준은 마지막 시도이며, 실패한 앞선 시도도 JSON에 남긴다.
Codex MCP의 초기 승인 거부나 계측 경로의 샌드박스 오류를 제품 편집 오류로 바꾸어 세지 않는다.

[2026-12-05 측정 보고서](../../docs/08_agent_evaluation_2026-12-05.md)를 참고한다.
