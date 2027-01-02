package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type cmdResult struct {
	stdout string
	stderr string
	code   int
}

func (c *memCluster) runScript(script string) cmdResult {
	// Collapse backslash-newline continuations and parse heredocs cleanly.
	lines := strings.Split(strings.ReplaceAll(script, "\r\n", "\n"), "\n")
	var outBuf, errBuf strings.Builder
	lastCode := 0
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "#") || line == "set -euo pipefail" {
			continue
		}
		// Join lines when a quoted string spans multiple lines (e.g. jsonpath
		// templates with a literal newline or multi-line python3 -c scripts).
		for !shellQuotesBalanced(line) && i+1 < len(lines) {
			i++
			line += "\n" + lines[i]
		}
		// Handle backslash line continuations
		for strings.HasSuffix(line, "\\") && i+1 < len(lines) {
			i++
			line = strings.TrimSuffix(line, "\\") + " " + strings.TrimSpace(lines[i])
		}
		// Handle cat <<'EOF' > path / kubectl apply -f - <<'EOF'
		if idx := strings.Index(line, "<<"); idx >= 0 {
			header := strings.TrimSpace(line[:idx])
			rest := strings.TrimSpace(line[idx+2:])
			rest = strings.TrimPrefix(rest, "-")
			fields := strings.Fields(rest)
			if len(fields) == 0 {
				continue
			}
			delim := strings.Trim(fields[0], `"'`)
			redirect := strings.TrimSpace(strings.Join(fields[1:], " "))
			var body []string
			for i+1 < len(lines) {
				i++
				if strings.TrimSpace(lines[i]) == delim {
					break
				}
				body = append(body, lines[i])
			}
			content := strings.Join(body, "\n") + "\n"
			if strings.HasPrefix(redirect, ">") {
				target := strings.TrimSpace(strings.TrimPrefix(redirect, ">"))
				target = c.expandTarget(target)
				c.Files[target] = content
				continue
			}
			r := c.execLine(header, content)
			outBuf.WriteString(r.stdout)
			errBuf.WriteString(r.stderr)
			lastCode = r.code
			continue
		}
		// Skip simple shell if/fi blocks from setup.sh (e.g., snapshot fixture guard)
		if strings.HasPrefix(line, "if ") {
			var inner []string
			for i+1 < len(lines) {
				i++
				t := strings.TrimSpace(lines[i])
				if t == "fi" {
					break
				}
				if t == "then" {
					continue
				}
				inner = append(inner, t)
			}
			r := c.runScript(strings.Join(inner, "\n"))
			outBuf.WriteString(r.stdout)
			errBuf.WriteString(r.stderr)
			lastCode = r.code
			continue
		}
		// Split chained commands on && and ; (outside quotes)
		for _, seg := range splitChain(line) {
			r := c.execLine(seg.cmd, "")
			outBuf.WriteString(r.stdout)
			errBuf.WriteString(r.stderr)
			lastCode = r.code
			if seg.op == "&&" && r.code != 0 {
				break
			}
			if seg.op == "||" && r.code == 0 {
				break
			}
		}
	}
	return cmdResult{stdout: outBuf.String(), stderr: errBuf.String(), code: lastCode}
}

type chainSeg struct {
	cmd string
	op  string // next separator: && | || | ; | ""
}

func splitChain(line string) []chainSeg {
	var segs []chainSeg
	var buf strings.Builder
	var inq rune
	for i := 0; i < len(line); i++ {
		ch := rune(line[i])
		if (ch == '\'' || ch == '"') && inq == 0 {
			inq = ch
			buf.WriteRune(ch)
			continue
		}
		if ch == inq {
			inq = 0
			buf.WriteRune(ch)
			continue
		}
		if inq == 0 {
			if i+1 < len(line) && line[i] == '&' && line[i+1] == '&' {
				segs = append(segs, chainSeg{cmd: strings.TrimSpace(buf.String()), op: "&&"})
				buf.Reset()
				i++
				continue
			}
			if i+1 < len(line) && line[i] == '|' && line[i+1] == '|' {
				segs = append(segs, chainSeg{cmd: strings.TrimSpace(buf.String()), op: "||"})
				buf.Reset()
				i++
				continue
			}
			if line[i] == ';' {
				segs = append(segs, chainSeg{cmd: strings.TrimSpace(buf.String()), op: ";"})
				buf.Reset()
				continue
			}
		}
		buf.WriteRune(ch)
	}
	if s := strings.TrimSpace(buf.String()); s != "" {
		segs = append(segs, chainSeg{cmd: s})
	}
	return segs
}

func splitPipes(line string) []string {
	var parts []string
	var buf strings.Builder
	var inq rune
	for i := 0; i < len(line); i++ {
		ch := rune(line[i])
		if (ch == '\'' || ch == '"') && inq == 0 {
			inq = ch
		} else if ch == inq {
			inq = 0
		} else if ch == '|' && inq == 0 {
			parts = append(parts, strings.TrimSpace(buf.String()))
			buf.Reset()
			continue
		}
		buf.WriteRune(ch)
	}
	parts = append(parts, strings.TrimSpace(buf.String()))
	return parts
}

func tokenizeArgs(s string) []string {
	var args []string
	var buf strings.Builder
	var inq rune
	inTok := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == '\\' && inq != '\'' && i+1 < len(s) {
			buf.WriteByte(s[i+1])
			i++
			inTok = true
			continue
		}
		if (ch == '\'' || ch == '"') && inq == 0 {
			inq = rune(ch)
			inTok = true
			continue
		}
		if rune(ch) == inq {
			inq = 0
			continue
		}
		if (ch == ' ' || ch == '\t') && inq == 0 {
			if inTok {
				args = append(args, buf.String())
				buf.Reset()
				inTok = false
			}
			continue
		}
		buf.WriteByte(ch)
		inTok = true
	}
	if inTok {
		args = append(args, buf.String())
	}
	return args
}

func (c *memCluster) expandTarget(t string) string {
	t = strings.Trim(strings.TrimSpace(t), `"'`)
	if strings.HasPrefix(t, "$(dirname ") && strings.HasSuffix(t, ")") {
		inner := strings.Trim(strings.TrimSuffix(strings.TrimPrefix(t, "$(dirname "), ")"), `"' `)
		return path.Dir(c.resolvePath(inner))
	}
	return c.resolvePath(t)
}

func (c *memCluster) execLine(line, stdin string) cmdResult {
	line = strings.TrimSpace(line)
	if line == "" {
		return cmdResult{}
	}
	pipes := splitPipes(line)
	curIn := stdin
	var res cmdResult
	for _, p := range pipes {
		// Detect simple output redirect > / >> (skip 2>&1)
		redirectMode := ""
		redirectFile := ""
		clean := strings.ReplaceAll(p, "2>&1", "")
		if idx := findRedirect(clean); idx >= 0 {
			if idx+1 < len(clean) && clean[idx+1] == '>' {
				redirectMode = ">>"
				redirectFile = c.expandTarget(clean[idx+2:])
			} else {
				redirectMode = ">"
				redirectFile = c.expandTarget(clean[idx+1:])
			}
			clean = strings.TrimSpace(clean[:idx])
		}
		res = c.execSingle(clean, curIn)
		if redirectFile != "" {
			if redirectMode == ">>" {
				c.Files[redirectFile] += res.stdout
			} else {
				c.Files[redirectFile] = res.stdout
			}
			res.stdout = ""
		}
		curIn = res.stdout
	}
	return res
}

func findRedirect(s string) int {
	var inq rune
	for i := 0; i < len(s); i++ {
		ch := rune(s[i])
		if (ch == '\'' || ch == '"') && inq == 0 {
			inq = ch
		} else if ch == inq {
			inq = 0
		} else if ch == '>' && inq == 0 {
			return i
		}
	}
	return -1
}

func shellQuotesBalanced(s string) bool {
	var inq byte
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if inq == 0 {
			if ch == '\\' {
				i++
				continue
			}
			if ch == '\'' || ch == '"' {
				inq = ch
			}
			continue
		}
		if inq == '"' && ch == '\\' {
			i++
			continue
		}
		if ch == inq {
			inq = 0
		}
	}
	return inq == 0
}

func (c *memCluster) glob(pattern string) []string {
	p := c.resolvePath(pattern)
	var out []string
	for f := range c.Files {
		if ok, _ := path.Match(p, f); ok {
			out = append(out, f)
		}
	}
	sort.Strings(out)
	return out
}

func (c *memCluster) execSingle(cmd, stdin string) cmdResult {
	cmd = strings.TrimSpace(cmd)
	if strings.HasPrefix(cmd, "! ") {
		r := c.execSingle(strings.TrimSpace(cmd[2:]), stdin)
		if r.code == 0 {
			r.code = 1
		} else {
			r.code = 0
			r.stderr = ""
		}
		return r
	}
	args := tokenizeArgs(cmd)
	if len(args) == 0 {
		return cmdResult{}
	}
	// Expand simple path globs (e.g. /opt/course/capstone/cap01/*).
	if len(args) > 1 {
		exp := []string{args[0]}
		for _, a := range args[1:] {
			if strings.Contains(a, "*") && (strings.HasPrefix(a, "/") || strings.HasPrefix(a, "./") || strings.HasPrefix(a, "../")) {
				if matches := c.glob(a); len(matches) > 0 {
					exp = append(exp, matches...)
					continue
				}
			}
			exp = append(exp, a)
		}
		args = exp
	}
	prog := args[0]
	rest := args[1:]
	switch prog {
	case "kubectl", "k":
		return c.runKubectl(rest, stdin)
	case "cat":
		if len(rest) == 0 {
			return cmdResult{stdout: stdin}
		}
		var out strings.Builder
		for _, f := range rest {
			p := c.resolvePath(f)
			v, ok := c.Files[p]
			if !ok {
				return cmdResult{stderr: fmt.Sprintf("cat: %s: No such file or directory\n", p), code: 1}
			}
			out.WriteString(v)
		}
		return cmdResult{stdout: out.String()}
	case "ls":
		dir := c.Cwd
		for _, a := range rest {
			if !strings.HasPrefix(a, "-") {
				dir = c.resolvePath(a)
			}
		}
		prefix := strings.TrimSuffix(dir, "/") + "/"
		seen := map[string]bool{}
		for f := range c.Files {
			if strings.HasPrefix(f, prefix) {
				name := strings.Split(strings.TrimPrefix(f, prefix), "/")[0]
				seen[name] = true
			}
		}
		var names []string
		for n := range seen {
			names = append(names, n)
		}
		sort.Strings(names)
		if len(names) == 0 {
			return cmdResult{}
		}
		return cmdResult{stdout: strings.Join(names, "\n") + "\n"}
	case "head", "tail":
		n := 10
		var file string
		for i := 0; i < len(rest); i++ {
			if rest[i] == "-n" && i+1 < len(rest) {
				if v, err := strconv.Atoi(rest[i+1]); err == nil {
					n = v
				}
				i++
			} else if !strings.HasPrefix(rest[i], "-") {
				file = rest[i]
			}
		}
		data := stdin
		if file != "" {
			v, ok := c.Files[c.resolvePath(file)]
			if !ok {
				return cmdResult{stderr: fmt.Sprintf("%s: %s: No such file\n", prog, file), code: 1}
			}
			data = v
		}
		ls := strings.Split(strings.TrimSuffix(data, "\n"), "\n")
		if prog == "head" && len(ls) > n {
			ls = ls[:n]
		} else if prog == "tail" && len(ls) > n {
			ls = ls[len(ls)-n:]
		}
		return cmdResult{stdout: strings.Join(ls, "\n") + "\n"}
	case "grep":
		showLine := false
		var pos []string
		for _, a := range rest {
			if a == "-n" || a == "-in" || a == "-ni" {
				showLine = true
			} else if strings.HasPrefix(a, "-") {
				continue
			} else {
				pos = append(pos, a)
			}
		}
		if len(pos) == 0 {
			return cmdResult{code: 1}
		}
		pat := strings.ReplaceAll(pos[0], `\|`, `|`)
		re, err := regexp.Compile(pat)
		if err != nil {
			re = regexp.MustCompile(regexp.QuoteMeta(pos[0]))
		}
		data := stdin
		if len(pos) >= 2 {
			v, ok := c.Files[c.resolvePath(pos[1])]
			if !ok {
				return cmdResult{stderr: fmt.Sprintf("grep: %s: No such file\n", pos[1]), code: 2}
			}
			data = v
		}
		var out []string
		for i, ln := range strings.Split(data, "\n") {
			if re.MatchString(ln) {
				if showLine {
					out = append(out, fmt.Sprintf("%d:%s", i+1, ln))
				} else {
					out = append(out, ln)
				}
			}
		}
		if len(out) == 0 {
			return cmdResult{code: 1}
		}
		return cmdResult{stdout: strings.Join(out, "\n") + "\n"}
	case "sed":
		return c.runSed(rest, stdin)
	case "echo":
		return cmdResult{stdout: strings.Join(rest, " ") + "\n"}
	case "printf":
		if len(rest) == 0 {
			return cmdResult{}
		}
		return cmdResult{stdout: runPrintf(rest[0], rest[1:])}
	case "mkdir", "chmod", "touch", "true":
		return cmdResult{}
	case "rm":
		for _, a := range rest {
			if strings.HasPrefix(a, "-") {
				continue
			}
			delete(c.Files, c.resolvePath(a))
		}
		return cmdResult{}
	case "cp":
		if len(rest) >= 2 {
			src := c.resolvePath(rest[0])
			dst := c.resolvePath(rest[1])
			if v, ok := c.Files[src]; ok {
				c.Files[dst] = v
				return cmdResult{}
			}
			return cmdResult{stderr: "cp: source not found\n", code: 1}
		}
		return cmdResult{code: 1}
	case "mv":
		if len(rest) >= 2 {
			src := c.resolvePath(rest[0])
			dst := c.resolvePath(rest[1])
			if v, ok := c.Files[src]; ok {
				c.Files[dst] = v
				delete(c.Files, src)
				return cmdResult{}
			}
		}
		return cmdResult{code: 1}
	case "pwd":
		return cmdResult{stdout: c.Cwd + "\n"}
	case "cd":
		if len(rest) > 0 {
			c.Cwd = c.resolvePath(rest[0])
		}
		return cmdResult{}
	case "export":
		for _, a := range rest {
			if idx := strings.IndexByte(a, '='); idx > 0 {
				c.Env[a[:idx]] = a[idx+1:]
			}
		}
		return cmdResult{}
	case "env":
		var out []string
		for k, v := range c.Env {
			out = append(out, k+"="+v)
		}
		sort.Strings(out)
		return cmdResult{stdout: strings.Join(out, "\n") + "\n"}
	case "trivy":
		if len(rest) > 0 && rest[0] == "--version" {
			return cmdResult{stdout: "Version: 0.58.0 (wasm-sim)\n"}
		}
		return cmdResult{stdout: "trivy scan simulated (use local Docker/OrbStack mode for real image scans)\n"}
	case "etcdutl":
		return cmdResult{stdout: "etcdutl v3.5.17 (wasm-sim)\n"}
	case "bash":
		if len(rest) >= 2 && rest[0] == "-n" {
			return cmdResult{}
		}
		// bash -c '<script>'
		for i := 0; i < len(rest); i++ {
			if rest[i] == "-c" && i+1 < len(rest) {
				return c.runScript(rest[i+1])
			}
		}
		return cmdResult{}
	case "python3", "python":
		return c.runPython(rest, stdin)
	case "help":
		return cmdResult{stdout: "kube-forge browser WASM shell (kubectl/k, cat, ls, head, tail, grep, sed -i, echo, rm, cp, mv, cd, pwd, trivy, etcdutl, clear)\n"}
	case "clear":
		return cmdResult{stdout: "\x1b[2J\x1b[H"}
	default:
		return cmdResult{stderr: fmt.Sprintf("bash: %s: command not found (WASM browser mode supports kubectl/k and core text tools)\n", prog), code: 127}
	}
}

func (c *memCluster) runSed(args []string, stdin string) cmdResult {
	inPlace := false
	var exprs []string
	var files []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-i" || strings.HasPrefix(a, "-i") {
			inPlace = true
		} else if a == "-e" && i+1 < len(args) {
			exprs = append(exprs, args[i+1])
			i++
		} else if len(exprs) == 0 && !strings.HasPrefix(a, "-") {
			exprs = append(exprs, a)
		} else if !strings.HasPrefix(a, "-") {
			files = append(files, a)
		}
	}
	applySed := func(text string) string {
		for _, ex := range exprs {
			text = applySedExpr(text, ex)
		}
		return text
	}
	if len(files) == 0 {
		return cmdResult{stdout: applySed(stdin)}
	}
	var out strings.Builder
	for _, f := range files {
		p := c.resolvePath(f)
		v, ok := c.Files[p]
		if !ok {
			return cmdResult{stderr: fmt.Sprintf("sed: %s: No such file\n", p), code: 1}
		}
		res := applySed(v)
		if inPlace {
			c.Files[p] = res
		} else {
			out.WriteString(res)
		}
	}
	return cmdResult{stdout: out.String()}
}

func (c *memCluster) runKubectl(args []string, stdin string) cmdResult {
	ns := "default"
	output := ""
	dryRun := false
	allNS := false
	ignoreNF := false
	asUser := ""
	subresource := ""
	fileArg := ""
	patchArg := ""
	patchType := ""
	literals := map[string]string{}
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case (a == "-n" || a == "--namespace") && i+1 < len(args):
			ns = args[i+1]
			i++
		case strings.HasPrefix(a, "-n="):
			ns = strings.TrimPrefix(a, "-n=")
		case (a == "-o" || a == "--output") && i+1 < len(args):
			output = args[i+1]
			i++
		case strings.HasPrefix(a, "-o="):
			output = strings.TrimPrefix(a, "-o=")
		case a == "--dry-run=client" || a == "--dry-run":
			dryRun = true
		case a == "-A" || a == "--all-namespaces":
			allNS = true
		case strings.HasPrefix(a, "--ignore-not-found"):
			ignoreNF = true
		case strings.HasPrefix(a, "--as="):
			asUser = strings.TrimPrefix(a, "--as=")
		case a == "--as" && i+1 < len(args):
			asUser = args[i+1]
			i++
		case strings.HasPrefix(a, "--subresource="):
			subresource = strings.TrimPrefix(a, "--subresource=")
		case a == "--subresource" && i+1 < len(args):
			subresource = args[i+1]
			i++
		case (a == "-f" || a == "--filename") && i+1 < len(args):
			fileArg = args[i+1]
			i++
		case (a == "-p" || a == "--patch") && i+1 < len(args):
			patchArg = args[i+1]
			i++
		case strings.HasPrefix(a, "-p="):
			patchArg = strings.TrimPrefix(a, "-p=")
		case a == "--type" || a == "--grace-period":
			i++
		case strings.HasPrefix(a, "--type="):
			patchType = strings.TrimPrefix(a, "--type=")
		case a == "--type" || a == "--grace-period":
			if a == "--type" && i+1 < len(args) {
				patchType = args[i+1]
			}
			i++
		case (a == "--from-literal") && i+1 < len(args):
			kv := args[i+1]
			if idx := strings.IndexByte(kv, '='); idx > 0 {
				literals[kv[:idx]] = kv[idx+1:]
			}
			i++
		case strings.HasPrefix(a, "--from-literal="):
			kv := strings.TrimPrefix(a, "--from-literal=")
			if idx := strings.IndexByte(kv, '='); idx > 0 {
				literals[kv[:idx]] = kv[idx+1:]
			}
		case strings.HasPrefix(a, "--replicas="):
			pos = append(pos, a)
		case a == "--":
			pos = append(pos, a)
		case strings.HasPrefix(a, "--"):
			continue
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 {
		return cmdResult{stderr: "kubectl: missing command\n", code: 1}
	}
	sub := pos[0]
	switch sub {
	case "apply", "replace":
		raw := stdin
		if fileArg != "" && fileArg != "-" {
			v, ok := c.Files[c.resolvePath(fileArg)]
			if !ok {
				return cmdResult{stderr: fmt.Sprintf("error: path %q does not exist\n", fileArg), code: 1}
			}
			raw = v
		}
		docs := parseKubeDocs(raw)
		var out strings.Builder
		for _, doc := range docs {
			doc = normalizeObj(doc, ns)
			key := objKey(doc, ns)
			// Preserve rollout history when an updated object replaces the previous one.
			if prev := c.Objects[key]; prev != nil {
				if pc, ok := prev["_previousContainers"]; ok {
					if _, has := doc["_previousContainers"]; !has {
						doc["_previousContainers"] = pc
					}
				}
			}
			c.Objects[key] = doc
			fmt.Fprintf(&out, "%s/%s configured\n", strings.ToLower(asString(doc["kind"])), asString(asMap(doc["metadata"])["name"]))
		}
		return cmdResult{stdout: out.String()}
	case "create":
		if fileArg != "" && len(pos) >= 1 {
			raw := stdin
			if fileArg != "-" {
				v, ok := c.Files[c.resolvePath(fileArg)]
				if !ok {
					return cmdResult{stderr: fmt.Sprintf("error: path %q does not exist\n", fileArg), code: 1}
				}
				raw = v
			}
			var out strings.Builder
			for _, doc := range parseKubeDocs(raw) {
				doc = normalizeObj(doc, ns)
				c.Objects[objKey(doc, ns)] = doc
				fmt.Fprintf(&out, "%s/%s created\n", strings.ToLower(asString(doc["kind"])), asString(asMap(doc["metadata"])["name"]))
			}
			return cmdResult{stdout: out.String()}
		}
		if len(pos) < 3 {
			return cmdResult{stderr: "error: create requires <kind> <name>\n", code: 1}
		}
		rawKind := pos[1]
		kind := canonKind(rawKind)
		name := pos[2]
		if rawKind == "secret" && len(pos) >= 4 {
			// kubectl create secret generic <name> --from-literal=k=v
			name = pos[3]
		}
		obj := map[string]any{"apiVersion": "v1", "kind": kind, "metadata": map[string]any{"name": name}}
		if kind == "Secret" {
			obj["type"] = "Opaque"
			data := map[string]any{}
			for k, v := range literals {
				data[k] = base64.StdEncoding.EncodeToString([]byte(v))
			}
			obj["data"] = data
		} else if kind == "ConfigMap" && len(literals) > 0 {
			data := map[string]any{}
			for k, v := range literals {
				data[k] = v
			}
			obj["data"] = data
		}
		if !clusterScoped[kind] {
			asMap(obj["metadata"])["namespace"] = ns
		}
		obj = normalizeObj(obj, ns)
		if dryRun {
			if strings.Contains(output, "yaml") {
				s := fmt.Sprintf("apiVersion: v1\nkind: %s\nmetadata:\n  name: %s\n", kind, name)
				if !clusterScoped[kind] {
					s += "  namespace: " + ns + "\n"
				}
				return cmdResult{stdout: s}
			}
			b, _ := json.Marshal(obj)
			return cmdResult{stdout: string(b) + "\n"}
		}
		c.Objects[objKey(obj, ns)] = obj
		return cmdResult{stdout: fmt.Sprintf("%s/%s created\n", strings.ToLower(kind), name)}
	case "delete":
		if fileArg != "" {
			return cmdResult{stdout: "deleted\n"}
		}
		if len(pos) < 2 {
			return cmdResult{code: 1}
		}
		k, nm := pos[1], ""
		if idx := strings.IndexByte(k, '/'); idx >= 0 {
			nm = k[idx+1:]
			k = k[:idx]
		} else if len(pos) >= 3 {
			nm = pos[2]
		}
		ck := canonKind(k)
		key := ck + "/" + ns + "/" + nm
		if clusterScoped[ck] {
			key = ck + "/" + nm
		}
		if _, ok := c.Objects[key]; ok {
			delete(c.Objects, key)
			return cmdResult{stdout: fmt.Sprintf("%s %q deleted\n", strings.ToLower(ck), nm)}
		}
		if ignoreNF {
			return cmdResult{}
		}
		return cmdResult{stderr: fmt.Sprintf("Error from server (NotFound): %s %q not found\n", ck, nm), code: 1}
	case "scale":
		if len(pos) < 2 {
			return cmdResult{code: 1}
		}
		k, nm := pos[1], ""
		if idx := strings.IndexByte(k, '/'); idx >= 0 {
			nm = k[idx+1:]
			k = k[:idx]
		}
		rep := 1
		for _, p := range pos[2:] {
			if strings.HasPrefix(p, "--replicas=") {
				if n, err := strconv.Atoi(strings.TrimPrefix(p, "--replicas=")); err == nil {
					rep = n
				}
			}
		}
		ck := canonKind(k)
		o := c.Objects[ck+"/"+ns+"/"+nm]
		if o == nil {
			return cmdResult{stderr: "not found\n", code: 1}
		}
		if sp := asMap(o["spec"]); sp != nil {
			sp["replicas"] = rep
		}
		o["status"] = map[string]any{"replicas": rep, "readyReplicas": rep, "availableReplicas": rep}
		return cmdResult{stdout: fmt.Sprintf("%s.%s scaled\n", strings.ToLower(ck), nm)}
	case "set":
		if len(pos) >= 4 && pos[1] == "image" {
			k, nm := pos[2], ""
			if idx := strings.IndexByte(k, '/'); idx >= 0 {
				nm = k[idx+1:]
				k = k[:idx]
			}
			ck := canonKind(k)
			o := c.Objects[ck+"/"+ns+"/"+nm]
			if o == nil {
				return cmdResult{stderr: "not found\n", code: 1}
			}
			kv := strings.SplitN(pos[3], "=", 2)
			if len(kv) == 2 {
				var containers []any
				if ck == "Deployment" {
					containers = asSlice(asMap(asMap(asMap(o["spec"])["template"])["spec"])["containers"])
				} else {
					containers = asSlice(asMap(o["spec"])["containers"])
				}
				// Keep a copy of the previous containers so `rollout undo` can restore them.
				if prev, _ := json.Marshal(containers); len(prev) > 0 {
					var cp []any
					if json.Unmarshal(prev, &cp) == nil {
						o["_previousContainers"] = cp
					}
				}
				for _, ct := range containers {
					if cm := asMap(ct); asString(cm["name"]) == kv[0] {
						cm["image"] = kv[1]
					}
				}
				normalizeObj(o, ns)
				return cmdResult{stdout: fmt.Sprintf("%s/%s image updated\n", strings.ToLower(ck), nm)}
			}
		}
		return cmdResult{stderr: "unsupported set command\n", code: 1}
	case "label", "annotate":
		if len(pos) < 3 {
			return cmdResult{code: 1}
		}
		k, nm := pos[1], ""
		kvStart := 2
		if idx := strings.IndexByte(k, '/'); idx >= 0 {
			nm = k[idx+1:]
			k = k[:idx]
		} else {
			nm = pos[2]
			kvStart = 3
		}
		ck := canonKind(k)
		key := ck + "/" + ns + "/" + nm
		if clusterScoped[ck] {
			key = ck + "/" + nm
		}
		o := c.Objects[key]
		if o == nil {
			return cmdResult{stderr: "not found\n", code: 1}
		}
		field := "labels"
		if sub == "annotate" {
			field = "annotations"
		}
		meta := asMap(o["metadata"])
		target := asMap(meta[field])
		if target == nil {
			target = map[string]any{}
			meta[field] = target
		}
		for _, kv := range pos[kvStart:] {
			if p := strings.SplitN(kv, "=", 2); len(p) == 2 {
				target[p[0]] = p[1]
			}
		}
		return cmdResult{stdout: fmt.Sprintf("%s/%s labeled\n", strings.ToLower(ck), nm)}
	case "patch":
		if len(pos) < 2 {
			return cmdResult{code: 1}
		}
		k, nm := pos[1], ""
		if idx := strings.IndexByte(k, '/'); idx >= 0 {
			nm = k[idx+1:]
			k = k[:idx]
		} else if len(pos) >= 3 {
			nm = pos[2]
		}
		ck := canonKind(k)
		key := ck + "/" + ns + "/" + nm
		if clusterScoped[ck] {
			key = ck + "/" + nm
		}
		o := c.Objects[key]
		if o == nil {
			return cmdResult{stderr: "not found\n", code: 1}
		}
		if patchType == "json" {
			var ops []map[string]any
			if err := json.Unmarshal([]byte(patchArg), &ops); err != nil {
				return cmdResult{stderr: "invalid json patch\n", code: 1}
			}
			applyJSONPatch(o, ops)
		} else {
			var patch map[string]any
			if json.Unmarshal([]byte(patchArg), &patch) != nil {
				return cmdResult{stderr: "invalid json patch\n", code: 1}
			}
			deepMergeMap(o, patch)
		}
		normalizeObj(o, ns)
		c.Objects[key] = o
		return cmdResult{stdout: fmt.Sprintf("%s/%s patched\n", strings.ToLower(ck), nm)}
	case "rollout":
		if len(pos) < 3 {
			return cmdResult{code: 1}
		}
		sub := pos[1]
		tgt := pos[2]
		k, nm := tgt, ""
		if idx := strings.IndexByte(tgt, '/'); idx >= 0 {
			k, nm = tgt[:idx], tgt[idx+1:]
		} else if len(pos) >= 4 {
			nm = pos[3]
		}
		ck := canonKind(k)
		key := ck + "/" + ns + "/" + nm
		if clusterScoped[ck] {
			key = ck + "/" + nm
		}
		o := c.Objects[key]
		if o == nil {
			return cmdResult{stderr: fmt.Sprintf("Error from server (NotFound): %s %q not found\n", ck, nm), code: 1}
		}
		switch sub {
		case "undo":
			prev, ok := o["_previousContainers"]
			if !ok {
				return cmdResult{stderr: "error: no rollout history found\n", code: 1}
			}
			delete(o, "_previousContainers")
			if ck == "Deployment" {
				if ts := asMap(asMap(o["spec"])["template"]); ts != nil {
					if ss := asMap(ts["spec"]); ss != nil {
						ss["containers"] = prev
					}
				}
			} else {
				if sp := asMap(o["spec"]); sp != nil {
					sp["containers"] = prev
				}
			}
			normalizeObj(o, ns)
			c.Objects[key] = o
			return cmdResult{stdout: fmt.Sprintf("%s/%s rolled back\n", strings.ToLower(ck), nm)}
		case "restart":
			normalizeObj(o, ns)
			c.Objects[key] = o
			return cmdResult{stdout: fmt.Sprintf("%s/%s restarted\n", strings.ToLower(ck), nm)}
		case "status":
			return cmdResult{stdout: fmt.Sprintf("deployment %q successfully rolled out\n", nm)}
		case "history":
			return cmdResult{stdout: fmt.Sprintf("%s/%s\nREVISION  CHANGE-CAUSE\n1         <none>\n", strings.ToLower(ck), nm)}
		}
		return cmdResult{stderr: "kubectl: unsupported rollout subcommand\n", code: 1}
	case "exec":
		tgt := ""
		for i := 0; i < len(pos); i++ {
			if pos[i] == "--" {
				break
			}
			if i == 1 {
				tgt = pos[i]
			}
		}
		url := ""
		afterSep := false
		for _, p := range pos {
			if p == "--" {
				afterSep = true
				continue
			}
			if afterSep && (strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://")) {
				url = p
				break
			}
		}
		if url != "" {
			if !c.evalNetpolExec(ns, tgt, url) {
				return cmdResult{stderr: "wget: download timed out\n", code: 1}
			}
			return cmdResult{stdout: "ok\n"}
		}
		return cmdResult{}
	case "logs":
		return cmdResult{stdout: "[wasm-sim] simulated pod logs\n"}
	case "wait":
		return cmdResult{stdout: "condition met\n"}
	case "event", "events":
		return cmdResult{stdout: "No events.\n"}
	case "top", "explain", "diff", "edit", "cp", "port-forward", "run", "expose":
		return cmdResult{stdout: "wasm-sim: simulated kubectl " + sub + "\n"}
	case "auth":
		if len(pos) >= 4 && pos[1] == "can-i" {
			target := pos[3]
			if subresource != "" && !strings.Contains(target, "/") {
				target += "/" + subresource
			}
			ok := c.checkRBAC(pos[2], target, asUser, ns)
			if ok {
				return cmdResult{stdout: "yes\n", code: 0}
			}
			return cmdResult{stdout: "no\n", code: 1}
		}
		return cmdResult{code: 1}
	case "api-resources":
		return cmdResult{stdout: "NAME         SHORTNAMES   APIVERSION   NAMESPACED   KIND\nconfigmaps   cm           v1           true         ConfigMap\npods         po           v1           true         Pod\nsecrets                   v1           true         Secret\ndeployments  deploy       apps/v1      true         Deployment\n"}
	case "describe":
		if len(pos) < 2 {
			return cmdResult{code: 1}
		}
		return cmdResult{stdout: fmt.Sprintf("Name: %s\nNamespace: %s\n", pos[1], ns)}
	case "get":
		if len(pos) < 2 {
			return cmdResult{code: 1}
		}
		tgt := pos[1]
		if tgt == "endpoints" && len(pos) >= 3 {
			ep := c.computeEndpoints(ns, pos[2])
			if ep == nil {
				return cmdResult{stderr: "not found\n", code: 1}
			}
			if output == "json" {
				b, _ := json.Marshal(ep)
				return cmdResult{stdout: string(b)}
			}
			return cmdResult{stdout: fmt.Sprintf("NAME        ENDPOINTS\n%s  active\n", pos[2])}
		}
		var k, nm string
		if idx := strings.IndexByte(tgt, '/'); idx >= 0 {
			k, nm = tgt[:idx], tgt[idx+1:]
		} else {
			k = tgt
			if len(pos) >= 3 {
				nm = pos[2]
			}
		}
		ck := canonKind(k)
		if nm != "" {
			key := ck + "/" + ns + "/" + nm
			if clusterScoped[ck] {
				key = ck + "/" + nm
			}
			o := c.Objects[key]
			if o == nil {
				return cmdResult{stderr: fmt.Sprintf("Error from server (NotFound): %s %q not found\n", ck, nm), code: 1}
			}
			if output == "json" {
				b, _ := json.Marshal(o)
				return cmdResult{stdout: string(b)}
			}
			if strings.HasPrefix(output, "jsonpath=") {
				return cmdResult{stdout: formatJSONPathTemplate(o, strings.TrimPrefix(output, "jsonpath="))}
			}
			if output == "name" {
				return cmdResult{stdout: fmt.Sprintf("%s/%s\n", strings.ToLower(ck), nm)}
			}
			if output == "yaml" {
				return cmdResult{stdout: toYAML(o, 0) + "\n"}
			}
			b, _ := json.MarshalIndent(o, "", "  ")
			return cmdResult{stdout: string(b) + "\n"}
		}
		var items []map[string]any
		for _, o := range c.sortedObjects() {
			if asString(o["kind"]) != ck {
				continue
			}
			if clusterScoped[ck] || allNS || asString(asMap(o["metadata"])["namespace"]) == ns {
				items = append(items, o)
			}
		}
		if output == "json" {
			b, _ := json.Marshal(map[string]any{"items": items})
			return cmdResult{stdout: string(b)}
		}
		var out strings.Builder
		switch ck {
		case "Pod":
			out.WriteString("NAMESPACE   NAME   READY   STATUS   RESTARTS   AGE\n")
			for _, o := range items {
				m := asMap(o["metadata"])
				st := asString(asMap(o["status"])["phase"])
				fmt.Fprintf(&out, "%s   %s   1/1   %s   0   1m\n", asString(m["namespace"]), asString(m["name"]), st)
			}
		case "Node":
			out.WriteString("NAME           STATUS   ROLES           AGE   VERSION\n")
			for _, o := range items {
				fmt.Fprintf(&out, "%s   Ready    control-plane   1d    v1.32.2-wasm\n", asString(asMap(o["metadata"])["name"]))
			}
		case "ClusterRoleBinding":
			out.WriteString("NAME   ROLE\n")
			for _, o := range items {
				fmt.Fprintf(&out, "%s   ClusterRole/%s\n", asString(asMap(o["metadata"])["name"]), asString(asMap(o["roleRef"])["name"]))
			}
		case "Namespace":
			out.WriteString("NAME   STATUS   AGE   LABELS\n")
			for _, o := range items {
				m := asMap(o["metadata"])
				fmt.Fprintf(&out, "%s   Active   1d   %v\n", asString(m["name"]), m["labels"])
			}
		default:
			out.WriteString("NAME\n")
			for _, o := range items {
				fmt.Fprintf(&out, "%s\n", asString(asMap(o["metadata"])["name"]))
			}
		}
		return cmdResult{stdout: out.String()}
	default:
		return cmdResult{stderr: fmt.Sprintf("kubectl: unsupported subcommand %q\n", sub), code: 1}
	}
}
