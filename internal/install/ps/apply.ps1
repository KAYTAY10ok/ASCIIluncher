# Applies a list of shortcut operations read from $PlanFile (JSON) and
# writes one result per operation to $OutFile.
#   patch   : back the shortcut up, then point it at the launcher
#   create  : make a new shortcut
#   restore : copy the backup over the shortcut
#   delete  : remove a shortcut
param([string]$PlanFile, [string]$OutFile)
$ErrorActionPreference = 'Stop'
$sh = New-Object -ComObject WScript.Shell
$plan = [IO.File]::ReadAllText($PlanFile) | ConvertFrom-Json
$results = New-Object System.Collections.ArrayList
foreach ($op in @($plan)) {
  $ok = $true; $err = ''
  try {
    switch ($op.op) {
      'patch' {
        if ($op.backup) {
          New-Item -ItemType Directory -Force -Path (Split-Path -Parent $op.backup) | Out-Null
          Copy-Item -LiteralPath $op.path -Destination $op.backup -Force
        }
        $l = $sh.CreateShortcut($op.path)
        $l.TargetPath = $op.target
        $l.Arguments = $op.args
        if ($op.icon) { $l.IconLocation = $op.icon }
        if ($op.workdir) { $l.WorkingDirectory = $op.workdir }
        $l.Save()
      }
      'create' {
        New-Item -ItemType Directory -Force -Path (Split-Path -Parent $op.path) | Out-Null
        $l = $sh.CreateShortcut($op.path)
        $l.TargetPath = $op.target
        $l.Arguments = $op.args
        if ($op.icon) { $l.IconLocation = $op.icon }
        if ($op.workdir) { $l.WorkingDirectory = $op.workdir }
        if ($op.description) { $l.Description = $op.description }
        $l.Save()
      }
      'restore' {
        Copy-Item -LiteralPath $op.backup -Destination $op.path -Force
        Remove-Item -LiteralPath $op.backup -Force -ErrorAction SilentlyContinue
      }
      'delete' {
        if (Test-Path -LiteralPath $op.path) { Remove-Item -LiteralPath $op.path -Force }
        $parent = Split-Path -Parent $op.path
        if ($op.removeEmptyParent -and (Test-Path -LiteralPath $parent) -and -not (Get-ChildItem -LiteralPath $parent -Force)) {
          Remove-Item -LiteralPath $parent -Force
        }
      }
    }
  } catch { $ok = $false; $err = $_.Exception.Message }
  [void]$results.Add([pscustomobject]@{ path = [string]$op.path; ok = $ok; error = $err })
}
$json = ConvertTo-Json -InputObject @($results) -Depth 3 -Compress
[IO.File]::WriteAllText($OutFile, $json, (New-Object System.Text.UTF8Encoding($false)))
