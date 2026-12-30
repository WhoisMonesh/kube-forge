param(
  [string]$Ref = "main",
  [ValidateSet("", "docker", "rancher", "podman", "skip")]
  [string]$Runtime = "",
  [switch]$AutoUp,
  [switch]$Uninstall,
  [switch]$RemoveRuntime
)

$ErrorActionPreference = "Stop"

$RepoUrl = "https://github.com/WhoisMonesh/kube-forge.git"
$InstallDir = if ($env:KUBE_FORGE_HOME) { $env:KUBE_FORGE_HOME } else { Join-Path $HOME ".kube-forge" }
$BinDir = if ($env:KUBE_FORGE_BIN) { $env:KUBE_FORGE_BIN } else { Join-Path $HOME ".local\bin" }

Write-Host @'
  _          _                  __                      
 | | ___   _| |__   ___        / _| ___  _ __ __ _  ___ 
 | |/ / | | | '_ \ / _ \ _____| |_ / _ \| '__/ _` |/ _ \
 |   <| |_| | |_) |  __/_____|  _| (_) | | | (_| |  __/
 |_|\_\\__,_|_.__/ \___|      |_|  \___/|_|  \__, |\___|
                                             |___/      
'@ -ForegroundColor Cyan
Write-Host "  Automated Installer (Windows)  |  CKA · CKAD · CKS · KCNA · KCSA · CAPSTONE (243 tasks)" -ForegroundColor White
Write-Host "  https://github.com/WhoisMonesh/kube-forge`n" -ForegroundColor DarkGray

function Step([string]$Msg) { Write-Host "==> $Msg" -ForegroundColor Cyan }
function Ok([string]$Msg)   { Write-Host "  ✓ $Msg" -ForegroundColor Green }
function Warn([string]$Msg) { Write-Host "  ! $Msg" -ForegroundColor Yellow }

if ($Uninstall) {
  $uScript = Join-Path $InstallDir "scripts\uninstall.ps1"
  if (Test-Path $uScript) {
    if ($RemoveRuntime) { & $uScript -RemoveRuntime } else { & $uScript }
  } else {
    Warn "uninstall.ps1 not found at $uScript. Run:"
    Write-Host "  irm https://raw.githubusercontent.com/WhoisMonesh/kube-forge/main/scripts/uninstall.ps1 | iex"
  }
  exit 0
}

function Test-DockerReady {
  if (-not (Get-Command docker -ErrorAction SilentlyContinue)) { return $false }
  docker info *> $null
  return ($LASTEXITCODE -eq 0)
}

function Wait-Docker([int]$Tries = 45) {
  for ($i = 0; $i -lt $Tries; $i++) {
    if (Test-DockerReady) { return $true }
    Start-Sleep -Seconds 2
  }
  return $false
}

function Install-Runtime([string]$Choice) {
  $hasWinget = [bool](Get-Command winget -ErrorAction SilentlyContinue)
  switch ($Choice) {
    "docker" {
      if (-not $hasWinget) {
        Warn "winget not found. Download Docker Desktop: https://www.docker.com/products/docker-desktop/"
        return
      }
      Step "Installing Docker Desktop via winget..."
      winget install --id Docker.DockerDesktop -e --accept-package-agreements --accept-source-agreements
      $ddExe = "C:\Program Files\Docker\Docker\Docker Desktop.exe"
      if (Test-Path $ddExe) {
        Step "Launching Docker Desktop..."
        Start-Process $ddExe | Out-Null
        if (Wait-Docker 60) { Ok "Docker Desktop engine ready" }
        else { Warn "Finish Docker Desktop first-run setup (enable WSL2 backend), then run 'kube-forge up'." }
      }
    }
    "rancher" {
      if (-not $hasWinget) {
        Warn "winget not found. Download Rancher Desktop: https://rancherdesktop.io/"
        return
      }
      Step "Installing Rancher Desktop via winget (lightweight k3s/Docker engine)..."
      winget install --id suse.RancherDesktop -e --accept-package-agreements --accept-source-agreements
      Warn "Open Rancher Desktop, select 'dockerd (moby)' runtime, then run 'kube-forge up'."
    }
    "podman" {
      if (-not $hasWinget) {
        Warn "winget not found. Download Podman Desktop: https://podman-desktop.io/"
        return
      }
      Step "Installing Podman Desktop via winget..."
      winget install --id RedHat.Podman-Desktop -e --accept-package-agreements --accept-source-agreements
      Warn "Open Podman Desktop, initialize the Podman machine, then enable Docker compatibility."
    }
    default {
      Warn "Skipping container runtime install. Full hands-on labs require Docker Desktop or Rancher Desktop."
    }
  }
}

# System detection
$arch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture
$ramGB = [math]::Round((Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory / 1GB)
Step "Detected system: Windows ($arch, ~${ramGB} GB RAM)"

# Check WSL2 status
if (Get-Command wsl -ErrorAction SilentlyContinue) {
  Ok "WSL available"
} else {
  Warn "WSL2 not detected. For best container performance run: wsl --install"
}

# Ensure git
if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
  if (Get-Command winget -ErrorAction SilentlyContinue) {
    $ans = Read-Host "git not found. Install Git for Windows via winget? [Y/n]"
    if ($ans -notmatch "^[nN]") {
      winget install --id Git.Git -e --accept-package-agreements --accept-source-agreements
      $env:Path = [System.Environment]::GetEnvironmentVariable("Path", "Machine") + ";" + [System.Environment]::GetEnvironmentVariable("Path", "User")
    }
  }
  if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
    Write-Error "git is required. Install Git for Windows first: winget install Git.Git"
    exit 1
  }
}
Ok "git found: $(git --version)"

# Detect or install container runtime
if (Test-DockerReady) {
  $dver = (docker version --format '{{.Server.Version}}' 2>$null)
  Ok "Docker engine reachable: $dver"
} elseif ($Runtime) {
  Install-Runtime $Runtime
} elseif (Get-Command docker -ErrorAction SilentlyContinue) {
  Warn "Docker CLI found, but engine is not running yet. Start Docker Desktop before running 'kube-forge up'."
} else {
  Write-Host "`n  Choose a container runtime to install:" -ForegroundColor White
  Write-Host "    1) Docker Desktop    (Recommended on Windows — WSL2 backend)" -ForegroundColor Green
  Write-Host "    2) Rancher Desktop   (Lightweight open-source k3s/Docker engine)"
  Write-Host "    3) Podman Desktop    (Daemonless open-source alternative)"
  Write-Host "    4) Skip for now      (CLI + MCQ/local Go mode only)"
  $pick = Read-Host "  Select [1-4] (default 1)"
  switch ($pick) {
    "2" { Install-Runtime "rancher" }
    "3" { Install-Runtime "podman" }
    "4" { Install-Runtime "skip" }
    default { Install-Runtime "docker" }
  }
}

# Clone or update kube-forge
function Ensure-GitFetchRefspec([string]$Dir) {
  $specs = git -C $Dir config --get-all remote.origin.fetch 2>$null
  if ($specs -notmatch 'refs/heads/\*') {
    git -C $Dir config --add remote.origin.fetch "+refs/heads/*:refs/remotes/origin/*" 2>$null
  }
}

Step "Installing kube-forge ($Ref) into $InstallDir"
if (Test-Path (Join-Path $InstallDir ".git")) {
  Ensure-GitFetchRefspec $InstallDir
  git -C $InstallDir fetch --tags origin "+refs/heads/*:refs/remotes/origin/*"
  git -C $InstallDir show-ref --verify --quiet "refs/remotes/origin/$Ref"
  if ($LASTEXITCODE -eq 0) {
    git -C $InstallDir checkout -q -B $Ref "refs/remotes/origin/$Ref"
  } else {
    git -C $InstallDir checkout -q $Ref 2>$null
    if ($LASTEXITCODE -ne 0) { git -C $InstallDir checkout -q -B main refs/remotes/origin/main }
  }
  Ok "Updated existing installation"
} else {
  git clone --depth 1 --branch $Ref $RepoUrl $InstallDir 2>$null
  if ($LASTEXITCODE -ne 0) { git clone --depth 1 $RepoUrl $InstallDir }
  Ensure-GitFetchRefspec $InstallDir
  Ok "Cloned repository"
}

# Create native Windows CLI shim: kube-forge.cmd
if (-not (Test-Path $BinDir)) { New-Item -ItemType Directory -Path $BinDir -Force | Out-Null }
$shimPath = Join-Path $BinDir "kube-forge.cmd"
$shimContent = @"
@echo off
setlocal enabledelayedexpansion
set "KF_HOME=$InstallDir"
if "%~1"=="up" (
  docker compose -f "%KF_HOME%\deploy\k3s\compose.yaml" up -d --build
  echo kube-forge is starting at http://localhost:8090
  exit /b %ERRORLEVEL%
)
if "%~1"=="down" (
  docker compose -f "%KF_HOME%\deploy\k3s\compose.yaml" down --remove-orphans
  exit /b %ERRORLEVEL%
)
if "%~1"=="status" (
  docker compose -f "%KF_HOME%\deploy\k3s\compose.yaml" ps
  curl -sf http://127.0.0.1:8090/api/ready
  echo.
  exit /b 0
)
if "%~1"=="logs" (
  set "SVC=%~2"
  if "%SVC%"=="" set "SVC=kf-server"
  docker compose -f "%KF_HOME%\deploy\k3s\compose.yaml" logs -f --tail=100 "%SVC%"
  exit /b %ERRORLEVEL%
)
if "%~1"=="update" (
  set "UPD_BRANCH=%~2"
  if "!UPD_BRANCH!"=="" set "UPD_BRANCH=main"
  if "!UPD_BRANCH:~0,2!"=="--" set "UPD_BRANCH=main"
  if not exist "%KF_HOME%\.git" (
    echo Error: kube-forge OTA update requires a git installation at %KF_HOME%
    exit /b 1
  )
  for /f "delims=" %%s in ('git -C "%KF_HOME%" rev-parse --short=7 HEAD') do set "PREV_SHA=%%s"
  echo ==^> Checking updates for branch '!UPD_BRANCH!' ^(current: !PREV_SHA!^)...
  git -C "%KF_HOME%" config --get-all remote.origin.fetch | findstr /c:"refs/heads/*" >nul 2>&1 || git -C "%KF_HOME%" config --add remote.origin.fetch "+refs/heads/*:refs/remotes/origin/*" >nul 2>&1
  git -C "%KF_HOME%" fetch --tags origin "+refs/heads/!UPD_BRANCH!:refs/remotes/origin/!UPD_BRANCH!" || exit /b 1
  for /f "delims=" %%s in ('git -C "%KF_HOME%" rev-parse --short=7 refs/remotes/origin/!UPD_BRANCH!') do set "REMOTE_SHA=%%s"
  if "!PREV_SHA!"=="!REMOTE_SHA!" (
    echo   Already up to date ^(!PREV_SHA!^).
    exit /b 0
  )
  echo ==^> Update available: !PREV_SHA! -^> !REMOTE_SHA!
  git -C "%KF_HOME%" log --no-merges --pretty="      - %%h %%s" "HEAD..refs/remotes/origin/!UPD_BRANCH!"
  for /f "delims=" %%b in ('git -C "%KF_HOME%" rev-parse --abbrev-ref HEAD') do set "CUR_BRANCH=%%b"
  if "!CUR_BRANCH!"=="HEAD" (
    git -C "%KF_HOME%" checkout -B "!UPD_BRANCH!" "refs/remotes/origin/!UPD_BRANCH!" || exit /b 1
  ) else (
    git -C "%KF_HOME%" merge --ff-only "refs/remotes/origin/!UPD_BRANCH!" || exit /b 1
  )
  where python >nul 2>&1 && (
    python "%KF_HOME%\scripts\validate_banks.py" || (
      echo ERROR: Validation failed! Rolling back to !PREV_SHA!...
      git -C "%KF_HOME%" reset --hard "!PREV_SHA!"
      exit /b 1
    )
  )
  docker compose -f "%KF_HOME%\deploy\k3s\compose.yaml" up -d --build kf-server
  echo   OTA update complete: !PREV_SHA! -^> !REMOTE_SHA!
  exit /b %ERRORLEVEL%
)
if "%~1"=="uninstall" (
  powershell -NoProfile -ExecutionPolicy Bypass -File "%KF_HOME%\scripts\uninstall.ps1" %2 %3
  exit /b %ERRORLEVEL%
)
if "%~1"=="doctor" (
  echo kube-forge preflight (Windows)
  docker version --format "docker  : {{.Server.Version}}" 2>nul || echo docker  : NOT REACHABLE
  docker compose version --short 2>nul || echo compose : MISSING
  python --version 2>nul || echo python  : optional
  exit /b 0
)
echo usage: kube-forge {doctor^|up^|down^|status^|logs [service]^|update [branch]^|uninstall [-DryRun] [-RemoveRuntime]}
exit /b 1
"@
Set-Content -Path $shimPath -Value $shimContent -Encoding ASCII
Ok "Created CLI shim: $shimPath"

# Register kube-forge://update URL protocol so browser "Update Now" opens Windows Terminal/CMD
try {
  $protoRoot = "HKCU:\Software\Classes\kube-forge"
  New-Item -Path "$protoRoot\shell\open\command" -Force | Out-Null
  Set-ItemProperty -Path $protoRoot -Name "(Default)" -Value "URL:kube-forge Updater"
  Set-ItemProperty -Path $protoRoot -Name "URL Protocol" -Value ""
  $wt = Get-Command wt.exe -ErrorAction SilentlyContinue
  $protoCmd = if ($wt) {
    "`"$($wt.Source)`" cmd /k `"`"$shimPath`" update`""
  } else {
    "cmd.exe /k `"`"$shimPath`" update`""
  }
  Set-ItemProperty -Path "$protoRoot\shell\open\command" -Name "(Default)" -Value $protoCmd
  Ok "Registered kube-forge://update one-click Terminal handler"
} catch {
  Warn "Skipped kube-forge:// protocol registration: $_"
}

# Add $BinDir to User PATH if missing
$userPath = [System.Environment]::GetEnvironmentVariable("Path", "User")
if (-not $userPath) { $userPath = "" }
if ($userPath -notlike "*$BinDir*") {
  $newPath = if ($userPath.TrimEnd(';')) { "$($userPath.TrimEnd(';'));$BinDir" } else { $BinDir }
  [System.Environment]::SetEnvironmentVariable("Path", $newPath, "User")
  $env:Path = "$env:Path;$BinDir"
  Ok "Added $BinDir to User PATH"
}

if ($AutoUp -and (Test-DockerReady)) {
  Step "Auto-starting kube-forge stack (-AutoUp)..."
  Push-Location $InstallDir
  docker compose -f deploy\k3s\compose.yaml up -d --build
  Pop-Location
  Start-Process "http://localhost:8090"
  exit 0
}

Write-Host "`nInstallation complete!" -ForegroundColor Green
Write-Host "`n  Run now:" -ForegroundColor White
Write-Host "    kube-forge doctor" -ForegroundColor Cyan
Write-Host "    kube-forge up" -ForegroundColor Cyan
Write-Host "    http://localhost:8090`n" -ForegroundColor White
Write-Host "  (Open a new PowerShell window if 'kube-forge' isn't on PATH yet.)" -ForegroundColor DarkGray
