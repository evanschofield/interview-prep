<#
.SYNOPSIS
Finds common problems and suggests fixes. Changes nothing. Exits with 1 when it finds a problem.
.PARAMETER VerifyModel
Also compare the model with its checksum, which takes up to a minute.
#>
[CmdletBinding()]
param([switch]$VerifyModel)

. (Join-Path $PSScriptRoot 'lib\Common.ps1')

$script:failures = 0
function Write-Ok([string]$Text) { Write-Host "  ok    $Text" }
function Write-Note([string]$Text, [string]$Advice) { Write-Host "  note  $Text`n        $Advice" }
function Write-Failure([string]$Text, [string]$Fix) {
    Write-Host "  FAIL  $Text`n        Fix: $Fix"
    $script:failures++
}
function Complete-Doctor {
    if ($script:failures -eq 0) { Write-Host "`nNo problems found."; exit 0 }
    Write-Host "`nProblems found: $($script:failures)"
    exit 1
}

# Returns the state and health of a service, such as "running healthy". Empty when it has no container.
function Get-ServiceState([string]$Name) {
    $id = Invoke-Quiet { Invoke-Compose --profile tutor ps '-aq' $Name } | Select-Object -First 1
    if ($id) { return "$(docker inspect --format '{{.State.Status}} {{if .State.Health}}{{.State.Health.Status}}{{end}}' $id)".Trim() }
    return ''
}

function Test-ServiceState([string]$Name) {
    $state = Get-ServiceState $Name
    if ($state -in 'running healthy', 'running') { Write-Ok "$Name is running" }
    elseif ($state -eq 'running starting') { Write-Note "$Name is still starting" 'Wait a minute and run doctor again.' }
    elseif (-not $state) { Write-Failure "$Name has no container" 'Run scripts\start.ps1.' }
    else { Write-Failure "$Name is $state" "Read its log with: docker compose logs $Name. Then run scripts\start.ps1." }
}

Write-Host 'Docker'
$problem = Get-DockerProblem
if ($problem) {
    Write-Failure "Docker isn't usable" $problem
    Complete-Doctor
}
Write-Ok "Docker $(docker version --format '{{.Server.Version}}') with Compose $(docker compose version --short)"
$memory = [int64](docker info --format '{{.MemTotal}}') / 1MB
if ($memory -ge 6000) { Write-Ok "Docker has $([math]::Floor($memory / 1024)) GB of memory" }
else { Write-Note "Docker has only $([int]$memory) MB of memory" 'Give WSL at least 6 GB in %USERPROFILE%\.wslconfig.' }
$free = Get-FreeDiskMB $Root
if ($free -ge 5000) { Write-Ok "$([math]::Floor($free / 1024)) GB of disk space is free" }
else { Write-Failure "Only $free MB of disk space is free" "Free some space. 'docker builder prune' removes the build cache of all your projects." }

Write-Host 'Setup'
if (-not (Test-Path -LiteralPath $EnvFile)) {
    Write-Failure "The app isn't set up" 'Run scripts\setup.ps1.'
    Complete-Doctor
}
if ((Get-EnvValue 'SANDBOX_TOKEN') -and (Get-EnvValue 'LLM_API_KEY')) { Write-Ok 'Tokens are set' }
else { Write-Failure 'A token is missing in .env' 'Run scripts\setup.ps1. It fills in missing tokens.' }
if (Test-EnvFilePrivate) { Write-Ok 'Only you can read .env' }
else { Write-Note 'Other users may be able to read .env' 'Run scripts\setup.ps1. It restricts access.' }
$null = Invoke-Quiet { Invoke-Compose config --quiet }
if ($LASTEXITCODE -eq 0) { Write-Ok 'The Compose configuration is valid' }
else { Write-Failure "The Compose configuration isn't valid" 'Run scripts\setup.ps1. For details, run: docker compose config --quiet' }
foreach ($name in 'python', 'java', 'cpp', 'typescript') {
    $null = Invoke-Quiet { docker image inspect "$(Get-SandboxImagePrefix)-${name}:local" }
    if ($LASTEXITCODE -eq 0) { Write-Ok "The $name image exists" }
    else { Write-Failure "The $name image is missing" 'Run scripts\setup.ps1 to build it.' }
}

Write-Host 'App'
Test-ServiceState 'sandbox-manager'
Test-ServiceState 'app'
$port = [int](Get-EnvValue 'APP_PORT')
if (Test-OwnPort $port) {
    $null = Invoke-Quiet { & "$env:SystemRoot\System32\curl.exe" --noproxy '*' --silent --fail --max-time 5 --output NUL "http://127.0.0.1:$port/api/v1/health" }
    if ($LASTEXITCODE -eq 0) { Write-Ok "The app answers at $(Get-AppUrl)" }
    else { Write-Failure "The app doesn't answer on port $port" 'Read its log with: docker compose logs app' }
}
elseif (Test-PortInUse $port) {
    Write-Failure "Another program uses port $port" 'Stop that program, or choose another port with: scripts\setup.ps1 -Port 8080'
}

Write-Host 'Tutor'
$tierId = Get-EnvValue 'TUTOR_TIER'
$gpu = Get-EnvValue 'TUTOR_GPU'
if (-not $tierId -or $tierId -eq 'none') {
    Write-Ok "No tutor model is installed, by choice. To add one, run scripts\setup.ps1 with -Tier and an ID from config\models.json."
    Complete-Doctor
}
$tier = Get-Tier $tierId
if (-not $tier) {
    Write-Failure "Tier '$tierId' no longer exists" 'Run scripts\setup.ps1 and choose another one.'
    Complete-Doctor
}
if (-not (Test-TierDownloaded $tier)) {
    Write-Failure 'The model file is missing or incomplete' "Run: scripts\setup.ps1 -Tier $tierId"
}
elseif ($VerifyModel -and (Get-FileHash -LiteralPath (Get-TierPath $tier) -Algorithm SHA256).Hash -ne $tier.sha256) {
    Write-Failure 'The model file is damaged' "Delete $(Get-TierPath $tier) and run: scripts\setup.ps1 -Tier $tierId"
}
else { Write-Ok "$($tier.model_name) is downloaded" }
Test-ServiceState 'llm'
if ($gpu -eq 'cpu') {
    Write-Note 'The tutor runs on the CPU, so replies are slow' 'On Windows, only NVIDIA GPUs work. If you have one, update its driver and run scripts\setup.ps1 again.'
}
elseif ((Get-ServiceState 'llm') -eq 'running healthy') {
    $devices = Invoke-Quiet { Invoke-Compose exec '-T' llm /app/llama-server --list-devices }
    if ("$devices" -match 'CUDA') { Write-Ok 'The tutor can use the GPU' }
    else { Write-Failure "The tutor can't use the GPU" 'Update the NVIDIA driver and restart Docker Desktop, or run: scripts\setup.ps1 -Gpu cpu' }
}
Complete-Doctor
