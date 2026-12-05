param([string]$Exe, [string]$Out)
$a = @'
@@@ WRITE 9f2c
hello
@@@ DONE 9f2c
@@@ END 9f2c ✓
'@
$k = @'
@@@ OLD 9f2c
한a
@@@ NEW 9f2c
한b
@@@ DONE 9f2c
@@@ END 9f2c ✓
'@
"PS " + $PSVersionTable.PSVersion.ToString() + " OutputEncoding=" + $OutputEncoding.WebName
$a | & $Exe "$Out\ps51_ascii.bin"
$k | & $Exe "$Out\ps51_korean.bin"
$OutputEncoding = New-Object System.Text.UTF8Encoding $false
"OutputEncoding=" + $OutputEncoding.WebName + " (no BOM)"
$a | & $Exe "$Out\ps51u_ascii.bin"
$k | & $Exe "$Out\ps51u_korean.bin"
