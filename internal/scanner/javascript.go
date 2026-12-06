package scanner

import (
	"bufio"
	"os"
	"regexp"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

var (
	// crypto.createHash('md5') / createHmac / createCipheriv('des-cbc')
	reJSCreate  = regexp.MustCompile(`crypto\.(createHash|createHmac|createSign|createVerify|createCipheriv|createDecipheriv|createECDH)\s*\(\s*['"]([\w-]+)['"]`)
	// crypto.generateKeyPair(Sync)('rsa'|'ec'|'ed25519')
	reJSKeyPair = regexp.MustCompile(`crypto\.generateKeyPair(Sync)?\s*\(\s*['"](\w+)['"]`)
	// CryptoJS.AES.encrypt / CryptoJS.MD5 / CryptoJS.DES
	reCryptoJS  = regexp.MustCompile(`CryptoJS\.(AES|DES|TripleDES|MD5|SHA1|SHA256|SHA512|RC4|Rabbit)\b`)
	// jwt.sign / jwt.verify (jsonwebtoken)
	reJSJWT     = regexp.MustCompile(`\bjwt\.(sign|verify|decode)\s*\(`)
	// TLS options: secureProtocol, minVersion, rejectUnauthorized:false = big finding
	reJSTLSOff  = regexp.MustCompile(`rejectUnauthorized\s*:\s*false`)
	reJSTLSVer  = regexp.MustCompile(`(secureProtocol|minVersion|maxVersion)\s*[:=]\s*['"](\w+)['"]`)
	// crypto imports = dependency signal
	reJSCryptoImp = regexp.MustCompile(`(?:require\(|from)\s*['"](crypto|node:crypto|jsonwebtoken|jose|node-forge|bcrypt|crypto-js|jsrsasign|openpgp)['"]`)
)

func scanJSFile(root, path string) []model.Finding {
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
	san := &jsSanitizer{}
	var stack []jsScope
	for sc.Scan() {
		lineNo++
		line := sc.Text()
		structural := san.strip(line)

		// brace-scoped container tracking
		for len(stack) > 0 && depth < stack[len(stack)-1].depth {
			stack = stack[:len(stack)-1]
		}
		if m := reJSClassDecl.FindStringSubmatch(structural); m != nil {
			stack = append(stack, jsScope{name: m[1], depth: depth + strings.Count(structural, "{"), class: true})
		} else if name := jsDeclName(structural); name != "" {
			stack = append(stack, jsScope{name: name, depth: depth + strings.Count(structural, "{")})
		}
		container := jsContainer(stack)
		depth += strings.Count(structural, "{") - strings.Count(structural, "}")

		emit := func(alg, api string) {
			name, risk, repl, note := model.Classify(alg)
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindAPICall,
				API: api, Algorithm: name, Evidence: clip(line, 160),
				Container: container, Risk: risk, Replacement: repl, Note: note,
			})
		}

		if m := reJSCreate.FindStringSubmatch(line); m != nil {
			emit(m[2], "crypto."+m[1])
		}
		if m := reJSKeyPair.FindStringSubmatch(line); m != nil {
			emit(m[2], "crypto.generateKeyPair")
		}
		if m := reCryptoJS.FindStringSubmatch(line); m != nil {
			emit(m[1], "CryptoJS."+m[1])
		}
		if reJSJWT.MatchString(line) {
			emit("JWT", "jsonwebtoken")
		}
		if reJSTLSOff.MatchString(line) {
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindAPICall,
				API: "tls options", Algorithm: "TLS verify off",
				Evidence: clip(line, 160), Risk: model.RiskCritical,
				Note: "rejectUnauthorized:false disables certificate verification - MITM exposure today",
			})
		}
		if m := reJSTLSVer.FindStringSubmatch(line); m != nil {
			emit("TLS "+m[2], "tls "+m[1])
		}
		if m := reJSCryptoImp.FindStringSubmatch(line); m != nil {
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindDependency,
				Algorithm: "crypto lib import", Evidence: clip(line, 120),
				Risk: model.RiskInfo,
				Note: "crypto library in use: " + m[1],
			})
		}
	}
	return findings
}
