import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./styles.css";
import { App } from "./App";
import { isWasmMode } from "./wasmBridge";
import { registerOtaServiceWorker, stripOtaQueryParam } from "./otaWasm";

stripOtaQueryParam();
if (isWasmMode()) {
  registerOtaServiceWorker();
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>
);
