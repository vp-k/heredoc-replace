$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
$work = [IO.Directory]::CreateTempSubdirectory('myedit-smb-').FullName
$project = Join-Path $work 'project'
$state = Join-Path $work 'state'
$stateRoot = Join-Path $state 'myedit'
$target = Join-Path $project 'target.txt'
$localAppData = $env:LOCALAPPDATA
try {
    $drive = [IO.Path]::GetPathRoot($work)
    $share = '\\localhost\' + $drive[0] + '$'
    if (!(Test-Path -LiteralPath $share -PathType Container)) {
        Write-Output 'manual_required=SMB (administrative share is unavailable)'
        return
    }
    $unc = $share + '\' + $work.Substring($drive.Length)
    $remoteProject = Join-Path $unc 'project'
    $remoteTarget = Join-Path $remoteProject 'target.txt'
    New-Item -ItemType Directory -Path $project,$stateRoot -Force | Out-Null
    $exe = Join-Path $work 'heredoc-replace.exe'
    go build -p 1 -o $exe ./cmd/myedit
    if ($LASTEXITCODE) { throw 'go build failed' }
    $inputPath = Join-Path $work 'request'
    [IO.File]::WriteAllText($inputPath, "@@@ WRITE abcd`nexpected`n@@@ DONE abcd`n@@@ END abcd ✓`n")
    Push-Location -LiteralPath $project
    try {
        $output = & $exe write $remoteTarget --root $remoteProject --input $inputPath --json
        $exitCode = $LASTEXITCODE
        Write-Output "SMB target exit=$exitCode $output"
        $result = $output | ConvertFrom-Json
        if ($exitCode -ne 22 -or $result.code -ne 'io-error' -or $result.detail -notlike '*remote NTFS is unsupported*' -or (Test-Path -LiteralPath $target)) {
            throw 'SMB target was not rejected safely'
        }
        $env:LOCALAPPDATA = Join-Path $unc 'state'
        $output = & $exe write target.txt --root $project --input $inputPath --json
        $exitCode = $LASTEXITCODE
        Write-Output "SMB state exit=$exitCode $output"
        $result = $output | ConvertFrom-Json
        if ($exitCode -ne 22 -or $result.code -ne 'io-error' -or $result.detail -notlike '*remote NTFS is unsupported*' -or (Test-Path -LiteralPath $target)) {
            throw 'SMB state was not rejected safely'
        }
    } finally {
        Pop-Location
    }
} finally {
    $env:LOCALAPPDATA = $localAppData
    if (Test-Path -LiteralPath $target) {
        Remove-Item -LiteralPath $target
    }
    foreach ($name in @('request', 'heredoc-replace.exe')) {
        Remove-Item -LiteralPath (Join-Path $work $name) -ErrorAction SilentlyContinue
    }
    foreach ($dir in @($stateRoot,$state,$project,$work)) {
        if (Test-Path -LiteralPath $dir -PathType Container) { [IO.Directory]::Delete($dir) }
    }
}
