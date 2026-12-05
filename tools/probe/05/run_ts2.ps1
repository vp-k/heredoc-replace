$ErrorActionPreference = 'Continue'
$me = Get-Process -Id $PID; $me.PriorityClass = 'Idle'
$me.ProcessorAffinity = [int64][math]::Max(1, [math]::Pow(2, [Environment]::ProcessorCount) - 2)
$P = $PSScriptRoot; $S = "$P\samples"; $WT = "$P\wt"; $TMP = "$P\tmp"; $OUT = "$P\out"; $R = "$P\runner\runner.exe"
$TS5 = $env:MYEDIT_PROBE_TSC5
$TS7 = $env:MYEDIT_PROBE_TSC7
$node = (Get-Command node).Source
$m = [Threading.Mutex]::new($false, 'Global\myedit-probe'); [void]$m.WaitOne()
$rows = [Collections.Generic.List[string]]::new()
try {
  function Run([string]$label, [string]$tool, [string[]]$a, [string]$in, [string]$mode = 'stdin', [string[]]$extra = @()) {
    $argv = @('-label', $label, '-tool', $tool, '-wt', $WT, '-tmp', $TMP, '-out', $OUT, '-mode', $mode)
    if ($in) { $argv += @('-in', "$S\$in") }
    foreach ($x in $a) { $argv += @("-a=$x") }
    $argv += $extra
    $rows.Add(((& $R @argv) -join ' '))
  }
  $tsa = @('--noEmit','--pretty','false','--noResolve','--noLib','--skipLibCheck','--typeRoots','.','--target','esnext','--module','esnext','--experimentalDecorators','input.ts')
  foreach ($v in @(@('ts5', $TS5), @('ts7', $TS7))) {
    foreach ($f in 'ts_good.ts','ts_bad.ts','ts_tla.ts','ts_paramdeco.ts') { Run "troot-$($v[0]):$f" $node (@($v[1]) + $tsa) $f 'file:input.ts' }
    Run "ver-$($v[0])" $node @($v[1], "--version") ""
  }
} finally { $m.ReleaseMutex(); $m.Dispose() }
Remove-Item -Recurse -Force "$TMP\node_modules"
[IO.File]::WriteAllText("$P\results_ts3.tsv", (($rows -join "`n") + "`n"))
$rows
