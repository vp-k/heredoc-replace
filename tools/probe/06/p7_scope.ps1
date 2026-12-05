param([string]$Stub, [string]$Req)
"PS " + $PSVersionTable.PSVersion.ToString()
$env:STUB_EXIT = '10'
$PSNativeCommandUseErrorActionPreference = $true
$ErrorActionPreference = 'Stop'
& {
  $PSNativeCommandUseErrorActionPreference = $false
  & $Stub write a.py "--input=$Req" | Select-Object -Last 1
  "exit=$LASTEXITCODE"
}
"after scope reached"