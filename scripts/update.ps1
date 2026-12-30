<#
.SYNOPSIS
Gets the latest version, rebuilds and restarts. Keeps settings, data and models.
.PARAMETER NoPull
Rebuild the version that is already here.
.PARAMETER Yes
Don't ask, even when a new version needs another model download.
#>
[CmdletBinding()]
param([switch]$NoPull, [switch]$Yes)

. (Join-Path $PSScriptRoot 'lib\Common.ps1')

if (-not (Test-Path -LiteralPath $EnvFile)) { Stop-Script "The app isn't set up. Run scripts\setup.ps1 first." }
if (-not $NoPull) {
    Write-Step 'Getting the latest version'
    $null = Invoke-Quiet { git -C $Root rev-parse --abbrev-ref '@{upstream}' }
    if ($LASTEXITCODE -ne 0) { Stop-Script 'This branch has no remote to update from. To rebuild the current version, use -NoPull.' }
    if (git -C $Root status --porcelain --untracked-files=no) {
        Stop-Script 'You have local changes. Commit or undo them first, or use -NoPull.'
    }
    git -C $Root pull --ff-only
    if ($LASTEXITCODE -ne 0) { Stop-Script "The latest version couldn't be downloaded." }
}
# Runs the new version of setup, which keeps everything that .env already says.
& (Join-Path $PSScriptRoot 'setup.ps1') -Yes:$Yes
exit $LASTEXITCODE
