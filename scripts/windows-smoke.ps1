# Smoke test on Windows (used by CI): shows the overlay, detects apps,
# installs (patching shortcuts), opens an app through the launcher, then
# uninstalls and checks every shortcut is back exactly as before.
# Screenshots and logs go to smoke\.
$ErrorActionPreference = 'Continue'
Set-Location (Split-Path $PSScriptRoot)
New-Item -ItemType Directory -Force smoke | Out-Null
go build -o smoke\asciilauncher.exe ./cmd/asciilauncher
if ($LASTEXITCODE) { exit 1 }
go build -ldflags "-H=windowsgui" -o smoke\asciilauncherw.exe ./cmd/asciilauncher
if ($LASTEXITCODE) { exit 1 }
$fail = 0
$data = Join-Path $env:LOCALAPPDATA 'ASCIILauncher'

Add-Type -AssemblyName System.Windows.Forms, System.Drawing
function Shot($path) {
    try {
        $b = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
        $bmp = New-Object System.Drawing.Bitmap $b.Width, $b.Height
        $g = [System.Drawing.Graphics]::FromImage($bmp)
        $g.CopyFromScreen($b.Location, [System.Drawing.Point]::Empty, $b.Size)
        $bmp.Save((Join-Path (Get-Location) $path))
        $g.Dispose(); $bmp.Dispose()
    } catch { Write-Host "screenshot failed: $_" }
}
$wsh = New-Object -ComObject WScript.Shell
function Shortcuts {
    $dirs = @("$env:ProgramData\Microsoft\Windows\Start Menu\Programs", "$env:APPDATA\Microsoft\Windows\Start Menu\Programs",
              [Environment]::GetFolderPath('Desktop'), [Environment]::GetFolderPath('CommonDesktopDirectory'))
    foreach ($d in $dirs) {
        if (-not (Test-Path $d)) { continue }
        Get-ChildItem $d -Recurse -Filter *.lnk -ErrorAction SilentlyContinue | ForEach-Object {
            $l = $wsh.CreateShortcut($_.FullName)
            "{0} | {1} | {2} | {3}" -f $_.FullName, $l.TargetPath, $l.Arguments, $l.IconLocation
        }
    }
}

Write-Host "== overlay"
$p = Start-Process -FilePath .\smoke\asciilauncher.exe -ArgumentList 'preview', 'claude', '--gui' -PassThru `
    -RedirectStandardError smoke\preview.err -RedirectStandardOutput smoke\preview.out -WindowStyle Hidden
Start-Sleep -Milliseconds 1400
Shot 'smoke\overlay.png'
$p.WaitForExit(15000) | Out-Null
Get-Content smoke\preview.err, smoke\preview.out -ErrorAction SilentlyContinue
Write-Host "preview exit code: $($p.ExitCode)"
if ($p.ExitCode -ne 0) { $fail = 1 }

Write-Host "== list"
.\smoke\asciilauncher.exe list

$before = Shortcuts | Sort-Object
$before | Out-File smoke\shortcuts-before.txt

Write-Host "== install"
.\smoke\asciilauncher.exe install
if ($LASTEXITCODE -or -not (Test-Path "$data\asciilauncher.exe")) {
    Write-Host "install failed"
    exit 1
}
& "$data\asciilauncher.exe" status
Write-Host "-- patched shortcuts"
Shortcuts | Where-Object { $_ -like '*asciilauncher*' } | Tee-Object smoke\shortcuts-patched.txt

Write-Host "== open through the launcher"
$app = $null
foreach ($id in 'edge', 'chrome', 'firefox', 'vscode') {
    $ids = (& "$data\asciilauncher.exe" status) -join "`n"
    if ($ids -match "(?m)^\s+$id\s") { $app = $id; break }
}
if ($app) {
    Start-Process "$data\asciilauncherw.exe" -ArgumentList 'open', $app
    Start-Sleep -Milliseconds 1300
    Shot 'smoke\open.png'
    Start-Sleep -Seconds 4
    $procs = @{ edge = 'msedge'; chrome = 'chrome'; firefox = 'firefox'; vscode = 'Code' }
    if (Get-Process $procs[$app] -ErrorAction SilentlyContinue) { Write-Host "$app started" } else { Write-Host "$app did NOT start"; $fail = 1 }
    Get-Process $procs[$app] -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
} else { Write-Host "no app to open" }

Write-Host "== uninstall"
& "$data\asciilauncher.exe" uninstall
Start-Sleep -Seconds 3
$after = Shortcuts | Sort-Object
$after | Out-File smoke\shortcuts-after.txt
$diff = Compare-Object $before $after
if ($diff) { Write-Host "shortcuts differ after uninstall:"; $diff | Format-Table -AutoSize | Out-String -Width 400; $fail = 1 }
else { Write-Host "shortcuts restored exactly" }
Copy-Item "$data\*.log" smoke\ -ErrorAction SilentlyContinue
exit $fail
