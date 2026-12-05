param([string]$Stub, [string]$Out)
# Saved as UTF-8 without BOM on purpose. Literal check character below.
$r = @'
@@@ WRITE t9k2
hi
@@@ DONE t9k2
@@@ END t9k2 ✓
'@
"PS " + $PSVersionTable.PSVersion.ToString()
[IO.File]::WriteAllText("$Out\p51_nobom_literal.txt", $r, (New-Object System.Text.UTF8Encoding $false))
& $Stub write a.py "--input=$Out\p51_nobom_literal.txt"
