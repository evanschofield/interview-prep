<#
.SYNOPSIS
Stops the app and keeps all data. Docker doesn't start it again until you run start.ps1.
#>
[CmdletBinding()]
param()

. (Join-Path $PSScriptRoot 'lib\Common.ps1')

if (-not (Test-Path -LiteralPath $EnvFile)) { Stop-Script "The app isn't set up." }
Assert-Docker
Invoke-Compose --profile tutor stop
if ($LASTEXITCODE -ne 0) { Stop-Script "The app couldn't be stopped." }
Remove-SandboxContainer
Write-Host 'The app is stopped. Your data is kept.'
