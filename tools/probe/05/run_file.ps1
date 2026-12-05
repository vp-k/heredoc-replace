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
  foreach ($f in 'go_good.go','go_bad.go','go_nopkg.go','go_crlf.go','go_bad_ko.go','empty.txt') { Run "fgo:$f" 'gofmt' @('-l','input.go') $f 'file:input.go' }
  $cp = @('-copy', "$P\check.py")
  foreach ($f in 'py_good.py','py_bad.py','py_return.py','py_bad_ko.py','py_warn.py','py_deep.py','empty.txt') { Run "fpy:$f" 'python3' @('-I','-B','check.py','py','input.py') $f 'file:input.py' $cp }
  foreach ($f in 'json_good.json','json_bad.json','json_crlf.json','json_nan.json','json_bom.json','empty.txt') { Run "fjson:$f" 'python3' @('-I','-B','check.py','json','input.json') $f 'file:input.json' $cp }
  Run 'fpy-badarg' 'python3' @('-I','-B','check.py','zz','input.py') 'py_good.py' 'file:input.py' $cp
  $pk = @('-copy', "$P\pkg_empty\package.json")
  foreach ($f in 'js_esm.js','js_sloppy.js') {
    Run "fmjs:$f" 'node' @('--check','input.mjs') $f 'file:input.mjs' $pk
    Run "fcjs:$f" 'node' @('--check','input.cjs') $f 'file:input.cjs' $pk
  }
  Run 'fjs:js_jsx.js' 'node' @('--check','input.js') 'js_jsx.js' 'file:input.js' $pk
  foreach ($f in 'sh_good.sh','sh_bad.sh','sh_bad2.sh','sh_crlf.sh','sh_bad_ko.sh','empty.txt') { Run "fsh:$f" $env:MYEDIT_PROBE_GIT_BASH @('-n','input.sh') $f 'file:input.sh' }
  $tsa = @('--noEmit','--pretty','false','--noResolve','--noLib','--skipLibCheck','--target','esnext','--module','esnext','--experimentalDecorators','input.ts')
  foreach ($v in @(@('ts5', $TS5), @('ts7', $TS7))) {
    foreach ($f in 'ts_good.ts','ts_bad.ts') { Run "types-$($v[0]):$f" $node (@($v[1]) + $tsa) $f 'file:input.ts' }
  }
} finally { $m.ReleaseMutex(); $m.Dispose() }
Remove-Item -Recurse -Force "$TMP\node_modules"
[IO.File]::WriteAllText("$P\results_file.tsv", (($rows -join "`n") + "`n"))
$rows
