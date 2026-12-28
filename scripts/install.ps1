$ErrorActionPreference = "Stop"

$RepoUrl = "https://github.com/WhoisMonesh/kube-forge.git"
$InstallDir = if ($env:KUBE_FORGE_HOME) { $env:KUBE_FORGE_HOME } else { Join-Path $HOME ".kube-forge" }
$Ref = if ($env:KUBE_FORGE_REF) { $env:KUBE_FORGE_REF } else { "v0.3.0" }

Write-Host "Installing kube-forge ($Ref)..." -ForegroundColor Cyan

if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
  Write-Error "git is required. Install Git for Windows first: winget install Git.Git"
  exit 1
}

if (Test-Path (Join-Path $InstallDir ".git")) {
  Write-Host "Updating existing installation at $InstallDir..."
  git -C $InstallDir fetch --tags origin
  git -C $InstallDir checkout $Ref
} else {
  Write-Host "Cloning $RepoUrl into $InstallDir..."
  git clone --depth 1 --branch $Ref $RepoUrl $InstallDir
}

if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
  Write-Host ""
  Write-Host "Note: Docker Desktop was not found on PATH." -ForegroundColor Yellow
  Write-Host "  Install with: winget install Docker.DockerDesktop"
}

Write-Host ""
Write-Host "Installed kube-forge at $InstallDir" -ForegroundColor Green
Write-Host "Next steps (in Git Bash or WSL):"
Write-Host "  cd ~/.kube-forge"
Write-Host "  ./kf doctor"
Write-Host "  ./kf up"
Write-Host "  Open http://localhost:8090"
