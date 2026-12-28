# CKA Exam Speed Tips

## Fast Shell Setup
```bash
alias k=kubectl
export do="--dry-run=client -o yaml"
export now="--force --grace-period=0"
```

## High-Value Generators
- **Namespace:** `k create ns myns $do | k apply -f -`
- **Role / RoleBinding:** `k -n myns create role r --verb=get,list,watch --resource=pods`
- **HPA (modern syntax):** `k -n myns autoscale deploy web --min=1 --max=5 --cpu=70%`
- **Quota:** `k -n myns create quota q --hard=pods=8`
- **Verify RBAC:** `k auth can-i list pods -n myns --as=system:serviceaccount:myns:sa`

## Gateway API Checklist
- Check CRDs: `k get crd | grep gateway`
- Check Gateways: `k get gateway -A`
- Always set `apiVersion: gateway.networking.k8s.io/v1` and `parentRefs[0].name: forge-gw`.

## etcd Offline Restore
- Always use **`etcdutl snapshot restore`** (with `--data-dir`), not legacy v2 `etcdctl`.
