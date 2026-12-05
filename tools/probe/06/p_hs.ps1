param([string]$Stub)
"PS " + $PSVersionTable.PSVersion.ToString()
@'
@@@ WRITE t9k2
'@ x
'@
'@ | & $Stub write a.py | Select-String '^(src|0000)'
