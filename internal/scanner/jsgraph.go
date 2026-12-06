package scanner

import (
	"regexp"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

// JS/TS structural graph: brace-scoped function/method tracking +
// call-site edges. Handles `function f()`, `f = (...) => {}`,
// `const f = function`, and class/object methods `f() {`.

var (
	reJSFuncDecl  = regexp.MustCompile(`\bfunction\s*\*?\s*(\w+)\s*\(`)
	reJSAssignFn  = regexp.MustCompile(`\b(?:const|let|var)\s+(\w+)\s*=\s*(?:async\s*)?(?:function|\()`)
	// arrows: `name = (...) =>` and object literal `name: (...) =>`
	reJSArrow     = regexp.MustCompile(`\b(\w+)\s*[:=]\s*(?:async\s*)?\([^)]*\)\s*=>`)
	// object literal `name: function(...) {` / `name: async function`
	reJSObjectFn  = regexp.MustCompile(`\b(\w+)\s*:\s*(?:async\s+)?function`)
	// method shorthand inside class/object: `name(args) {`, `#private() {`
	reJSMethod    = regexp.MustCompile(`^\s*(?:public\s+|private\s+|protected\s+|static\s+|async\s+|get\s+|set\s+|\*\s*)*(#?\w+)\s*\([^;{}]*\)\s*\{`)
	reJSClassDecl = regexp.MustCompile(`\bclass\s+(\w+)`)
)

var jsKeywords = map[string]bool{
	"if": true, "for": true, "while": true, "switch": true, "catch": true,
	"function": true, "return": true, "do": true, "else": true, "new": true,
	"typeof": true, "delete": true, "void": true, "in": true, "of": true,
	"case": true, "throw": true, "with": true, "yield": true, "await": true,
	"import": true, "export": true, "class": true, "extends": true,
	"const": true, "let": true, "var": true, "try": true, "finally": true,
	"this": true, "super": true, "constructor": true, "async": true,
	"require": true, "module": true, "default": true,
}

type jsScope struct {
	name  string
	depth int
	class bool
}

func jsContainer(stack []jsScope) string {
	fn, cls := "", ""
	for _, s := range stack {
		if s.class {
			cls = s.name
		} else {
			fn = s.name
		}
	}
	if fn == "" {
		return ""
	}
	if cls != "" {
		return cls + "." + fn
	}
	return fn
}

// jsDeclName extracts a declared function/method name from a structural line.
func jsDeclName(line string) string {
	if m := reJSFuncDecl.FindStringSubmatch(line); m != nil {
		return m[1]
	}
	if m := reJSAssignFn.FindStringSubmatch(line); m != nil {
		return m[1]
	}
	if m := reJSArrow.FindStringSubmatch(line); m != nil {
		return m[1]
	}
	if m := reJSObjectFn.FindStringSubmatch(line); m != nil {
		return m[1]
	}
	if m := reJSMethod.FindStringSubmatch(line); m != nil &&
		!jsKeywords[m[1]] && !strings.Contains(line[:strings.Index(line, "(")], "=") {
		return m[1]
	}
	return ""
}

func buildJSCallGraph(root string, jsFiles []string) []model.CallEdge {
	// pass 1: index declarations
	index := map[string][]string{}
	for _, path := range jsFiles {
		san := &jsSanitizer{}
		forEachLine(path, func(raw string) bool {
			line := san.strip(raw)
			if name := jsDeclName(line); name != "" {
				index[name] = append(index[name], rel(root, path))
			}
			return true
		})
	}
	if len(index) == 0 {
		return nil
	}

	// pass 2: brace-scoped callers + call sites
	var edges []model.CallEdge
	seen := map[string]bool{}
	for _, path := range jsFiles {
		relPath := rel(root, path)
		san := &jsSanitizer{}
		depth := 0
		lineNo := 0
		var stack []jsScope
		forEachLine(path, func(raw string) bool {
			line := san.strip(raw)
			lineNo++
			for len(stack) > 0 && depth < stack[len(stack)-1].depth {
				stack = stack[:len(stack)-1]
			}
			isDecl := false
			if m := reJSClassDecl.FindStringSubmatch(line); m != nil {
				stack = append(stack, jsScope{name: m[1], depth: depth + strings.Count(line, "{"), class: true})
				isDecl = true
			} else if name := jsDeclName(line); name != "" {
				stack = append(stack, jsScope{name: name, depth: depth + strings.Count(line, "{")})
				isDecl = true
			}
			caller := jsContainer(stack)
			if caller != "" && !isDecl {
				for _, m := range reCallSite.FindAllStringSubmatch(line, -1) {
					callee := m[1]
					if jsKeywords[callee] || callee == caller {
						continue
					}
					decls, ok := index[callee]
					if !ok {
						continue
					}
					key := relPath + "|" + caller + "|" + callee
					if seen[key] {
						continue
					}
					seen[key] = true
					calleeFile := decls[0]
					for _, f := range decls { // same-file decls win
						if f == relPath {
							calleeFile = f
							break
						}
					}
					edges = append(edges, model.CallEdge{
						Caller: caller, CallerFile: relPath,
						Callee: callee, CalleeFile: calleeFile, Line: lineNo,
					})
				}
			}
			depth += strings.Count(line, "{") - strings.Count(line, "}")
			return true
		})
	}
	return edges
}
