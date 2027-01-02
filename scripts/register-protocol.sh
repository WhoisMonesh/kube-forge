#!/usr/bin/env bash
# Registers the kube-forge://update OS URL handler so clicking "Update Now" in the
# browser opens your default Terminal, runs `kube-forge update`, and restarts the stack
# without ever mounting docker.sock inside a container. Zero root required.
set -euo pipefail

SCRIPT_DIR="$(cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -P "$SCRIPT_DIR/.." && pwd)"
# Prefer this checkout's ./kf so symlinks under ~/.local/bin never redirect updates to a different clone.
if [ -x "$REPO_ROOT/kf" ]; then
  KF_BIN="$REPO_ROOT/kf"
else
  KF_BIN="${KUBE_FORGE_BIN:-$HOME/.local/bin}/kube-forge"
fi

OS="$(uname -s)"
case "$OS" in
  Darwin)
    APP_DIR="$HOME/Applications/kube-forge Updater.app"
    mkdir -p "$HOME/Applications"
    rm -rf "$APP_DIR"

    TMP_SCPT="$(mktemp /tmp/kf-updater.XXXXXX.applescript)"
    trap 'rm -f "$TMP_SCPT"' EXIT
    cat >"$TMP_SCPT" <<EOF
on open location this_URL
  set cmd to "clear; cd '$REPO_ROOT' && '$KF_BIN' update; rc=\$?; echo ''; echo \"Update exit code: \$rc\"; echo 'You can close this terminal window.'; read -r -p 'Press Enter to close...' _"
  tell application "Terminal"
    activate
    do script cmd
  end tell
end open location

on run
  set cmd to "clear; cd '$REPO_ROOT' && '$KF_BIN' update; rc=\$?; echo ''; echo \"Update exit code: \$rc\"; echo 'You can close this terminal window.'; read -r -p 'Press Enter to close...' _"
  tell application "Terminal"
    activate
    do script cmd
  end tell
end run
EOF
    if ! command -v osacompile >/dev/null 2>&1; then
      echo "  ! osacompile not found — skipped macOS URL handler registration"
      exit 0
    fi
    osacompile -o "$APP_DIR" "$TMP_SCPT"

    PLIST="$APP_DIR/Contents/Info.plist"
    /usr/libexec/PlistBuddy -c "Add :CFBundleIdentifier string dev.kubeforge.updater" "$PLIST" 2>/dev/null \
      || /usr/libexec/PlistBuddy -c "Set :CFBundleIdentifier dev.kubeforge.updater" "$PLIST"
    /usr/libexec/PlistBuddy -c "Delete :CFBundleURLTypes" "$PLIST" 2>/dev/null || true
    /usr/libexec/PlistBuddy -c "Add :CFBundleURLTypes array" "$PLIST"
    /usr/libexec/PlistBuddy -c "Add :CFBundleURLTypes:0 dict" "$PLIST"
    /usr/libexec/PlistBuddy -c "Add :CFBundleURLTypes:0:CFBundleURLName string kube-forge Updater" "$PLIST"
    /usr/libexec/PlistBuddy -c "Add :CFBundleURLTypes:0:CFBundleURLSchemes array" "$PLIST"
    /usr/libexec/PlistBuddy -c "Add :CFBundleURLTypes:0:CFBundleURLSchemes:0 string kube-forge" "$PLIST"

    LSREG="/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"
    if [ -x "$LSREG" ]; then
      "$LSREG" -f "$APP_DIR" >/dev/null 2>&1 || true
    fi
    echo "  ✓ Registered kube-forge://update handler ($APP_DIR)"
    ;;
  Linux)
    APPS_DIR="$HOME/.local/share/applications"
    HELPER="$HOME/.local/share/kube-forge-open-updater.sh"
    mkdir -p "$APPS_DIR" "$(dirname "$HELPER")"
    cat >"$HELPER" <<EOF
#!/usr/bin/env bash
CMD="clear; cd '$REPO_ROOT' && '$KF_BIN' update; rc=\$?; echo ''; echo \"Update exit code: \$rc\"; read -r -p 'Press Enter to close...' _"
if command -v x-terminal-emulator >/dev/null 2>&1; then
  exec x-terminal-emulator -e bash -lc "\$CMD"
elif command -v gnome-terminal >/dev/null 2>&1; then
  exec gnome-terminal -- bash -lc "\$CMD"
elif command -v konsole >/dev/null 2>&1; then
  exec konsole -e bash -lc "\$CMD"
elif command -v xfce4-terminal >/dev/null 2>&1; then
  exec xfce4-terminal -e "bash -lc '\$CMD'"
elif command -v alacritty >/dev/null 2>&1; then
  exec alacritty -e bash -lc "\$CMD"
else
  exec bash -lc "\$CMD"
fi
EOF
    chmod +x "$HELPER"
    cat >"$APPS_DIR/kube-forge-updater.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=kube-forge Updater
Exec=$HELPER %u
Terminal=false
NoDisplay=true
MimeType=x-scheme-handler/kube-forge;
EOF
    if command -v xdg-mime >/dev/null 2>&1; then
      xdg-mime default kube-forge-updater.desktop x-scheme-handler/kube-forge || true
    fi
    if command -v update-desktop-database >/dev/null 2>&1; then
      update-desktop-database "$APPS_DIR" >/dev/null 2>&1 || true
    fi
    echo "  ✓ Registered kube-forge://update handler ($APPS_DIR/kube-forge-updater.desktop)"
    ;;
  *)
    echo "  ! Unsupported OS for register-protocol.sh: $OS (Windows uses scripts/install.ps1)"
    ;;
esac
