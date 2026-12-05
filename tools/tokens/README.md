# 토큰 측정

`measure.py`는 Bash의 `cat` 전체 쓰기, `heredoc-replace patch`, `heredoc-replace write --overwrite`를 각각 실행합니다. 실행마다 원본을 새 임시 루트에 복사하고, 결과 파일의 SHA-256이 고정 기대값과 다르면 측정을 중단합니다.

Python 환경에 `tokenizers==0.23.1`을 설치하고, 07에서 정한 SHA-256의 `tokenizer.json`을 준비합니다. 아래 인자는 각각 토크나이저, Bash, gofmt가 든 디렉터리, 출시 빌드, `myedit_fault` 빌드, 결과 TSV 경로를 받습니다.

```text
python tools/tokens/measure.py --tokenizer TOKENIZER --bash BASH --gofmt-dir GO_BIN --release-binary RELEASE --fault-binary FAULT --output RESULTS_TSV
```

`token_ratio`는 `patch` 명령과 실제 응답의 토큰 수를 더한 뒤 `cat` 명령의 토큰 수로 나눈 값입니다. 300줄 이상 표본에서 0.15를 넘으면 종료 코드 1을 반환합니다. `isolated_check_ms`는 주입 빌드로 따로 측정합니다. 검사기가 없는 확장자는 0으로 기록합니다.

현재 명령으로 Go와 한글 표본 32건을 Windows에서 측정했습니다. 300줄 이상 표본 24건의 최대 비율은 0.144651로 출시 기준을 통과했습니다. 이전 이름으로 측정한 TSV도 보관합니다. [현재 측정](windows-heredoc-replace.tsv) · [이전 측정](windows.tsv)
