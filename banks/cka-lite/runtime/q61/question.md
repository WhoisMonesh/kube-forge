# Topology Spread Constraints

In namespace **`{{.namespace}}`**, create Deployment **`{{.dep}}`** (`busybox:1.37`, `sleep 3600`, `replicas: 2`) with `topologySpreadConstraints` (`maxSkew: 1`, `topologyKey: kubernetes.io/hostname`, `whenUnsatisfiable: ScheduleAnyway`).
