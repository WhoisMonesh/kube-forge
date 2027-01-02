param(
  [switch]$DryRun,
  [switch]$KeepRuntime,
  [switch]$RemoveRuntime
)

$ErrorActionPreference = "Stop"
$InstallDir = if ($env:KUBE_FORGE_HOME) { $env:KUBE_FORGE_HOME } else { Join-Path $HOME ".kube-forge" }
$BinDir = if ($env:KUBE_FORGE_BIN) { $env:KUBE_FORGE_BIN } else { Join-Path $HOME ".local\bin" }
$ShimPath = Join-Path $BinDir "kube-forge.cmd"

Write-Host @'
  _          _                  __                      
 | | ___   _| |__   ___        / _| ___  _ __ __ _  ___ 
 | |/ / | | | '_ \ / _ \ _____| |_ / _ \| '__/ _` |/ _ \
 |   <| |_| | |_) |  __/_____|  _| (_) | | | (_| |  __/
 |_|\_\\__,_|_.__/ \___|      |_|  \___/|_|  \__, |\___|
                                             |___/      
'@ -ForegroundColor Cyan
Write-Host "  Complete Cleanup / Uninstaller  |  Windows`n" -ForegroundColor White

function Invoke-Step([string]$Label, [scriptblock]$Action) {
  if ($DryRun) {
    Write-Host "  [dry-run] $Label" -ForegroundColor Yellow
  } else {
    & $Action
  }
}

# Ask interactively when neither -KeepRuntime nor -RemoveRuntime was passed
if (-not $DryRun -and -not $KeepRuntime -and -not $RemoveRuntime) {
  Write-Host "  Choose cleanup mode:" -ForegroundColor White
  Write-Host "    1) Remove kube-forge & keep runtime   (Recommended — keeps Docker / Rancher / Podman)" -ForegroundColor Green
  Write-Host "    2) Remove EVERYTHING                  (Also uninstalls Docker Desktop / Rancher / Podman)"
  $pick = Read-Host "  Select [1-2] (default 1)"
  if ($pick -eq "2") { $RemoveRuntime = $true }
  Write-Host ""
}

# 1. Remove kube-forge Docker containers, volumes, networks, and images
if (Get-Command docker -ErrorAction SilentlyContinue) {
  docker info *> $null
  if ($LASTEXITCODE -eq 0) {
    Write-Host "==> Removing kube-forge Docker containers, volumes, network, and images" -ForegroundColor Cyan
    $composeArgs = $null
    docker compose version *> $null
    if ($LASTEXITCODE -eq 0) {
      $composeExe = "docker"
      $composePrefix = @("compose")
    } elseif (Get-Command docker-compose -ErrorAction SilentlyContinue) {
      $composeExe = "docker-compose"
      $composePrefix = @()
    } else {
      $composeExe = $null
      $composePrefix = @()
    }
    foreach ($rel in @("deploy\k3s\compose.yaml", "deploy\full\compose.yaml", "deploy\topology\docker-compose.yml")) {
      $cfg = Join-Path $InstallDir $rel
      if ((Test-Path $cfg) -and $composeExe) {
        $label = ("$composeExe $($composePrefix -join ' ') -f $cfg down -v --remove-orphans").Trim()
        Invoke-Step $label {
          & $composeExe @composePrefix -f $cfg down -v --remove-orphans 2>$null
        }
      }
    }
    $ctrs = docker ps -aq --filter "name=^kube-forge-" 2>$null
    if ($ctrs) { Invoke-Step "docker rm -f $ctrs" { docker rm -f $ctrs | Out-Null } }

    $vols = docker volume ls -q --filter "name=^kube-forge_" 2>$null
    if ($vols) { Invoke-Step "docker volume rm -f $vols" { docker volume rm -f $vols | Out-Null } }

    $nets = docker network ls -q --filter "name=^kube-forge_" 2>$null
    if ($nets) { Invoke-Step "docker network rm $nets" { docker network rm $nets | Out-Null } }

    foreach ($img in @("kube-forge-kf-server", "kube-forge-kf-proxy", "kube-forge-kf-desktop")) {
      docker image inspect $img *> $null
      if ($LASTEXITCODE -eq 0) {
        Invoke-Step "docker rmi $img" { docker rmi $img | Out-Null }
      }
    }
    Write-Host "  ✓ Docker resources cleaned" -ForegroundColor Green
  } else {
    Write-Host "  ! Docker engine not running — skipped container/volume cleanup." -ForegroundColor Yellow
  }
} else {
  Write-Host "  ! Docker not found — skipped container/volume cleanup." -ForegroundColor Yellow
}

# 2. Uninstall Scoop package & bucket if present
if (Get-Command scoop -ErrorAction SilentlyContinue) {
  $scoopList = scoop list kube-forge 2>$null | Out-String
  if ($scoopList -match "kube-forge") {
    Write-Host "==> Uninstalling Scoop package" -ForegroundColor Cyan
    Invoke-Step "scoop uninstall kube-forge" { scoop uninstall kube-forge }
    Write-Host "  ✓ Removed Scoop kube-forge" -ForegroundColor Green
  }
  if ($RemoveRuntime) {
    $buckets = scoop bucket list 2>$null | Out-String
    if ($buckets -match "whoismonesh") {
      Invoke-Step "scoop bucket rm whoismonesh" { scoop bucket rm whoismonesh }
    }
  }
}

# 3. Remove kube-forge:// protocol handler, CLI shim & install directory
Write-Host "==> Removing local installation files" -ForegroundColor Cyan
$protoRoot = "HKCU:\Software\Classes\kube-forge"
if (Test-Path $protoRoot) {
  Invoke-Step "Remove-Item -Recurse -Force $protoRoot" { Remove-Item -Recurse -Force $protoRoot }
  Write-Host "  ✓ Removed kube-forge://update protocol handler" -ForegroundColor Green
}
if (Test-Path $ShimPath) {
  Invoke-Step "Remove-Item -Force $ShimPath" { Remove-Item -Force $ShimPath }
  Write-Host "  ✓ Removed $ShimPath" -ForegroundColor Green
}
if (Test-Path $InstallDir) {
  Invoke-Step "Remove-Item -Recurse -Force $InstallDir" { Remove-Item -Recurse -Force $InstallDir }
  Write-Host "  ✓ Removed $InstallDir" -ForegroundColor Green
}

# 4. Clean $BinDir from User PATH (only if empty or exact entry)
$userPath = [System.Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -and $userPath -like "*$BinDir*") {
  Write-Host "==> Cleaning $BinDir from User PATH" -ForegroundColor Cyan
  Invoke-Step "Remove $BinDir from User PATH" {
    $parts = $userPath -split ';' | Where-Object { $_ -and ($_ -ne $BinDir) }
    [System.Environment]::SetEnvironmentVariable("Path", ($parts -join ';'), "User")
  }
  Write-Host "  ✓ Cleaned User PATH" -ForegroundColor Green
}

# 5. Optional: remove Docker Desktop / Rancher Desktop / Podman Desktop (-RemoveRuntime)
if ($RemoveRuntime) {
  Write-Host "==> Removing container runtimes (-RemoveRuntime)" -ForegroundColor Cyan
  if (Get-Command winget -ErrorAction SilentlyContinue) {
    foreach ($pkg in @("Docker.DockerDesktop", "suse.RancherDesktop", "RedHat.Podman-Desktop")) {
      $found = winget list --id $pkg 2>$null | Out-String
      if ($found -match [regex]::Escape($pkg)) {
        Invoke-Step "winget uninstall --id $pkg" {
          winget uninstall --id $pkg -e --accept-source-agreements
        }
      }
    }
  }
  $dockerCfg = Join-Path $HOME ".docker"
  if (Test-Path $dockerCfg) {
    Invoke-Step "Remove-Item -Recurse -Force $dockerCfg" { Remove-Item -Recurse -Force $dockerCfg }
  }
  Write-Host "  ✓ Container runtimes cleaned" -ForegroundColor Green
}

if ($DryRun) {
  Write-Host "`nDry run complete — nothing was deleted." -ForegroundColor Yellow
} else {
  Write-Host "`nkube-forge has been completely removed from your system." -ForegroundColor Green
  if (-not $RemoveRuntime) {
    Write-Host "  (Docker Desktop / Rancher / Podman were kept. Re-run with -RemoveRuntime to remove them too.)"
  }
}
