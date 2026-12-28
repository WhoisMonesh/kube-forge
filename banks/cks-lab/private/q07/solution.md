```bash
# 1. Inspect the drifted Falco rule
cat {{.rulePath}}

# 2. Fix rule name, condition macro, and priority in place
sed -i.bak   -e 's/rule: Disabled Shell Check/rule: Detect Shell/'   -e 's/never_match/spawned_process/'   -e 's/priority: DEBUG/priority: WARNING/'   {{.rulePath}} && rm -f {{.rulePath}}.bak

# 3. Verify updated rule
cat {{.rulePath}}
```

**Root cause & fix:** The Falco rule used a disabled `never_match` condition, generic name, and `DEBUG` severity, silently suppressing shell alerts. Restoring `rule: Detect Shell`, `spawned_process`, and `priority: WARNING` re-enables runtime detection.
