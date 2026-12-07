$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

$installer = 'https://astral.sh/uv/0.13.10/install.ps1'
$install = $args.Count -gt 0 -and $args[0] -eq 'install'

function Format-Argument([string]$value) {
    if ($value -and $value -notmatch '[\s"]') { return $value }
    return '"' + ($value -replace '(\\*)"', '$1$1\"' -replace '(\\+)$', '$1$1') + '"'
}

$rest = @($args | Select-Object -Skip ([int]$install) | ForEach-Object { Format-Argument $_ })

function Find-Uv {
    $found = Get-Command uv.exe -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($found) { return $found.Source }
    $folders = @($env:UV_INSTALL_DIR, $env:XDG_BIN_HOME, (Join-Path $HOME '.local\bin'), (Join-Path $env:LOCALAPPDATA 'Microsoft\WinGet\Links'), (Join-Path $HOME '.cargo\bin'))
    foreach ($folder in $folders) {
        if (-not $folder) { continue }
        $candidate = Join-Path $folder 'uv.exe'
        if (Test-Path -LiteralPath $candidate -PathType Leaf) { return $candidate }
    }
    return $null
}

function Install-Uv {
    if (-not $env:CLAUDE_PLUGIN_DATA) { return }
    $setup = Join-Path $env:CLAUDE_PLUGIN_DATA 'setup'
    $logs = Join-Path $env:CLAUDE_PLUGIN_DATA 'logs'
    New-Item -ItemType Directory -Force -Path $setup, $logs | Out-Null
    $attempted = Join-Path $setup 'attempted'
    if ((Test-Path -LiteralPath $attempted) -and (Get-Item -LiteralPath $attempted).LastWriteTimeUtc -gt [DateTime]::UtcNow.AddHours(-1)) { return }
    try {
        $lock = [IO.File]::Open((Join-Path $setup 'lock'), 'OpenOrCreate', 'ReadWrite', 'None')
    } catch {
        return
    }
    $log = Join-Path $logs 'setup.log'
    $ErrorActionPreference = 'Continue'
    try {
        if (Find-Uv) { return }
        Set-Content -LiteralPath $attempted -Value ([DateTime]::UtcNow.ToString('o'))
        & (Join-Path $PSHOME 'powershell.exe') -NoProfile -NonInteractive -ExecutionPolicy Bypass -Command "`$ProgressPreference = 'SilentlyContinue'; [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12; Invoke-RestMethod '$installer' | Invoke-Expression" *> $log
    } catch {
        Add-Content -LiteralPath $log -Value "$_"
    } finally {
        $lock.Dispose()
    }
}

$uv = Find-Uv
if (-not $uv -and $install) {
    Install-Uv
    $uv = Find-Uv
}
if (-not $uv) { exit 0 }
$env:PATH = (Split-Path -Parent $uv) + ';' + $env:PATH
& $uv @rest
exit $LASTEXITCODE
