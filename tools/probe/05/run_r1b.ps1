$ErrorActionPreference = 'Continue'
$me = Get-Process -Id $PID; $me.PriorityClass = 'Idle'
$me.ProcessorAffinity = [int64][math]::Max(1, [math]::Pow(2, [Environment]::ProcessorCount) - 2)
$P = $PSScriptRoot; $S = "$P\samples"; $WT = "$P\wt"; $TMP = "$P\tmp"; $OUT = "$P\out"; $R = "$P\runner\runner.exe"
$TS5 = $env:MYEDIT_PROBE_TSC5
$TS7 = $env:MYEDIT_PROBE_TSC7
$node = (Get-Command node).Source
$MIN = 'PATH,PATHEXT,SystemRoot,SystemDrive,windir,ComSpec'
$m = [Threading.Mutex]::new($false, 'Global\myedit-probe'); [void]$m.WaitOne()
$rows = [Collections.Generic.List[string]]::new()
try {
  function Run([string]$label, [string]$tool, [string[]]$a, [string]$in, [string]$mode, [string[]]$extra = @()) {
    $argv = @('-label', $label, '-tool', $tool, '-wt', $WT, '-tmp', $TMP, '-out', $OUT, '-mode', $mode, '-privtemp')
    if ($in) { $argv += @('-in', "$S\$in") }
    foreach ($x in $a) { $argv += @("-a=$x") }
    $argv += $extra
    $rows.Add(((& $R @argv) -join ' '))
  }
  $al = @('-envallow', $MIN, '-setenv', 'NODE_DISABLE_COMPILE_CACHE=1')
  $nc = @('--noEmit','--noCheck','--pretty','false','--noResolve','--skipLibCheck','--typeRoots','./no-types')
  foreach ($v in @(@('ts5', $TS5), @('ts7', $TS7))) {
    Run "r1b-$($v[0])-trace:ts_imp.ts" $node (@($v[1]) + $nc + '--traceResolution' + 'input.ts') 'ts_imp.ts' 'file:input.ts' $al
    Run "r1b-$($v[0])-norepl:ts_good.ts" $node (@($v[1]) + $nc + '--libReplacement' + 'false' + 'input.ts') 'ts_good.ts' 'file:input.ts' $al
    Run "r1b-$($v[0])-norepl-trace:ts_imp.ts" $node (@($v[1]) + $nc + '--libReplacement' + 'false' + '--traceResolution' + 'input.ts') 'ts_imp.ts' 'file:input.ts' $al
    Run "r1b-$($v[0]):ts_imp.ts" $node (@($v[1]) + $nc + 'input.ts') 'ts_imp.ts' 'file:input.ts' $al
  }
} finally { $m.ReleaseMutex(); $m.Dispose() }
[IO.File]::WriteAllText("$P\results_r1b.tsv", (($rows -join "`n") + "`n"))
$rows
