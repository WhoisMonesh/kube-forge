**Where to look:** Check `Services and Networking` task **Every Other Request to the Service Fails**. Target namespace: `{{.namespace}}`. The Service has endpoints, so ask a different question: are they all the right ones?
---
**How to inspect:** Compare the addresses in `kubectl get endpointslices -n {{.namespace}} -o yaml` with `kubectl get pods -n {{.namespace}} -o wide --show-labels`. How many Pods match the selector of `service/{{.svc}}`, and do they all listen on `8080`?
---
**Fix strategy:** The selector uses only the label that both workloads share. Add the label that sets the web Pods apart to the Service selector. Leave the worker and its labels alone.
