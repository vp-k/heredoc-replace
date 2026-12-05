$ErrorActionPreference = 'Continue'
$me = Get-Process -Id $PID; $me.PriorityClass = 'Idle'
$me.ProcessorAffinity = [int64][math]::Max(1, [math]::Pow(2, [Environment]::ProcessorCount) - 2)
$P = $PSScriptRoot; $S = "$P\samples"; $WT = "$P\wt"; $TMP = "$P\tmp"; $OUT = "$P\out"; $R = "$P\runner\runner.exe"
$m = [Threading.Mutex]::new($false, 'Global\myedit-probe'); [void]$m.WaitOne()
$rows = [Collections.Generic.List[string]]::new()
try {
  $cp = @('-copy', "$P\check.py")
  foreach ($f in 'py_good.py','py_bad.py','py_warn.py','py_deep.py','py_nul.py','empty.txt') {
    $rows.Add(((& $R -label "py2:$f" -tool python3 -wt $WT -tmp $TMP -out $OUT -mode 'file:input.py' -privtemp -in "$S\$f" '-a=-I' '-a=-S' '-a=-B' '-a=check.py' '-a=py' '-a=input.py' @cp) -join ' '))
  }
  foreach ($f in 'json_good.json','json_bad.json','json_nan.json','json_bom.json','empty.txt') {
    $rows.Add(((& $R -label "json2:$f" -tool python3 -wt $WT -tmp $TMP -out $OUT -mode 'file:input.json' -privtemp -in "$S\$f" '-a=-I' '-a=-S' '-a=-B' '-a=check.py' '-a=json' '-a=input.json' @cp) -join ' '))
  }
  $rows.Add(((& $R -label "py2:badarg" -tool python3 -wt $WT -tmp $TMP -out $OUT -mode 'file:input.py' -privtemp -in "$S\py_good.py" '-a=-I' '-a=-S' '-a=-B' '-a=check.py' '-a=zz' '-a=input.py' @cp) -join ' '))
} finally { $m.ReleaseMutex(); $m.Dispose() }
[IO.File]::WriteAllText("$P\results_py2.tsv", (($rows -join "`n") + "`n"))
$rows
