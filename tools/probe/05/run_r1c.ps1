$ErrorActionPreference = 'Continue'
$me = Get-Process -Id $PID; $me.PriorityClass = 'Idle'
$me.ProcessorAffinity = [int64][math]::Max(1, [math]::Pow(2, [Environment]::ProcessorCount) - 2)
$P = $PSScriptRoot; $S = "$P\samples"; $WT = "$P\wt"; $TMP = "$P\tmp"; $OUT = "$P\out"; $R = "$P\runner\runner.exe"
$TSDIR = $env:MYEDIT_PROBE_TYPESCRIPT5
$MIN = 'PATH,PATHEXT,SystemRoot,SystemDrive,windir,ComSpec'
$m = [Threading.Mutex]::new($false, 'Global\myedit-probe'); [void]$m.WaitOne()
$rows = [Collections.Generic.List[string]]::new()
$junctions = @()
try {
  foreach ($d in "$P\shimdir\sp ace 한 (x)", "$P\shimdir\amp&dir") {
    $j = "$d\node_modules\typescript"
    if (-not (Test-Path $j)) { New-Item -ItemType Junction -Path $j -Target $TSDIR | Out-Null }
    $junctions += $j
  }
  function Run([string]$label, [string]$tool, [string[]]$a, [string]$in, [string]$mode, [string[]]$extra = @()) {
    $argv = @('-label', $label, '-tool', $tool, '-wt', $WT, '-tmp', $TMP, '-out', $OUT, '-mode', $mode, '-privtemp')
    if ($in) { $argv += @('-in', "$S\$in") }
    foreach ($x in $a) { $argv += @("-a=$x") }
    $argv += $extra
    $rows.Add(((& $R @argv) -join ' '))
  }
  $al = @('-envallow', $MIN, '-setenv', 'NODE_DISABLE_COMPILE_CACHE=1')
  $nc = '--noEmit --noCheck --pretty false --noResolve --skipLibCheck --typeRoots ./no-types input.ts'
  $cmd = $env:ComSpec
  $t = "$P\shimdir\sp ace 한&(x)^!\t.cmd"
  $cl = $cmd + ' /d /v:off /s /c ""' + $t + '" --noEmit input.ts"'
  $rows.Add("cmdline: $cl")
  # Run 'r1c-argshim:ts_good.ts' $cmd @() 'ts_good.ts' 'file:input.ts' ($al + @('-cmdline', $cl))
  foreach ($d in "$P\shimdir\sp ace 한 (x)", "$P\shimdir\amp&dir") {
    $shim = "$d\node_modules\.bin\tsc.cmd"
    $cl = $cmd + ' /d /v:off /s /c ""' + $shim + '" ' + $nc + '"'
    $rows.Add("cmdline: $cl")
    foreach ($f in 'ts_good.ts','ts_bad.ts') { Run "r1c-npmshim:$f" $cmd @() $f 'file:input.ts' ($al + @('-cmdline', $cl)) }
  }
} finally {
  foreach ($j in $junctions) { if (Test-Path $j) { [IO.Directory]::Delete($j) } }
  $m.ReleaseMutex(); $m.Dispose()
}
[IO.File]::WriteAllText("$P\results_r1c.tsv", (($rows -join "`n") + "`n"), [Text.UTF8Encoding]::new($false))
$rows
