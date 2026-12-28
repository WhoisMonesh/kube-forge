### 1. Diagnose / inspect
```bash
kubectl -n {{.namespace}} get pod {{.pod}} -o jsonpath='{.spec.containers[0].resources}'
```

### 2. Apply surgical fix
```bash
python3 -c 'import pathlib; q=chr(34); p=pathlib.Path("/opt/course/ckad-q11-{{.pod}}.yaml"); t=p.read_text(); a,b=t.split("limits:",1); p.write_text(a+"limits:"+b.replace(f"memory: {q}32Mi{q}",f"memory: {q}{{.memLim}}{q}",1))'
kubectl -n {{.namespace}} replace --force -f /opt/course/ckad-q11-{{.pod}}.yaml
```

### 3. Verify
```bash
kubectl -n {{.namespace}} get pod {{.pod}} -o jsonpath='{.spec.containers[0].resources.limits.memory}'
```

**Root cause & fix:** Container `app` had an undersized `32Mi` memory limit. Updating only the `limits.memory` field (leaving `requests.memory` at `32Mi`) and force-replacing the Pod brings it within policy.
