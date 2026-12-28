```bash
# 1. Inspect current CI scan script
cat {{.outFile}}

# 2. Enforce HIGH,CRITICAL severity gate with exit code 1
sed -i.bak   -e 's/--severity LOW,MEDIUM/--severity HIGH,CRITICAL/'   -e 's/--exit-code 0/--exit-code 1/'   {{.outFile}} && rm -f {{.outFile}}.bak
chmod +x {{.outFile}}

# 3. Verify script flags and syntax
bash -n {{.outFile}} && cat {{.outFile}}
```

**Root cause & fix:** The Trivy script scanned only `LOW,MEDIUM` severities with `--exit-code 0`, allowing vulnerable images straight into production. Switching to `--severity HIGH,CRITICAL --exit-code 1` makes the CI pipeline fail closed.
