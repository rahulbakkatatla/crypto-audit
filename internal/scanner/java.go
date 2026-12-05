package scanner

import (
	"bufio"
	"os"
	"regexp"

	"quantumready/internal/model"
)

var (
	// Cipher.getInstance("AES/CBC/PKCS5Padding"), KeyPairGenerator.getInstance("RSA")...
	reGetInstance = regexp.MustCompile(`([A-Za-z]+)\.getInstance\(\s*"([^"]+)"`)
	// algorithm literal kept in a variable: String t = "AES/CBC/PKCS5Padding";
	reStringLit = regexp.MustCompile(`"([^"]{2,80})"`)
	rePEMBlock  = regexp.MustCompile(`BEGIN\s+[A-Z ]*PRIVATE KEY`)
	reKeyStore  = regexp.MustCompile(`\bKeyStore\b`)
	reCryptoImp = regexp.MustCompile(`import\s+(javax\.crypto|java\.security|org\.bouncycastle|com\.nimbusds)`)
)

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
	for sc.Scan() {
		lineNo++
		line := sc.Text()

		// 1. X.getInstance("ALGO") — the strongest evidence: the API + algorithm
		getInstanceArgs := map[string]bool{}
		for _, m := range reGetInstance.FindAllStringSubmatch(line, -1) {
			api, alg := m[1], m[2]
			getInstanceArgs[alg] = true
			name, risk, repl, note := model.Classify(alg)
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindAPICall,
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
				Algorithm: name, Evidence: clip(line, 160),
				Risk: risk, Replacement: repl,
				Note: note + " (algorithm via literal)",
			})
		}

		// 3. Inline private key material
		if rePEMBlock.MatchString(line) {
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindKeyMaterial,
				Algorithm: "private key", Evidence: clip(line, 80),
				Risk: model.RiskCritical,
				Note: "inline private key material in source - move to secrets manager",
			})
		}

		// 4. KeyStore usage — where cert/key stores get loaded
		if reKeyStore.MatchString(line) {
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindAPICall,
				API: "KeyStore", Algorithm: "keystore",
				Evidence: clip(line, 160), Risk: model.RiskInfo,
				Note: "key store usage - contains keys/certs needing migration inventory",
			})
		}
	}
	return findings
}
