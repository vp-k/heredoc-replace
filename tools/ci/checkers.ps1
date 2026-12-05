$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$node = (Get-Command node).Source
$versions = [ordered]@{ 'TS5' = '5.9.3'; 'TS7' = '7.0.2'; 'TS_OLD' = '5.5.4' }
foreach ($item in $versions.GetEnumerator()) {
    $prefix = Join-Path $env:RUNNER_TEMP "myedit-ts-$($item.Value)"
    npm install --no-fund --no-audit --prefix $prefix "typescript@$($item.Value)"
    $toolDir = Join-Path $prefix 'node_modules/.bin'
    Copy-Item -LiteralPath $node -Destination $toolDir
    $tsc = if ($IsWindows) { 'tsc.cmd' } else { 'tsc' }
    & (Join-Path $toolDir $tsc) --version
    "MYEDIT_CI_$($item.Key)=$toolDir" >> $env:GITHUB_ENV
}
