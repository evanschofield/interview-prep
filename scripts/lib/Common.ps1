# Shared by the Windows scripts. Dot-source it, don't run it.
# It must work in Windows PowerShell 5.1, which is part of Windows.
# common.sh is the version for macOS, Linux and WSL. Change both together.

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version 2.0

$Root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$EnvFile = Join-Path $Root '.env'
$ModelsConfig = Join-Path $Root 'config\models.json'
$ModelsDir = Join-Path $Root 'models'
$HostDir = Join-Path $Root 'data\host'     # mounted into the app
$PresetsDir = Join-Path $Root 'data\llm'   # mounted into llama-server
$MinCompose = [version]'2.24'

function Write-Step([string]$Text) { Write-Host "`n==> $Text" }
function Write-Problem([string]$Text) { Write-Host "Warning: $Text" -ForegroundColor Yellow }

function Stop-Script([string]$Text, [int]$Code = 1) {
    Write-Host "Error: $Text" -ForegroundColor Red
    exit $Code
}

function Test-Interactive { -not [Console]::IsInputRedirected -and [Environment]::UserInteractive }

function Confirm-Choice([string]$Question, [bool]$Default) {
    $hint = if ($Default) { '[Y/n]' } else { '[y/N]' }
    $answer = Read-Host "$Question $hint"
    if (-not $answer) { return $Default }
    return $answer -match '^(y|yes)$'
}

# Runs a program, hides its error output and returns its lines. Windows PowerShell turns redirected error output into
# exceptions when the preference is Stop, so this lowers it. Check $LASTEXITCODE for the result.
function Invoke-Quiet([scriptblock]$Command) {
    $ErrorActionPreference = 'SilentlyContinue'
    & $Command 2>$null
}

# --- .env -------------------------------------------------------------------------------------------------------------

function Get-EnvValue([string]$Key) {
    if (-not (Test-Path -LiteralPath $EnvFile)) { return '' }
    $value = ''
    foreach ($line in [IO.File]::ReadAllLines($EnvFile)) {
        if ($line.StartsWith("$Key=")) { $value = $line.Substring($Key.Length + 1) }
    }
    return $value
}

# Lets only the current user read a file. The SID works in every display language.
function Protect-EnvFile([string]$Path) {
    $sid = [Security.Principal.WindowsIdentity]::GetCurrent().User.Value
    $null = Invoke-Quiet { & "$env:SystemRoot\System32\icacls.exe" $Path /inheritance:r /grant:r "*${sid}:(F)" }
    if ($LASTEXITCODE -ne 0) { Write-Problem "Couldn't restrict access to $Path." }
}

function Test-EnvFilePrivate {
    $me = [Security.Principal.WindowsIdentity]::GetCurrent().User.Value
    foreach ($rule in (Get-Acl -LiteralPath $EnvFile).GetAccessRules($true, $true, [Security.Principal.SecurityIdentifier])) {
        # Administrators and the system can read every file anyway.
        if ($rule.IdentityReference.Value -notin @($me, 'S-1-5-18', 'S-1-5-32-544')) { return $false }
    }
    return $true
}

function Write-EnvFile([string[]]$Lines) {
    $temporary = "$EnvFile.tmp"
    # Restrict the file before it holds a token.
    [IO.File]::WriteAllText($temporary, '')
    Protect-EnvFile $temporary
    [IO.File]::WriteAllText($temporary, (($Lines -join "`n") + "`n"))
    Move-Item -LiteralPath $temporary -Destination $EnvFile -Force
}

# Keeps comments and unknown keys.
function Set-EnvValue([string]$Key, [string]$Value) {
    $done = $false
    $lines = @(foreach ($line in [IO.File]::ReadAllLines($EnvFile)) {
            if (-not $line.StartsWith("$Key=")) { $line; continue }
            if (-not $done) { "$Key=$Value" }
            $done = $true
        })
    if (-not $done) { $lines += "$Key=$Value" }
    Write-EnvFile $lines
}

function New-Token {
    $bytes = New-Object byte[] 32
    $generator = [Security.Cryptography.RandomNumberGenerator]::Create()
    try { $generator.GetBytes($bytes) } finally { $generator.Dispose() }
    return -join ($bytes | ForEach-Object { $_.ToString('x2') })
}

# Creates .env when it is missing, and fills in empty tokens. Never replaces a token.
function Initialize-EnvFile {
    if (-not (Test-Path -LiteralPath $EnvFile)) { Write-EnvFile ([IO.File]::ReadAllLines((Join-Path $Root '.env.example'))) }
    foreach ($key in 'SANDBOX_TOKEN', 'LLM_API_KEY') {
        if (-not (Get-EnvValue $key)) { Set-EnvValue $key (New-Token) }
    }
    if (-not (Test-EnvFilePrivate)) { Protect-EnvFile $EnvFile }
}

function Get-ProjectName {
    if ($env:COMPOSE_PROJECT_NAME) { return $env:COMPOSE_PROJECT_NAME }
    $name = Get-EnvValue 'COMPOSE_PROJECT_NAME'
    if ($name) { return $name }
    return 'interview-prep'
}

# --- Docker -----------------------------------------------------------------------------------------------------------

# Runs Compose with .env as the only source of settings, so existing variables can't change what gets started.
# Uses $args because a param block would treat options such as -d as its own parameters.
function Invoke-Compose {
    $arguments = $args
    $project = Get-ProjectName
    $saved = @{}
    foreach ($name in 'APP_PORT', 'SANDBOX_TOKEN', 'LLM_API_KEY', 'COMPOSE_FILE', 'COMPOSE_PROFILES', 'COMPOSE_PATH_SEPARATOR',
        'TUTOR_TIER', 'TUTOR_GPU', 'TUTOR_GPU_OVERRIDE', 'LLM_FLAGS', 'LLM_MEMORY', 'APP_UID', 'APP_GID', 'DOCKER_SOCKET') {
        $saved[$name] = [Environment]::GetEnvironmentVariable($name)
        [Environment]::SetEnvironmentVariable($name, $null)
    }
    Push-Location -LiteralPath $Root
    try { & docker compose -p $project @arguments }
    finally {
        Pop-Location
        foreach ($name in $saved.Keys) { [Environment]::SetEnvironmentVariable($name, $saved[$name]) }
    }
}

# Returns a problem and its fix, or nothing when Docker is usable.
function Get-DockerProblem {
    if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
        return "Docker isn't installed. Install Docker Desktop: https://docs.docker.com/desktop/setup/install/windows-install/"
    }
    $os = Invoke-Quiet { docker info --format '{{.OSType}}' }
    if ($LASTEXITCODE -ne 0 -or -not $os) {
        return "Docker isn't running. Start Docker Desktop, wait until it's ready, and try again."
    }
    if ("$os".Trim() -ne 'linux') {
        return 'Docker runs Windows containers. In the Docker Desktop menu, choose "Switch to Linux containers".'
    }
    $version = "$(Invoke-Quiet { docker compose version --short })" -replace '^v', '' -replace '[-+].*$', ''
    $parsed = $null
    if (-not [version]::TryParse($version, [ref]$parsed) -or $parsed -lt $MinCompose) {
        return "Docker Compose $MinCompose or later is required, and this is '$version'. Update Docker Desktop."
    }
}

function Assert-Docker {
    $problem = Get-DockerProblem
    if ($problem) { Stop-Script $problem }
}

# Only tests change the prefix, so that they don't replace the images of a real install.
function Get-SandboxImagePrefix {
    if ($env:SANDBOX_IMAGE_PREFIX) { return $env:SANDBOX_IMAGE_PREFIX }
    return 'interview-prep-sandbox'
}

# Disposable containers belong to sandbox-manager, not to Compose. It removes them itself, unless it was killed.
# They inherit the labels that Compose gave their image, which also finds containers from an image before an update.
function Remove-SandboxContainer {
    foreach ($name in 'python', 'java', 'cpp', 'typescript') {
        $ids = @(docker ps -aq --filter "label=com.docker.compose.project=$(Get-ProjectName)" --filter "label=com.docker.compose.service=sandbox-$name")
        if ($ids) { $null = docker rm -f @ids }
    }
}

# Gives existing user data to the user that the app now runs as. That user changes when setup moves between Windows and
# WSL.
function Set-DataOwner {
    $volume = "$(Get-ProjectName)_app-data"
    $null = Invoke-Quiet { docker volume inspect $volume }
    if ($LASTEXITCODE -ne 0) { return }
    Invoke-Compose stop app
    docker run --rm --network none --read-only --cap-drop ALL --cap-add CHOWN --cap-add DAC_OVERRIDE --user 0:0 `
        --volume "${volume}:/data" --entrypoint /helper "$(Get-ProjectName)-app" `
        chown (Get-EnvValue 'APP_UID') (Get-EnvValue 'APP_GID') /data
    if ($LASTEXITCODE -ne 0) { Stop-Script "The app's data couldn't be prepared." }
}

# --- Hardware ---------------------------------------------------------------------------------------------------------

function Get-RamMB { [int64][math]::Floor((Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory / 1MB) }

function Get-NvidiaSmiOutput {
    $path = Join-Path $env:SystemRoot 'System32\nvidia-smi.exe'
    if (Test-Path -LiteralPath $path) { Invoke-Quiet { & $path --query-gpu=memory.total,name --format=csv,noheader,nounits } }
}

# Returns the GPUs that the tutor can use. Docker Desktop exposes only NVIDIA GPUs to containers.
function Get-UsableGpu {
    foreach ($line in @(Get-NvidiaSmiOutput)) {
        if ($line -match '^\s*(\d+)\s*,\s*(.+?)\s*$') {
            [pscustomobject]@{ name = $Matches[2]; memory_mb = [int]$Matches[1]; backend = 'cuda' }
        }
    }
}

# Matches the Hardware schema in api/openapi.yaml.
function Get-HardwareJson([object[]]$Gpus) {
    [ordered]@{ os = 'windows'; ram_mb = (Get-RamMB); gpus = @($Gpus | Where-Object { $_ }) } | ConvertTo-Json -Depth 4 -Compress
}

# --- Model tiers ------------------------------------------------------------------------------------------------------

function Get-ModelsConfig { [IO.File]::ReadAllText($ModelsConfig) | ConvertFrom-Json }
function Get-Tier([string]$Id) { (Get-ModelsConfig).tiers | Where-Object { $_.id -ceq $Id } }
function Get-CommonFlag { (Get-ModelsConfig).server.common_flags -join ' ' }

# Returns the largest tier that fits.
function Get-RecommendedTier([int]$MemoryMB) {
    (Get-ModelsConfig).tiers | Where-Object { $_.min_vram_mb -le $MemoryMB } |
        Sort-Object min_vram_mb -Descending | Select-Object -First 1
}

function Format-Gigabyte([double]$Bytes) { [string]::Format([Globalization.CultureInfo]::InvariantCulture, '{0:0.0} GB', $Bytes / 1e9) }

function Get-TierPath($Tier) { Join-Path $ModelsDir $Tier.file }

function Test-TierDownloaded($Tier) {
    $path = Get-TierPath $Tier
    return (Test-Path -LiteralPath $path) -and (Get-Item -LiteralPath $path).Length -eq $Tier.size_bytes
}

# Writes one llama-server preset per tier, named after the tier ID.
function Write-Preset([string]$ModelRoot) {
    $lines = @('; Written by setup from config/models.json. Changes here are lost.', 'version = 1')
    foreach ($tier in (Get-ModelsConfig).tiers) {
        $lines += '', "[$($tier.id)]", "model = $ModelRoot/$($tier.file)", "ctx-size = $($tier.context_tokens)"
        $flags = @($tier.flags)
        for ($i = 0; $i -lt $flags.Count; $i++) {
            $name = $flags[$i] -replace '^--', ''
            $value = 'true'
            if ($i + 1 -lt $flags.Count -and $flags[$i + 1] -notmatch '^--') { $i++; $value = $flags[$i] }
            $lines += "$name = $value"
        }
    }
    $null = New-Item -ItemType Directory -Force $PresetsDir
    [IO.File]::WriteAllText((Join-Path $PresetsDir 'presets.ini'), (($lines -join "`n") + "`n"))
}

# --- Downloads --------------------------------------------------------------------------------------------------------

# Resumes Destination.part. Destination appears only after the checksum matches. Returns whether it worked.
function Save-VerifiedFile([string]$Url, [string]$Destination, [int64]$Size, [string]$Sha256) {
    if ((Test-Path -LiteralPath $Destination) -and (Get-Item -LiteralPath $Destination).Length -eq $Size) {
        Write-Host "Already downloaded: $(Split-Path -Leaf $Destination)"
        return $true
    }
    $null = New-Item -ItemType Directory -Force (Split-Path -Parent $Destination)
    $part = "$Destination.part"
    $have = if (Test-Path -LiteralPath $part) { (Get-Item -LiteralPath $part).Length } else { 0 }
    if ($have -gt $Size) { Remove-Item -LiteralPath $part; $have = 0 }
    if ($have -lt $Size) {
        if ($have) { Write-Host "Resuming at $(Format-Gigabyte $have) of $(Format-Gigabyte $Size)" }
        # Part of Windows since 2018. Invoke-WebRequest can't resume and is much slower.
        $curl = Join-Path $env:SystemRoot 'System32\curl.exe'
        $progress = if ([Console]::IsErrorRedirected) { '-sS' } else { '--progress-bar' }
        $common = '--fail', '--location', $progress, '--retry', '5', '--retry-delay', '2', '--connect-timeout', '20', '--output', $part
        & $curl @common --continue-at - $Url | Out-Null
        # 33: the server can't resume. Start again from the beginning.
        if ($LASTEXITCODE -eq 33) {
            Remove-Item -LiteralPath $part
            & $curl @common $Url | Out-Null
        }
        if ($LASTEXITCODE -ne 0) {
            Write-Problem "The download stopped (curl error $LASTEXITCODE). Run the same command again to resume it."
            return $false
        }
    }
    Write-Host 'Checking the SHA-256 checksum'
    if ((Get-Item -LiteralPath $part).Length -ne $Size -or (Get-FileHash -LiteralPath $part -Algorithm SHA256).Hash -ne $Sha256) {
        Remove-Item -LiteralPath $part
        Write-Problem "The checksum of $(Split-Path -Leaf $Destination) doesn't match, so the file was deleted. Run the same command again."
        return $false
    }
    Move-Item -LiteralPath $part -Destination $Destination -Force
    return $true
}

# INTERVIEW_PREP_MODEL_HOST replaces the download host, for a mirror or a test. The checksum still applies.
function Save-Tier($Tier) {
    $site = if ($env:INTERVIEW_PREP_MODEL_HOST) { $env:INTERVIEW_PREP_MODEL_HOST } else { 'https://huggingface.co' }
    Save-VerifiedFile "$site/$($Tier.repo)/resolve/$($Tier.revision)/$($Tier.file)" (Get-TierPath $Tier) $Tier.size_bytes $Tier.sha256
}

# --- Ports and disk ---------------------------------------------------------------------------------------------------

function Test-PortInUse([int]$Port) {
    $listeners = [Net.NetworkInformation.IPGlobalProperties]::GetIPGlobalProperties().GetActiveTcpListeners()
    if ($listeners | Where-Object { $_.Port -eq $Port }) { return $true }
    # Hyper-V reserves port ranges that have no listener, so also try to use the port.
    $listener = New-Object Net.Sockets.TcpListener ([Net.IPAddress]::Loopback, $Port)
    try { $listener.Start(); return $false } catch { return $true } finally { $listener.Stop() }
}

function Test-OwnPort([int]$Port) {
    [bool](Invoke-Quiet { docker ps -q --filter "label=com.docker.compose.project=$(Get-ProjectName)" --filter "publish=$Port" })
}

function Test-PortAvailable([int]$Port) { -not (Test-PortInUse $Port) -or (Test-OwnPort $Port) }

function Get-NextFreePort {
    foreach ($port in 8080, 8088, 8888, 18080, 18081, 18082, 18083, 18084, 18085) {
        if (Test-PortAvailable $port) { return $port }
    }
}

function Get-FreeDiskMB([string]$Path) {
    [int64][math]::Floor((New-Object IO.DriveInfo ([IO.Path]::GetPathRoot($Path))).AvailableFreeSpace / 1MB)
}

function Get-AppUrl {
    $port = Get-EnvValue 'APP_PORT'
    if (-not $port -or $port -eq '80') { return 'http://localhost' }
    return "http://localhost:$port"
}

# --- Start ------------------------------------------------------------------------------------------------------------

# Exits with 1 when the app doesn't start. The app works without the tutor, so that is only a warning.
function Start-App {
    foreach ($folder in $ModelsDir, $HostDir, $PresetsDir) { $null = New-Item -ItemType Directory -Force $folder }
    Invoke-Compose up '-d' --wait --wait-timeout 180 sandbox-manager app
    if ($LASTEXITCODE -ne 0) {
        Write-Problem "The app didn't start. If the message above mentions a port, choose another one with 'scripts\setup.ps1 -Port 8080'."
        Stop-Script 'To find the cause, run scripts\doctor.ps1.'
    }
    $tier = Get-EnvValue 'TUTOR_TIER'
    if (-not $tier -or $tier -eq 'none') {
        $null = Invoke-Quiet { Invoke-Compose --profile tutor rm '-sf' llm }
        return
    }
    Invoke-Compose up '-d' llm
    if ($LASTEXITCODE -ne 0) {
        Write-Problem "The tutor didn't start. The rest of the app works without it. Run scripts\doctor.ps1 to find the cause."
    }
}
