#!/usr/bin/env bash
kubectl exec -n {{.namespace}} deploy/producer -- wget -qO- -T 3 http://collector >/dev/null
