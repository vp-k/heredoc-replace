param([string]$Stub, [string]$Req)
"PS " + $PSVersionTable.PSVersion.ToString()
$env:STUB_EXIT = '10'
$PSNativeCommandUseErrorActionPreference = $true
$ErrorActionPreference = 'Stop'

# A: both settings on, output assigned
$o = $null
try {
  $o = & $Stub write a.py --input $Req
  "A no exception LASTEXITCODE=$LASTEXITCODE"
} catch {
  "A exception " + $_.Exception.GetType().Name + " LASTEXITCODE=$LASTEXITCODE assigned=" + [bool]$o
}

# B: both settings on, output not assigned
try {
  & $Stub write a.py --input $Req | Select-Object -Last 1
  "B no exception LASTEXITCODE=$LASTEXITCODE"
} catch {
  "B exception LASTEXITCODE=$LASTEXITCODE"
}

# C: turn the preference off in a child scope only
& {
  $PSNativeCommandUseErrorActionPreference = $false
  $o = & $Stub write a.py --input $Req
  "C LASTEXITCODE=$LASTEXITCODE last=" + $o[-1]
}
"C after scope: preference=$PSNativeCommandUseErrorActionPreference"

# D: 2>&1 with the preference off
& {
  $PSNativeCommandUseErrorActionPreference = $false
  $o = & $Stub write a.py --input $Req 2>&1
  "D LASTEXITCODE=$LASTEXITCODE count=" + $o.Count
}
$env:STUB_EXIT = '0'
