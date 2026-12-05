param(
  [string]$Doc = (Join-Path $PSScriptRoot '../../../docs/03_edit_engine_v1.md'),
  [string]$Dir = $PSScriptRoot
)
# Checks every hex run and removed/added pair in the doc against probe output.
$ex = [IO.File]::ReadAllText("$Dir\docex.txt")
$enc = [IO.File]::ReadAllText("$Dir\enc.txt")
$all = ($ex + "`n" + $enc) -replace ' {2,}', ' '

# entries: after hex -> list of "r/a"
$entries = @()
$cur = $null
foreach ($l in $ex -split "`n") {
  if ($l -match '^== ') { $cur = [ordered]@{ name = $l; after = $null; ra = $null; err = $null }; $entries += $cur; continue }
  if ($null -eq $cur) { continue }
  if ($l -match '^\s+after hex\s*(.*)$') { $cur.after = $Matches[1].Trim() }
  elseif ($l -match '^\s+removed=(\d+) added=(\d+)') { $cur.ra = "$($Matches[1])/$($Matches[2])" }
  elseif ($l -match '^\s+ERR (.*)$') { $cur.err = $Matches[1] }
}
# write lines: "  overwrite ...  HEX removed X added Y"
$writes = @()
foreach ($l in $ex -split "`n") {
  if ($l -match '^\s+(overwrite|new file)') { $writes += ($l -replace ' {2,}', ' ') }
}

$t = [IO.File]::ReadAllText($Doc, [Text.Encoding]::UTF8)
$lines = $t -split "`n"
$bad = 0; $ok = 0; $pairs = 0
# E3 code block: join hex across lines
$inCode = $false; $block = @()
for ($i = 0; $i -lt $lines.Count; $i++) {
  $l = $lines[$i]
  if ($l -match '^```') {
    if ($inCode -and ($block -join "`n") -match '원본') {
      $joined = ($block -join ' ')
      $orig = [regex]::Match($joined, '원본\s+(.*?)\s+결과').Groups[1].Value -replace '\s+', ' '
      $res = [regex]::Match($joined, '결과\s+(.*?)\s+removed').Groups[1].Value -replace '\s+', ' '
      $ra = [regex]::Match($joined, 'removed=(\d+) added=(\d+)')
      $hit = @($entries | Where-Object { $_.after -eq $res -and $_.ra -eq "$($ra.Groups[1].Value)/$($ra.Groups[2].Value)" })
      if ($all.Contains($orig) -and $hit) { $ok++; "OK   E3 block -> $($hit[0].name)" } else { $bad++; "BAD  E3 block orig=$($all.Contains($orig)) res=$res" }
    }
    $inCode = -not $inCode; $block = @(); continue
  }
  if ($inCode) { $block += $l; continue }
  $runs = @([regex]::Matches($l, '`((?:[0-9A-F]{2} )*[0-9A-F]{2})`') | ForEach-Object { $_.Groups[1].Value })
  foreach ($r in $runs) {
    if ($all.Contains($r)) { $ok++ } else { $bad++; "MISS L$($i+1) [$r] :: $l" }
  }
  # pair check: last hex run is the result
  $pm = [regex]::Match($l, '(?:removed=(\d+) added=(\d+))|(?:\| (\d+)/(\d+) \|)|(?:` (\d+)/(\d+) \|)')
  if ($pm.Success -and $runs.Count -gt 0) {
    $g = $pm.Groups
    $ra = if ($g[1].Success) { "$($g[1].Value)/$($g[2].Value)" } elseif ($g[3].Success) { "$($g[3].Value)/$($g[4].Value)" } else { "$($g[5].Value)/$($g[6].Value)" }
    $res = $runs[-1]
    $pairs++
    $hit = @($entries | Where-Object { $_.after -eq $res -and $_.ra -eq $ra })
    $whit = $writes | Where-Object { $_.Contains($res) -and $_.Contains("removed $($ra.Split('/')[0]) added $($ra.Split('/')[1])") }
    if (-not $hit -and -not $whit) { $bad++; "PAIR L$($i+1) res=[$res] ra=$ra :: $l" }
  }
}
"hex ok=$ok bad=$bad pairs checked=$pairs"
