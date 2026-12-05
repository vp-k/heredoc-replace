param([string]$Only = '')
$ErrorActionPreference = 'Continue'
$me = Get-Process -Id $PID; $me.PriorityClass = 'Idle'
$me.ProcessorAffinity = [int64][math]::Max(1, [math]::Pow(2, [Environment]::ProcessorCount) - 2)
$P = $PSScriptRoot
$S = "$P\samples"; $WT = "$P\wt"; $TMP = "$P\tmp"; $OUT = "$P\out"
New-Item -ItemType Directory -Force $TMP, $OUT, $WT | Out-Null
$R = "$P\runner\runner.exe"
$TS5 = $env:MYEDIT_PROBE_TSC5
$TS7 = $env:MYEDIT_PROBE_TSC7
$node = (Get-Command node).Source

$m = [Threading.Mutex]::new($false, 'Global\myedit-probe')
[void]$m.WaitOne()
$rows = [Collections.Generic.List[string]]::new()
try {
  if (-not (Test-Path $R) -or $Only -eq 'build') {
    Push-Location "$P\runner"; go build -p 1 -o runner.exe . ; "build exit $LASTEXITCODE"; Pop-Location
    if ($Only -eq 'build') { return }
  }
  function Run([string]$label, [string]$tool, [string[]]$a, [string]$in, [string]$mode = 'stdin', [string[]]$extra = @()) {
    $argv = @('-label', $label, '-tool', $tool, '-wt', $WT, '-tmp', $TMP, '-out', $OUT, '-mode', $mode)
    if ($in) { $argv += @('-in', "$S\$in") }
    foreach ($x in $a) { $argv += @("-a=$x") }
    $argv += $extra
    $line = & $R @argv
    $rows.Add(($line -join ' '))
  }
  $py = @('-I', '-B', 'check.py')
  $cp = @('-copy', "$P\check.py")

  if ($Only -eq '' -or $Only -eq 'go') {
    foreach ($f in 'go_good.go','go_bad.go','go_nopkg.go','go_bad_ko.go','empty.txt') { Run "gofmt-l:$f" 'gofmt' @('-l') $f }
    Run 'gofmt-e:go_bad.go' 'gofmt' @('-e') 'go_bad.go'
    Run 'gofmt-file:go_nopkg.go' 'gofmt' @('-l','input.go') 'go_nopkg.go' 'file:input.go'
    Run 'gofmt-bogus' 'gofmt' @('-zz') 'go_good.go'
  }
  if ($Only -eq '' -or $Only -eq 'py') {
    foreach ($t in 'python3','python') {
      foreach ($f in 'py_good.py','py_bad.py','py_return.py','py_bad_ko.py','py_shebang.py','empty.txt') { Run "${t}-py:$f" $t ($py + 'py') $f 'stdin' $cp }
    }
    foreach ($f in 'json_good.json','json_bad.json','json_two.json','json_nan.json','json_comment.json','json_bom.json','json_bad_ko.json','empty.txt') { Run "python3-json:$f" 'python3' ($py + 'json') $f 'stdin' $cp }
    Run 'python3-bogus' 'python3' @('-I','-B','-Z') 'py_good.py'
    Run 'python3-noscript' 'python3' @('-I','-B','nosuch.py','py') 'py_good.py'
  }
  if ($Only -eq '' -or $Only -eq 'js') {
    foreach ($f in 'js_good.js','js_bad.js','js_esm.js','js_tla.js','js_shebang.js','js_jsx.js','js_bad_ko.js','empty.txt') { Run "node-check:$f" 'node' @('--check') $f }
    Run 'node-check-mod:js_esm.js' 'node' @('--check','--input-type=module') 'js_esm.js'
    Run 'node-check-cjs:js_esm.js' 'node' @('--check','--input-type=commonjs') 'js_esm.js'
    Run 'node-check-mts:ts_good.ts' 'node' @('--check','--input-type=module-typescript') 'ts_good.ts'
    Run 'node-check-mts:ts_enum.ts' 'node' @('--check','--input-type=module-typescript') 'ts_enum.ts'
    Run 'node-bogus' 'node' @('--zz-bogus','--check') 'js_good.js'
  }
  if ($Only -eq '' -or $Only -eq 'ts') {
    $tsa = @('--noEmit','--pretty','false','--noResolve','--noLib','--skipLibCheck','--target','esnext','--module','esnext','--experimentalDecorators','input.ts')
    foreach ($v in @(@('ts5', $TS5), @('ts7', $TS7))) {
      foreach ($f in 'ts_good.ts','ts_bad.ts','ts_tla.ts','ts_paramdeco.ts','ts_enum.ts','ts_semantic.ts','empty.txt') {
        Run "$($v[0]):$f" $node (@($v[1]) + $tsa) $f 'file:input.ts'
      }
      Run "$($v[0])-min:ts_paramdeco.ts" $node @($v[1], '--noEmit','--pretty','false','input.ts') 'ts_paramdeco.ts' 'file:input.ts'
      Run "$($v[0])-min:ts_tla.ts" $node @($v[1], '--noEmit','--pretty','false','input.ts') 'ts_tla.ts' 'file:input.ts'
      Run "$($v[0])-bogus" $node @($v[1], '--zzBogus','input.ts') 'ts_good.ts' 'file:input.ts'
    }
    Run 'tsc-path' 'tsc' @('--version') ''
  }
  if ($Only -eq '' -or $Only -eq 'sh') {
    $gitbash = $env:MYEDIT_PROBE_GIT_BASH
    foreach ($f in 'sh_good.sh','sh_bad.sh','sh_bad2.sh','sh_bashism.sh','sh_bad_ko.sh','empty.txt') { Run "gitbash-n:$f" $gitbash @('-n') $f }
    Run 'gitbash-bogus' $gitbash @('-n','--zzbogus') 'sh_good.sh'
    Run 'gitsh-n:sh_bashism.sh' 'sh' @('-n') 'sh_bashism.sh'
    Run 'pathbash-n:sh_good.sh' 'bash' @('-n') 'sh_good.sh' 'stdin' @('-timeout', '20s')
    Run 'pathbash-n:sh_bad.sh' 'bash' @('-n') 'sh_bad.sh' 'stdin' @('-timeout', '20s')
  }
  if ($Only -eq '' -or $Only -eq 'json') {
    Run 'node-jsonparse:json_bad.json' 'node' @('-e', 'JSON.parse(require("fs").readFileSync(0,"utf8"))') 'json_bad.json'
    Run 'jq-empty:json_bad.json' 'jq' @('empty') 'json_bad.json'
    Run 'jq-empty:json_two.json' 'jq' @('empty') 'json_two.json'
    Run 'jq-empty:json_nan.json' 'jq' @('empty') 'json_nan.json'
  }
  if ($Only -eq 'kill') {
    foreach ($k in 'job','direct','taskkill') {
      Remove-Item "$P\killprobe\pids.txt" -ErrorAction SilentlyContinue
      Run "kill-$k" "$P\killprobe\tree.cmd" @() '' 'stdin' @('-timeout', '3s', '-kill', $k)
      Start-Sleep -Milliseconds 500
      $rows.Add("alive-after-$k`: " + ((& $R alive "$P\killprobe\pids.txt") -join ' | '))
      if (Test-Path "$P\killprobe\pids.txt") {
        foreach ($pidv in (Get-Content "$P\killprobe\pids.txt")) {
          if (Get-Process -Id $pidv -ErrorAction SilentlyContinue) { taskkill /PID $pidv /F | Out-Null; $rows.Add("cleanup killed PID $pidv") }
        }
      }
    }
  }
  if ($Only -eq 'cold') {
    $tsc = @('--noEmit','--pretty','false','--noResolve','--noLib','--skipLibCheck','--typeRoots','.','--target','esnext','--module','esnext','--experimentalDecorators','input.ts')
    $pk = @('-copy', "$P\pkg_empty\package.json")
    foreach ($i in 1..3) {
      Run "cold$i-gofmt" 'gofmt' @('-l','input.go') 'go_good.go' 'file:input.go' @('-privtemp')
      Run "cold$i-python3" 'python3' @('-I','-B','check.py','py','input.py') 'py_good.py' 'file:input.py' ($cp + '-privtemp')
      Run "cold$i-node" 'node' @('--check','input.js') 'js_good.js' 'file:input.js' ($pk + '-privtemp')
      Run "cold$i-gitbash" $env:MYEDIT_PROBE_GIT_BASH @('-n','input.sh') 'sh_good.sh' 'file:input.sh' @('-privtemp')
      Run "cold$i-ts5" $node (@($TS5) + $tsc) 'ts_good.ts' 'file:input.ts' @('-privtemp')
      Run "cold$i-ts7" $node (@($TS7) + $tsc) 'ts_good.ts' 'file:input.ts' @('-privtemp')
    }
  }
} finally { $m.ReleaseMutex(); $m.Dispose() }
$name = if ($Only) { $Only } else { 'all' }
[IO.File]::WriteAllText("$P\results_$name.tsv", (($rows -join "`n") + "`n"))
$rows
