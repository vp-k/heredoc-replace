param([string]$Stub, [string]$Out)
# How PowerShell passes --input=<path> forms to a native program.
"PS " + $PSVersionTable.PSVersion.ToString()
$p = Join-Path $Out 'sp dir\req.v1.txt'
$q = Join-Path $Out 'req.v1.txt'
[IO.File]::WriteAllText($p, "x`n", [Text.UTF8Encoding]::new($false))
[IO.File]::WriteAllText($q, "x`n", [Text.UTF8Encoding]::new($false))
"--- literal unquoted, no space"
& $Stub write a.py --input=.\req.v1.txt | Select-String '^arg'
"--- unquoted variable, no space"
& $Stub write a.py --input=$q | Select-String '^(arg|src)'
"--- unquoted variable, space"
& $Stub write a.py --input=$p | Select-String '^(arg|src)'
"--- quoted variable, space"
& $Stub write a.py "--input=$p" | Select-String '^(arg|src)'
"--- separate value, space"
& $Stub write a.py --input $p | Select-String '^(arg|src)'
"--- target with dot after dash"
& $Stub write -- -a.b.py | Select-String '^arg'
