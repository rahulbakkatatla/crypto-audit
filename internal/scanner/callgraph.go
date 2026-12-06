package scanner

import (
	"bufio"
	"os"
	"regexp"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

// Structural call graphs per language — comment/string-aware line parsing,
// declaration indexing, and type-lite callee resolution. Answers
// "who calls the crypto code?" without a cgo parser dependency.

var reCallSite = regexp.MustCompile(`\b([a-zA-Z_]\w*)\s*\(`)

// ---- Java: class-aware resolution ----------------------------------------

var (
	reJavaClass = regexp.MustCompile(`(?:^|\s)(?:class|interface|enum|record|@interface)\s+(\w+)`)
	// Type var;  Type var = ...  (Type var, params) — Type starts uppercase
	reJavaVarDecl = regexp.MustCompile(`\b([A-Z]\w*)\s+(\w+)\s*(?:[;,)=]|=)`)
	// var = new Type(
	reJavaVarNew = regexp.MustCompile(`\b(\w+)\s*=\s*new\s+([A-Z]\w*)`)
	// var.method(
	reJavaQualCall = regexp.MustCompile(`\b(\w+)\s*\.\s*(\w+)\s*\(`)
)

// isInitBlock detects class-level initializer blocks: `{` or `static {`
func isInitBlock(line string) bool {
	t := strings.TrimSpace(line)
	return t == "{" || t == "static {" || t == "static{"
}

// reMethodDeclStart matches the head of a method signature through the
// opening paren — used to buffer multi-line declarations.
var reMethodDeclStart = regexp.MustCompile(`^\s*(?:@\w+[^\n]*\s+)?(?:(?:public|private|protected|static|final|synchronized|abstract|default|native|strictfp)\s+)*(?:[\w<>\[\].?,\s&@]+?\s+)?(\w+)\s*\(`)

// signatureAcc handles Java signatures split across lines:
//
//	public void foo(
//	    String a,
//	    int b) {
//
// feed returns (name, true) when a complete declaration is recognized.
type signatureAcc struct{ buf string }

func (a *signatureAcc) feed(line string) (string, bool) {
	if a.buf != "" {
		a.buf += " " + strings.TrimSpace(line)
		if m := reMethodDecl.FindStringSubmatch(a.buf); m != nil && !methodKeywords[m[1]] {
			a.buf = ""
			return m[1], true
		}
		if strings.ContainsAny(line, ";{}") || len(a.buf) > 800 {
			a.buf = ""
		}
		return "", false
	}
	if m := reMethodDecl.FindStringSubmatch(line); m != nil &&
		!methodKeywords[m[1]] && !strings.Contains(line, "=") {
		return m[1], true
	}
	if m := reMethodDeclStart.FindStringSubmatch(line); m != nil && !methodKeywords[m[1]] &&
		!strings.ContainsAny(line, ";{=") {
		a.buf = line
	}
	return "", false
}

type javaDecl struct{ file, class string }

func buildJavaCallGraph(root string, javaFiles []string) []model.CallEdge {
	// pass 1: index classes and method decls (with enclosing class)
	classFile := map[string]string{}
	methodIndex := map[string][]javaDecl{} // method name -> decl sites
	for _, path := range javaFiles {
		relPath := rel(root, path)
		san := &javaSanitizer{}
		depth := 0
		acc := &signatureAcc{}
		var classStack []struct {
			name  string
			depth int
		}
		forEachLine(path, func(raw string) bool {
			line := san.strip(raw)
			for len(classStack) > 0 && depth < classStack[len(classStack)-1].depth {
				classStack = classStack[:len(classStack)-1]
			}
			if m := reJavaClass.FindStringSubmatch(line); m != nil {
				classFile[m[1]] = relPath
				classStack = append(classStack, struct {
					name  string
					depth int
				}{m[1], depth + strings.Count(line, "{") + 1})
			}
			cls := ""
			if len(classStack) > 0 {
				cls = classStack[len(classStack)-1].name
			}
			if name, ok := acc.feed(line); ok {
				methodIndex[name] = append(methodIndex[name], javaDecl{relPath, cls})
			}
			depth += strings.Count(line, "{") - strings.Count(line, "}")
			return true
		})
	}
	if len(methodIndex) == 0 {
		return nil
	}

	// pass 2: per-file var->type map + enclosing method + call sites
	var edges []model.CallEdge
	seen := map[string]bool{}
	pickDecl := func(callee, callerFile, cls string) javaDecl {
		decls := methodIndex[callee]
		for _, d := range decls { // same class wins
			if cls != "" && d.class == cls {
				return d
			}
		}
		for _, d := range decls { // then same file
			if d.file == callerFile {
				return d
			}
		}
		return decls[0]
	}
	for _, path := range javaFiles {
		relPath := rel(root, path)
		san := &javaSanitizer{}
		varType := map[string]string{} // var -> Type (fields, locals, params)
		depth := 0
		lineNo := 0
		acc := &signatureAcc{}
		var stack []struct {
			name  string
			depth int
		}
		var classStack []struct {
			name  string
			depth int
		}
		forEachLine(path, func(raw string) bool {
			line := san.strip(raw)
			lineNo++
			for len(stack) > 0 && depth < stack[len(stack)-1].depth {
				stack = stack[:len(stack)-1]
			}
			for len(classStack) > 0 && depth < classStack[len(classStack)-1].depth {
				classStack = classStack[:len(classStack)-1]
			}
			curClass := ""
			if len(classStack) > 0 {
				curClass = classStack[len(classStack)-1].name
			}
			if m := reJavaClass.FindStringSubmatch(line); m != nil {
				classStack = append(classStack, struct {
					name  string
					depth int
				}{m[1], depth + strings.Count(line, "{") + 1})
			}
			// var type tracking
			for _, m := range reJavaVarDecl.FindAllStringSubmatch(line, -1) {
				varType[m[2]] = m[1]
			}
			for _, m := range reJavaVarNew.FindAllStringSubmatch(line, -1) {
				varType[m[1]] = m[2]
			}
			isDecl := false
			if name, ok := acc.feed(line); ok {
				stack = append(stack, struct {
					name  string
					depth int
				}{name, depth + strings.Count(line, "{")})
				isDecl = true
			} else if len(stack) == 0 && isInitBlock(line) {
				// class-level init block: { or static { — name the scope
				stack = append(stack, struct {
					name  string
					depth int
				}{"<init>", depth + strings.Count(line, "{")})
				isDecl = true
			}
			if len(stack) > 0 && !isDecl {
				caller := stack[len(stack)-1].name
				qual := map[string]string{} // callee -> preferred declaring file
				for _, m := range reJavaQualCall.FindAllStringSubmatch(line, -1) {
					if t := varType[m[1]]; t != "" {
						if f, ok := classFile[t]; ok {
							qual[m[2]] = f
						}
					}
				}
				for _, m := range reCallSite.FindAllStringSubmatch(line, -1) {
					callee := m[1]
					if callee == caller || methodKeywords[callee] {
						continue
					}
					if _, ok := methodIndex[callee]; !ok {
						continue
					}
					key := relPath + "|" + caller + "|" + callee
					if seen[key] {
						continue
					}
					seen[key] = true
					d := pickDecl(callee, relPath, curClass)
					if f, ok := qual[callee]; ok { // var.method() -> var's class file
						d.file = f
					}
					edges = append(edges, model.CallEdge{
						Caller: caller, CallerFile: relPath,
						Callee: callee, CalleeFile: d.file, Line: lineNo,
					})
				}
			}
			depth += strings.Count(line, "{") - strings.Count(line, "}")
			return true
		})
	}
	return edges
}

// ---- helpers -------------------------------------------------------------

func forEachLine(path string, fn func(string) bool) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		if !fn(sc.Text()) {
			return
		}
	}
}
