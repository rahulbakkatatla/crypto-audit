package scanner

import (
	"bufio"
	"os"
	"regexp"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

var (
	// hashlib.md5(), hashlib.sha1(), hashlib.new("md5")
	rePyHashlib  = regexp.MustCompile(`hashlib\.(md5|sha1|sha256|sha384|sha512|blake2\w*)\s*\(`)
	rePyHashNew  = regexp.MustCompile(`hashlib\.new\(\s*['"](\w+)['"]`)
	// PyCryptodome: AES.new, DES.new, DES3.new, ARC4.new, Blowfish.new, RSA.generate, ECC.generate, DSA.generate
	rePyCrypto   = regexp.MustCompile(`\b(AES|DES|DES3|ARC4|Blowfish|Salsa20|ChaCha20)\.new\(`)
	rePyKeyGen   = regexp.MustCompile(`\b(RSA|ECC|DSA|ed25519|Ed25519)\.generate(_private_key)?\(`)
	// cryptography lib primitives
	rePyHazmat   = regexp.MustCompile(`\b(rsa\.generate_private_key|ec\.generate_private_key|dsa\.generate_private_key|ed25519\.\w+\.generate|Fernet\s*\()`)
	// TLS versions: ssl.PROTOCOL_TLSv1 / PROTOCOL_SSLv23 / PROTOCOL_TLS_CLIENT
	rePyTLS      = regexp.MustCompile(`ssl\.(PROTOCOL_\w+|wrap_socket|CERT_NONE)`)
	// JWT signing surface
	rePyJWT      = regexp.MustCompile(`\bjwt\.(encode|decode)\s*\(`)
	// crypto imports = dependency signal
	rePyCryptoImp = regexp.MustCompile(`^\s*(?:from|import)\s+(Crypto|Cryptodome|cryptography|nacl|OpenSSL|jwt|ssl|hashlib|bcrypt|argon2)`)
)

func scanPythonFile(root, path string) []model.Finding {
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
	san := &pySanitizer{}
	var stack []pyScope
	for sc.Scan() {
		lineNo++
		line := sc.Text()
		structural := san.strip(line)

		// indentation-scoped container tracking
		if strings.TrimSpace(structural) != "" {
			ind := indentOf(structural)
			if m := rePyDefDecl.FindStringSubmatch(structural); m != nil {
				stack = popPyScope(stack, ind)
				stack = append(stack, pyScope{name: m[2], indent: ind})
			} else if m := rePyClassDecl.FindStringSubmatch(structural); m != nil {
				stack = popPyScope(stack, ind)
				stack = append(stack, pyScope{name: m[2], indent: ind, class: true})
			} else {
				stack = popPyScope(stack, ind)
			}
		}
		container := pyContainer(stack)

		emit := func(alg, api string) {
			name, risk, repl, note := model.Classify(alg)
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindAPICall,
				API: api, Algorithm: name, Evidence: clip(line, 160),
				Container: container, Risk: risk, Replacement: repl, Note: note,
			})
		}

		if m := rePyHashlib.FindStringSubmatch(line); m != nil {
			emit(m[1], "hashlib."+m[1])
		}
		if m := rePyHashNew.FindStringSubmatch(line); m != nil {
			emit(m[1], "hashlib.new")
		}
		if m := rePyCrypto.FindStringSubmatch(line); m != nil {
			emit(m[1], m[1]+".new")
		}
		if m := rePyKeyGen.FindStringSubmatch(line); m != nil {
			emit(m[1], m[1]+".generate")
		}
		if m := rePyHazmat.FindStringSubmatch(line); m != nil {
			emit(m[1], "cryptography:"+m[1])
		}
		if m := rePyTLS.FindStringSubmatch(line); m != nil {
			emit("TLS "+m[1], "ssl."+m[1])
		}
		if rePyJWT.MatchString(line) {
			emit("JWT", "jwt.encode/decode")
		}
		if m := rePyCryptoImp.FindStringSubmatch(line); m != nil {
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
