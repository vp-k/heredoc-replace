$ErrorActionPreference = 'Continue'
$me = Get-Process -Id $PID; $me.PriorityClass = 'Idle'
$me.ProcessorAffinity = [int64][math]::Max(1, [math]::Pow(2, [Environment]::ProcessorCount) - 2)
$P = $PSScriptRoot; $S = "$P\samples"; $WT = "$P\wt"; $TMP = "$P\tmp"; $OUT = "$P\out"; $R = "$P\runner\runner.exe"
$R2 = "$P\r2"
$TSDIR = $env:MYEDIT_PROBE_TYPESCRIPT5
$TS5 = "$TSDIR\bin\tsc"
$TS7 = $env:MYEDIT_PROBE_TSC7
$node = (Get-Command node).Source
$gitbash = $env:MYEDIT_PROBE_GIT_BASH
$MIN = 'PATH,PATHEXT,SystemRoot,SystemDrive,windir,ComSpec'
$al = @('-envallow', $MIN, '-setenv', 'NODE_DISABLE_COMPILE_CACHE=1', '-setenv', 'LC_ALL=C')
$nc = @('--noEmit','--noCheck','--pretty','false','--noResolve','--skipLibCheck','--typeRoots','./no-types')
$cmd = "$([Environment]::SystemDirectory)\cmd.exe"
$m = [Threading.Mutex]::new($false, 'Global\myedit-probe'); [void]$m.WaitOne()
$rows = [Collections.Generic.List[string]]::new()
$junction = "$P\shimdir\sp ace 한 (x)\node_modules\typescript"
try {
  Push-Location $R2
  go build -p 1 -o crash.exe ./crash; $rows.Add("build crash exit $LASTEXITCODE")
  go build -p 1 -o acl.exe ./acl; $rows.Add("build acl exit $LASTEXITCODE")
  Pop-Location
  function Run([string]$label, [string]$tool, [string[]]$a, [string]$in, [string]$mode, [string[]]$extra = @()) {
    $argv = @('-label', $label, '-tool', $tool, '-wt', $WT, '-tmp', $TMP, '-out', $OUT, '-mode', $mode, '-privtemp')
    if ($in) { $argv += @('-in', "$S\$in") }
    foreach ($x in $a) { $argv += @("-a=$x") }
    $argv += $extra
    $rows.Add(((& $R @argv) -join ' '))
  }

  # 1. NODE_V8_COVERAGE inherited from the parent, pointing into the work tree copy
  $env:NODE_V8_COVERAGE = "$WT\cov"
  Run 'r2-cov-inherit:node' $node @('--check','input.js') 'js_good.js' 'file:input.js' @('-copy', "$P\pkg_empty\package.json")
  Run 'r2-cov-inherit:ts5' $node (@($TS5) + $nc + 'input.ts') 'ts_good.ts' 'file:input.ts'
  if (Test-Path "$WT\cov") { $rows.Add("cov dir after inherit: " + ((Get-ChildItem "$WT\cov" | Measure-Object).Count) + " files"); Remove-Item -Recurse -Force "$WT\cov" }
  Run 'r2-cov-allow:node' $node @('--check','input.js') 'js_good.js' 'file:input.js' ($al + @('-copy', "$P\pkg_empty\package.json"))
  Run 'r2-cov-allow:ts5' $node (@($TS5) + $nc + 'input.ts') 'ts_good.ts' 'file:input.ts' $al
  $rows.Add("cov dir after allow: " + (Test-Path "$WT\cov"))
  Remove-Item Env:\NODE_V8_COVERAGE

  # 2. .d.cts error sample on both tsc versions
  foreach ($v in @(@('ts5', $TS5), @('ts7', $TS7))) {
    Run "r2-dcts-$($v[0]):dts_bad.ts" $node (@($v[1]) + $nc + 'input.d.cts') 'dts_bad.ts' 'file:input.d.cts' $al
  }

  # 3. bash here-document without its end marker
  Run 'r2-bash:sh_heredoc.sh' $gitbash @('-n','input.sh') 'sh_heredoc.sh' 'file:input.sh' $al

  # 4. NTSTATUS exit code, direct and through cmd.exe
  $cs = "$R2\crashshim"
  New-Item -ItemType Directory -Force $cs | Out-Null
  Copy-Item "$R2\crash.exe" "$cs\crash.exe" -Force
  [IO.File]::WriteAllText("$cs\c.cmd", "@`"%~dp0crash.exe`" %*`r`n")
  Run 'r2-crash-direct' "$cs\crash.exe" @() '' 'stdin' $al
  $cl = $cmd + ' /d /e:on /v:off /s /c ""' + "$cs\c.cmd" + '" x"'
  $rows.Add("cmdline: $cl")
  Run 'r2-crash-cmd' $cmd @() '' 'stdin' ($al + @('-cmdline', $cl))

  # 5. npm shim with /e:on and cmd.exe from the system directory
  if (-not (Test-Path $junction)) { New-Item -ItemType Junction -Path $junction -Target $TSDIR | Out-Null }
  $shim = "$P\shimdir\sp ace 한 (x)\node_modules\.bin\tsc.cmd"
  $cl = $cmd + ' /d /e:on /v:off /s /c ""' + $shim + '" ' + ($nc -join ' ') + ' input.ts"'
  $rows.Add("cmdline: $cl")
  foreach ($f in 'ts_good.ts','ts_bad.ts') { Run "r2-npmshim-e:$f" $cmd @() $f 'file:input.ts' ($al + @('-cmdline', $cl)) }

  # 6. ACL of a temp dir under a shared parent: inherited versus protected
  $sh = "$R2\shared"
  if (Test-Path $sh) { Remove-Item -Recurse -Force $sh }
  New-Item -ItemType Directory -Force $sh | Out-Null
  icacls $sh /grant '*S-1-5-32-545:(OI)(CI)R' | Out-Null
  $rows.Add("acl plain: " + ((& "$R2\acl.exe" "$sh\plain" plain) -join ' '))
  $rows.Add("acl prot: " + ((& "$R2\acl.exe" "$sh\prot") -join ' '))
  foreach ($x in "$sh\plain\input.ts", "$sh\prot\input.ts") {
    $acl = Get-Acl $x
    $rows.Add("access $x : " + (($acl.Access | ForEach-Object { "$($_.IdentityReference)=$($_.FileSystemRights)/inh=$($_.IsInherited)" }) -join '; '))
  }
  Remove-Item -Recurse -Force $sh
} finally {
  if (Test-Path $junction) { [IO.Directory]::Delete($junction) }
  if (Test-Path Env:\NODE_V8_COVERAGE) { Remove-Item Env:\NODE_V8_COVERAGE }
  $m.ReleaseMutex(); $m.Dispose()
}
[IO.File]::WriteAllText("$P\results_r2.tsv", (($rows -join "`n") + "`n"), [Text.UTF8Encoding]::new($false))
$rows
