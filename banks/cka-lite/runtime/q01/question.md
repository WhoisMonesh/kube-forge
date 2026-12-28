# Scoped CI ServiceAccount RBAC

In namespace **`{{.namespace}}`**:

1. Create the namespace if it does not exist.
2. Create ServiceAccount **`{{.sa}}`**.
3. Create Role **`{{.role}}`** allowing `get`, `list`, and `watch` on **`pods`** only.
4. Bind **`{{.role}}`** to **`{{.sa}}`** using a RoleBinding in **`{{.namespace}}`**.

Do **not** grant `delete` or cluster-wide permissions.
