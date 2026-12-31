package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"kube-forge/internal/bank"
	"kube-forge/internal/grader"
)

// applyWasmBehavioralCheck mirrors the format-aware checks used by the native grader.
// Keeping these checks in the browser prevents valid labs from becoming automatic
// failures merely because they use JSON/YAML/systemd assertions.
func applyWasmBehavioralCheck(cr *grader.CheckResult, c bank.CheckSpec, body string) bool {
	nonEmpty := 0
	for _, line := range strings.Split(body, "\n") {
		if strings.TrimSpace(line) != "" {
			nonEmpty++
		}
	}
	if c.MinLines > 0 && nonEmpty < c.MinLines {
		cr.Actual = fmt.Sprintf("%d lines", nonEmpty)
		cr.Expect = fmt.Sprintf(">= %d non-empty lines", c.MinLines)
		cr.Message = fmt.Sprintf("%s has only %d non-empty lines (need >= %d)", c.Path, nonEmpty, c.MinLines)
		return true
	}
	switch c.Kind {
	case "regex_match":
		re, err := regexp.Compile(c.Regex)
		if err != nil {
			cr.Message = fmt.Sprintf("invalid regex %q: %v", c.Regex, err)
			return true
		}
		matched := re.MatchString(body)
		cr.Expect = c.Regex
		if c.Absent {
			cr.Expect = "not matching " + c.Regex
			matched = !matched
			if matched {
				cr.Passed, cr.Earned, cr.Message = true, c.Points, "forbidden pattern absent"
			} else {
				cr.Message = fmt.Sprintf("pattern %q still matches in %s", c.Regex, c.Path)
			}
			return true
		}
		if matched {
			cr.Passed, cr.Earned, cr.Actual, cr.Message = true, c.Points, re.FindString(body), "regex matched"
		} else {
			cr.Message = fmt.Sprintf("pattern %q did not match in %s", c.Regex, c.Path)
		}
		return true
	case "json_key":
		var doc any
		if err := json.Unmarshal([]byte(body), &doc); err != nil {
			cr.Message = fmt.Sprintf("invalid JSON in %s: %v", c.Path, err)
			return true
		}
		val, found := wasmLookupDot(doc, c.Key)
		applyWasmKeyAssertion(cr, c, val, found)
		return true
	case "yaml_key":
		val, found := wasmLookupYAML(body, c.Key)
		applyWasmKeyAssertion(cr, c, val, found)
		return true
	case "systemd_directive", "ini_value":
		val, found := wasmLookupINI(body, c.Section, c.Key)
		applyWasmKeyAssertion(cr, c, val, found)
		return true
	default:
		return false
	}
}

func applyWasmKeyAssertion(cr *grader.CheckResult, c bank.CheckSpec, val string, found bool) {
	cr.Actual = val
	if c.Absent {
		if !found || (c.Equals != "" && val != c.Equals) || (c.Contains != "" && !strings.Contains(val, c.Contains)) {
			cr.Passed, cr.Earned, cr.Message = true, c.Points, "key absent/drifted as expected"
		} else {
			cr.Message = fmt.Sprintf("key %s still has value %q", c.Key, val)
		}
		return
	}
	if !found {
		cr.Expect = firstWasmNonEmpty(c.Equals, c.Contains, c.Key)
		cr.Message = fmt.Sprintf("key %q not found in %s", c.Key, c.Path)
		return
	}
	if c.Equals != "" {
		cr.Expect = c.Equals
		if val == c.Equals {
			cr.Passed, cr.Earned, cr.Message = true, c.Points, "key matched"
		} else {
			cr.Message = fmt.Sprintf("key %s=%q, want %q", c.Key, val, c.Equals)
		}
		return
	}
	if c.Contains != "" {
		cr.Expect = c.Contains
		if strings.Contains(val, c.Contains) {
			cr.Passed, cr.Earned, cr.Message = true, c.Points, "key contains expected value"
		} else {
			cr.Message = fmt.Sprintf("key %s=%q missing %q", c.Key, val, c.Contains)
		}
		return
	}
	cr.Passed, cr.Earned, cr.Expect, cr.Message = true, c.Points, c.Key, "key present"
}

func firstWasmNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func wasmLookupDot(cur any, path string) (string, bool) {
	if path == "" {
		return "", false
	}
	return wasmLookupParts(cur, strings.Split(path, "."))
}
func wasmLookupParts(cur any, parts []string) (string, bool) {
	if len(parts) == 0 {
		return wasmFormatAny(cur), true
	}
	switch n := cur.(type) {
	case map[string]any:
		for end := len(parts); end >= 1; end-- {
			if v, ok := n[strings.Join(parts[:end], ".")]; ok {
				if out, found := wasmLookupParts(v, parts[end:]); found {
					return out, true
				}
			}
		}
	case []any:
		i, err := strconv.Atoi(parts[0])
		if err == nil && i >= 0 && i < len(n) {
			return wasmLookupParts(n[i], parts[1:])
		}
	}
	return "", false
}
func wasmFormatAny(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case float64:
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		b, _ := json.Marshal(x)
		return string(b)
	}
}

func wasmLookupINI(text, section, key string) (string, bool) {
	current := ""
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			current = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		if section != "" && current != section {
			continue
		}
		if i := strings.IndexByte(line, '='); i > 0 && strings.TrimSpace(line[:i]) == key {
			return strings.TrimSpace(line[i+1:]), true
		}
	}
	return "", false
}

// wasmLookupYAML intentionally supports the YAML subset used by the exercise manifests:
// maps, lists, quoted/scalar values, comments and dotted paths with numeric indexes.
func wasmLookupYAML(text, path string) (string, bool) {
	lines := []wasmYLine{}
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		t := strings.TrimLeft(raw, " ")
		if strings.HasPrefix(t, "#") || t == "---" || t == "..." {
			continue
		}
		t = wasmStripComment(t)
		if strings.TrimSpace(t) != "" {
			lines = append(lines, wasmYLine{len(raw) - len(strings.TrimLeft(raw, " ")), strings.TrimSpace(t)})
		}
	}
	if len(lines) == 0 {
		return "", false
	}
	root, _ := wasmYBlock(lines, 0, lines[0].indent)
	return wasmLookupDot(root, path)
}

type wasmYLine struct {
	indent int
	text   string
}

func wasmYBlock(lines []wasmYLine, i, indent int) (any, int) {
	if i >= len(lines) {
		return nil, i
	}
	list := strings.HasPrefix(lines[i].text, "-")
	if list {
		out := []any{}
		for i < len(lines) && lines[i].indent == indent && strings.HasPrefix(lines[i].text, "-") {
			rest := strings.TrimSpace(strings.TrimPrefix(lines[i].text, "-"))
			i++
			if rest == "" {
				var v any
				if i < len(lines) && lines[i].indent > indent {
					v, i = wasmYBlock(lines, i, lines[i].indent)
				}
				out = append(out, v)
				continue
			}
			if k, v, ok := wasmYKV(rest); ok {
				m := map[string]any{k: wasmYScalar(v)}
				if v == "" {
					if i < len(lines) && lines[i].indent > indent {
						m[k], i = wasmYBlock(lines, i, lines[i].indent)
					} else {
						m[k] = ""
					}
				}
				if i < len(lines) && lines[i].indent > indent && !strings.HasPrefix(lines[i].text, "-") {
					sub := lines[i].indent
					for i < len(lines) && lines[i].indent == sub {
						sk, sv, ok := wasmYKV(lines[i].text)
						if !ok {
							i++
							continue
						}
						i++
						if sv == "" && i < len(lines) && lines[i].indent > sub {
							m[sk], i = wasmYBlock(lines, i, lines[i].indent)
						} else {
							m[sk] = wasmYScalar(sv)
						}
					}
				}
				out = append(out, m)
			} else {
				out = append(out, wasmYScalar(rest))
			}
		}
		return out, i
	}
	m := map[string]any{}
	for i < len(lines) && lines[i].indent == indent && !strings.HasPrefix(lines[i].text, "-") {
		k, v, ok := wasmYKV(lines[i].text)
		if !ok {
			i++
			continue
		}
		i++
		if v == "" {
			if i < len(lines) && lines[i].indent > indent {
				m[k], i = wasmYBlock(lines, i, lines[i].indent)
			} else {
				m[k] = ""
			}
		} else {
			m[k] = wasmYScalar(v)
		}
	}
	return m, i
}
func wasmYKV(s string) (string, string, bool) {
	inS, inD := false, false
	for i, ch := range s {
		if ch == '\'' && !inD {
			inS = !inS
		}
		if ch == '"' && !inS {
			inD = !inD
		}
		if ch == ':' && !inS && !inD && (i == len(s)-1 || s[i+1] == ' ' || s[i+1] == '\t') {
			return strings.Trim(strings.TrimSpace(s[:i]), "\"'"), strings.TrimSpace(s[i+1:]), true
		}
	}
	return "", "", false
}
func wasmStripComment(s string) string {
	inS, inD := false, false
	for i, ch := range s {
		if ch == '\'' && !inD {
			inS = !inS
		}
		if ch == '"' && !inS {
			inD = !inD
		}
		if ch == '#' && !inS && !inD && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t') {
			return s[:i]
		}
	}
	return s
}
func wasmYScalar(s string) any {
	s = strings.TrimSpace(s)
	if s == "" || s == "null" || s == "~" {
		return nil
	}
	if s == "true" {
		return true
	}
	if s == "false" {
		return false
	}
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		return s[1 : len(s)-1]
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return float64(n)
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return s
}
