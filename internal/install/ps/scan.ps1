# Lists every shortcut (.lnk) on the desktops, in the Start menus and on the
# taskbar, plus the Start menu apps (Store apps included), and writes the
# result as JSON to $OutFile.
param([string]$OutFile)
$ErrorActionPreference = 'SilentlyContinue'
$sh = New-Object -ComObject WScript.Shell
$roots = @(
  @{ scope = 'user';   kind = 'desktop';   path = [Environment]::GetFolderPath('Desktop');                recurse = $false },
  @{ scope = 'common'; kind = 'desktop';   path = [Environment]::GetFolderPath('CommonDesktopDirectory'); recurse = $false },
  @{ scope = 'user';   kind = 'startmenu'; path = [Environment]::GetFolderPath('Programs');               recurse = $true },
  @{ scope = 'common'; kind = 'startmenu'; path = [Environment]::GetFolderPath('CommonPrograms');         recurse = $true },
  @{ scope = 'user';   kind = 'taskbar';   path = (Join-Path $env:APPDATA 'Microsoft\Internet Explorer\Quick Launch\User Pinned\TaskBar'); recurse = $false }
)
$links = New-Object System.Collections.ArrayList
foreach ($r in $roots) {
  if (-not $r.path -or -not (Test-Path -LiteralPath $r.path)) { continue }
  $files = if ($r.recurse) { Get-ChildItem -LiteralPath $r.path -Filter *.lnk -Recurse -File } else { Get-ChildItem -LiteralPath $r.path -Filter *.lnk -File }
  foreach ($f in $files) {
    $l = $sh.CreateShortcut($f.FullName)
    [void]$links.Add([pscustomobject]@{
      path = $f.FullName; name = $f.BaseName; scope = $r.scope; kind = $r.kind
      target = [string]$l.TargetPath; args = [string]$l.Arguments
      workdir = [string]$l.WorkingDirectory; icon = [string]$l.IconLocation
    })
  }
}
$start = New-Object System.Collections.ArrayList
try {
  foreach ($a in (Get-StartApps)) { [void]$start.Add([pscustomobject]@{ name = [string]$a.Name; id = [string]$a.AppID }) }
} catch {}
$id = [Security.Principal.WindowsIdentity]::GetCurrent()
$elevated = ([Security.Principal.WindowsPrincipal]$id).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
# The JSON is assembled piece by piece: Windows PowerShell 5's ConvertTo-Json
# gives up on large documents (maxJsonLength), and there can be thousands of
# shortcuts.
function J($o) {
  if ($null -eq $o) { return 'null' }
  return (ConvertTo-Json -InputObject $o -Depth 3 -Compress)
}
$policy = 'Unknown'
try { $policy = [string](Get-ExecutionPolicy) } catch {}
$ErrorActionPreference = 'Stop'
try {
  $parts = @(
    ('"links":[' + ((@($links) | ForEach-Object { J $_ }) -join ',') + ']'),
    ('"startApps":[' + ((@($start) | ForEach-Object { J $_ }) -join ',') + ']'),
    ('"elevated":' + $(if ($elevated) { 'true' } else { 'false' })),
    ('"executionPolicy":' + (J $policy)),
    ('"documents":' + (J ([string][Environment]::GetFolderPath('MyDocuments')))),
    ('"programs":' + (J ([string][Environment]::GetFolderPath('Programs')))),
    ('"desktop":' + (J ([string][Environment]::GetFolderPath('Desktop'))))
  )
  $json = '{' + ($parts -join ',') + '}'
  [IO.File]::WriteAllText($OutFile, $json, (New-Object System.Text.UTF8Encoding($false)))
} catch {
  [Console]::Error.WriteLine("scan: $($_.Exception.Message)")
  exit 1
}
