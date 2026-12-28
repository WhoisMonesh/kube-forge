# Falco Rule: Suspicious Outbound Port

Create **`/opt/course/kf-fnet-{{.tag}}.yaml`** detecting outbound TCP connections to port **`3333`** (`fd.rport = 3333`) with `priority: WARNING`.
