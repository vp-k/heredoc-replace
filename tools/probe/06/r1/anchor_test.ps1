# r1 probe: the 06 anchor-reading snippet against 03 line splitting.
# Expected arrays are written by hand from 03: BOM stripped, LF ends a line,
# one CR before LF dropped, lone CR is content, no extra line after a final LF.
$me = Get-Process -Id $PID; $me.PriorityClass = 'Idle'
$me.ProcessorAffinity = [int64][math]::Max(1, [math]::Pow(2, [Environment]::ProcessorCount) - 2)
$m = New-Object Threading.Mutex($false, 'Global\myedit-probe')
[void]$m.WaitOne()
try {
  $here = Split-Path -Parent $MyInvocation.MyCommand.Path
  $snippet = Join-Path $here 'snippet.ps1'
  $work = Join-Path $here 'cases'
  if (-not (Test-Path $work)) { [void](New-Item -ItemType Directory -Path $work) }
  $han = [string][char]0xD55C
  $cases = @(
    @{ n = 'lone CR mid';      b = @(0x61,0x0D,0x62,0x0A,0x63,0x0A); e = @('   1| a<CR>b', '   2| c') },
    @{ n = 'trailing lone CR'; b = @(0x61,0x0D);                     e = @('   1| a<CR>') },
    @{ n = 'empty';            b = @();                              e = @() },
    @{ n = 'BOM only';         b = @(0xEF,0xBB,0xBF);                e = @() },
    @{ n = 'BOM + text';       b = @(0xEF,0xBB,0xBF,0x78,0x0A);      e = @('   1| x') },
    @{ n = 'trailing spaces';  b = @(0x78,0x20,0x20,0x0A);           e = @('   1| x  ') },
    @{ n = 'CRLF';             b = @(0x61,0x0D,0x0A,0x62,0x0D,0x0A); e = @('   1| a', '   2| b') },
    @{ n = 'no final LF';      b = @(0x61,0x0A,0x62);                e = @('   1| a', '   2| b') },
    @{ n = 'CR CR LF';         b = @(0x0D,0x0D,0x0A);                e = @('   1| <CR>') },
    @{ n = 'a LF CR';          b = @(0x61,0x0A,0x0D);                e = @('   1| a', '   2| <CR>') },
    @{ n = 'tab';              b = @(0x09,0x78,0x0A);                e = @("   1| `tx") },
    @{ n = 'single LF';        b = @(0x0A);                          e = @('   1| ') },
    @{ n = 'BOM + CRLF';       b = @(0xEF,0xBB,0xBF,0x61,0x0D,0x0A); e = @('   1| a') },
    @{ n = 'Korean';           b = @(0xED,0x95,0x9C,0x0A);           e = @("   1| $han") }
  )
  # Change $PWD away from the process directory to check relative paths.
  [Environment]::CurrentDirectory = $here
  Set-Location -LiteralPath $work
  $fail = 0; $i = 0
  foreach ($c in $cases) {
    $i++
    $name = "case$i.bin"
    [IO.File]::WriteAllBytes((Join-Path $work $name), [byte[]]$c.b)
    $p = $name
    $out = @(. $snippet)
    $ok = ($out.Count -eq $c.e.Count)
    if ($ok) { for ($j = 0; $j -lt $out.Count; $j++) { if ($out[$j] -cne $c.e[$j]) { $ok = $false } } }
    if (-not $ok) { $fail++ }
    "{0,-17} {1}  got={2}" -f $c.n, $(if ($ok) { 'PASS' } else { 'FAIL' }), (($out | ForEach-Object { "[$_]" }) -join '')
  }
  "fail=$fail of $($cases.Count)  PS " + $PSVersionTable.PSVersion.ToString() + "  process cwd=" + [Environment]::CurrentDirectory + "  PWD=" + $PWD.Path
} finally { $m.ReleaseMutex(); $m.Dispose() }
