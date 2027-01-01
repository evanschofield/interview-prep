<#
.SYNOPSIS
Sets up and starts the app on Windows. Safe to run again: it keeps tokens, data and finished downloads.

.DESCRIPTION
Without a terminal, use -Yes, -Tier or -NoTutor.

.PARAMETER Tier
Install this tutor model without asking. IDs are in config\models.json.
.PARAMETER NoTutor
Install without a tutor model.
.PARAMETER Yes
Accept the recommended model, or the one you chose before, and any suggested port.
.PARAMETER Port
Serve the app on this port. The default is 80.
.PARAMETER Gpu
Override GPU detection. Setup remembers it until you use auto.
.PARAMETER NoStart
Prepare everything, but don't start the app.

.EXAMPLE
powershell -ExecutionPolicy Bypass -File scripts\setup.ps1
#>
[Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSReviewUnusedParameter', '', Justification = 'Invoke-Setup reads them')]
[CmdletBinding()]
param(
    [string]$Tier = '',
    [switch]$NoTutor,
    [switch]$Yes,
    [ValidateRange(0, 65535)][int]$Port = 0,
    [ValidateSet('auto', 'cpu', 'cuda')][string]$Gpu,
    [switch]$NoStart
)

. (Join-Path $PSScriptRoot 'lib\Common.ps1')

# Language images and build cache
$ImagesDiskMB = 12000

function Select-Port([int]$Requested, [bool]$AcceptSuggestion) {
    $port = $Requested
    if (-not $port -and -not [int]::TryParse((Get-EnvValue 'APP_PORT'), [ref]$port)) { $port = 80 }
    if (Test-PortAvailable $port) { return $port }
    if ($Requested) { Stop-Script "Port $port isn't available. Choose another one with -Port." }
    $free = Get-NextFreePort
    if (-not $free) { Stop-Script "Port $port and the usual alternatives are in use. Choose one with -Port." }
    if (-not $AcceptSuggestion -and (Test-Interactive)) {
        if (-not (Confirm-Choice "Port $port isn't available. Use $free instead?" $true)) { Stop-Script 'Choose a port with -Port.' }
    }
    else { Write-Host "Port $port isn't available. Using $free instead." }
    return $free
}

# Returns a tier, or nothing for no tutor.
function Select-Tier([string]$Requested, [bool]$SkipTutor, [bool]$AcceptSuggestion, [int]$MemoryMB) {
    $recommended = Get-RecommendedTier $MemoryMB
    if ($SkipTutor) { return }
    if ($Requested) { return Get-Tier $Requested }
    $previous = Get-EnvValue 'TUTOR_TIER'
    if ($previous -eq 'none') {
        Write-Host 'Keeping your choice: no tutor model. To add one, use -Tier.'
        return
    }
    if ($previous) {
        $tier = Get-Tier $previous
        if ($tier -and ($AcceptSuggestion -or (Test-TierDownloaded $tier))) {
            Write-Host "Keeping your choice: $($tier.model_name). To change it, use -Tier or -NoTutor."
            return $tier
        }
    }
    if ($AcceptSuggestion) { return $recommended }
    if (-not (Test-Interactive)) {
        Stop-Script 'Choose a tutor model with -Tier, accept the recommended one with -Yes, or skip it with -NoTutor.'
    }
    $ids = @((Get-ModelsConfig).tiers | ForEach-Object { $_.id })
    Write-Host "The tutor runs a language model on this computer. Choose one to download from huggingface.co:`n"
    foreach ($tier in (Get-ModelsConfig).tiers) {
        $mark = if ($tier.id -eq $recommended.id) { '  (recommended)' } else { '' }
        Write-Host ('  {0,-6} {1,-34} {2,8} download, {3} license{4}' -f $tier.id, $tier.model_name, (Format-Gigabyte $tier.size_bytes), $tier.license, $mark)
        Write-Host "         $($tier.quality_note)"
    }
    Write-Host "  none   No tutor. Written hints still work.`n"
    while ($true) {
        $answer = Read-Host "Model [$($recommended.id)]"
        if (-not $answer) { return $recommended }
        if ($answer -eq 'none') { return }
        if ($answer -in $ids) { return Get-Tier $answer.ToLowerInvariant() }
        Write-Host "Type one of: $($ids -join ' ') none"
    }
}

function Assert-Disk([string]$Folder, [int64]$NeededMB, [string]$Purpose) {
    $free = Get-FreeDiskMB $Folder
    if ($free -lt $NeededMB) {
        Stop-Script "About $([math]::Floor($NeededMB / 1000)) GB of free disk space is needed for $Purpose, and drive $([IO.Path]::GetPathRoot($Folder)) has $([math]::Floor($free / 1000)) GB."
    }
}

function Assert-DiskSpace($Tier, [string]$GpuType) {
    $models = 1000
    $images = $ImagesDiskMB
    if ($Tier) {
        if (-not (Test-TierDownloaded $Tier)) { $models += [int]($Tier.size_bytes / 1MB) }
        if ($GpuType -eq 'cuda') { $images += 8000 }
    }
    # Nothing large is left to create once the images exist.
    if (Invoke-Quiet { Invoke-Compose images '-q' app }) { $images = 2000 }
    # Docker Desktop keeps images in a virtual disk in this folder, unless the user moved it.
    $store = $env:LOCALAPPDATA
    if ([IO.Path]::GetPathRoot($store) -eq [IO.Path]::GetPathRoot($Root)) { Assert-Disk $Root ($models + $images) 'the app' }
    else {
        Assert-Disk $Root $models 'the app'
        Assert-Disk $store $images 'Docker images'
    }
}

function Set-TutorConfig($Tier, [string]$GpuType) {
    $files = 'compose.yaml'
    $profiles = ''
    if ($Tier) {
        $profiles = 'tutor'
        if ($GpuType -eq 'cuda') { $files = 'compose.yaml:compose.cuda.yaml' }
        # Leave a quarter of Docker's memory to the app and the sandbox.
        $memory = [int64](docker info --format '{{.MemTotal}}')
        Set-EnvValue 'LLM_MEMORY' "$([math]::Floor($memory * 3 / 4 / 1MB))m"
        Set-EnvValue 'LLM_FLAGS' (Get-CommonFlag)
    }
    Set-EnvValue 'COMPOSE_PATH_SEPARATOR' ':'
    Set-EnvValue 'COMPOSE_FILE' $files
    Set-EnvValue 'COMPOSE_PROFILES' $profiles
    Set-EnvValue 'TUTOR_GPU' $GpuType
    Set-EnvValue 'TUTOR_TIER' $(if ($Tier) { $Tier.id } else { 'none' })
}

function Invoke-Setup {
    if ($Tier -and $NoTutor) { Stop-Script 'Use either -Tier or -NoTutor.' 2 }
    if ($Tier -and -not (Get-Tier $Tier)) {
        Stop-Script "Unknown tier '$Tier'. Available: $(((Get-ModelsConfig).tiers | ForEach-Object { $_.id }) -join ' ')" 2
    }

    Write-Step 'Checking Docker'
    Assert-Docker
    Write-Host 'Docker is ready.'

    Write-Step 'Checking hardware'
    $gpus = @(Get-UsableGpu)
    $best = $gpus | Sort-Object memory_mb -Descending | Select-Object -First 1
    $override = if ($Gpu) { $Gpu } else { Get-EnvValue 'TUTOR_GPU_OVERRIDE' }
    if ($override -eq 'auto') { $override = '' }
    $gpuType = if ($override) { $override } elseif ($best) { 'cuda' } else { 'cpu' }
    $memory = if ($best -and $gpuType -eq 'cuda') { $best.memory_mb } else { 0 }
    # A GPU that the tutor can't use would lead the app to recommend a model that is too large.
    if ($gpuType -eq 'cpu') { $gpus = @() }
    $null = New-Item -ItemType Directory -Force $HostDir, $ModelsDir
    [IO.File]::WriteAllText((Join-Path $HostDir 'hardware.json'), (Get-HardwareJson $gpus) + "`n")
    $gpuText = if ($memory) { "$gpuType with $([math]::Round($memory / 1024)) GB" } else { $gpuType }
    Write-Host "windows, $([math]::Round((Get-RamMB) / 1024)) GB of RAM, tutor on $gpuText"

    Write-Step 'Choosing a tutor model'
    $choice = Select-Tier $Tier $NoTutor.IsPresent $Yes.IsPresent $memory
    if ($choice) { Write-Host "$($choice.model_name), $(Format-Gigabyte $choice.size_bytes), $($choice.license) license" }
    else { Write-Host 'No tutor model.' }
    Assert-DiskSpace $choice $gpuType

    Write-Step 'Writing settings'
    Initialize-EnvFile
    $appPort = Select-Port $Port $Yes.IsPresent
    Set-EnvValue 'COMPOSE_PROJECT_NAME' (Get-ProjectName)
    Set-EnvValue 'APP_PORT' "$appPort"
    # Docker Desktop maps the ownership of files in Windows folders itself. Setup in WSL may have saved another user.
    Set-EnvValue 'APP_UID' '65532'
    Set-EnvValue 'APP_GID' '65532'
    Write-Preset '/models'
    Write-Host 'Settings are in .env. Existing tokens are kept.'

    if ($choice) {
        Write-Step 'Downloading the model'
        if (-not (Save-Tier $choice)) { Stop-Script "The model isn't complete. Run setup again to resume, or use -NoTutor." }
    }
    Set-TutorConfig $choice $gpuType
    Set-EnvValue 'TUTOR_GPU_OVERRIDE' $override

    Write-Step 'Building images. The first time takes several minutes.'
    Invoke-Compose --profile images build
    if ($LASTEXITCODE -ne 0) { Stop-Script "The images couldn't be built." }
    Set-DataOwner
    if ($choice) {
        Invoke-Compose pull llm
        if ($LASTEXITCODE -ne 0) { Stop-Script "The llama.cpp image couldn't be downloaded. Run setup again." }
    }

    if ($NoStart) {
        Write-Host "`nSetup is complete. Start the app with scripts\start.ps1."
        return
    }
    Write-Step 'Starting'
    Start-App
    Write-Host "`nThe app is running at $(Get-AppUrl)"
}

# Tests dot-source this file to call single functions.
if ($MyInvocation.InvocationName -ne '.') { Invoke-Setup }
