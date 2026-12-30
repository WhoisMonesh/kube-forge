import { useEffect, useRef } from "react";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import "@xterm/xterm/css/xterm.css";
import { loadUISettings } from "./components/GlobalModals";

export function TerminalPane() {
  const hostRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    const el = hostRef.current;
    if (!el) return;

    const term = new Terminal({
      cursorBlink: true,
      fontSize: loadUISettings().terminalFontSize || 13,
      fontFamily: '"IBM Plex Mono", ui-monospace, SFMono-Regular, Menlo, Monaco, monospace',
      theme: {
        background: "#0b0f16",
        foreground: "#dfe5ee",
        cursor: "#7ba3f8",
        selectionBackground: "rgba(123, 163, 248, 0.3)",
      },
    });
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.open(el);
    fit.fit();

    const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
    const ws = new WebSocket(`${proto}//${window.location.host}/api/terminal`);

    ws.onopen = () => {
      term.writeln("\x1b[38;5;111m[kube-forge]\x1b[0m connected to live browser PTY (xterm.js)");
      ws.send(JSON.stringify({ type: "resize", cols: term.cols, rows: term.rows }));
    };
    ws.onmessage = (ev) => term.write(ev.data);
    ws.onerror = () => term.writeln("\r\n\x1b[31m[kube-forge] terminal websocket error\x1b[0m");
    ws.onclose = () => term.writeln("\r\n\x1b[33m[kube-forge] session closed\x1b[0m");

    const sub = term.onData((data) => {
      if (ws.readyState === WebSocket.OPEN) ws.send(data);
    });

    const ro = new ResizeObserver(() => {
      try {
        fit.fit();
        if (ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({ type: "resize", cols: term.cols, rows: term.rows }));
        }
      } catch {
        // ignore resize errors while unmounting
      }
    });
    ro.observe(el);

    const onSettings = () => {
      try {
        term.options.fontSize = loadUISettings().terminalFontSize || 13;
        fit.fit();
        if (ws.readyState === WebSocket.OPEN) {
          ws.send(JSON.stringify({ type: "resize", cols: term.cols, rows: term.rows }));
        }
      } catch {
        // ignore
      }
    };
    window.addEventListener("kf-settings-changed", onSettings);

    return () => {
      window.removeEventListener("kf-settings-changed", onSettings);
      ro.disconnect();
      sub.dispose();
      ws.close();
      term.dispose();
    };
  }, []);

  return (
    <div className="terminal-pane">
      <div className="terminal-chrome">
        <span>workstation · live bash PTY</span>
        <span style={{ color: "#63d68a" }}>● connected (xterm.js)</span>
      </div>
      <div className="terminal-box" ref={hostRef} />
    </div>
  );
}
