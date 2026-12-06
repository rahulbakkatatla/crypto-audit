package scanner

import (
	"bufio"
	"os"
	"regexp"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

var (
	rePEMBlock   = regexp.MustCompile(`-----BEGIN\s+[A-Z0-9 ]*PRIVATE KEY`)
	reAWSKeyLike = regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)
)

// scanKeyMaterial finds key material embedded in ANY text file — language-
// agnostic by design. A private key pasted into a Python file or committed
// to .env is the same incident as one in Java source.
func scanKeyMaterial(root, path string) []model.Finding {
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

		if m := rePEMBlock.FindString(line); m != "" {
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindKeyMaterial,
				Algorithm: "private key", Evidence: m + " -----",
				Risk: model.RiskCritical,
				Note: "inline private key material in source - move to secrets manager",
			})
		}
		if reAWSKeyLike.MatchString(line) {
			findings = append(findings, model.Finding{
				File: relPath, Line: lineNo, Kind: model.KindKeyMaterial,
				Algorithm: "AWS access key", Evidence: "AKIA... (masked)",
				Risk: model.RiskCritical,
				Note: "AWS access key id committed in source - rotate immediately",
			})
		}
	}
	return findings
}
