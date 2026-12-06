package scanner

import (
	"bufio"
	"os"
	"regexp"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

var (
	// stdlib crypto imports: "crypto/rsa", "crypto/md5", "crypto/tls" ...
	reGoCryptoImp = regexp.MustCompile(`"(crypto/(rsa|ecdsa|elliptic|aes|des|rc4|md5|sha1|sha256|sha512|tls|x509|ed25519|cipher|hmac|subtle)|golang\.org/x/crypto/[\w/]+)"`)
	// key generation + usage calls
	reGoKeyGen = regexp.MustCompile(`\b(rsa|ecdsa|ed25519)\.GenerateKey\(`)
	reGoCipher = regexp.MustCompile(`\b(des|tripleDes|rc4|aes)\.New(Cipher)?\(`)
	reGoHash   = regexp.MustCompile(`\b(md5|sha1|sha256|sha512)\.New\(`)
	// the big one: InsecureSkipVerify: true
	reGoInsecure = regexp.MustCompile(`InsecureSkipVerify\s*:\s*true`)
	// tls.Config versions
	reGoTLSVer = regexp.MustCompile(`(MinVersion|MaxVersion)\s*:\s*tls\.Version(TLS\d+)`)
)

func scanGoFile(root, path string) []model.Finding {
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
	for sc.Scan() {
		lineNo++
		line := sc.Text()

		emit := func(alg, api string) {
			name, risk, repl, note := model.Classify(alg)
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindAPICall,
				API: api, Algorithm: name, Evidence: clip(line, 160),
				Risk: risk, Replacement: repl, Note: note,
			})
		}

		if m := reGoCryptoImp.FindStringSubmatch(line); m != nil {
			// e.g. "crypto/rsa" -> classify the leaf token
			leaf := m[2]
			if leaf == "" {
				leaf = m[1]
			}
			emit(leaf, "import "+m[1])
		}
		if m := reGoKeyGen.FindStringSubmatch(line); m != nil {
			emit(m[1], m[1]+".GenerateKey")
		}
		if m := reGoCipher.FindStringSubmatch(line); m != nil {
			emit(m[1], m[1]+".New")
		}
		if m := reGoHash.FindStringSubmatch(line); m != nil {
			emit(m[1], m[1]+".New")
		}
		if reGoInsecure.MatchString(line) {
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindAPICall,
				API: "tls.Config", Algorithm: "TLS verify off",
				Evidence: clip(line, 160), Risk: model.RiskCritical,
				Note: "InsecureSkipVerify:true disables cert verification - MITM exposure today",
			})
		}
		if m := reGoTLSVer.FindStringSubmatch(line); m != nil {
			emit("TLS "+m[2], "tls.Config "+m[1])
		}
	}
	return findings
}
