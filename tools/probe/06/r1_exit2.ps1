# r1 probe 2: native command as last statement, preset -1, cmd exit
$me = Get-Process -Id $PID; $me.PriorityClass = 'Idle'
$me.ProcessorAffinity = [int64][math]::Max(1, [math]::Pow(2, [Environment]::ProcessorCount) - 2)
$m = [Threading.Mutex]::new($false, 'Global\myedit-probe')
[void]$m.WaitOne()
try {
  $dir = Split-Path -Parent $MyInvocation.MyCommand.Path
  $stubW = Join-Path $dir 'stub.exe'
  $req = Join-Path $dir 'req_t9k2.txt'
  $env:STUB_EXIT = '21'
  function Show($name, $out, $code) {
    $last = ($out | Where-Object { $_ -match '^exit=' }) -join ','
    "{0,-40} outer={1,-5} printed={2}" -f $name, $code, $last
  }
  foreach ($ps in @('pwsh', 'powershell')) {
    $pc = [ordered]@{
      'native last, no pipe'         = "& '$stubW' replace a.py '--input=$req'"
      'print; set LASTEXITCODE last' = "& '$stubW' replace a.py '--input=$req' > `$null; `$rc = `$LASTEXITCODE; `"exit=`$rc`"; `$global:LASTEXITCODE = `$rc"
      'preset -1, not found, exit'   = "`$global:LASTEXITCODE = -1; nosuchcmd-r1 replace a.py; `$rc = `$LASTEXITCODE; `"exit=`$rc`"; exit `$rc"
      'preset -1, found, exit'       = "`$global:LASTEXITCODE = -1; & '$stubW' replace a.py '--input=$req' > `$null; `$rc = `$LASTEXITCODE; `"exit=`$rc`"; exit `$rc"
    }
    foreach ($k in $pc.Keys) {
      $o = & $ps -NoProfile -Command $pc[$k] 2>&1; Show "$ps : $k" $o $LASTEXITCODE
    }
  }
  $o = & cmd /v:on /c "`"$stubW`" replace a.py `"--input=$req`" >nul & echo exit=!errorlevel! & exit !errorlevel!" 2>&1; Show 'cmd /v:on: echo & exit' $o $LASTEXITCODE
  $o = & cmd /v:on /c "nosuchcmd-r1 replace a.py & echo exit=!errorlevel! & exit !errorlevel!" 2>&1; Show 'cmd /v:on: not found, exit' $o $LASTEXITCODE
  $bat = Join-Path $dir 'r1_exit3.cmd'
  [IO.File]::WriteAllText($bat, "@echo off`r`n`"$stubW`" replace a.py `"--input=$req`" >nul`r`necho exit=%errorlevel%`r`nexit /b %errorlevel%`r`n", [Text.UTF8Encoding]::new($false))
  $o = & cmd /c "`"$bat`"" 2>&1; Show 'cmd batch: echo, exit /b' $o $LASTEXITCODE
  $env:STUB_EXIT = '0'
  "PS " + $PSVersionTable.PSVersion.ToString() + " / 5.1: " + (& powershell -NoProfile -Command '$PSVersionTable.PSVersion.ToString()')
  "OS " + [Environment]::OSVersion.VersionString
} finally { $m.ReleaseMutex(); $m.Dispose() }
