# kube-forge Roadmap & Upgrade Ideas

Ideas for upcoming releases (PRs welcome!):

1. **Multi-node `kind` HA & real etcd labs:** Add a true embedded-etcd backup/restore and control-plane troubleshooting track for higher-RAM machines (`--profile full`).
2. **WebSocket live Pod/Event watch:** Replace 5s polling on the **Cluster** tab with a streaming Server-Sent Events (SSE) or WebSocket feed backed by `kubectl get --watch`.
3. **Custom User Bank Importer:** Allow learners to load external JSON/Markdown question banks from a local directory via the UI or `KF_EXTRA_BANKS`.
4. **Live Falco Runtime Security Stream:** Surface Falco alerts directly inside a **Security Events** panel during CKS labs.
5. **Helm Chart & Air-Gapped Bundle:** Publish a Helm chart and pre-cached container image bundle for classrooms, bootcamps, and offline study.
6. **Per-Domain Timed Micro-Drills:** Add 10–15 minute focused sprint modes (e.g., *Networking Sprint*, *RBAC Sprint*, *CKS Hardening Sprint*).
7. **Interactive YAML Manifest Diff:** On failed tasks in the **Score** screen, show a side-by-side diff of candidate YAML vs. expected fields.
8. **Keyboard-First Exam Accessibility:** Full ARIA labeling, high-contrast theme preset, screen-reader announcements for timer alerts, and customizable keybindings.
9. **Multi-Cluster Context Switching:** Authentic CKA/CKS `kubectl config use-context` switching across 2–3 lightweight clusters (`k3s` + `vcluster`).
10. **Exportable Study Cards (Anki/CSV):** Export missed KCNA/KCSA MCQs and CKA/CKAD/CKS weak commands directly to Anki decks or CSV.
11. **Session Snapshot & Resume:** Persist running hands-on cluster state snapshots so learners can pause a 2-hour exam overnight and resume seamlessly.
12. **Plugin Grader SDK:** Allow custom Go/WASM assertion plugins while keeping `kf-server` zero-dependency by default.
