$ErrorActionPreference = 'Stop'
$req = @'
@@@ OLD 3f9a7c1e
    return a - b
@@@ NEW 3f9a7c1e
    return a + b
@@@ DONE 3f9a7c1e
@@@ END 3f9a7c1e {CK}

'@ -replace '\{CK\}', [char]0x2713
$f = Join-Path $PSScriptRoot 'out\req-3f9a7c1e.txt'
[IO.File]::WriteAllText($f, $req, [Text.UTF8Encoding]::new($false))
& (Join-Path $PSScriptRoot 'stub.exe') replace src/calc.py "--input=$f"
"exit=$LASTEXITCODE"
$PSVersionTable.PSVersion.ToString()
