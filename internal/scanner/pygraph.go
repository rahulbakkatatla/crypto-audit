package scanner

import (
	"regexp"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

// Python structural graph: indentation-scoped def/class tracking +
// call-site edges. Same architecture as the Java graph, but scopes are
// indentation-delimited instead of brace-delimited.

var (
	rePyDefDecl   = regexp.MustCompile(`^(\s*)(?:async\s+)?def\s+(\w+)\s*\(`)
	rePyClassDecl = regexp.MustCompile(`^(\s*)class\s+(\w+)`)
	rePyCallSite  = regexp.MustCompile(`\b(\w+)\s*\(`)
)

var pyKeywords = map[string]bool{
	"def": true, "class": true, "import": true, "from": true, "if": true,
	"elif": true, "else": true, "for": true, "while": true, "return": true,
	"with": true, "try": true, "except": true, "finally": true, "lambda": true,
	"not": true, "and": true, "or": true, "in": true, "is": true, "as": true,
	"pass": true, "break": true, "continue": true, "yield": true, "del": true,
	"assert": true, "raise": true, "global": true, "nonlocal": true,
	"print": true, "self": true, "super": true, "None": true, "True": true, "False": true,
}

func indentOf(line string) int {
	n := 0
	for i := 0; i < len(line) && (line[i] == ' ' || line[i] == '\t'); i++ {
		if line[i] == '\t' {
			n += 8
		} else {
			n++
		}
	}
	return n
}

// pyScope is a def/class on the indentation stack.
type pyScope struct {
	name   string
	indent int
	class  bool
}

// pyContainer returns the enclosing "def" (prefixed by class if nested).
func pyContainer(stack []pyScope) string {
	def, cls := "", ""
	for _, s := range stack {
		if s.class {
			cls = s.name
		} else {
			def = s.name
		}
	}
	if def == "" {
		return ""
	}
	if cls != "" {
		return cls + "." + def
	}
	return def
}

// popPyScope drops scopes whose body ended (indent <= scope indent).
func popPyScope(stack []pyScope, indent int) []pyScope {
	for len(stack) > 0 && indent <= stack[len(stack)-1].indent {
		stack = stack[:len(stack)-1]
	}
	return stack
}

func buildPythonCallGraph(root string, pyFiles []string) []model.CallEdge {
	// pass 1: index def/class declarations
	index := map[string][]string{}
	for _, path := range pyFiles {
		san := &pySanitizer{}
		forEachLine(path, func(raw string) bool {
			line := san.strip(raw)
			if m := rePyDefDecl.FindStringSubmatch(line); m != nil {
				index[m[2]] = append(index[m[2]], rel(root, path))
			}
			return true
		})
	}
	if len(index) == 0 {
		return nil
	}

	// pass 2: indentation-scoped callers + call sites
	var edges []model.CallEdge
	seen := map[string]bool{}
	for _, path := range pyFiles {
		relPath := rel(root, path)
		san := &pySanitizer{}
		lineNo := 0
		var stack []pyScope
		forEachLine(path, func(raw string) bool {
			line := san.strip(raw)
			lineNo++
			if strings.TrimSpace(line) == "" {
				return true // blank lines don't close scopes
			}
			ind := indentOf(line)
			// decl lines live at their own indent — check before popping
			isDecl := false
			if m := rePyDefDecl.FindStringSubmatch(line); m != nil {
				stack = popPyScope(stack, ind)
				stack = append(stack, pyScope{name: m[2], indent: ind})
				isDecl = true
			} else if m := rePyClassDecl.FindStringSubmatch(line); m != nil {
				stack = popPyScope(stack, ind)
				stack = append(stack, pyScope{name: m[2], indent: ind, class: true})
				isDecl = true
			} else {
				stack = popPyScope(stack, ind)
			}
			caller := pyContainer(stack)
			if caller == "" || isDecl {
				return true
			}
			for _, m := range rePyCallSite.FindAllStringSubmatch(line, -1) {
				callee := m[1]
				if pyKeywords[callee] || callee == caller {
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
				for _, f := range decls { // same-file defs win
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
			return true
		})
	}
	return edges
}
