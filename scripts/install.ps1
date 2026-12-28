param(
  [string]$Ref = "v0.3.2",
  [ValidateSet("", "docker", "skip")]
  [string]$Runtime = "",
  [switch]$AutoUp,
  [switch]$Uninstall
)

$ErrorActionPreference = "Stop"

$RepoUrl = "https://github.com/WhoisMonesh/kube-forge.git"
$InstallDir = if ($env:KUBE_FORGE_HOME) { $env:KUBE_FORGE_HOME } else { Join-Path $HOME ".kube-forge" }

Write-Host @'
  _          _                  __                      
 | | ___   _| |__   ___        / _| ___  _ __ __ _  ___ 
 | |/ / | | | '_ \ / _ \ _____| |_ / _ \| '__/ _` |/ _ \
 |   <| |_| | |_) |  __/_____|  _| (_) | | | (_| |  __/
 |_|\_\\__,_|_.__/ \___|      |_|  \___/|_|  \__, |\___|
                                             |___/      
'@ -ForegroundColor Cyan
Write-Host "  Automated Installer  |  CKA · CKAD · CKS · KCNA · KCSA (220 tasks)" -ForegroundColor White
Write-Host "  https://github.com/WhoisMonesh/kube-forge`n" -ForegroundColor DarkGray

if ($Uninstall) {
  & (Join-Path $InstallDir "scripts\uninstall.ps1")
  exit 0
}

if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
  Write-Error "git is required. Install Git for Windows first: winget install Git.Git"
  exit 1
}
Write-Host "  ✓ git found" -ForegroundColor Green

if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
  $pick = $Runtime
  if (-not $pick) {
    $ans = Read-Host "Docker Desktop not found. Install via winget now? [Y/n]"
    $pick = if ($ans -match "^[nN]") { "skip" } else { "docker" }
  }
  if ($pick -eq "docker" -and (Get-Command winget -ErrorAction SilentlyContinue)) {
    Write-Host "==> Installing Docker Desktop via winget..." -ForegroundColor Cyan
    winget install --id Docker.DockerDesktop -e --accept-package-agreements --accept-source-agreements
    Write-Host "  ! Start Docker Desktop after installation completes, then run './kf up'." -ForegroundColor Yellow
  } else {
    Write-Host "  ! Install Docker Desktop manually: winget install Docker.DockerDesktop" -ForegroundColor Yellow
  }
} else {
  Write-Host "  ✓ docker found" -ForegroundColor Green
}

Write-Host "==> Installing kube-forge ($Ref) into $InstallDir" -ForegroundColor Cyan
if (Test-Path (Join-Path $InstallDir ".git")) {
  git -C $InstallDir fetch --tags origin
  git -C $InstallDir checkout -q $Ref
  Write-Host "  ✓ Updated existing installation" -ForegroundColor Green
} else {
  git clone --depth 1 --branch $Ref $RepoUrl $InstallDir
  Write-Host "  ✓ Cloned repository" -ForegroundColor Green
}

if ($AutoUp) {
  Write-Host "==> Starting kube-forge stack..." -ForegroundColor Cyan
  Push-Location $InstallDir
  docker compose -f deploy/k3s/compose.yaml up -d --build
  Pop-Location
  Start-Process "http://localhost:8090"
  exit 0
}

Write-Host "`nInstallation complete!" -ForegroundColor Green
Write-Host "Next steps (in Git Bash or WSL):"
Write-Host "  cd ~/.kube-forge"
Write-Host "  ./kf doctor"
Write-Host "  ./kf up"
Write-Host "  http://localhost:8090"
