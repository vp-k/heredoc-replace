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
    foreach ($f in 'ts_dup.ts','ts_octal.ts','ts_return.ts','ts_unterm.ts','dts_good.d.ts') {
      Run "nc-$($v[0]):$f" $node (@($v[1]) + $nc + 'input.ts') $f 'file:input.ts'
    }
    Run "nc-$($v[0])-dts:dts_good.d.ts" $node (@($v[1]) + $nc + 'input.d.ts') 'dts_good.d.ts' 'file:input.d.ts'
    Run "nc-$($v[0])-tsx:tsx_good.tsx" $node (@($v[1]) + $nc + '--jsx' + 'preserve' + 'input.tsx') 'tsx_good.tsx' 'file:input.tsx'
    Run "nc-$($v[0])-tsx:tsx_bad.tsx" $node (@($v[1]) + $nc + '--jsx' + 'preserve' + 'input.tsx') 'tsx_bad.tsx' 'file:input.tsx'
    Run "nc-$($v[0])-tsxnojsx:tsx_good.tsx" $node (@($v[1]) + $nc + 'input.tsx') 'tsx_good.tsx' 'file:input.tsx'
  }
  $cp = @('-copy', "$P\check.py")
  Run 'py:py_nul.py' 'python3' @('-I','-B','check.py','py','input.py') 'py_nul.py' 'file:input.py' $cp
  Run 'pyver' 'python3' @('-I','-B','-c','import sys;print(sys.version)') ''
} finally { $m.ReleaseMutex(); $m.Dispose() }
[IO.File]::WriteAllText("$P\results_ts6.tsv", (($rows -join "`n") + "`n"))
$rows
