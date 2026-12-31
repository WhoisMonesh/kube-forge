**Where to look:** Check `Application Environment, Configuration and Security` task **Deployment With No Pods in a Restricted Namespace**. Target namespace: `{{.namespace}}`. A Deployment does not create Pods itself. Look one level down, at the object that does.
---
**How to inspect:** Run `kubectl describe replicaset -n {{.namespace}}` and read the `FailedCreate` event, which lists every missing setting, then `kubectl get namespace {{.namespace}} --show-labels`. After the Pods are admitted, check that they also start: which user does the `busybox` image run as?
---
**Fix strategy:** Add the four settings the `restricted` standard asks for to the Pod template: `runAsNonRoot`, a `RuntimeDefault` seccomp profile, `allowPrivilegeEscalation: false` and dropping `ALL` capabilities. The image runs as root by default, so a non-zero `runAsUser` is needed as well.
