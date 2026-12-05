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
    $argv = @('-label', $label, '-tool', $tool, '-wt', $WT, '-tmp', $TMP, '-out', $OUT, '-mode', $mode, '-privtemp')
    if ($in) { $argv += @('-in', "$S\$in") }
    foreach ($x in $a) { $argv += @("-a=$x") }
    $argv += $extra
    $rows.Add(((& $R @argv) -join ' '))
  }
  $nc = @('--noEmit','--noCheck','--pretty','false','--noResolve','--skipLibCheck','--typeRoots','./no-types')
  foreach ($v in @(@('ts5', $TS5), @('ts7', $TS7))) {
    foreach ($f in 'ts_good.ts','ts_bad.ts','ts_tla.ts','ts_paramdeco.ts','ts_enum.ts','ts_semantic.ts','ts_semantic2.ts','ts_cjsimport.ts','empty.txt') {
      Run "lib-$($v[0]):$f" $node (@($v[1]) + $nc + 'input.ts') $f 'file:input.ts'
    }
    Run "lib-$($v[0])-mts:ts_good.ts" $node (@($v[1]) + $nc + 'input.mts') 'ts_good.ts' 'file:input.mts'
    Run "lib-$($v[0])-cts:ts_cjsimport.ts" $node (@($v[1]) + $nc + 'input.cts') 'ts_cjsimport.ts' 'file:input.cts'
    Run "lib-$($v[0])-mts:ts_bad.ts" $node (@($v[1]) + $nc + 'input.mts') 'ts_bad.ts' 'file:input.mts'
  }
} finally { $m.ReleaseMutex(); $m.Dispose() }
[IO.File]::WriteAllText("$P\results_ts5.tsv", (($rows -join "`n") + "`n"))
$rows
