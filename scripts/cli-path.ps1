# Register an unpacked Client for the current Windows user.
[CmdletBinding()]
param([ValidateSet('Enable','Disable','Remove')][string]$Mode='Enable')
$ErrorActionPreference='Stop'
$folder = (Get-Item -LiteralPath $PSScriptRoot).FullName
$exe = Join-Path $folder 'lightstack.exe'
if (-not (Test-Path -LiteralPath $exe -PathType Leaf) -or $folder.Contains(';')) { throw 'Invalid Client directory' }
$key = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey('Environment')
try {
    $raw = [string]$key.GetValue('Path','',[Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
    $kind = if ($key.GetValueNames() -contains 'Path') { $key.GetValueKind('Path') } else { [Microsoft.Win32.RegistryValueKind]::ExpandString }
    $entries = @($raw.Split(';'))
    $record = 'LIGHTSTACK_MANAGED_CLI_DIRECTORY'
    $owner = $key.GetValue($record)
    if ($Mode -ne 'Enable') {
        if ($owner -eq $folder) {
            $matchesHere = @($entries | Where-Object { $_ -eq $folder })
            if ($matchesHere.Count -gt 1) { throw 'Ambiguous PATH registration' }
            if ($matchesHere.Count -eq 1) {
                $key.SetValue('Path',(($entries | Where-Object { $_ -ne $folder }) -join ';'),$kind)
            }
            $key.DeleteValue($record)
        }
        return
    }
    if ($owner -eq $folder -and $entries -contains $folder) { return }
    if ($owner -or $entries -contains $folder -or (Get-Command lightstack -ErrorAction SilentlyContinue)) {
        throw 'Existing command or registration. Remove only the old managed entry before switching.'
    }
    $new = if ($raw) { "$raw;$folder" } else { $folder }
    $key.SetValue('Path',$new,$kind)
    $key.SetValue($record,$folder)
    Write-Output 'Open a new terminal after refreshing your user environment.'
} finally {
    $key.Close()
}
