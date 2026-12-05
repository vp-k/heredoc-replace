# r1 probe: does the outer runner get the stub's exit code?
$me = Get-Process -Id $PID; $me.PriorityClass = 'Idle'
$me.ProcessorAffinity = [int64][math]::Max(1, [math]::Pow(2, [Environment]::ProcessorCount) - 2)
$m = [Threading.Mutex]::new($false, 'Global\myedit-probe')
[void]$m.WaitOne()
try {
  $dir = Split-Path -Parent $MyInvocation.MyCommand.Path
  $stubW = Join-Path $dir 'stub.exe'
  $req = Join-Path $dir 'req_t9k2.txt'
  $stubU = './stub.exe'
  $reqU = './req_t9k2.txt'
  $env:STUB_EXIT = '21'
  $bash = $env:MYEDIT_PROBE_GIT_BASH

  function Show($name, $out, $code) {
    $last = ($out | Where-Object { $_ -match '^exit=' }) -join ','
    "{0,-34} outer={1,-5} printed={2}" -f $name, $code, $last
  }

  $cases = [ordered]@{
    'bash: echo last'          = "$stubU replace a.py --input=$reqU >/dev/null; echo `"exit=`$?`""
    'bash: rc; echo; (exit rc)' = "$stubU replace a.py --input=$reqU >/dev/null; rc=`$?; echo `"exit=`$rc`"; (exit `$rc)"
    'bash: set -e; echo'       = "set -e; $stubU replace a.py --input=$reqU >/dev/null; echo `"exit=`$?`""
    'bash: not found'          = "nosuchcmd-r1 replace a.py; rc=`$?; echo `"exit=`$rc`"; (exit `$rc)"
  }
  Push-Location $dir
  try {
    foreach ($k in $cases.Keys) {
      $o = & $bash -c $cases[$k] 2>&1; Show $k $o $LASTEXITCODE
    }
  } finally { Pop-Location }

  foreach ($ps in @('pwsh', 'powershell')) {
    $pc = [ordered]@{
      'native last'          = "& '$stubW' replace a.py '--input=$req' | Out-Null"
      'native; print'        = "& '$stubW' replace a.py '--input=$req' | Out-Null; `"exit=`$LASTEXITCODE`""
      'native; print; exit'  = "& '$stubW' replace a.py '--input=$req' | Out-Null; `$rc = `$LASTEXITCODE; `"exit=`$rc`"; exit `$rc"
      'not found; print'     = "`$global:LASTEXITCODE = 0; nosuchcmd-r1 replace a.py; `"exit=`$LASTEXITCODE`""
      'not found; print; exit' = "`$global:LASTEXITCODE = 0; nosuchcmd-r1 replace a.py; `$rc = `$LASTEXITCODE; `"exit=`$rc`"; exit `$rc"
    }
    foreach ($k in $pc.Keys) {
      $o = & $ps -NoProfile -Command $pc[$k] 2>&1; Show "$ps : $k" $o $LASTEXITCODE
    }
  }

  # cmd: one line, %errorlevel% vs !errorlevel!
  $o = & cmd /c "`"$stubW`" replace a.py `"--input=$req`" >nul & echo exit=%errorlevel%" 2>&1; Show 'cmd: %errorlevel% one line' $o $LASTEXITCODE
  $o = & cmd /v:on /c "`"$stubW`" replace a.py `"--input=$req`" >nul & echo exit=!errorlevel!" 2>&1; Show 'cmd /v:on: !errorlevel!' $o $LASTEXITCODE
  $o = & cmd /v:on /c "nosuchcmd-r1 replace a.py & echo exit=!errorlevel!" 2>&1; Show 'cmd /v:on: not found' $o $LASTEXITCODE
  # cmd batch file, two lines
  $bat = Join-Path $dir 'r1_exit.cmd'
  [IO.File]::WriteAllText($bat, "@echo off`r`n`"$stubW`" replace a.py `"--input=$req`" >nul`r`necho exit=%errorlevel%`r`n", [Text.UTF8Encoding]::new($false))
  $o = & cmd /c "`"$bat`"" 2>&1; Show 'cmd batch: two lines' $o $LASTEXITCODE
  "PS " + $PSVersionTable.PSVersion.ToString()
  $env:STUB_EXIT = '0'
} finally { $m.ReleaseMutex(); $m.Dispose() }
