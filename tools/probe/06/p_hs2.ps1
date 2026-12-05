param([string]$Stub)
"PS " + $PSVersionTable.PSVersion.ToString()
'started'
@'
@@@ WRITE t9k2
'@
'body-after-terminator-ran'
'@ | & $Stub write a.py | Select-String '^(src|0000)'
