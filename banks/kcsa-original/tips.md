# KCSA Quick Review

- **4Cs (outside-in):** Cloud → Cluster → Container → Code.
- **Admission order:** AuthN → AuthZ → Mutating Admission → Schema Validation → Validating Admission.
- **Audit levels:** `None` → `Metadata` → `Request` → `RequestResponse` (use `Metadata` for `secrets`!).
- **Supply Chain:** Digest pinning, SBOMs, Sigstore/Cosign signatures, Trivy CVE scans, SLSA provenance.
- **Runtime:** Falco (eBPF/syscall alerting), seccomp (syscall filter), AppArmor (MAC profiles), NetworkPolicies (default-deny).
