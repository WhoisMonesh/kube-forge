package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Lightweight interpreter for the small python3 subset used by lab solutions:
//   - `python3 -c 'import json,sys; o=json.load(sys.stdin); ...; print(json.dumps(o))'`
//   - `python3 -c 'p="..."; s=open(p).read(); open(p,"w").write(s.replace(a,b))'`
//   - multi-line `python3 -c '...'` scripts
//   - `python3 -m json.tool <file>`
// It intentionally supports only the syntax those one-liners need.

type pyModule string

const (
	pyModJSON pyModule = "json"
	pyModSys  pyModule = "sys"
)

type pyStdin struct{}

type pyFile struct {
	ctx  *pyCtx
	path string
	mode string
}

type pyCtx struct {
	c     *memCluster
	stdin string
	out   strings.Builder
	vars  map[string]any
}

type pyTok struct {
	kind string // ident | num | str | op | nl | eof
	val  string
}

func pyTokenize(src string) ([]pyTok, error) {
	var toks []pyTok
	depth := 0
	i := 0
	for i < len(src) {
		ch := src[i]
		if ch == ' ' || ch == '\t' || ch == '\r' {
			i++
			continue
		}
		if ch == '#' {
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		}
		if ch == '\n' {
			if depth == 0 {
				toks = append(toks, pyTok{"nl", "\n"})
			}
			i++
			continue
		}
		if ch == '\'' || ch == '"' {
			quote := ch
			i++
			var b strings.Builder
			closed := false
			for i < len(src) {
				c := src[i]
				if c == '\\' && i+1 < len(src) {
					switch src[i+1] {
					case 'n':
						b.WriteByte('\n')
					case 't':
						b.WriteByte('\t')
					case 'r':
						b.WriteByte('\r')
					case '\\':
						b.WriteByte('\\')
					case '\'':
						b.WriteByte('\'')
					case '"':
						b.WriteByte('"')
					default:
						b.WriteByte(src[i+1])
					}
					i += 2
					continue
				}
				if c == quote {
					i++
					closed = true
					break
				}
				b.WriteByte(c)
				i++
			}
			if !closed {
				return nil, fmt.Errorf("unterminated string")
			}
			toks = append(toks, pyTok{"str", b.String()})
			continue
		}
		if (ch >= '0' && ch <= '9') || (ch == '-' && i+1 < len(src) && src[i+1] >= '0' && src[i+1] <= '9') {
			j := i + 1
			for j < len(src) && ((src[j] >= '0' && src[j] <= '9') || src[j] == '.') {
				j++
			}
			toks = append(toks, pyTok{"num", src[i:j]})
			i = j
			continue
		}
		if ch == '_' || (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') {
			j := i + 1
			for j < len(src) && (src[j] == '_' || (src[j] >= 'a' && src[j] <= 'z') || (src[j] >= 'A' && src[j] <= 'Z') || (src[j] >= '0' && src[j] <= '9')) {
				j++
			}
			toks = append(toks, pyTok{"ident", src[i:j]})
			i = j
			continue
		}
		if i+1 < len(src) {
			two := src[i : i+2]
			if two == "==" || two == "!=" || two == "<=" || two == ">=" {
				toks = append(toks, pyTok{"op", two})
				i += 2
				continue
			}
		}
		switch ch {
		case '[', '(', '{':
			depth++
		case ']', ')', '}':
			if depth > 0 {
				depth--
			}
		}
		toks = append(toks, pyTok{"op", string(ch)})
		i++
	}
	toks = append(toks, pyTok{"eof", ""})
	return toks, nil
}

type pyNode interface{}

type pyLit struct{ v any }
type pyVar struct{ name string }
type pyList struct{ items []pyNode }
type pyDict struct {
	keys []pyNode
	vals []pyNode
}
type pyAttr struct {
	base pyNode
	name string
}
type pyIndex struct{ base, idx pyNode }
type pyCall struct {
	fn   pyNode
	args []pyNode
}
type pyBin struct {
	op          string
	left, right pyNode
}
type pyStmt struct {
	kind   string // assign | expr | assert | import
	target pyNode
	value  pyNode
	msg    pyNode
}

type pyParser struct {
	toks []pyTok
	pos  int
}

func (p *pyParser) peek() pyTok { return p.toks[p.pos] }
func (p *pyParser) next() pyTok {
	t := p.toks[p.pos]
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return t
}
func (p *pyParser) expectOp(op string) error {
	t := p.next()
	if t.kind != "op" || t.val != op {
		return fmt.Errorf("expected %q got %q", op, t.val)
	}
	return nil
}
func (p *pyParser) atSep() bool {
	t := p.peek()
	return t.kind == "nl" || t.kind == "eof" || (t.kind == "op" && t.val == ";")
}

func (p *pyParser) parseStatements() ([]pyStmt, error) {
	var out []pyStmt
	for {
		for p.peek().kind == "nl" || (p.peek().kind == "op" && p.peek().val == ";") {
			p.next()
		}
		t := p.peek()
		if t.kind == "eof" {
			break
		}
		if t.kind == "ident" && t.val == "import" {
			p.next()
			for !p.atSep() {
				p.next()
			}
			out = append(out, pyStmt{kind: "import"})
			continue
		}
		if t.kind == "ident" && t.val == "assert" {
			p.next()
			e, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			var msg pyNode
			if p.peek().kind == "op" && p.peek().val == "," {
				p.next()
				m, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				msg = m
			}
			out = append(out, pyStmt{kind: "assert", value: e, msg: msg})
			continue
		}
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.peek().kind == "op" && p.peek().val == "=" {
			p.next()
			rhs, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			out = append(out, pyStmt{kind: "assign", target: e, value: rhs})
		} else {
			out = append(out, pyStmt{kind: "expr", value: e})
		}
	}
	return out, nil
}

func (p *pyParser) parseExpr() (pyNode, error) {
	left, err := p.parsePostfix()
	if err != nil {
		return nil, err
	}
	if p.peek().kind == "ident" && p.peek().val == "in" {
		p.next()
		right, err := p.parsePostfix()
		if err != nil {
			return nil, err
		}
		return pyBin{op: "in", left: left, right: right}, nil
	}
	if p.peek().kind == "ident" && p.peek().val == "not" && p.pos+1 < len(p.toks) && p.toks[p.pos+1].kind == "ident" && p.toks[p.pos+1].val == "in" {
		p.next()
		p.next()
		right, err := p.parsePostfix()
		if err != nil {
			return nil, err
		}
		return pyBin{op: "not in", left: left, right: right}, nil
	}
	if p.peek().kind == "op" && (p.peek().val == "==" || p.peek().val == "!=") {
		op := p.next().val
		right, err := p.parsePostfix()
		if err != nil {
			return nil, err
		}
		return pyBin{op: op, left: left, right: right}, nil
	}
	return left, nil
}

func (p *pyParser) parsePostfix() (pyNode, error) {
	node, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t.kind == "op" && t.val == "." {
			p.next()
			id := p.next()
			if id.kind != "ident" {
				return nil, fmt.Errorf("expected attribute name")
			}
			node = pyAttr{base: node, name: id.val}
			continue
		}
		if t.kind == "op" && t.val == "[" {
			p.next()
			idx, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if err := p.expectOp("]"); err != nil {
				return nil, err
			}
			node = pyIndex{base: node, idx: idx}
			continue
		}
		if t.kind == "op" && t.val == "(" {
			p.next()
			var args []pyNode
			for !(p.peek().kind == "op" && p.peek().val == ")") {
				a, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				args = append(args, a)
				if p.peek().kind == "op" && p.peek().val == "," {
					p.next()
					continue
				}
				break
			}
			if err := p.expectOp(")"); err != nil {
				return nil, err
			}
			node = pyCall{fn: node, args: args}
			continue
		}
		break
	}
	return node, nil
}

func (p *pyParser) parsePrimary() (pyNode, error) {
	t := p.next()
	switch t.kind {
	case "str":
		return pyLit{t.val}, nil
	case "num":
		if strings.Contains(t.val, ".") {
			f, err := strconv.ParseFloat(t.val, 64)
			if err != nil {
				return nil, err
			}
			return pyLit{f}, nil
		}
		n, err := strconv.Atoi(t.val)
		if err != nil {
			return nil, err
		}
		return pyLit{n}, nil
	case "ident":
		switch t.val {
		case "True":
			return pyLit{true}, nil
		case "False":
			return pyLit{false}, nil
		case "None":
			return pyLit{nil}, nil
		}
		return pyVar{t.val}, nil
	case "op":
		switch t.val {
		case "[":
			var items []pyNode
			for !(p.peek().kind == "op" && p.peek().val == "]") {
				e, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				items = append(items, e)
				if p.peek().kind == "op" && p.peek().val == "," {
					p.next()
					continue
				}
				break
			}
			if err := p.expectOp("]"); err != nil {
				return nil, err
			}
			return pyList{items}, nil
		case "{":
			var keys, vals []pyNode
			for !(p.peek().kind == "op" && p.peek().val == "}") {
				k, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				if err := p.expectOp(":"); err != nil {
					return nil, err
				}
				v, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				keys = append(keys, k)
				vals = append(vals, v)
				if p.peek().kind == "op" && p.peek().val == "," {
					p.next()
					continue
				}
				break
			}
			if err := p.expectOp("}"); err != nil {
				return nil, err
			}
			return pyDict{keys: keys, vals: vals}, nil
		case "(":
			e, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if err := p.expectOp(")"); err != nil {
				return nil, err
			}
			return e, nil
		}
	}
	return nil, fmt.Errorf("unexpected token %q", t.val)
}

func (ctx *pyCtx) eval(n pyNode) (any, error) {
	switch x := n.(type) {
	case pyLit:
		return x.v, nil
	case pyVar:
		if x.name == "json" {
			return pyModJSON, nil
		}
		if x.name == "sys" {
			return pyModSys, nil
		}
		if v, ok := ctx.vars[x.name]; ok {
			return v, nil
		}
		return nil, fmt.Errorf("name %q is not defined", x.name)
	case pyList:
		out := make([]any, 0, len(x.items))
		for _, it := range x.items {
			v, err := ctx.eval(it)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case pyDict:
		out := map[string]any{}
		for i := range x.keys {
			k, err := ctx.eval(x.keys[i])
			if err != nil {
				return nil, err
			}
			v, err := ctx.eval(x.vals[i])
			if err != nil {
				return nil, err
			}
			out[pyKeyString(k)] = v
		}
		return out, nil
	case pyAttr:
		base, err := ctx.eval(x.base)
		if err != nil {
			return nil, err
		}
		if m, ok := base.(pyModule); ok && m == pyModSys && x.name == "stdin" {
			return pyStdin{}, nil
		}
		return nil, fmt.Errorf("unsupported attribute .%s", x.name)
	case pyIndex:
		base, err := ctx.eval(x.base)
		if err != nil {
			return nil, err
		}
		idx, err := ctx.eval(x.idx)
		if err != nil {
			return nil, err
		}
		return pyIndexGet(base, idx)
	case pyCall:
		return ctx.evalCall(x)
	case pyBin:
		l, err := ctx.eval(x.left)
		if err != nil {
			return nil, err
		}
		r, err := ctx.eval(x.right)
		if err != nil {
			return nil, err
		}
		switch x.op {
		case "in":
			return pyContains(r, l), nil
		case "not in":
			return !pyContains(r, l), nil
		case "==":
			return pyEqual(l, r), nil
		case "!=":
			return !pyEqual(l, r), nil
		}
		return nil, fmt.Errorf("unsupported operator %s", x.op)
	}
	return nil, fmt.Errorf("unsupported expression")
}

func (ctx *pyCtx) evalCall(c pyCall) (any, error) {
	if v, ok := c.fn.(pyVar); ok {
		switch v.name {
		case "open":
			if len(c.args) < 1 {
				return nil, fmt.Errorf("open() missing path")
			}
			pv, err := ctx.eval(c.args[0])
			if err != nil {
				return nil, err
			}
			mode := "r"
			if len(c.args) > 1 {
				mv, err := ctx.eval(c.args[1])
				if err != nil {
					return nil, err
				}
				if s, ok := mv.(string); ok {
					mode = s
				}
			}
			return &pyFile{ctx: ctx, path: pyKeyString(pv), mode: mode}, nil
		case "print":
			var parts []string
			for _, a := range c.args {
				val, err := ctx.eval(a)
				if err != nil {
					return nil, err
				}
				parts = append(parts, pyRepr(val))
			}
			ctx.out.WriteString(strings.Join(parts, " ") + "\n")
			return nil, nil
		case "len":
			if len(c.args) < 1 {
				return 0, nil
			}
			val, err := ctx.eval(c.args[0])
			if err != nil {
				return nil, err
			}
			switch t := val.(type) {
			case string:
				return len(t), nil
			case []any:
				return len(t), nil
			case map[string]any:
				return len(t), nil
			}
			return 0, nil
		case "str":
			if len(c.args) < 1 {
				return "", nil
			}
			val, err := ctx.eval(c.args[0])
			if err != nil {
				return nil, err
			}
			return pyRepr(val), nil
		case "int":
			if len(c.args) < 1 {
				return 0, nil
			}
			val, err := ctx.eval(c.args[0])
			if err != nil {
				return nil, err
			}
			return pyToInt(val), nil
		}
		return nil, fmt.Errorf("unsupported function %q", v.name)
	}
	if a, ok := c.fn.(pyAttr); ok {
		base, err := ctx.eval(a.base)
		if err != nil {
			return nil, err
		}
		if m, ok := base.(pyModule); ok && m == pyModJSON {
			switch a.name {
			case "load":
				if len(c.args) != 1 {
					return nil, fmt.Errorf("json.load expects 1 arg")
				}
				av, err := ctx.eval(c.args[0])
				if err != nil {
					return nil, err
				}
				if _, ok := av.(pyStdin); !ok {
					return nil, fmt.Errorf("json.load unsupported source")
				}
				var v any
				if err := json.Unmarshal([]byte(ctx.stdin), &v); err != nil {
					return nil, err
				}
				return v, nil
			case "dumps":
				if len(c.args) < 1 {
					return nil, fmt.Errorf("json.dumps expects 1 arg")
				}
				av, err := ctx.eval(c.args[0])
				if err != nil {
					return nil, err
				}
				b, err := json.Marshal(av)
				if err != nil {
					return nil, err
				}
				return string(b), nil
			}
			return nil, fmt.Errorf("unsupported json.%s", a.name)
		}
		var args []any
		for _, an := range c.args {
			val, err := ctx.eval(an)
			if err != nil {
				return nil, err
			}
			args = append(args, val)
		}
		return ctx.callMethod(base, a.name, args)
	}
	return nil, fmt.Errorf("unsupported call")
}

func (ctx *pyCtx) callMethod(base any, name string, args []any) (any, error) {
	switch b := base.(type) {
	case map[string]any:
		switch name {
		case "get":
			if len(args) == 0 {
				return nil, fmt.Errorf("get() missing key")
			}
			k := pyKeyString(args[0])
			if v, ok := b[k]; ok {
				return v, nil
			}
			if len(args) > 1 {
				return args[1], nil
			}
			return nil, nil
		case "pop":
			if len(args) == 0 {
				return nil, fmt.Errorf("pop() missing key")
			}
			k := pyKeyString(args[0])
			if v, ok := b[k]; ok {
				delete(b, k)
				return v, nil
			}
			if len(args) > 1 {
				return args[1], nil
			}
			return nil, fmt.Errorf("KeyError: %q", k)
		case "setdefault":
			if len(args) == 0 {
				return nil, fmt.Errorf("setdefault() missing key")
			}
			k := pyKeyString(args[0])
			if v, ok := b[k]; ok {
				return v, nil
			}
			var def any
			if len(args) > 1 {
				def = args[1]
			}
			b[k] = def
			return def, nil
		case "keys":
			out := make([]any, 0, len(b))
			for k := range b {
				out = append(out, k)
			}
			return out, nil
		case "values":
			out := make([]any, 0, len(b))
			for _, v := range b {
				out = append(out, v)
			}
			return out, nil
		}
	case string:
		switch name {
		case "replace":
			if len(args) < 2 {
				return nil, fmt.Errorf("replace() needs 2 args")
			}
			return strings.ReplaceAll(b, pyKeyString(args[0]), pyKeyString(args[1])), nil
		case "strip":
			return strings.TrimSpace(b), nil
		case "lower":
			return strings.ToLower(b), nil
		case "upper":
			return strings.ToUpper(b), nil
		case "split":
			sep := ""
			if len(args) > 0 {
				sep = pyKeyString(args[0])
			}
			parts := strings.Split(b, sep)
			out := make([]any, len(parts))
			for i, p := range parts {
				out[i] = p
			}
			return out, nil
		}
	case []any:
		switch name {
		case "append":
			if len(args) > 0 {
				return append(b, args[0]), nil
			}
		}
	case *pyFile:
		switch name {
		case "read":
			p := ctx.c.resolvePath(b.path)
			v, ok := ctx.c.Files[p]
			if !ok {
				return nil, fmt.Errorf("FileNotFoundError: %s", b.path)
			}
			return v, nil
		case "write":
			if len(args) < 1 {
				return nil, fmt.Errorf("write() needs arg")
			}
			p := ctx.c.resolvePath(b.path)
			content := pyKeyString(args[0])
			ctx.c.Files[p] = content
			return len(content), nil
		}
	}
	return nil, fmt.Errorf("unsupported method .%s on %T", name, base)
}

func (ctx *pyCtx) assign(target pyNode, val any) error {
	switch t := target.(type) {
	case pyVar:
		ctx.vars[t.name] = val
		return nil
	case pyIndex:
		base, err := ctx.eval(t.base)
		if err != nil {
			return err
		}
		idx, err := ctx.eval(t.idx)
		if err != nil {
			return err
		}
		switch b := base.(type) {
		case map[string]any:
			b[pyKeyString(idx)] = val
			return nil
		case []any:
			i := pyToInt(idx)
			if i < 0 {
				i += len(b)
			}
			if i >= 0 && i < len(b) {
				b[i] = val
				return nil
			}
			return fmt.Errorf("IndexError")
		}
		return fmt.Errorf("object does not support item assignment")
	}
	return fmt.Errorf("unsupported assignment target")
}

func pyIndexGet(base, idx any) (any, error) {
	switch b := base.(type) {
	case map[string]any:
		k := pyKeyString(idx)
		if v, ok := b[k]; ok {
			return v, nil
		}
		return nil, fmt.Errorf("KeyError: %q", k)
	case []any:
		i := pyToInt(idx)
		if i >= 0 && i < len(b) {
			return b[i], nil
		}
		return nil, fmt.Errorf("IndexError")
	}
	return nil, fmt.Errorf("object is not subscriptable")
}

func pyKeyString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case int:
		return strconv.Itoa(t)
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "True"
		}
		return "False"
	}
	return fmt.Sprint(v)
}

func pyRepr(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case nil:
		return "None"
	case bool:
		if t {
			return "True"
		}
		return "False"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

func pyToInt(v any) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case string:
		if n, err := strconv.Atoi(t); err == nil {
			return n
		}
	}
	return 0
}

func pyTruthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case string:
		return t != ""
	case int:
		return t != 0
	case float64:
		return t != 0
	}
	return true
}

func pyEqual(a, b any) bool {
	af, aok := pyNumber(a)
	bf, bok := pyNumber(b)
	if aok && bok {
		return af == bf
	}
	return reflect.DeepEqual(a, b)
}

func pyNumber(v any) (float64, bool) {
	switch t := v.(type) {
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case float64:
		return t, true
	}
	return 0, false
}

func pyContains(container, item any) bool {
	switch c := container.(type) {
	case string:
		s, ok := item.(string)
		if !ok {
			s = pyKeyString(item)
		}
		return strings.Contains(c, s)
	case []any:
		for _, v := range c {
			if pyEqual(v, item) {
				return true
			}
		}
		return false
	case map[string]any:
		_, ok := c[pyKeyString(item)]
		return ok
	}
	return false
}

func (c *memCluster) runPython(args []string, stdin string) cmdResult {
	if len(args) == 0 {
		return cmdResult{stderr: "python3: missing argument\n", code: 2}
	}
	if args[0] == "-m" && len(args) >= 2 && args[1] == "json.tool" {
		var doc any
		if len(args) >= 3 {
			p := c.resolvePath(args[2])
			v, ok := c.Files[p]
			if !ok {
				return cmdResult{stderr: fmt.Sprintf("python3: can't open file %q: No such file or directory\n", args[2]), code: 2}
			}
			if err := json.Unmarshal([]byte(v), &doc); err != nil {
				return cmdResult{stderr: "Invalid JSON: " + err.Error() + "\n", code: 1}
			}
		} else {
			if err := json.Unmarshal([]byte(stdin), &doc); err != nil {
				return cmdResult{stderr: "Invalid JSON: " + err.Error() + "\n", code: 1}
			}
		}
		b, _ := json.MarshalIndent(doc, "", "  ")
		return cmdResult{stdout: string(b) + "\n"}
	}
	if args[0] == "-c" && len(args) >= 2 {
		return c.runPythonSource(args[1], stdin)
	}
	return cmdResult{stderr: "python3: unsupported invocation in wasm sim\n", code: 1}
}

func (c *memCluster) runPythonSource(src, stdin string) cmdResult {
	toks, err := pyTokenize(src)
	if err != nil {
		return cmdResult{stderr: "python3: " + err.Error() + "\n", code: 1}
	}
	p := &pyParser{toks: toks}
	stmts, err := p.parseStatements()
	if err != nil {
		return cmdResult{stderr: "python3: " + err.Error() + "\n", code: 1}
	}
	ctx := &pyCtx{c: c, stdin: stdin, vars: map[string]any{}}
	for _, st := range stmts {
		switch st.kind {
		case "import":
			continue
		case "assign":
			v, err := ctx.eval(st.value)
			if err != nil {
				return cmdResult{stdout: ctx.out.String(), stderr: "python3: " + err.Error() + "\n", code: 1}
			}
			if err := ctx.assign(st.target, v); err != nil {
				return cmdResult{stdout: ctx.out.String(), stderr: "python3: " + err.Error() + "\n", code: 1}
			}
		case "expr":
			if _, err := ctx.eval(st.value); err != nil {
				return cmdResult{stdout: ctx.out.String(), stderr: "python3: " + err.Error() + "\n", code: 1}
			}
		case "assert":
			v, err := ctx.eval(st.value)
			if err != nil {
				return cmdResult{stdout: ctx.out.String(), stderr: "python3: " + err.Error() + "\n", code: 1}
			}
			if !pyTruthy(v) {
				msg := "assertion failed"
				if st.msg != nil {
					if mv, err := ctx.eval(st.msg); err == nil {
						msg = pyRepr(mv)
					}
				}
				return cmdResult{stdout: ctx.out.String(), stderr: "AssertionError: " + msg + "\n", code: 1}
			}
		}
	}
	return cmdResult{stdout: ctx.out.String()}
}
