@{
    Rules        = @{
        PSUseCompatibleSyntax = @{ Enable = $true; TargetVersions = @('5.1', '7.4') }
    }
    ExcludeRules = @(
        # These scripts talk to a person at a terminal. Write-Host is the right command for that.
        'PSAvoidUsingWriteHost',
        # The functions are private helpers with one or two parameters, not commands for users.
        'PSAvoidUsingPositionalParameters',
        'PSUseShouldProcessForStateChangingFunctions'
    )
}
