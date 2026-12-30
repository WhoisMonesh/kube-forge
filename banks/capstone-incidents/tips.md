# Capstone SEV-1 Multi-Fault Outages — Cheat Sheet

1. **Read every staged file first:** Multi-fault outages always span 2–3 fields or files.
2. **Use `File Inspector`:** Open **View | Edit | Diff vs Initial** to compare against the broken baseline before saving.
3. **Never wipe a manifest to a stub:** Grading enforces `minLines` structural integrity and `absent: true` checks.
4. **Verify every acceptance criterion:** Check selectors, ports, PSA/RBAC rules, probes, quotas, and TLS refs together.
5. **Use `Δ N changed`:** Track which incident files you've edited before hitting **Check Task**.
