param([string]$Exe, [string]$Out)
$a = @'
@@@ WRITE 9f2c
hello
@@@ DONE 9f2c
@@@ END 9f2c ✓
'@
$a | & $Exe "$Out\ps7_ascii.bin"
$k = @'
@@@ OLD 9f2c
한a
@@@ NEW 9f2c
한b
@@@ DONE 9f2c
@@@ END 9f2c ✓
'@
$k | & $Exe "$Out\ps7_korean.bin"
