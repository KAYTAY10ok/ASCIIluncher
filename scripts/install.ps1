# ASCII Launcher — installation en une ligne (Windows 10/11, PowerShell)
#
#   irm https://github.com/KAYTAY10ok/ASCIIluncher/releases/latest/download/install.ps1 | iex
#
# Désinstaller :
#   $env:ASCIILAUNCHER_ACTION='uninstall'; irm https://github.com/KAYTAY10ok/ASCIIluncher/releases/latest/download/install.ps1 | iex
#
# Version précise : $env:ASCIILAUNCHER_VERSION='v0.1.0' avant la commande.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

$repo = 'KAYTAY10ok/ASCIIluncher'
$version = if ($env:ASCIILAUNCHER_VERSION) { $env:ASCIILAUNCHER_VERSION } else { 'latest' }
$action = if ($env:ASCIILAUNCHER_ACTION) { $env:ASCIILAUNCHER_ACTION } else { 'install' }
$home_ = Join-Path $env:LOCALAPPDATA 'ASCIILauncher'

function Say($m) { Write-Host ":: $m" -ForegroundColor DarkGray }

if ($action -ne 'install') {
  $exe = Join-Path $home_ 'asciilauncher.exe'
  if (-not (Test-Path $exe)) { throw "ASCII Launcher n'est pas installé." }
  & $exe $action
  return
}

$arch = 'amd64'
if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64' -or $env:PROCESSOR_ARCHITEW6432 -eq 'ARM64') { $arch = 'arm64' }
$file = "asciilauncher-windows-$arch.zip"
$url = if ($version -eq 'latest') { "https://github.com/$repo/releases/latest/download/$file" }
       else { "https://github.com/$repo/releases/download/$version/$file" }

$tmp = Join-Path ([IO.Path]::GetTempPath()) ("asciilauncher-" + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $tmp | Out-Null
try {
  [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
  Say "Téléchargement de $url"
  Invoke-WebRequest -Uri $url -OutFile (Join-Path $tmp $file) -UseBasicParsing
  Expand-Archive -Path (Join-Path $tmp $file) -DestinationPath $tmp -Force
  & (Join-Path $tmp 'asciilauncher.exe') install
  if ($LASTEXITCODE -ne 0) { throw "l'installation a échoué ($LASTEXITCODE)" }
} finally {
  Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue
}
