# 직접 실행하는 파일 편집 예제

`heredoc-replace`를 PATH에 둔 뒤 저장소 루트에서 실행합니다. 예제는 임시 프로젝트에 `settings.txt`를 만들고 `[worker]`의 `timeout`만 30에서 60으로 바꿉니다. `[backup]`의 같은 줄과 `template`에 든 `$HOME`, `$(date)`, 백틱, 따옴표는 그대로 남습니다. 마지막 `undo`가 `timeout=30`을 복원합니다.

## macOS·Linux

```bash
repo=$PWD
demo=$(mktemp -d)
mkdir "$demo/project" "$demo/state"
(
  cd "$demo/project" && export XDG_STATE_HOME="$demo/state" &&
  heredoc-replace write settings.txt --root . --input "$repo/examples/demo/write.request" --agent &&
  heredoc-replace patch settings.txt --root . --input "$repo/examples/demo/patch.request" --agent &&
  cat settings.txt &&
  heredoc-replace undo settings.txt --root . --agent &&
  cat settings.txt
)
```

## Windows PowerShell

```powershell
$repo = (Get-Location).Path
$demo = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid().ToString('N'))
$project = Join-Path $demo 'project'
$state = Join-Path $demo 'state'
New-Item -ItemType Directory -Path $project, $state -Force | Out-Null
$previousLocalAppData = $env:LOCALAPPDATA
Push-Location -LiteralPath $project
try {
    $env:LOCALAPPDATA = $state
    heredoc-replace write settings.txt --root . --input (Join-Path $repo 'examples/demo/write.request') --agent
    if ($LASTEXITCODE -ne 0) { throw 'write 실패' }
    heredoc-replace patch settings.txt --root . --input (Join-Path $repo 'examples/demo/patch.request') --agent
    if ($LASTEXITCODE -ne 0) { throw 'patch 실패' }
    Get-Content -LiteralPath settings.txt
    heredoc-replace undo settings.txt --root . --agent
    if ($LASTEXITCODE -ne 0) { throw 'undo 실패' }
    Get-Content -LiteralPath settings.txt
} finally {
    $env:LOCALAPPDATA = $previousLocalAppData
    Pop-Location
}
```

`--agent`의 JSON에는 쓰기 여부인 `written`, 구문 검사 결과인 `check`, 실행기가 취할 다음 행동인 `next_action`이 함께 들어갑니다. [에이전트 연동](../../docs/06_agent_integration_v1.md)
