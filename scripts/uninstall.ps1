<#
.SYNOPSIS
Removes the app's containers, networks and images. Asks separately before deleting user data and models.
.PARAMETER Yes
Don't ask. Keeps user data and models unless you add the switches below.
.PARAMETER DeleteData
Also delete your progress, code, notes and chats.
.PARAMETER DeleteModels
Also delete downloaded models.
#>
[CmdletBinding()]
param([switch]$Yes, [switch]$DeleteData, [switch]$DeleteModels)

. (Join-Path $PSScriptRoot 'lib\Common.ps1')

Assert-Docker
$project = Get-ProjectName
$removeData = $DeleteData.IsPresent
$removeModels = $DeleteModels.IsPresent
if (-not $Yes) {
    if (-not (Test-Interactive)) { Stop-Script 'Use -Yes to uninstall without a terminal.' }
    if (-not (Confirm-Choice "Remove the containers, networks and images of '$project'?" $false)) { Stop-Script 'Nothing was removed.' }
    if (-not $removeData) { $removeData = Confirm-Choice "Also delete your progress, code, notes and chats? This can't be undone." $false }
    if (-not $removeModels) { $removeModels = Confirm-Choice 'Also delete downloaded models?' $false }
}

# Compose needs a .env file with tokens even to remove things.
Initialize-EnvFile
Invoke-Compose --profile '*' down --remove-orphans
if ($LASTEXITCODE -ne 0) { Stop-Script "The containers couldn't be removed." }
Remove-SandboxContainer
$images = @(docker images -q --filter "label=com.docker.compose.project=$project" | Sort-Object -Unique)
if ($images) { $null = docker rmi -f @images }

if ($removeData) {
    $volumes = @(docker volume ls -q --filter "label=com.docker.compose.project=$project")
    if ($volumes) { $null = docker volume rm @volumes }
    Write-Host 'Deleted your data.'
}
else { Write-Host "Kept your data in the Docker volume ${project}_app-data." }

if ($removeModels) {
    foreach ($tier in (Get-ModelsConfig).tiers) {
        $path = Get-TierPath $tier
        Remove-Item -LiteralPath $path, "$path.part" -Force -ErrorAction SilentlyContinue
    }
    if (Test-Path -LiteralPath $ModelsDir) {
        if (Get-ChildItem -LiteralPath $ModelsDir -Force) { Write-Host "Kept other files in $ModelsDir." }
        else { Remove-Item -LiteralPath $ModelsDir }
    }
    Write-Host 'Deleted the models.'
}
elseif (Test-Path -LiteralPath $ModelsDir) { Write-Host "Kept models in $ModelsDir." }

Remove-Item -LiteralPath $HostDir, $PresetsDir -Recurse -Force -ErrorAction SilentlyContinue
$data = Join-Path $Root 'data'
if ((Test-Path -LiteralPath $data) -and -not (Get-ChildItem -LiteralPath $data -Force)) { Remove-Item -LiteralPath $data }
Remove-Item -LiteralPath $EnvFile -Force
Write-Host 'Uninstalled. The llama.cpp images stay, because other programs may use them. To list them, run: docker images ghcr.io/ggml-org/llama.cpp'
Write-Host 'You can now delete this folder.'
