$ErrorActionPreference = 'Continue'
$me = Get-Process -Id $PID; $me.PriorityClass = 'Idle'
$me.ProcessorAffinity = [int64][math]::Max(1, [math]::Pow(2, [Environment]::ProcessorCount) - 2)
$P = $PSScriptRoot; $S = "$P\samples"; $WT = "$P\wt"; $TMP = "$P\tmp"; $OUT = "$P\out"; $R = "$P\runner\runner.exe"
$gitbash = $env:MYEDIT_PROBE_GIT_BASH
$MIN = 'PATH,PATHEXT,SystemRoot,SystemDrive,windir,ComSpec'
$al = @('-envallow', $MIN, '-setenv', 'NODE_DISABLE_COMPILE_CACHE=1', '-setenv', 'LC_ALL=C')
$lf = [Text.UTF8Encoding]::new($false)
[IO.File]::WriteAllText("$S\sh_dbracket.sh", "#!/bin/bash`nif [[ a b ]]; then`n  echo x`nfi`n", $lf)
[IO.File]::WriteAllText("$S\sh_cmdsub.sh", "#!/bin/bash`necho `$(ls`necho done`n", $lf)
[IO.File]::WriteAllText("$S\sh_brace.sh", "#!/bin/bash`necho `${x`necho done`n", $lf)
$m = [Threading.Mutex]::new($false, 'Global\myedit-probe'); [void]$m.WaitOne()
$rows = [Collections.Generic.List[string]]::new()
try {
  foreach ($f in 'sh_dbracket.sh','sh_cmdsub.sh','sh_brace.sh') {
    $argv = @('-label', "r2b-bash:$f", '-tool', $gitbash, '-wt', $WT, '-tmp', $TMP, '-out', $OUT, '-mode', 'file:input.sh', '-privtemp', '-in', "$S\$f", '-a=-n', '-a=input.sh') + $al
    $rows.Add(((& $R @argv) -join ' '))
  }
} finally {
  $m.ReleaseMutex(); $m.Dispose()
}
[IO.File]::WriteAllText("$P\results_r2b.tsv", (($rows -join "`n") + "`n"), $lf)
$rows
