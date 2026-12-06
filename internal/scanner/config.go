package scanner

import (
	"bufio"
	"os"
	"regexp"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

var (
	reKeyLine     = regexp.MustCompile(`^\s*['"]?([A-Za-z0-9_.\-]+)['"]?\s*[:=]\s*(.*)$`)
	reCryptoKey   = regexp.MustCompile(`(?i)(priv|key|secret|cipher|cert|ssl|tls|keystore|truststore|password|credential|signing)`)
	rePlaceholder = regexp.MustCompile(`(?i)^\s*['"]?(test|changeme|change_me|todo|xxx+|placeholder|dummy|default|none|null)?\s*['"]?\s*$`)
	reFileRef     = regexp.MustCompile(`(?i)\.(jks|p12|pfx|pem|crt|cer|key)\b`)
)

func canonicalize(key string) string {
	k := strings.ToLower(key)
	k = strings.ReplaceAll(k, "_", "")
	k = strings.ReplaceAll(k, "-", "")
	k = strings.ReplaceAll(k, ".", "")
	return k
}

func scanConfigFile(root, path string) ([]model.ConfigRef, []model.Finding) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil
	}
	defer f.Close()

	relPath := rel(root, path)
	var refs []model.ConfigRef
	var findings []model.Finding

	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := sc.Text()
		m := reKeyLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		key, val := m[1], strings.TrimSpace(m[2])
		if !reCryptoKey.MatchString(key) {
			// also flag references to key/cert files in values
			if reFileRef.MatchString(val) {
				findings = append(findings, model.Finding{
					File: relPath, Line: lineNo, Kind: model.KindConfigKey,
					Algorithm: "key/cert file ref", Evidence: clip(line, 120),
					Risk: model.RiskInfo,
					Note: "config points at key/certificate file - migration touches this",
				})
			}
			continue
		}

		placeholder := rePlaceholder.MatchString(val) || val == "" || strings.EqualFold(val, "\"\"") || strings.EqualFold(val, "''")
		refs = append(refs, model.ConfigRef{
			File: relPath, Line: lineNo, Key: key,
			Canonical: canonicalize(key), Placeholder: placeholder,
		})
	}
	return refs, findings
}
