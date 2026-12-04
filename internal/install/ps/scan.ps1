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
$result = [pscustomobject]@{
  links = @($links); startApps = @($start); elevated = [bool]$elevated
  executionPolicy = [string](Get-ExecutionPolicy)
  documents = [Environment]::GetFolderPath('MyDocuments')
  programs = [Environment]::GetFolderPath('Programs')
  desktop = [Environment]::GetFolderPath('Desktop')
}
$json = $result | ConvertTo-Json -Depth 5 -Compress
[IO.File]::WriteAllText($OutFile, $json, (New-Object System.Text.UTF8Encoding($false)))
