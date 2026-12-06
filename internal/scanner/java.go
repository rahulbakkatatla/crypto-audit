package scanner

import (
	"bufio"
	"os"
	"regexp"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

var (
	// Cipher.getInstance("AES/CBC/PKCS5Padding"), KeyPairGenerator.getInstance("RSA")...
	reGetInstance = regexp.MustCompile(`([A-Za-z]+)\.getInstance\(\s*"([^"]+)"`)
	// algorithm literal kept in a variable: String t = "AES/CBC/PKCS5Padding";
	reStringLit = regexp.MustCompile(`"([^"]{2,80})"`)
	reKeyStore  = regexp.MustCompile(`\bKeyStore\b`)
	reCryptoImp = regexp.MustCompile(`import\s+(javax\.crypto|java\.security|org\.bouncycastle|com\.nimbusds)`)
	// AST-lite: method declaration at line level
	reMethodDecl = regexp.MustCompile(`^\s*(?:@\w+[^\n]*\s+)?(?:(?:public|private|protected|static|final|synchronized|abstract|default|native|strictfp)\s+)*(?:[\w<>\[\].?,\s&@]+?\s+)?(\w+)\s*\([^;{]*\)\s*(?:throws\s+[\w.\s,]+)?\{`)
)

var methodKeywords = map[string]bool{
	"if": true, "for": true, "while": true, "switch": true, "catch": true,
	"return": true, "try": true, "synchronized": true, "new": true, "do": true,
	"else": true, "case": true, "throw": true, "super": true, "this": true,
}

func scanJavaFile(root, path string) []model.Finding {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var findings []model.Finding
	relPath := rel(root, path)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)

	lineNo := 0
	depth := 0
	san := &javaSanitizer{}
	acc := &signatureAcc{}
	var stack []struct {
		name  string
		depth int
	}
	for sc.Scan() {
		lineNo++
		line := sc.Text()
		// structural view for brace/method tracking — strips comments and
		// string contents so "}" inside a literal can't corrupt depth
		structural := san.strip(line)

		// pop methods whose body closed before this line
		for len(stack) > 0 && depth < stack[len(stack)-1].depth {
			stack = stack[:len(stack)-1]
		}

		// AST-lite: detect a method declaration (not a call site — those
		// carry '=' before the paren or a keyword name); multi-line
		// signatures joined by the accumulator
		container := ""
		if name, ok := acc.feed(structural); ok {
			stack = append(stack, struct {
				name  string
				depth int
			}{name, depth + strings.Count(structural, "{")})
		} else if len(stack) == 0 && isInitBlock(structural) {
			stack = append(stack, struct {
				name  string
				depth int
			}{"<init>", depth + strings.Count(structural, "{")})
		}
		if len(stack) > 0 {
			container = stack[len(stack)-1].name
		}

		// 1. X.getInstance("ALGO") — the strongest evidence: the API + algorithm
		getInstanceArgs := map[string]bool{}
		for _, m := range reGetInstance.FindAllStringSubmatch(line, -1) {
			api, alg := m[1], m[2]
			getInstanceArgs[alg] = true
			name, risk, repl, note := model.Classify(alg)
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindAPICall,
				Container: container,
				API: api + ".getInstance", Algorithm: name,
				Evidence: clip(line, 160), Risk: risk,
				Replacement: repl, Note: note,
			})
		}

		// 2. Algorithm literals held in variables ("AES/CBC/PKCS5Padding" passed
		//    to getInstance later via a variable name) — the case that regex 1 misses.
		for _, m := range reStringLit.FindAllStringSubmatch(line, -1) {
			lit := m[1]
			if !model.LooksLikeAlgorithm(lit) || getInstanceArgs[lit] {
				continue
			}
			name, risk, repl, note := model.Classify(lit)
			if name == lit && risk == model.RiskInfo {
				continue // unclassified, skip
			}
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindAPICall,
				Container: container,
				Algorithm: name, Evidence: clip(line, 160),
				Risk: risk, Replacement: repl,
				Note: note + " (algorithm via literal)",
			})
		}

		// 3. KeyStore usage — where cert/key stores get loaded
		if reKeyStore.MatchString(line) {
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindAPICall,
				Container: container,
				API: "KeyStore", Algorithm: "keystore",
				Evidence: clip(line, 160), Risk: model.RiskInfo,
				Note: "key store usage - contains keys/certs needing migration inventory",
			})
		}

		// update brace depth AFTER all checks on this line
		depth += strings.Count(structural, "{") - strings.Count(structural, "}")
	}
	return findings
}
