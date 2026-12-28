declare const __BUILD_ID__: string;

interface KfWasmRuntime {
  init: (bundleJson: string) => string;
  call: (method: string, path: string, body: string) => string;
  exec: (cmd: string) => string;
}

declare global {
  interface Window {
    Go?: new () => {
      importObject: WebAssembly.Imports;
      run: (instance: WebAssembly.Instance) => Promise<void>;
    };
    kfWasm?: KfWasmRuntime;
  }
}

export function isWasmMode(): boolean {
  if (import.meta.env.VITE_WASM_MODE === "1") return true;
  if (typeof window !== "undefined") {
    const q = new URLSearchParams(window.location.search);
    if (q.get("mode") === "wasm") return true;
  }
  return false;
}

let bootPromise: Promise<KfWasmRuntime> | null = null;

function loadScript(src: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const s = document.createElement("script");
    s.src = src;
    s.async = true;
    s.onload = () => resolve();
    s.onerror = () => reject(new Error(`failed to load ${src}`));
    document.head.appendChild(s);
  });
}

export function ensureWasm(): Promise<KfWasmRuntime> {
  if (bootPromise) return bootPromise;
  bootPromise = (async () => {
    const base = import.meta.env.BASE_URL || "/";
    const v = encodeURIComponent(typeof __BUILD_ID__ !== "undefined" ? __BUILD_ID__ : "dev");
    if (!window.Go) {
      await loadScript(`${base}wasm/wasm_exec.js?v=${v}`);
    }
    if (!window.Go) {
      throw new Error("Go WASM runtime (wasm_exec.js) did not initialize");
    }
    const go = new window.Go();
    const [wasmResp, bundleResp] = await Promise.all([
      fetch(`${base}wasm/kf-engine.wasm?v=${v}`),
      fetch(`${base}wasm/banks.json?v=${v}`),
    ]);
    if (!wasmResp.ok) throw new Error(`failed to fetch kf-engine.wasm (${wasmResp.status})`);
    if (!bundleResp.ok) throw new Error(`failed to fetch banks.json (${bundleResp.status})`);

    const [wasmBytes, bundleText] = await Promise.all([wasmResp.arrayBuffer(), bundleResp.text()]);
    const { instance } = await WebAssembly.instantiate(wasmBytes, go.importObject);
    void go.run(instance);

    // Wait one microtask tick for main() to register window.kfWasm
    for (let i = 0; i < 40 && !window.kfWasm; i++) {
      await new Promise((r) => setTimeout(r, 15));
    }
    if (!window.kfWasm) {
      throw new Error("kfWasm failed to register on window");
    }
    const initRes = JSON.parse(window.kfWasm.init(bundleText)) as { error?: string };
    if (initRes.error) throw new Error(initRes.error);
    return window.kfWasm;
  })();
  return bootPromise;
}

export async function wasmCall<T>(method: string, url: string, body?: string): Promise<T> {
  const w = await ensureWasm();
  const raw = w.call(method, url, body ?? "");
  const parsed = JSON.parse(raw) as T & { error?: string };
  if (parsed && typeof parsed === "object" && "error" in parsed && parsed.error) {
    throw new Error(parsed.error);
  }
  return parsed;
}

export async function wasmExec(cmd: string): Promise<{ stdout: string; stderr: string; code: number; cwd: string }> {
  const w = await ensureWasm();
  return JSON.parse(w.exec(cmd)) as { stdout: string; stderr: string; code: number; cwd: string };
}
