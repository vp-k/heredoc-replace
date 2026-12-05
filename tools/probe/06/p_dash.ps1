param([string]$Stub)
"PS " + $PSVersionTable.PSVersion.ToString()
& $Stub write -- '-a.b.py' | Select-String '^arg'
& $Stub write ./-a.b.py | Select-String '^arg'