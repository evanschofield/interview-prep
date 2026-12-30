# Tests the PowerShell scripts in a temporary copy, with a fake Docker and faked hardware. Needs Python.
# It never touches Docker or the .env file of this checkout.
# Defines functions that replace programs, so run it in its own process: powershell -File scripts\tests\run.ps1
[Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSReviewUnusedParameter', '', Justification = 'Fakes and check blocks')]
[Diagnostics.CodeAnalysis.SuppressMessageAttribute('PSAvoidGlobalVars', '', Justification = 'The scripts under test must see the fake docker')]
param()

$ErrorActionPreference = 'Stop'
$source = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$work = Join-Path ([IO.Path]::GetTempPath()) "interview-prep-test-$([guid]::NewGuid().ToString('N'))"
$repo = Join-Path $work 'repo'
$script:passed = 0
$script:failed = 0

function Test-Equal([string]$Name, $Expected, $Actual) {
    if ("$Expected" -ceq "$Actual") { $script:passed++; return }
    $script:failed++
    Write-Host "FAIL $Name`n  expected: $Expected`n  actual:   $Actual"
}
function Test-Contain([string]$Name, [string]$Part, [string]$Actual) {
    if ($Actual.Contains($Part)) { $script:passed++; return }
    $script:failed++
    Write-Host "FAIL $Name`n  expected: ...$Part...`n  actual:   $Actual"
}

# --- A copy of the repository with a tiny model and a fake docker ---------------------------------------------------------

$null = New-Item -ItemType Directory -Force "$repo\config", "$work\server", "$work\plain"
Copy-Item -Recurse "$source\scripts" "$repo\scripts"
Copy-Item "$source\.env.example", "$source\compose*.yaml" $repo
$bytes = New-Object byte[] 300000
(New-Object Random).NextBytes($bytes)
[IO.File]::WriteAllBytes("$work\model.gguf", $bytes)
$sha = (Get-FileHash "$work\model.gguf" -Algorithm SHA256).Hash.ToLowerInvariant()
$config = [IO.File]::ReadAllText("$source\config\models.json") -replace '"size_bytes": \d+', '"size_bytes": 300000' -replace '"sha256": "[0-9a-f]+"', "`"sha256`": `"$sha`""
[IO.File]::WriteAllText("$repo\config\models.json", $config)

$global:DockerCalls = New-Object Collections.ArrayList
$global:FakeCompose = '5.6.0'
$global:FakeOwnPort = ''
# Functions win over programs, also inside the scripts that this one calls.
function global:docker {
    $null = $global:DockerCalls.Add("$args")
    $global:LASTEXITCODE = 0
    switch -Wildcard ("$args") {
        '*OSType*' { 'linux' }
        '*MemTotal*' { '16000000000' }
        'compose version --short' { $global:FakeCompose }
        'ps -q*publish=*' { $global:FakeOwnPort }
    }
}

$servers = @()
function Start-FileServer([string]$State, [string]$Option) {
    $arguments = @("`"$source\scripts\tests\file_server.py`"", "`"$work\model.gguf`"", "`"$work\$State`"") + @($Option | Where-Object { $_ })
    $process = Start-Process python -ArgumentList $arguments -PassThru -WindowStyle Hidden
    $deadline = (Get-Date).AddSeconds(15)
    while (-not (Test-Path "$work\$State\port")) {
        if ((Get-Date) -gt $deadline) { throw "The test file server didn't start." }
        Start-Sleep -Milliseconds 100
    }
    return $process
}

# Runs a script and returns its output. Its exit code is in $script:code.
function Invoke-Script([string]$Name, [hashtable]$Options = @{}) {
    $global:LASTEXITCODE = 0
    $text = & "$repo\scripts\$Name.ps1" @Options 6>&1 3>&1 | Out-String
    $script:code = $global:LASTEXITCODE
    return $text
}
function Get-Setting([string]$Key) {
    foreach ($line in [IO.File]::ReadAllLines("$repo\.env")) { if ($line.StartsWith("$Key=")) { return $line.Substring($Key.Length + 1) } }
}

try {
    $servers += Start-FileServer 'server'
    $servers += Start-FileServer 'plain' '--no-range'
    $hostUrl = "http://127.0.0.1:$([IO.File]::ReadAllText("$work\server\port"))"
    $plainUrl = "http://127.0.0.1:$([IO.File]::ReadAllText("$work\plain\port"))"
    $env:COMPOSE_PROJECT_NAME = $null
    $env:SANDBOX_IMAGE_PREFIX = $null

    # --- Arguments ----------------------------------------------------------------------------------------------------

    $null = Invoke-Script setup @{ Tier = 'nope' }
    Test-Equal 'setup rejects an unknown tier' 2 $script:code
    $null = Invoke-Script setup @{ Tier = 'small'; NoTutor = $true }
    Test-Equal 'setup rejects -Tier with -NoTutor' 2 $script:code
    foreach ($options in @{ Gpu = 'tpu' }, @{ Port = 70000 }, @{ Unknown = 1 }) {
        $message = ''
        try { $null = Invoke-Script setup $options } catch { $message = 'rejected' }
        Test-Equal "setup rejects -$($options.Keys)" 'rejected' $message
    }
    $null = Invoke-Script start
    Test-Equal 'start needs setup first' 1 $script:code

    # --- Functions, with faked hardware -------------------------------------------------------------------------------

    . "$repo\scripts\setup.ps1"
    foreach ($case in @(0, 'small'), @(7799, 'small'), @(8188, '8gb'), @(12282, '12gb'), @(16303, '12gb'), @(24564, '24gb')) {
        Test-Equal "tier for $($case[0]) MB" $case[1] (Get-RecommendedTier $case[0]).id
    }
    function Get-RamMB { 32000 }
    function Get-NvidiaSmiOutput { }
    Test-Equal 'computer without a GPU' '{"os":"windows","ram_mb":32000,"gpus":[]}' (Get-HardwareJson @(Get-UsableGpu))
    function Get-NvidiaSmiOutput { '16303, NVIDIA GeForce RTX 5070 Ti' }
    Test-Equal 'NVIDIA GPU' '{"os":"windows","ram_mb":32000,"gpus":[{"name":"NVIDIA GeForce RTX 5070 Ti","memory_mb":16303,"backend":"cuda"}]}' (Get-HardwareJson @(Get-UsableGpu))
    Write-Preset '/models'
    $preset = [IO.File]::ReadAllText("$PresetsDir\presets.ini")
    Test-Contain 'preset with flags' "[8gb]`nmodel = /models/Qwen3.5-9B-Q4_K_M.gguf`nctx-size = 8192`ncache-type-k = q8_0`ncache-type-v = q8_0`n" $preset

    Test-Equal 'usable Docker' '' (Get-DockerProblem)
    $global:FakeCompose = '2.23.9'
    Test-Contain 'old Compose' '2.24 or later' (Get-DockerProblem)
    $global:FakeCompose = 'v2.40.3-desktop.1'
    Test-Equal 'Compose version with a suffix' '' (Get-DockerProblem)
    $global:FakeCompose = '5.6.0'
    Test-Equal 'an open port is in use' $true (Test-PortInUse ([int][IO.File]::ReadAllText("$work\server\port")))

    & {
        function Test-PortInUse([int]$Port) { $Port -in 80, 8080 }
        function Get-FreeDiskMB { 5000 }
        Test-Equal 'a busy port gets an alternative' 8088 (Select-Port 0 $true 6>$null)
        $global:FakeOwnPort = 'abc'
        Test-Equal "our own port isn't busy" 80 (Select-Port 0 $true 6>$null)
        $global:FakeOwnPort = ''
    }

    # --- Downloads ----------------------------------------------------------------------------------------------------

    $small = Get-Tier 'small'
    $model = Get-TierPath $small
    $hash = { (Get-FileHash -LiteralPath $model -Algorithm SHA256).Hash.ToLowerInvariant() }
    $partial = New-Object byte[] 100000
    [Array]::Copy($bytes, $partial, 100000)
    $null = New-Item -ItemType Directory -Force $ModelsDir

    $env:INTERVIEW_PREP_MODEL_HOST = $hostUrl
    Test-Equal 'download' $true (Save-Tier $small 6>$null)
    Test-Equal 'the download is complete' $sha (& $hash)
    $count = [IO.File]::ReadAllLines("$work\server\requests").Count
    Test-Equal 'a second download does nothing' $true (Save-Tier $small 6>$null)
    Test-Equal 'a second download sends no request' $count ([IO.File]::ReadAllLines("$work\server\requests").Count)
    Remove-Item $model
    [IO.File]::WriteAllBytes("$model.part", $partial)
    Test-Equal 'an interrupted download resumes' $true (Save-Tier $small 6>$null)
    Test-Contain 'it asks only for the rest' 'bytes=100000-' ([IO.File]::ReadAllLines("$work\server\requests") | Select-Object -Last 1)
    Test-Equal 'the resumed file is complete' $sha (& $hash)
    Remove-Item $model
    [IO.File]::WriteAllBytes("$model.part", $partial)
    $env:INTERVIEW_PREP_MODEL_HOST = $plainUrl
    Test-Equal 'a server without resume support works' $true (Save-Tier $small 6>$null)
    Test-Equal 'that file is complete too' $sha (& $hash)
    Remove-Item $model
    $env:INTERVIEW_PREP_MODEL_HOST = $hostUrl
    [IO.File]::WriteAllBytes("$model.part", (New-Object byte[] 100000))
    Test-Equal 'a damaged download fails' $false (Save-Tier $small 6>$null)
    Test-Equal 'a damaged download is deleted' $false ((Test-Path $model) -or (Test-Path "$model.part"))

    # --- Setup, twice -------------------------------------------------------------------------------------------------

    Remove-Item -Recurse -Force "$repo\data", "$repo\models"
    $output = Invoke-Script setup @{ Tier = 'small'; Gpu = 'cpu'; Port = 18000 }
    Test-Contain 'the first setup finishes' 'The app is running at http://localhost:18000' $output
    $token = Get-Setting 'SANDBOX_TOKEN'
    $key = Get-Setting 'LLM_API_KEY'
    Test-Equal 'the token has 256 bits' 64 $token.Length
    Test-Equal 'the tokens differ' $true ($token -cne $key)
    Test-Equal 'the output has no token' $false ($output.Contains($token) -or $output.Contains($key))
    Test-Equal 'only the user can read .env' $true (Test-EnvFilePrivate)
    Test-Equal 'the tutor profile is on' 'tutor' (Get-Setting 'COMPOSE_PROFILES')
    $before = [IO.File]::ReadAllText("$repo\.env")
    Test-Equal '.env has Unix line endings and no byte order mark' $false ($before.Contains("`r") -or [IO.File]::ReadAllBytes("$repo\.env")[0] -eq 239)
    $env:APP_PORT = '1'
    $env:SANDBOX_TOKEN = 'x'
    $output = Invoke-Script setup @{ Yes = $true }
    Test-Contain 'the second setup finishes' 'The app is running at http://localhost:18000' $output
    Test-Contain 'the second setup keeps the tier' 'Keeping your choice: Qwen3.5 4B' $output
    Test-Equal 'variables of the caller survive' '1x' "$env:APP_PORT$env:SANDBOX_TOKEN"
    $env:APP_PORT = $null
    $env:SANDBOX_TOKEN = $null
    Test-Equal 'the second setup changes no setting' $before ([IO.File]::ReadAllText("$repo\.env"))
    $null = Invoke-Script setup @{ NoTutor = $true }
    Test-Equal 'the tutor can be removed' 'none:compose.yaml:' "$(Get-Setting 'TUTOR_TIER'):$(Get-Setting 'COMPOSE_FILE'):$(Get-Setting 'COMPOSE_PROFILES')"
    Test-Equal 'tokens survive that' "$token$key" "$(Get-Setting 'SANDBOX_TOKEN')$(Get-Setting 'LLM_API_KEY')"

    # --- Uninstall ----------------------------------------------------------------------------------------------------

    $global:DockerCalls.Clear()
    Test-Contain 'uninstall keeps data' 'Kept your data' (Invoke-Script uninstall @{ Yes = $true })
    Test-Equal "uninstall doesn't look for volumes" 0 @($global:DockerCalls | Where-Object { $_ -like 'volume*' }).Count
    Test-Equal 'uninstall keeps the model' $true (Test-Path $model)
    Test-Equal 'uninstall removes .env' $false (Test-Path "$repo\.env")
    [IO.File]::WriteAllText("$ModelsDir\mine.gguf", '')
    $null = Invoke-Script uninstall @{ Yes = $true; DeleteData = $true; DeleteModels = $true }
    Test-Equal 'uninstall finds only its own volumes' 1 @($global:DockerCalls | Where-Object { $_ -like 'volume ls -q --filter label=com.docker.compose.project=interview-prep' }).Count
    Test-Equal 'uninstall deletes only its own models' 'mine.gguf' ((Get-ChildItem $ModelsDir).Name -join ' ')
}
finally {
    $servers | ForEach-Object { Stop-Process -Id $_.Id -ErrorAction SilentlyContinue }
    Remove-Item -Recurse -Force $work
}

Write-Host "$script:passed passed, $script:failed failed"
exit [int]($script:failed -gt 0)
