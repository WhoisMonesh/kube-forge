package main

import (
	"encoding/json"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// parseKubeDocs parses YAML multi-docs and also accepts JSON documents
// (e.g. the output of `kubectl get ... -o json | python3 ... | kubectl replace -f -`).
func parseKubeDocs(raw string) []map[string]any {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "{") {
		var one map[string]any
		if json.Unmarshal([]byte(trimmed), &one) == nil {
			if strings.HasPrefix(asString(one["kind"]), "List") {
				var out []map[string]any
				for _, it := range asSlice(one["items"]) {
					if m := asMap(it); m != nil {
						out = append(out, m)
					}
				}
				return out
			}
			return []map[string]any{one}
		}
		// JSON that spans multiple documents? fall through to YAML parser
	}
	return parseMultiYAML(raw)
}

// applyJSONPatch implements the RFC 6902 subset used by lab solutions
// (`add`, `replace`, `remove` with `/`-separated JSON pointers).
func applyJSONPatch(doc map[string]any, ops []map[string]any) {
	decode := func(s string) string {
		s = strings.ReplaceAll(s, "~1", "/")
		return strings.ReplaceAll(s, "~0", "~")
	}
	resolveParent := func(parts []string) (any, string) {
		var cur any = doc
		for _, p := range parts[:len(parts)-1] {
			switch c := cur.(type) {
			case map[string]any:
				nxt, ok := c[p]
				if !ok || nxt == nil {
					nxt = map[string]any{}
					c[p] = nxt
				}
				cur = nxt
			case []any:
				idx, err := strconv.Atoi(p)
				if err != nil || idx < 0 || idx >= len(c) {
					return nil, ""
				}
				cur = c[idx]
			}
		}
		return cur, decode(parts[len(parts)-1])
	}
	for _, op := range ops {
		kind := asString(op["op"])
		rawPath := asString(op["path"])
		rawParts := strings.Split(rawPath, "/")
		var parts []string
		for _, p := range rawParts {
			if p != "" {
				parts = append(parts, p)
			}
		}
		if len(parts) == 0 {
			continue
		}
		parent, leaf := resolveParent(parts)
		switch p := parent.(type) {
		case map[string]any:
			switch kind {
			case "remove":
				delete(p, leaf)
			case "add", "replace":
				p[leaf] = op["value"]
			}
		case []any:
			idx := len(p)
			if leaf != "-" {
				if n, err := strconv.Atoi(leaf); err == nil {
					idx = n
				}
			}
			switch kind {
			case "remove":
				if idx >= 0 && idx < len(p) {
					// Arrays inside maps are reachable by re-assignment only; delete
					// via slice replacement on the parent map or the root.
					replaceArrayInParent(doc, parts[:len(parts)-1], append(append([]any{}, p[:idx]...), p[idx+1:]...))
				}
			case "add":
				if idx < 0 {
					idx = 0
				}
				if idx > len(p) {
					idx = len(p)
				}
				narr := append(append(append([]any{}, p[:idx]...), op["value"]), p[idx:]...)
				replaceArrayInParent(doc, parts[:len(parts)-1], narr)
			case "replace":
				if idx >= 0 && idx < len(p) {
					narr := append([]any{}, p...)
					narr[idx] = op["value"]
					replaceArrayInParent(doc, parts[:len(parts)-1], narr)
				}
			}
		}
	}
}

func replaceArrayInParent(doc map[string]any, parentParts []string, arr []any) {
	if len(parentParts) == 0 {
		return
	}
	var cur any = doc
	for _, p := range parentParts[:len(parentParts)-1] {
		switch c := cur.(type) {
		case map[string]any:
			cur = c[p]
		case []any:
			idx, err := strconv.Atoi(p)
			if err != nil || idx < 0 || idx >= len(c) {
				return
			}
			cur = c[idx]
		}
	}
	leaf := parentParts[len(parentParts)-1]
	if m, ok := cur.(map[string]any); ok {
		m[leaf] = arr
	}
}

// evalNetpolExec mirrors the grader's fake kubectl exec connectivity check so
// `kubectl exec ... wget http://svc:port` reflects the live NetworkPolicies.
func (c *memCluster) evalNetpolExec(ns, srcTgt, url string) bool {
	re := regexp.MustCompile(`https?://([^/:]+)(?::(\d+))?`)
	m := re.FindStringSubmatch(url)
	if m == nil {
		return true
	}
	dstHost := m[1]
	dstPort := 80
	if m[2] != "" {
		if n, err := strconv.Atoi(m[2]); err == nil {
			dstPort = n
		}
	}
	var srcLabels map[string]any
	sk := "Pod"
	snm := srcTgt
	if idx := strings.IndexByte(srcTgt, '/'); idx >= 0 {
		sk = canonKind(srcTgt[:idx])
		snm = srcTgt[idx+1:]
	}
	if so := c.Objects[sk+"/"+ns+"/"+snm]; so != nil {
		if sk == "Deployment" {
			srcLabels = asMap(asMap(asMap(asMap(so["spec"])["template"])["metadata"])["labels"])
		} else {
			srcLabels = asMap(asMap(so["metadata"])["labels"])
		}
	}
	var dstLabels map[string]any
	if svc := c.Objects["Service/"+ns+"/"+dstHost]; svc != nil {
		dstLabels = asMap(asMap(svc["spec"])["selector"])
	} else if dp := c.Objects["Pod/"+ns+"/"+dstHost]; dp != nil {
		dstLabels = asMap(asMap(dp["metadata"])["labels"])
	} else if dp := c.Objects["Deployment/"+ns+"/"+dstHost]; dp != nil {
		dstLabels = asMap(asMap(dp["metadata"])["labels"])
		if len(dstLabels) == 0 {
			dstLabels = asMap(asMap(asMap(asMap(dp["spec"])["template"])["metadata"])["labels"])
		}
	}
	var selecting []map[string]any
	for _, o := range c.Objects {
		if asString(o["kind"]) != "NetworkPolicy" {
			continue
		}
		if asString(asMap(o["metadata"])["namespace"]) != ns {
			continue
		}
		spec := asMap(o["spec"])
		ps := asMap(spec["podSelector"])
		match := true
		for k, v := range asMap(ps["matchLabels"]) {
			if asString(dstLabels[k]) != asString(v) {
				match = false
				break
			}
		}
		pts := asSlice(spec["policyTypes"])
		hasIngress := len(pts) == 0
		for _, pt := range pts {
			if asString(pt) == "Ingress" {
				hasIngress = true
			}
		}
		if match && hasIngress {
			selecting = append(selecting, o)
		}
	}
	if len(selecting) == 0 {
		return true
	}
	for _, p := range selecting {
		for _, rule := range asSlice(asMap(p["spec"])["ingress"]) {
			rm := asMap(rule)
			okPort := true
			if ports := asSlice(rm["ports"]); len(ports) > 0 {
				okPort = false
				for _, pt := range ports {
					if asString(asMap(pt)["port"]) == strconv.Itoa(dstPort) {
						okPort = true
					}
				}
			}
			if !okPort {
				continue
			}
			froms := asSlice(rm["from"])
			if len(froms) == 0 {
				return true
			}
			for _, fr := range froms {
				fm := asMap(fr)
				if ps := asMap(fm["podSelector"]); ps != nil {
					ok := true
					for k, v := range asMap(ps["matchLabels"]) {
						if asString(srcLabels[k]) != asString(v) {
							ok = false
							break
						}
					}
					if ok {
						return true
					}
				}
				if fm["namespaceSelector"] != nil && fm["podSelector"] == nil {
					return true
				}
			}
		}
	}
	return false
}

// applySedExpr applies one sed expression to text. Supported forms:
//
//	s/old/new/[g], s|old|new|g, /pat/d, /pat/s/old/new/ and /pat/{n;s/old/new/;}
func applySedExpr(text, ex string) string {
	ex = strings.TrimSpace(ex)
	if ex == "" {
		return text
	}
	subOn := func(lines []string, sel func(string) bool, oldPat, newStr string, global bool) {
		re, err := regexp.Compile(oldPat)
		for li, ln := range lines {
			if sel != nil && !sel(ln) {
				continue
			}
			if global {
				if err != nil {
					lines[li] = strings.ReplaceAll(ln, oldPat, newStr)
				} else {
					lines[li] = re.ReplaceAllString(ln, newStr)
				}
			} else if err == nil {
				if re.MatchString(ln) {
					// emulate sed single replacement per line
					lines[li] = re.ReplaceAllString(ln, newStr)
				}
			} else if strings.Contains(ln, oldPat) {
				lines[li] = strings.Replace(ln, oldPat, newStr, 1)
			}
		}
	}
	parseSub := func(s string) (string, string, bool) {
		if len(s) < 3 || s[0] != 's' {
			return "", "", false
		}
		delim := s[1:2]
		rest := s[2:]
		parts := strings.Split(rest, delim)
		if len(parts) < 2 {
			return "", "", false
		}
		return parts[0], parts[1], len(parts) >= 3 && strings.Contains(parts[2], "g")
	}
	lines := strings.Split(text, "\n")
	if strings.HasPrefix(ex, "s") {
		if oldPat, newStr, global := parseSub(ex); oldPat != "" || newStr != "" {
			subOn(lines, nil, oldPat, newStr, global)
			return strings.Join(lines, "\n")
		}
	}
	if strings.HasPrefix(ex, "/") {
		// Split into address and command
		delimIdx := strings.LastIndex(ex, "/")
		if delimIdx > 0 {
			// find closing slash of address respecting escaped slashes
			closeIdx := -1
			for i := 1; i < len(ex); i++ {
				if ex[i] == '\\' {
					i++
					continue
				}
				if ex[i] == '/' {
					closeIdx = i
					break
				}
			}
			if closeIdx > 0 {
				pat := ex[1:closeIdx]
				cmd := strings.TrimSpace(ex[closeIdx+1:])
				re, err := regexp.Compile(pat)
				sel := func(ln string) bool {
					if err != nil {
						return strings.Contains(ln, pat)
					}
					return re.MatchString(ln)
				}
				switch {
				case cmd == "d":
					var kept []string
					for _, ln := range lines {
						if sel(ln) {
							continue
						}
						kept = append(kept, ln)
					}
					return strings.Join(kept, "\n")
				case strings.HasPrefix(cmd, "{"):
					// block form: /pat/{n;s/old/new/;} or /pat/{p;}
					inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(cmd, "{"), "}"))
					parts := strings.Split(inner, ";")
					for i := 0; i < len(lines); i++ {
						if !sel(lines[i]) {
							continue
						}
						for _, part := range parts {
							part = strings.TrimSpace(part)
							if part == "n" {
								i++
								if i >= len(lines) {
									break
								}
							} else if part == "d" {
								lines = append(lines[:i], lines[i+1:]...)
								i--
							} else if oldPat, newStr, global := parseSub(part); oldPat != "" || newStr != "" {
								subOn(lines[i:i+1], nil, oldPat, newStr, global)
							}
						}
					}
					return strings.Join(lines, "\n")
				case strings.HasPrefix(cmd, "s"):
					if oldPat, newStr, global := parseSub(cmd); oldPat != "" || newStr != "" {
						subOn(lines, sel, oldPat, newStr, global)
					}
					return strings.Join(lines, "\n")
				}
			}
		}
	}
	return text
}

// pathBase is used for glob tests.
func pathBase(p string) string { return path.Base(p) }

// toYAML renders an object in block YAML so `kubectl get ... -o yaml` output
// round-trips through the manifest parser and text tools (sed/awk/grep).
func toYAML(v any, indent int) string {
	sp := strings.Repeat("  ", indent)
	switch t := v.(type) {
	case nil:
		return "null"
	case bool:
		if t {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case string:
		return yamlScalar(t)
	case []any:
		if len(t) == 0 {
			return "[]"
		}
		var b strings.Builder
		for i, it := range t {
			if i > 0 {
				b.WriteString("\n")
			}
			sub := toYAML(it, indent+1)
			if m := asMap(it); m != nil && len(m) > 0 {
				lines := strings.Split(sub, "\n")
				b.WriteString(sp + "- " + strings.TrimLeft(lines[0], " "))
				for _, ln := range lines[1:] {
					b.WriteString("\n" + ln)
				}
			} else {
				b.WriteString(sp + "- " + sub)
			}
		}
		return b.String()
	case map[string]any:
		if len(t) == 0 {
			return "{}"
		}
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var b strings.Builder
		for i, k := range keys {
			if i > 0 {
				b.WriteString("\n")
			}
			val := t[k]
			switch val.(type) {
			case map[string]any, []any:
				if s := toYAML(val, indent+1); s == "{}" || s == "[]" {
					b.WriteString(sp + k + ": " + s)
				} else {
					b.WriteString(sp + k + ":\n" + s)
				}
			default:
				b.WriteString(sp + k + ": " + toYAML(val, indent+1))
			}
		}
		return b.String()
	default:
		return yamlScalar(asString(v))
	}
}

func yamlScalar(s string) string {
	if s == "" {
		return `""`
	}
	special := ":{}[],&*#?|-<>=!%@\"'\n\t"
	needsQuote := strings.ContainsAny(s, special)
	if !needsQuote {
		l := strings.ToLower(s)
		if l == "true" || l == "false" || l == "null" || l == "yes" || l == "no" || l == "~" {
			needsQuote = true
		}
	}
	if !needsQuote {
		if _, err := strconv.Atoi(s); err == nil {
			needsQuote = true
		}
	}
	if !needsQuote {
		if strings.HasPrefix(s, " ") || strings.HasSuffix(s, " ") {
			needsQuote = true
		}
	}
	if needsQuote {
		b, _ := json.Marshal(s)
		return string(b)
	}
	return s
}

// runPrintf implements the shell printf builtin for the formats used by lab
// solutions (`printf '%s\n' a b ...`, `printf '%s' x`, literal escapes).
// Like real printf, the format is reused until all arguments are consumed.
func runPrintf(format string, args []string) string {
	format = strings.ReplaceAll(format, `\n`, "\n")
	format = strings.ReplaceAll(format, `\t`, "\t")
	format = strings.ReplaceAll(format, `\r`, "\r")
	format = strings.ReplaceAll(format, `\\`, `\`)
	var b strings.Builder
	ai := 0
	for {
		start := ai
		for i := 0; i < len(format); i++ {
			c := format[i]
			if c == '%' && i+1 < len(format) {
				next := format[i+1]
				if next == '%' {
					b.WriteByte('%')
					i++
					continue
				}
				arg := ""
				if ai < len(args) {
					arg = args[ai]
					ai++
				}
				switch next {
				case 's':
					b.WriteString(arg)
					i++
				case 'd':
					if n, err := strconv.Atoi(arg); err == nil {
						b.WriteString(strconv.Itoa(n))
					} else {
						b.WriteString("0")
					}
					i++
				default:
					b.WriteByte(c)
				}
				continue
			}
			b.WriteByte(c)
		}
		if ai >= len(args) || ai == start {
			break
		}
	}
	return b.String()
}
