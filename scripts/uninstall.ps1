param(
  [switch]$DryRun
)

$ErrorActionPreference = "Stop"
$InstallDir = if ($env:KUBE_FORGE_HOME) { $env:KUBE_FORGE_HOME } else { Join-Path $HOME ".kube-forge" }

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

# 1. Remove kube-forge Docker containers, volumes, networks, and images
if (Get-Command docker -ErrorAction SilentlyContinue) {
  Write-Host "==> Removing kube-forge Docker containers, volumes, network, and images" -ForegroundColor Cyan
  foreach ($rel in @("deploy\k3s\compose.yaml", "deploy\full\compose.yaml")) {
    $cfg = Join-Path $InstallDir $rel
    if (Test-Path $cfg) {
      Invoke-Step "docker compose -f $cfg down -v --remove-orphans" {
        docker compose -f $cfg down -v --remove-orphans 2>$null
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
  Write-Host "  ! Docker not found — skipped container/volume cleanup." -ForegroundColor Yellow
}

# 2. Uninstall Scoop package if present
if (Get-Command scoop -ErrorAction SilentlyContinue) {
  $scoopList = scoop list kube-forge 2>$null | Out-String
  if ($scoopList -match "kube-forge") {
    Write-Host "==> Uninstalling Scoop package" -ForegroundColor Cyan
    Invoke-Step "scoop uninstall kube-forge" { scoop uninstall kube-forge }
    Write-Host "  ✓ Removed Scoop kube-forge" -ForegroundColor Green
  }
}

# 3. Remove install directory
if (Test-Path $InstallDir) {
  Write-Host "==> Removing $InstallDir" -ForegroundColor Cyan
  Invoke-Step "Remove-Item -Recurse -Force $InstallDir" {
    Remove-Item -Recurse -Force $InstallDir
  }
  Write-Host "  ✓ Removed $InstallDir" -ForegroundColor Green
}

if ($DryRun) {
  Write-Host "`nDry run complete — nothing was deleted." -ForegroundColor Yellow
} else {
  Write-Host "`nkube-forge has been completely removed from your system." -ForegroundColor Green
  Write-Host "  (Docker Desktop and unrelated containers were not touched.)"
}
