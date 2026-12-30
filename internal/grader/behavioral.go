package grader

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"kube-forge/internal/bank"
)

// runBehavioralCheck handles format-aware and behavioral assertions using pure Go stdlib.
// Supported kinds: regex_match, json_key, yaml_key, ini_value, systemd_directive, command_exit, tcp_listen.
func runBehavioralCheck(ctx context.Context, c bank.CheckSpec, r Runner) (CheckResult, bool) {
	cr := CheckResult{ID: c.ID, Desc: c.Desc, Kind: c.Kind, Points: c.Points, Why: c.Why}

	switch c.Kind {
	case "regex_match":
		text, err := readFileWithMinLines(c.Path, c.MinLines, &cr)
		if err != nil {
			return cr, true
		}
		re, err := regexp.Compile(c.Regex)
		if err != nil {
			cr.Message = fmt.Sprintf("invalid regex %q: %v", c.Regex, err)
			return cr, true
		}
		matched := re.MatchString(text)
		cr.Expect = c.Regex
		if c.Absent {
			cr.Expect = "not matching " + c.Regex
			if !matched {
				cr.Passed = true
				cr.Earned = c.Points
				cr.Message = "forbidden pattern absent"
			} else {
				cr.Actual = re.FindString(text)
				cr.Message = fmt.Sprintf("pattern %q still matches in %s", c.Regex, c.Path)
			}
			return cr, true
		}
		if matched {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Actual = re.FindString(text)
			cr.Message = "regex matched"
		} else {
			cr.Message = fmt.Sprintf("pattern %q did not match in %s", c.Regex, c.Path)
		}
		return cr, true

	case "json_key":
		text, err := readFileWithMinLines(c.Path, c.MinLines, &cr)
		if err != nil {
			return cr, true
		}
		var doc any
		if err := json.Unmarshal([]byte(text), &doc); err != nil {
			cr.Message = fmt.Sprintf("invalid JSON in %s: %v", c.Path, err)
			return cr, true
		}
		val, found := lookupDotPath(doc, c.Key)
		applyKeyAssertion(&cr, c, val, found)
		return cr, true

	case "yaml_key":
		text, err := readFileWithMinLines(c.Path, c.MinLines, &cr)
		if err != nil {
			return cr, true
		}
		val, found := lookupYAMLKey(text, c.Key)
		applyKeyAssertion(&cr, c, val, found)
		return cr, true

	case "ini_value", "systemd_directive":
		text, err := readFileWithMinLines(c.Path, c.MinLines, &cr)
		if err != nil {
			return cr, true
		}
		val, found := lookupINIValue(text, c.Section, c.Key)
		applyKeyAssertion(&cr, c, val, found)
		return cr, true

	case "command_exit":
		out, errb, code, err := r.Run(ctx, "bash", "-c", c.Command)
		if err != nil && code == -1 {
			cr.Message = err.Error()
			return cr, true
		}
		wantCode := 0
		if strings.TrimSpace(c.Expect) != "" {
			if n, pErr := strconv.Atoi(strings.TrimSpace(c.Expect)); pErr == nil {
				wantCode = n
			}
		}
		actualOut := strings.TrimSpace(firstNonEmpty(out, errb))
		cr.Actual = fmt.Sprintf("exit=%d %s", code, truncate(actualOut, 160))
		cr.Expect = fmt.Sprintf("exit=%d", wantCode)
		if code != wantCode {
			cr.Message = fmt.Sprintf("exit code %d, want %d", code, wantCode)
			return cr, true
		}
		if c.Equals != "" && strings.TrimSpace(out) != c.Equals {
			cr.Expect = c.Equals
			cr.Message = fmt.Sprintf("stdout %q != %q", strings.TrimSpace(out), c.Equals)
			return cr, true
		}
		if c.Contains != "" && !strings.Contains(out+"\n"+errb, c.Contains) {
			cr.Expect = "contains " + c.Contains
			cr.Message = fmt.Sprintf("output missing %q", c.Contains)
			return cr, true
		}
		cr.Passed = true
		cr.Earned = c.Points
		cr.Message = "command check passed"
		return cr, true

	case "tcp_listen":
		addr := fmt.Sprintf("127.0.0.1:%d", c.Port)
		conn, err := net.DialTimeout("tcp", addr, 800*time.Millisecond)
		listening := err == nil
		if conn != nil {
			_ = conn.Close()
		}
		cr.Actual = fmt.Sprintf("listening=%v", listening)
		if c.Absent {
			cr.Expect = fmt.Sprintf("port %d closed", c.Port)
			if !listening {
				cr.Passed = true
				cr.Earned = c.Points
				cr.Message = fmt.Sprintf("port %d is not listening", c.Port)
			} else {
				cr.Message = fmt.Sprintf("port %d is still listening", c.Port)
			}
			return cr, true
		}
		cr.Expect = fmt.Sprintf("port %d open", c.Port)
		if listening {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Message = fmt.Sprintf("port %d is listening", c.Port)
		} else {
			cr.Message = fmt.Sprintf("port %d is not listening", c.Port)
		}
		return cr, true
	}

	return cr, false
}

func resolveCheckPath(path string) string {
	if strings.HasPrefix(path, "/opt/course/") {
		if root := strings.TrimSpace(os.Getenv("KF_LAB_ROOT")); root != "" && root != "/opt/course" {
			return root + strings.TrimPrefix(path, "/opt/course")
		}
		if _, err := os.Stat(path); err != nil {
			if _, dErr := os.Stat(".data/course"); dErr == nil {
				return ".data/course" + strings.TrimPrefix(path, "/opt/course")
			}
		}
	}
	return path
}

func readFileWithMinLines(path string, minLines int, cr *CheckResult) (string, error) {
	raw, err := os.ReadFile(resolveCheckPath(path))
	if err != nil {
		cr.Message = err.Error()
		return "", err
	}
	text := string(raw)
	if minLines > 0 {
		lines := countNonEmptyLines(text)
		if lines < minLines {
			cr.Actual = fmt.Sprintf("%d lines", lines)
			cr.Expect = fmt.Sprintf(">= %d non-empty lines", minLines)
			cr.Message = fmt.Sprintf("%s has only %d non-empty lines (need >= %d)", path, lines, minLines)
			return "", fmt.Errorf("too few lines")
		}
	}
	return text, nil
}

func countNonEmptyLines(text string) int {
	n := 0
	for _, ln := range strings.Split(strings.TrimRight(text, "\r\n"), "\n") {
		if strings.TrimSpace(ln) != "" {
			n++
		}
	}
	return n
}

func applyKeyAssertion(cr *CheckResult, c bank.CheckSpec, val string, found bool) {
	cr.Actual = val
	if c.Absent {
		if !found {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Expect = "absent:" + c.Key
			cr.Message = "key absent as expected"
			return
		}
		if c.Equals != "" && val != c.Equals {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Expect = "not " + c.Equals
			cr.Message = "drifted value absent"
			return
		}
		if c.Contains != "" && !strings.Contains(val, c.Contains) {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Expect = "not containing " + c.Contains
			cr.Message = "forbidden substring absent"
			return
		}
		cr.Expect = "absent:" + firstNonEmpty(c.Equals, c.Contains, c.Key)
		cr.Message = fmt.Sprintf("key %s still present with value %q", c.Key, val)
		return
	}

	if !found {
		cr.Expect = firstNonEmpty(c.Equals, c.Contains, c.Key)
		cr.Message = fmt.Sprintf("key %q not found in %s", c.Key, c.Path)
		return
	}
	if c.Equals != "" {
		cr.Expect = c.Equals
		if val == c.Equals {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Message = "key matched"
		} else {
			cr.Message = fmt.Sprintf("key %s=%q, want %q", c.Key, val, c.Equals)
		}
		return
	}
	if c.Contains != "" {
		cr.Expect = c.Contains
		if strings.Contains(val, c.Contains) {
			cr.Passed = true
			cr.Earned = c.Points
			cr.Message = "key contains expected value"
		} else {
			cr.Message = fmt.Sprintf("key %s=%q missing %q", c.Key, val, c.Contains)
		}
		return
	}
	cr.Passed = true
	cr.Earned = c.Points
	cr.Expect = c.Key
	cr.Message = "key present"
}

func lookupDotPath(doc any, path string) (string, bool) {
	if path == "" {
		return "", false
	}
	return lookupDotParts(doc, strings.Split(path, "."))
}

// lookupDotParts resolves dot-separated paths including map keys that contain literal dots
// (e.g., "spec.hard.limits.memory" or "matchLabels.kubernetes.io/metadata.name").
func lookupDotParts(cur any, parts []string) (string, bool) {
	if len(parts) == 0 {
		return formatAny(cur), true
	}
	switch node := cur.(type) {
	case map[string]any:
		// Try longest literal dotted key first (e.g., "kubernetes.io/metadata.name", "limits.memory").
		for end := len(parts); end >= 1; end-- {
			k := strings.Join(parts[:end], ".")
			if v, ok := node[k]; ok {
				if val, found := lookupDotParts(v, parts[end:]); found {
					return val, true
				}
			}
		}
		return "", false
	case []any:
		idx, err := strconv.Atoi(parts[0])
		if err != nil || idx < 0 || idx >= len(node) {
			return "", false
		}
		return lookupDotParts(node[idx], parts[1:])
	default:
		return "", false
	}
}

func formatAny(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

// lookupINIValue finds a key inside an optional [section] in INI/systemd unit files.
func lookupINIValue(text, section, key string) (string, bool) {
	curSection := ""
	wantSection := strings.TrimSpace(section)
	wantKey := strings.TrimSpace(key)
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			curSection = strings.TrimSpace(line[1 : len(line)-1])
			continue
		}
		if wantSection != "" && curSection != wantSection {
			continue
		}
		if eq := strings.IndexByte(line, '='); eq > 0 {
			k := strings.TrimSpace(line[:eq])
			v := strings.TrimSpace(line[eq+1:])
			if k == wantKey {
				return v, true
			}
		}
	}
	return "", false
}

// lookupYAMLKey parses multi-document YAML with indentation-aware dot paths including list indices
// (e.g., "spec.template.spec.containers.0.image"). Pure Go stdlib — zero external dependencies.
func lookupYAMLKey(text, keyPath string) (string, bool) {
	if strings.TrimSpace(keyPath) == "" {
		return "", false
	}
	docs := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n---")
	for _, docText := range docs {
		root := parseSimpleYAMLDoc(docText)
		if root == nil {
			continue
		}
		if v, ok := lookupDotPath(root, keyPath); ok {
			return v, true
		}
	}
	return "", false
}

func parseSimpleYAMLDoc(doc string) any {
	lines := strings.Split(doc, "\n")
	var recs []lineRecAlias
	for _, raw := range lines {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		trimmed := strings.TrimLeft(raw, " ")
		if strings.HasPrefix(trimmed, "#") || trimmed == "---" || trimmed == "..." {
			continue
		}
		// Strip trailing inline comment outside quotes.
		trimmed = stripYAMLComment(trimmed)
		if strings.TrimSpace(trimmed) == "" {
			continue
		}
		recs = append(recs, lineRecAlias{indent: len(raw) - len(strings.TrimLeft(raw, " ")), text: strings.TrimRight(trimmed, " \t")})
	}
	if len(recs) == 0 {
		return nil
	}
	val, _ := parseYAMLBlock(recs, 0, recs[0].indent)
	return val
}

func parseYAMLBlock(recs []lineRecAlias, idx, baseIndent int) (any, int) {
	if idx >= len(recs) {
		return nil, idx
	}
	if strings.HasPrefix(recs[idx].text, "- ") || recs[idx].text == "-" {
		var arr []any
		for idx < len(recs) && recs[idx].indent == baseIndent && (strings.HasPrefix(recs[idx].text, "- ") || recs[idx].text == "-") {
			after := strings.TrimSpace(strings.TrimPrefix(recs[idx].text, "-"))
			itemIndent := recs[idx].indent
			idx++
			if after == "" {
				if idx < len(recs) && recs[idx].indent > itemIndent {
					v, next := parseYAMLBlock(recs, idx, recs[idx].indent)
					arr = append(arr, v)
					idx = next
				} else {
					arr = append(arr, nil)
				}
				continue
			}
			if k, vStr, ok := splitYAMLKV(after); ok {
				m := map[string]any{}
				if vStr == "" || vStr == "|" || vStr == ">" || vStr == "|-" || vStr == ">-" {
					if idx < len(recs) && recs[idx].indent > itemIndent {
						if vStr == "|" || vStr == ">" || vStr == "|-" || vStr == ">-" {
							m[k], idx = collectYAMLBlockScalar(recs, idx, recs[idx].indent)
						} else {
							m[k], idx = parseYAMLBlock(recs, idx, recs[idx].indent)
						}
					} else {
						m[k] = ""
					}
				} else {
					m[k] = parseYAMLScalar(vStr)
				}
				// Merge sibling keys indented under this list item map.
				if idx < len(recs) && recs[idx].indent > itemIndent && !strings.HasPrefix(recs[idx].text, "- ") {
					subIndent := recs[idx].indent
					for idx < len(recs) && recs[idx].indent == subIndent && !strings.HasPrefix(recs[idx].text, "- ") {
						sk, sv, sok := splitYAMLKV(recs[idx].text)
						if !sok {
							idx++
							continue
						}
						idx++
						if sv == "" || sv == "|" || sv == ">" || sv == "|-" || sv == ">-" {
							if idx < len(recs) && recs[idx].indent > subIndent {
								if sv == "|" || sv == ">" || sv == "|-" || sv == ">-" {
									m[sk], idx = collectYAMLBlockScalar(recs, idx, recs[idx].indent)
								} else {
									m[sk], idx = parseYAMLBlock(recs, idx, recs[idx].indent)
								}
							} else if idx < len(recs) && recs[idx].indent == subIndent && (strings.HasPrefix(recs[idx].text, "- ") || recs[idx].text == "-") {
								m[sk], idx = parseYAMLBlock(recs, idx, recs[idx].indent)
							} else {
								m[sk] = ""
							}
						} else {
							m[sk] = parseYAMLScalar(sv)
						}
					}
				}
				arr = append(arr, m)
			} else {
				arr = append(arr, parseYAMLScalar(after))
			}
		}
		return arr, idx
	}

	m := map[string]any{}
	for idx < len(recs) && recs[idx].indent == baseIndent {
		if strings.HasPrefix(recs[idx].text, "- ") {
			break
		}
		k, vStr, ok := splitYAMLKV(recs[idx].text)
		if !ok {
			idx++
			continue
		}
		idx++
		if vStr == "" || vStr == "|" || vStr == ">" || vStr == "|-" || vStr == ">-" {
			if idx < len(recs) && recs[idx].indent > baseIndent {
				if vStr == "|" || vStr == ">" || vStr == "|-" || vStr == ">-" {
					m[k], idx = collectYAMLBlockScalar(recs, idx, recs[idx].indent)
				} else {
					m[k], idx = parseYAMLBlock(recs, idx, recs[idx].indent)
				}
			} else if idx < len(recs) && recs[idx].indent == baseIndent && (strings.HasPrefix(recs[idx].text, "- ") || recs[idx].text == "-") {
				m[k], idx = parseYAMLBlock(recs, idx, recs[idx].indent)
			} else {
				m[k] = ""
			}
		} else {
			m[k] = parseYAMLScalar(vStr)
		}
	}
	return m, idx
}

type lineRecAlias = struct {
	indent int
	text   string
}

func collectYAMLBlockScalar(recs []lineRecAlias, idx, minIndent int) (string, int) {
	var parts []string
	for idx < len(recs) && recs[idx].indent >= minIndent {
		parts = append(parts, recs[idx].text)
		idx++
	}
	return strings.Join(parts, "\n"), idx
}

func splitYAMLKV(line string) (string, string, bool) {
	inSingle, inDouble := false, false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '"' && !inSingle && (i == 0 || line[i-1] != '\\') {
			inDouble = !inDouble
		} else if ch == ':' && !inSingle && !inDouble {
			if i == len(line)-1 || line[i+1] == ' ' || line[i+1] == '\t' {
				k := strings.Trim(strings.TrimSpace(line[:i]), "\"'")
				v := strings.TrimSpace(line[i+1:])
				return k, v, true
			}
		}
	}
	return "", "", false
}

func stripYAMLComment(s string) string {
	inSingle, inDouble := false, false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '"' && !inSingle && (i == 0 || s[i-1] != '\\') {
			inDouble = !inDouble
		} else if ch == '#' && !inSingle && !inDouble {
			if i == 0 || s[i-1] == ' ' || s[i-1] == '\t' {
				return s[:i]
			}
		}
	}
	return s
}

func parseYAMLScalar(s string) any {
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
	if (strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"")) || (strings.HasPrefix(s, "'") && strings.HasSuffix(s, "'")) {
		if len(s) >= 2 {
			return s[1 : len(s)-1]
		}
	}
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		if inner == "" {
			return []any{}
		}
		parts := strings.Split(inner, ",")
		out := make([]any, 0, len(parts))
		for _, p := range parts {
			out = append(out, parseYAMLScalar(p))
		}
		return out
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return float64(n)
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return s
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
