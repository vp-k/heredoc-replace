$ErrorActionPreference = 'Continue'
$me = Get-Process -Id $PID; $me.PriorityClass = 'Idle'
$me.ProcessorAffinity = [int64][math]::Max(1, [math]::Pow(2, [Environment]::ProcessorCount) - 2)
$P = $PSScriptRoot; $S = "$P\samples"; $WT = "$P\wt"; $TMP = "$P\tmp"; $OUT = "$P\out"; $R = "$P\runner\runner.exe"
$m = [Threading.Mutex]::new($false, 'Global\myedit-probe'); [void]$m.WaitOne()
$rows = [Collections.Generic.List[string]]::new()
try {
  Push-Location "$P\runner"; go build -p 1 -o runner.exe . ; $rows.Add("build exit $LASTEXITCODE"); Pop-Location
  function Run([string]$label, [string]$tool, [string[]]$a, [string]$in, [string]$mode = 'stdin', [string[]]$extra = @()) {
    $argv = @('-label', $label, '-tool', $tool, '-wt', $WT, '-tmp', $TMP, '-out', $OUT, '-mode', $mode)
    if ($in) { $argv += @('-in', "$S\$in") }
    foreach ($x in $a) { $argv += @("-a=$x") }
    $argv += $extra
    $rows.Add(((& $R @argv) -join ' '))
  }
  $pk = @('-copy', "$P\pkg_empty\package.json")
  foreach ($f in 'js_good.js','js_bad.js','js_esm.js','js_esm_bad.js','js_tla.js','js_sloppy.js','js_return.js') {
    Run "nodefile:$f" 'node' @('--check','input.js') $f 'file:input.js' $pk
    Run "nodemod:$f" 'node' @('--check','--input-type=module') $f
    Run "nodecjs:$f" 'node' @('--check','--input-type=commonjs') $f
  }
} finally { $m.ReleaseMutex(); $m.Dispose() }
[IO.File]::WriteAllText("$P\results_node2.tsv", (($rows -join "`n") + "`n"))
$rows
