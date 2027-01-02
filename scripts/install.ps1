param(
  [string]$Ref = "",
  [ValidateSet("", "docker", "rancher", "podman", "skip")]
  [string]$Runtime = "",
  [ValidateSet("", "lite", "full", "dev", "none")]
  [string]$Profile = "",
  [ValidateSet("", "yes", "no")]
  [string]$RegisterUpdater = "",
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
Write-Host "  Interactive Installer (Windows)  |  CKA · CKAD · CKS · KCNA · KCSA · CAPSTONE (248 tasks)" -ForegroundColor White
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

function Get-RuntimeBadge([string]$Name) {
  switch ($Name) {
    "docker" {
      if (Test-Path "C:\Program Files\Docker\Docker\Docker Desktop.exe") {
        if (Test-DockerReady) { return "[installed · running]" } else { return "[installed · stopped]" }
      }
      if (Get-Command docker -ErrorAction SilentlyContinue) {
        if (Test-DockerReady) { return "[installed · running]" } else { return "[installed · stopped]" }
      }
      return "[not installed]"
    }
    "rancher" {
      $rdPath = "$env:LOCALAPPDATA\Programs\Rancher Desktop\Rancher Desktop.exe"
      if ((Test-Path $rdPath) -or (Get-Command rdctl -ErrorAction SilentlyContinue)) {
        if (Test-DockerReady) { return "[installed · running]" } else { return "[installed · stopped]" }
      }
      return "[not installed]"
    }
    "podman" {
      if (Get-Command podman -ErrorAction SilentlyContinue) { return "[installed]" }
      return "[not installed]"
    }
  }
  return ""
}

function Install-OrStartRuntime([string]$Choice) {
  $hasWinget = [bool](Get-Command winget -ErrorAction SilentlyContinue)
  switch ($Choice) {
    "docker" {
      $ddExe = "C:\Program Files\Docker\Docker\Docker Desktop.exe"
      if (-not (Test-Path $ddExe) -and -not (Get-Command docker -ErrorAction SilentlyContinue)) {
        if (-not $hasWinget) {
          Warn "winget not found. Download Docker Desktop: https://www.docker.com/products/docker-desktop/"
          return
        }
        Step "Installing Docker Desktop via winget..."
        winget install --id Docker.DockerDesktop -e --accept-package-agreements --accept-source-agreements
      }
      if ((Test-Path $ddExe) -and -not (Test-DockerReady)) {
        Step "Starting Docker Desktop..."
        Start-Process $ddExe | Out-Null
        if (Wait-Docker 60) { Ok "Docker Desktop engine ready" }
        else { Warn "Finish Docker Desktop first-run setup (enable WSL2 backend), then run 'kube-forge up'." }
      } elseif (Test-DockerReady) {
        Ok "Docker Desktop engine ready"
      }
    }
    "rancher" {
      $rdExe = "$env:LOCALAPPDATA\Programs\Rancher Desktop\Rancher Desktop.exe"
      if (-not (Test-Path $rdExe) -and -not (Get-Command rdctl -ErrorAction SilentlyContinue)) {
        if (-not $hasWinget) {
          Warn "winget not found. Download Rancher Desktop: https://rancherdesktop.io/"
          return
        }
        Step "Installing Rancher Desktop via winget..."
        winget install --id suse.RancherDesktop -e --accept-package-agreements --accept-source-agreements
      }
      if ((Test-Path $rdExe) -and -not (Test-DockerReady)) {
        Step "Starting Rancher Desktop..."
        Start-Process $rdExe | Out-Null
        if (Wait-Docker 60) { Ok "Rancher Desktop engine ready" }
        else { Warn "Open Rancher Desktop, select 'dockerd (moby)' runtime, then run 'kube-forge up'." }
      } elseif (Test-DockerReady) {
        Ok "Rancher Desktop engine ready"
      }
    }
    "podman" {
      if (-not (Get-Command podman -ErrorAction SilentlyContinue)) {
        if (-not $hasWinget) {
          Warn "winget not found. Download Podman Desktop: https://podman-desktop.io/"
          return
        }
        Step "Installing Podman Desktop via winget..."
        winget install --id RedHat.Podman-Desktop -e --accept-package-agreements --accept-source-agreements
      }
      Warn "Ensure Podman machine is initialized and Docker compatibility is enabled."
    }
    default {
      Warn "Skipping container runtime setup. Local Go/CLI mode and browser WASM mode work without containers."
    }
  }
}

# System detection
$arch = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture
$ramGB = [math]::Round((Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory / 1GB)
Step "Detected system: Windows ($arch, ~${ramGB} GB RAM)"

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

# 1) Channel / Branch selection
if (-not $Ref) {
  Write-Host ""
  Step "Step 1/4: Select kube-forge channel / branch"
  Write-Host "    1) main    — Stable (latest fixes & all 248 tasks) [default]" -ForegroundColor Green
  Write-Host "    2) dev     — Nightly (WASM + experimental features)"
  Write-Host "    3) Custom  — Enter a specific branch or release tag (e.g. v0.8.0)"
  $pickRef = Read-Host "  Select [1-3] (default 1)"
  switch ($pickRef) {
    "2" { $Ref = "dev" }
    "3" {
      $customRef = Read-Host "  Enter branch or tag (default main)"
      $Ref = if ($customRef) { $customRef.Trim() } else { "main" }
    }
    default { $Ref = "main" }
  }
}
Ok "Channel/ref: $Ref"

# 2) Container runtime selection (always shown interactively when -Runtime is omitted)
if (-not $Runtime) {
  Write-Host ""
  Step "Step 2/4: Select container runtime"
  Write-Host ("    1) Docker Desktop   {0} — WSL2 backend" -f (Get-RuntimeBadge "docker")) -ForegroundColor White
  Write-Host ("    2) Rancher Desktop  {0} — lightweight k3s/Docker engine" -f (Get-RuntimeBadge "rancher"))
  Write-Host ("    3) Podman Desktop   {0} — daemonless open-source alternative" -f (Get-RuntimeBadge "podman"))
  Write-Host "    4) Skip / Local Go  — no container runtime (CLI / local dev only)"
  $pickRt = Read-Host "  Select [1-4]"
  switch ($pickRt) {
    "1" { $Runtime = "docker" }
    "2" { $Runtime = "rancher" }
    "3" { $Runtime = "podman" }
    default { $Runtime = "skip" }
  }
}
Install-OrStartRuntime $Runtime

# Clone or update kube-forge
function Ensure-GitFetchRefspec([string]$Dir) {
  $specs = git -C $Dir config --get-all remote.origin.fetch 2>$null
  if ($specs -notmatch 'refs/heads/\*') {
    git -C $Dir config --add remote.origin.fetch "+refs/heads/*:refs/remotes/origin/*" 2>$null
  }
}

Write-Host ""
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
set "KF_COMPOSE=docker compose"
docker compose version >nul 2>&1 || (
  where docker-compose >nul 2>&1 && set "KF_COMPOSE=docker-compose"
)
if "%~1"=="up" (
  set "PROF=lite"
  if "%~2"=="--profile" if not "%~3"=="" set "PROF=%~3"
  if "!PROF!"=="full" (
    !KF_COMPOSE! -f "%KF_HOME%\deploy\full\compose.yaml" up -d --build
  ) else (
    !KF_COMPOSE! -f "%KF_HOME%\deploy\k3s\compose.yaml" up -d --build
  )
  echo kube-forge (!PROF!) is starting at http://localhost:8090
  exit /b %ERRORLEVEL%
)
if "%~1"=="dev" (
  if exist "%KF_HOME%\bin\kf-server.exe" (
    "%KF_HOME%\bin\kf-server.exe"
    exit /b %ERRORLEVEL%
  )
  where go >nul 2>&1 || (
    echo Error: Go is required for local dev mode. Install Go or run 'kube-forge up'.
    exit /b 1
  )
  pushd "%KF_HOME%"
  go build -o bin\kf-server.exe .\cmd\kf-server && bin\kf-server.exe
  popd
  exit /b %ERRORLEVEL%
)
if "%~1"=="down" (
  !KF_COMPOSE! -f "%KF_HOME%\deploy\k3s\compose.yaml" down --remove-orphans
  !KF_COMPOSE! -f "%KF_HOME%\deploy\full\compose.yaml" down --remove-orphans
  !KF_COMPOSE! -f "%KF_HOME%\deploy\topology\docker-compose.yml" down --remove-orphans
  exit /b %ERRORLEVEL%
)
if "%~1"=="status" (
  !KF_COMPOSE! -f "%KF_HOME%\deploy\k3s\compose.yaml" ps
  curl -sf http://127.0.0.1:8090/api/ready
  echo.
  exit /b 0
)
if "%~1"=="logs" (
  set "SVC=%~2"
  if "%SVC%"=="" set "SVC=kf-server"
  !KF_COMPOSE! -f "%KF_HOME%\deploy\k3s\compose.yaml" logs -f --tail=100 "%SVC%"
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
  !KF_COMPOSE! -f "%KF_HOME%\deploy\k3s\compose.yaml" up -d --build kf-server
  echo   OTA update complete: !PREV_SHA! -^> !REMOTE_SHA!
  exit /b %ERRORLEVEL%
)
if "%~1"=="validate" (
  python "%KF_HOME%\scripts\validate_banks.py"
  exit /b %ERRORLEVEL%
)
if "%~1"=="uninstall" (
  shift
  powershell -NoProfile -ExecutionPolicy Bypass -File "%KF_HOME%\scripts\uninstall.ps1" %1 %2 %3
  exit /b %ERRORLEVEL%
)
if "%~1"=="doctor" (
  echo kube-forge preflight (Windows)
  docker version --format "docker  : {{.Server.Version}}" 2>nul || echo docker  : NOT REACHABLE
  !KF_COMPOSE! version --short 2>nul || echo compose : MISSING
  python --version 2>nul || echo python  : optional
  exit /b 0
)
echo usage: kube-forge {doctor^|validate^|up [--profile lite^|full]^|dev^|down^|status^|logs [service]^|update [branch]^|uninstall [-DryRun] [-KeepRuntime^|-RemoveRuntime]}
exit /b 1
"@
Set-Content -Path $shimPath -Value $shimContent -Encoding ASCII
Ok "Created CLI shim: $shimPath"

# 3) One-click updater URL handler option
if (-not $RegisterUpdater) {
  Write-Host ""
  Step "Step 3/4: One-click browser updater (kube-forge://update)"
  $pickUpd = Read-Host "  Register Windows Terminal/CMD handler for one-click updates? [Y/n]"
  $RegisterUpdater = if ($pickUpd -match "^[nN]") { "no" } else { "yes" }
}
if ($RegisterUpdater -eq "yes") {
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
} else {
  Warn "Skipped kube-forge://update registration."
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

# 4) Launch mode selection (always prompts interactively)
if (-not $Profile) {
  Write-Host ""
  Step "Step 4/4: Choose what to start now"
  Write-Host "    1) lite  — k3s + xterm.js + noVNC desktop (http://localhost:8090)" -ForegroundColor White
  Write-Host "    2) full  — kind multi-node Kubernetes cluster"
  Write-Host "    3) dev   — local Go/CLI mode (no containers needed)"
  Write-Host "    4) none  — finish installation without starting [default]"
  $pickLaunch = Read-Host "  Select [1-4] (default 4)"
  switch ($pickLaunch) {
    "1" { $Profile = "lite" }
    "2" { $Profile = "full" }
    "3" { $Profile = "dev" }
    default { $Profile = "none" }
  }
}

switch ($Profile) {
  "lite" {
    Step "Starting kube-forge (lite profile)..."
    Push-Location $InstallDir
    docker compose -f deploy\k3s\compose.yaml up -d --build
    Pop-Location
    Start-Process "http://localhost:8090"
    exit 0
  }
  "full" {
    Step "Starting kube-forge (full kind profile)..."
    Push-Location $InstallDir
    docker compose -f deploy\full\compose.yaml up -d --build
    Pop-Location
    Start-Process "http://localhost:8090"
    exit 0
  }
  "dev" {
    Step "Starting kube-forge (local dev mode)..."
    & $shimPath dev
    exit 0
  }
}

Write-Host "`nInstallation complete!" -ForegroundColor Green
Write-Host "`n  Run anytime:" -ForegroundColor White
Write-Host "    kube-forge doctor" -ForegroundColor Cyan
Write-Host "    kube-forge up                  (lite: k3s + desktop)" -ForegroundColor Cyan
Write-Host "    kube-forge up --profile full   (kind multi-node)" -ForegroundColor Cyan
Write-Host "    kube-forge dev                 (local Go, no containers)" -ForegroundColor Cyan
Write-Host "    http://localhost:8090`n" -ForegroundColor White
Write-Host "  (Open a new PowerShell window if 'kube-forge' isn't on PATH yet.)" -ForegroundColor DarkGray
