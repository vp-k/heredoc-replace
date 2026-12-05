$ErrorActionPreference = 'Continue'
$me = Get-Process -Id $PID; $me.PriorityClass = 'Idle'
$me.ProcessorAffinity = [int64][math]::Max(1, [math]::Pow(2, [Environment]::ProcessorCount) - 2)
$P = $PSScriptRoot; $S = "$P\samples"; $WT = "$P\wt"; $TMP = "$P\tmp"; $OUT = "$P\out"; $R = "$P\runner\runner.exe"
$TS5 = $env:MYEDIT_PROBE_TSC5
$TS7 = $env:MYEDIT_PROBE_TSC7
$SHIM = $env:MYEDIT_PROBE_TSC5_SHIM
$node = (Get-Command node).Source
$bash = $env:MYEDIT_PROBE_GIT_BASH
$MIN = 'PATH,PATHEXT,SystemRoot,SystemDrive,windir,ComSpec'
$m = [Threading.Mutex]::new($false, 'Global\myedit-probe'); [void]$m.WaitOne()
$rows = [Collections.Generic.List[string]]::new()
try {
  Push-Location "$P\runner"; go build -p 1 -o runner.exe . ; $rows.Add("build exit $LASTEXITCODE"); Pop-Location
  function Run([string]$label, [string]$tool, [string[]]$a, [string]$in, [string]$mode, [string[]]$extra = @()) {
    $argv = @('-label', $label, '-tool', $tool, '-wt', $WT, '-tmp', $TMP, '-out', $OUT, '-mode', $mode, '-privtemp')
    if ($in) { $argv += @('-in', "$S\$in") }
    foreach ($x in $a) { $argv += @("-a=$x") }
    $argv += $extra
    $rows.Add(((& $R @argv) -join ' '))
  }
  $al = @('-envallow', $MIN)
  $cp = @('-copy', "$P\check.py")
  $pk = @('-copy', "$P\pkg_empty\package.json")
  $nc = @('--noEmit','--noCheck','--pretty','false','--noResolve','--skipLibCheck','--typeRoots','./no-types')
  # A. allowlist matrix
  foreach ($f in 'go_good.go','go_bad.go','go_bom.go','go_line.go','go_line2.go','go_ko2.go') { Run "r1-gofmt:$f" 'gofmt' @('-l','input.go') $f 'file:input.go' $al }
  foreach ($f in 'py_good.py','py_bad.py','py_bom.py','py_bom_latin.py','py_deep2.py') { Run "r1-py:$f" 'python3' @('-I','-S','-B','check.py','py','input.py') $f 'file:input.py' ($al + $cp) }
  foreach ($f in 'json_good.json','json_bad.json','json_nan.json','json_bom.json','json_bigint.json','json_deep.json','json_badutf8.json') { Run "r1-json:$f" 'python3' @('-I','-S','-B','check.py','json','input.json') $f 'file:input.json' ($al + $cp) }
  foreach ($f in 'js_good.js','js_bad.js','js_bom.js','js_ko.js') { Run "r1-node:$f" 'node' @('--check','input.js') $f 'file:input.js' ($al + $pk) }
  foreach ($f in 'sh_good.sh','sh_bad.sh','sh_bom.sh','sh_bom_if.sh','sh_extglob.sh') { Run "r1-bash:$f" $bash @('-n','input.sh') $f 'file:input.sh' $al }
  foreach ($v in @(@('ts5', $TS5), @('ts7', $TS7))) {
    foreach ($f in 'ts_good.ts','ts_bad.ts','ts_bom.ts') { Run "r1-$($v[0]):$f" $node (@($v[1]) + $nc + 'input.ts') $f 'file:input.ts' $al }
    Run "r1-$($v[0])-dmts:dts_good.d.ts" $node (@($v[1]) + $nc + 'input.d.mts') 'dts_good.d.ts' 'file:input.d.mts' $al
    Run "r1-$($v[0])-dcts:dts_good.d.ts" $node (@($v[1]) + $nc + 'input.d.cts') 'dts_good.d.ts' 'file:input.d.cts' $al
    Run "r1-$($v[0])-dmts:dts_bad.ts" $node (@($v[1]) + $nc + 'input.d.mts') 'dts_bad.ts' 'file:input.d.mts' $al
    Run "r1-$($v[0])-dts:dts_init.ts" $node (@($v[1]) + $nc + 'input.d.ts') 'dts_init.ts' 'file:input.d.ts' $al
    Run "r1-$($v[0])-ts:dts_init.ts" $node (@($v[1]) + $nc + 'input.ts') 'dts_init.ts' 'file:input.ts' $al
    Run "r1-$($v[0])-list:ts_good.ts" $node (@($v[1]) + $nc + '--listFiles' + 'input.ts') 'ts_good.ts' 'file:input.ts' $al
  }
  Run 'r1-ts5-nocache:ts_good.ts' $node (@($TS5) + $nc + 'input.ts') 'ts_good.ts' 'file:input.ts' ($al + @('-setenv', 'NODE_DISABLE_COMPILE_CACHE=1'))
  # H. inherited env effects
  $env:BASHOPTS = 'extglob'
  Run 'r1-bash-inherit-bashopts:sh_extglob.sh' $bash @('-n','input.sh') 'sh_extglob.sh' 'file:input.sh'
  Run 'r1-bash-allow-bashopts:sh_extglob.sh' $bash @('-n','input.sh') 'sh_extglob.sh' 'file:input.sh' $al
  Remove-Item Env:BASHOPTS
  $env:NODE_COMPILE_CACHE = "$WT\ncc"
  Run 'r1-ts5-inherit-ncc:ts_good.ts' $node (@($TS5) + $nc + 'input.ts') 'ts_good.ts' 'file:input.ts'
  Run 'r1-ts5-allow-ncc:ts_good.ts' $node (@($TS5) + $nc + 'input.ts') 'ts_good.ts' 'file:input.ts' $al
  Remove-Item Env:NODE_COMPILE_CACHE
  # I. npm shim through cmd /d /v:off /s /c
  $cl = $env:ComSpec + ' /d /v:off /s /c ""' + $SHIM + '" ' + ($nc -join ' ') + ' input.ts"'
  $rows.Add("cmdline: $cl")
  foreach ($f in 'ts_good.ts','ts_bad.ts') { Run "r1-shim:$f" $env:ComSpec @() $f 'file:input.ts' ($al + @('-cmdline', $cl)) }
} finally { $m.ReleaseMutex(); $m.Dispose() }
if (Test-Path "$WT\ncc") { $rows.Add("WT ncc exists: " + ((Get-ChildItem -Recurse "$WT\ncc" | Measure-Object).Count) + " entries"); Remove-Item -Recurse -Force "$WT\ncc" }
[IO.File]::WriteAllText("$P\results_r1.tsv", (($rows -join "`n") + "`n"))
$rows
