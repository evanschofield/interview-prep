<#
.SYNOPSIS
Starts the app.
#>
[CmdletBinding()]
param()

. (Join-Path $PSScriptRoot 'lib\Common.ps1')

if (-not (Test-Path -LiteralPath $EnvFile)) { Stop-Script "The app isn't set up. Run scripts\setup.ps1 first." }
Assert-Docker
Start-App
Write-Host "The app is running at $(Get-AppUrl)"
