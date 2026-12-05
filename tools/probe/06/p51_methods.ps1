param([string]$Stub, [string]$Out)
# Saved without BOM. The check character is built from its code point.
$ck = [string][char]0x2713
$r = "@@@ OLD t9k2`n" + [string][char]0xD55C + "a`n@@@ NEW t9k2`n" + [string][char]0xD55C + "b`n@@@ DONE t9k2`n@@@ END t9k2 $ck`n"
"PS " + $PSVersionTable.PSVersion.ToString() + " OutputEncoding=" + $OutputEncoding.WebName
$r > "$Out\m_redirect.txt"
$r | Out-File "$Out\m_outfile.txt"
$r | Out-File -Encoding utf8 "$Out\m_outfile_utf8.txt"
$r | Set-Content -Encoding UTF8 "$Out\m_setcontent_utf8.txt"
[IO.File]::WriteAllText("$Out\m_writealltext.txt", $r, (New-Object System.Text.UTF8Encoding $false))
foreach ($n in 'm_redirect','m_outfile','m_outfile_utf8','m_setcontent_utf8','m_writealltext') {
  $b = [IO.File]::ReadAllBytes("$Out\$n.txt")
  "{0} len={1} head={2}" -f $n, $b.Length, (($b[0..5] | ForEach-Object { $_.ToString('X2') }) -join ' ')
}
"--- empty input value forms"
& $Stub write a.py --input '' 2>&1 | Select-Object -First 3
& $Stub write a.py --input= 2>&1 | Select-Object -First 3
"--- exit code preferences in 5.1"
$env:STUB_EXIT = '10'
$PSNativeCommandUseErrorActionPreference = $true
$ErrorActionPreference = 'Stop'
try {
  $o = & $Stub write a.py "--input=$Out\m_writealltext.txt"
  "5.1 no exception, LASTEXITCODE=$LASTEXITCODE last=" + $o[-1]
} catch {
  "5.1 exception " + $_.Exception.GetType().Name + " LASTEXITCODE=$LASTEXITCODE"
}
$env:STUB_EXIT = '0'
