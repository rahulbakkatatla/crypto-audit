package scanner

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

// Real AST analysis for Go source via the stdlib parser — not regex.
// Finds crypto imports, crypto-package calls with enclosing function,
// tls.Config literals, and builds a real who-calls-whom call graph.

// crypto import path leaf -> classification token
var goCryptoLeaf = map[string]string{
	"rsa": "RSA", "ecdsa": "ECDSA", "elliptic": "ECC", "ed25519": "ED25519",
	"dsa": "DSA", "aes": "AES", "des": "DES", "rc4": "RC4",
	"md5": "MD5", "sha1": "SHA-1", "sha256": "SHA-256", "sha512": "SHA-512",
	"tls": "TLS", "x509": "x509", "hmac": "HMAC", "bcrypt": "BCRYPT",
	"pbkdf2": "PBKDF2", "chacha20": "CHACHA20", "curve25519": "CURVE25519",
	"cipher": "cipher", "subtle": "subtle", "ssh": "SSH",
}

var goTLSVer = map[string]string{
	"VersionSSL30": "TLSv1.0", "VersionTLS10": "TLSv1.0",
	"VersionTLS11": "TLSv1.1", "VersionTLS12": "TLSv1.2", "VersionTLS13": "TLSv1.3",
}

// scanGoAST parses every Go file once and returns findings + call edges.
// Files that fail to parse fall back to the regex scanner for findings.
func scanGoAST(root string, goFiles []string) ([]model.Finding, []model.CallEdge) {
	type parsed struct {
		path  string
		f     *ast.File
		fset  *token.FileSet
	}
	var files []parsed
	var findings []model.Finding
	var edges []model.CallEdge
	declIndex := map[string][]string{} // func/method name -> files declaring it

	for _, path := range goFiles {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			findings = append(findings, scanGoFile(root, path)...)
			continue
		}
		p := parsed{path: path, f: f, fset: fset}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok {
				declIndex[fd.Name.Name] = append(declIndex[fd.Name.Name], rel(root, path))
			}
		}
		files = append(files, p)
	}

	seenEdge := map[string]bool{}

	for _, p := range files {
		relPath := rel(root, p.path)
		pos := func(n ast.Node) (line int, evidence string) {
			pp := p.fset.Position(n.Pos())
			return pp.Line, clip(sourceLine(p.path, pp.Line), 160)
		}
		emit := func(n ast.Node, algToken, api, container string) {
			name, risk, repl, note := model.Classify(algToken)
			line, ev := pos(n)
			findings = append(findings, model.Finding{
				File: relPath, Line: line, Kind: model.KindAPICall,
				API: api, Algorithm: name, Evidence: ev, Container: container,
				Risk: risk, Replacement: repl, Note: note,
			})
		}

		// import-level findings + alias -> crypto leaf resolution
		cryptoAlias := map[string]string{} // local name -> leaf
		for _, imp := range p.f.Imports {
			ip := strings.Trim(imp.Path.Value, `"`)
			if !strings.HasPrefix(ip, "crypto/") && !strings.HasPrefix(ip, "golang.org/x/crypto/") {
				continue
			}
			leaf := filepath.Base(ip)
			alias := leaf
			if imp.Name != nil {
				alias = imp.Name.Name
			}
			cryptoAlias[alias] = leaf
			tok := goCryptoLeaf[leaf]
			if tok == "" {
				tok = leaf
			}
			emit(imp, tok, "import "+ip, "")
		}

		// per-function walk: crypto calls, tls.Config literals, call edges
		for _, d := range p.f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			caller := fd.Name.Name
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					sel, ok := x.Fun.(*ast.SelectorExpr)
					if !ok {
						if id, ok := x.Fun.(*ast.Ident); ok {
							addGoEdge(&edges, seenEdge, declIndex, relPath, caller, id.Name, p.fset.Position(x.Pos()).Line)
						}
						break
					}
					// crypto package call: pkg.Func(...)
					if id, ok := sel.X.(*ast.Ident); ok && cryptoAlias[id.Name] != "" {
						leaf := cryptoAlias[id.Name]
						tok := goCryptoLeaf[leaf]
						if tok == "" {
							tok = leaf
						}
						emit(x, tok, leaf+"."+sel.Sel.Name, caller+"()")
					}
					addGoEdge(&edges, seenEdge, declIndex, relPath, caller, sel.Sel.Name, p.fset.Position(x.Pos()).Line)
				case *ast.CompositeLit:
					// tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS10}
					// (also matches aliased imports: tl "crypto/tls" -> tl.Config{})
					sel, ok := x.Type.(*ast.SelectorExpr)
					if !ok || sel.Sel.Name != "Config" {
						break
					}
					if id, ok := sel.X.(*ast.Ident); !ok || cryptoAlias[id.Name] != "tls" {
						break
					}
					for _, elt := range x.Elts {
						kv, ok := elt.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						key, _ := kv.Key.(*ast.Ident)
						switch key.Name {
						case "InsecureSkipVerify":
							if id, ok := kv.Value.(*ast.Ident); ok && id.Name == "true" {
								line, ev := pos(kv)
								findings = append(findings, model.Finding{
									File: relPath, Line: line, Kind: model.KindAPICall,
									API: "tls.Config", Algorithm: "TLS verify off",
									Evidence: ev, Container: caller + "()",
									Risk:    model.RiskCritical,
									Note:    "InsecureSkipVerify:true disables cert verification - MITM exposure today",
								})
							}
						case "MinVersion", "MaxVersion":
							if v, ok := kv.Value.(*ast.SelectorExpr); ok {
								if tok := goTLSVer[v.Sel.Name]; tok != "" {
									emit(kv, tok, "tls.Config "+key.Name, caller+"()")
								}
							}
						}
					}
				}
				return true
			})
		}
	}
	return findings, edges
}

// sourceLine returns line n (1-based) from a file, trimmed. "" on any miss.
func sourceLine(path string, n int) string {
	var out string
	lineNo := 0
	forEachLine(path, func(line string) bool {
		lineNo++
		if lineNo == n {
			out = line
			return false
		}
		return true
	})
	return strings.TrimSpace(out)
}

func addGoEdge(edges *[]model.CallEdge, seen map[string]bool, index map[string][]string,
	file, caller, callee string, line int) {
	if callee == caller {
		return
	}
	decls, ok := index[callee]
	if !ok {
		return
	}
	key := file + "|" + caller + "|" + callee
	if seen[key] {
		return
	}
	seen[key] = true
	*edges = append(*edges, model.CallEdge{
		Caller: caller, CallerFile: file,
		Callee: callee, CalleeFile: decls[0], Line: line,
	})
}
