import { useEffect, useRef } from "react";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import "@xterm/xterm/css/xterm.css";
import { isWasmMode, wasmExec } from "./wasmBridge";
import { execLiveTabernetes } from "./tabernetesClient";
import { loadUISettings } from "./components/GlobalModals";

export function TerminalPane() {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const wasm = isWasmMode();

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

    if (wasm) {
      let cwd = "/opt/course";
      let line = "";
      let history: string[] = [];
      let histIdx = 0;

      const prompt = () => {
        term.write(`\r\n\x1b[38;5;114mroot@kf-wasm\x1b[0m:\x1b[38;5;111m${cwd}\x1b[0m# `);
      };

      term.writeln("\x1b[38;5;111m[kube-forge NIGHTLY]\x1b[0m browser shell — commands use live Tabernetes when its node is ready, otherwise the offline WASM simulator");
      term.writeln("\x1b[90mTry: kubectl get pods -A | ls /opt/course | cat /opt/course/... | help\x1b[0m");
      prompt();

      const sub = term.onData(async (data) => {
        if (data === "\r") {
          const cmd = line.trim();
          line = "";
          term.write("\r\n");
          if (cmd) {
            history.push(cmd);
            histIdx = history.length;
            try {
              const res = (await execLiveTabernetes(cmd)) || (await wasmExec(cmd));
              cwd = res.cwd || cwd;
              if (res.stdout) term.write(res.stdout.replace(/\n/g, "\r\n"));
              if (res.stderr) term.write(`\x1b[31m${res.stderr.replace(/\n/g, "\r\n")}\x1b[0m`);
            } catch (e) {
              term.write(`\x1b[31m${String(e)}\x1b[0m\r\n`);
            }
          }
          prompt();
          return;
        }
        if (data === "\u0003") {
          line = "";
          term.write("^C");
          prompt();
          return;
        }
        if (data === "\u000c") {
          term.clear();
          prompt();
          return;
        }
        if (data === "\u007f") {
          if (line.length > 0) {
            line = line.slice(0, -1);
            term.write("\b \b");
          }
          return;
        }
        if (data === "\x1b[A") {
          if (histIdx > 0) {
            while (line.length > 0) {
              line = line.slice(0, -1);
              term.write("\b \b");
            }
            histIdx--;
            line = history[histIdx] || "";
            term.write(line);
          }
          return;
        }
        if (data === "\x1b[B") {
          while (line.length > 0) {
            line = line.slice(0, -1);
            term.write("\b \b");
          }
          if (histIdx < history.length - 1) {
            histIdx++;
            line = history[histIdx] || "";
            term.write(line);
          } else {
            histIdx = history.length;
          }
          return;
        }
        if (data >= " " && data !== "\x7f") {
          line += data;
          term.write(data);
        }
      });

      const ro = new ResizeObserver(() => {
        try {
          fit.fit();
        } catch {
          // ignore
        }
      });
      ro.observe(el);

      const onWasmSettings = () => {
        try {
          term.options.fontSize = loadUISettings().terminalFontSize || 13;
          fit.fit();
        } catch {
          // ignore
        }
      };
      window.addEventListener("kf-settings-changed", onWasmSettings);

      return () => {
        window.removeEventListener("kf-settings-changed", onWasmSettings);
        ro.disconnect();
        sub.dispose();
        term.dispose();
      };
    }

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
  }, [wasm]);

  return (
    <div className="terminal-pane">
      <div className="terminal-chrome">
        <span>{wasm ? "workstation · pure-browser WASM simulator" : "workstation · live bash PTY"}</span>
        <span style={{ color: wasm ? "#f5c26b" : "#63d68a" }}>
          {wasm ? "● WASM local (simulated cluster)" : "● connected (xterm.js)"}
        </span>
      </div>
      <div className="terminal-box" ref={hostRef} />
    </div>
  );
}
