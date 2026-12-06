package report

import (
	"fmt"
	"sort"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

// ComplianceMarkdown maps findings onto the frameworks auditors ask about:
// CNSA 2.0 (quantum-vulnerable asymmetric crypto), NIST SP 800-131A
// (deprecated/ disallowed algorithms), and FIPS 203/204/205 (the approved
// post-quantum replacements). Auditable — every claim cites file:line.

func ComplianceMarkdown(r model.Report) string {
	var b strings.Builder
	b.WriteString("# Post-Quantum Compliance Report\n\n")
	b.WriteString(fmt.Sprintf("_Generated %s — %d target(s) scanned_\n\n",
		r.GeneratedAt.Format("2006-01-02"), len(r.Scans)))

	var broken, shor, weak, ok []model.Finding
	for _, s := range r.Scans {
		for _, f := range s.Findings {
			if f.Kind != model.KindAPICall && f.Kind != model.KindKeyMaterial {
				continue
			}
			switch f.Risk {
			case model.RiskCritical:
				broken = append(broken, f)
			case model.RiskHigh:
				shor = append(shor, f)
			case model.RiskMedium:
				weak = append(weak, f)
			default:
				ok = append(ok, f)
			}
		}
	}

	b.WriteString("## Summary\n\n")
	b.WriteString("| Framework | Requirement | Status | Items |\n|---|---|---|---|\n")
	b.WriteString(fmt.Sprintf("| **NIST SP 800-131A** | SHA-1/DES disallowed today | %s | %d findings |\n",
		status(len(broken)+len(weak) > 0, "VIOLATIONS", "COMPLIANT"), len(broken)+len(weak)))
	b.WriteString(fmt.Sprintf("| **CNSA 2.0** | RSA/ECC/DH → migrate by ~2030-2033 | %s | %d findings |\n",
		status(len(shor) > 0, "MIGRATION REQUIRED", "COMPLIANT"), len(shor)))
	b.WriteString(fmt.Sprintf("| **FIPS 203/204/205** | adopt ML-KEM/ML-DSA/SLH-DSA | NOT ADOPTED | %d sites need upgrade |\n", len(shor)))
	b.WriteString(fmt.Sprintf("| Baseline | already quantum-safe | OK | %d findings |\n\n", len(ok)))

	writeTable(&b, "## Violations — disallowed today (NIST SP 800-131A / RFC 8996)", append(broken, weak...))
	writeTable(&b, "## Migration required — Shor-vulnerable (CNSA 2.0)", shor)

	b.WriteString("## Approved replacements (FIPS 203/204/205)\n\n")
	b.WriteString("| Vulnerable class | NIST replacement |\n|---|---|\n")
	b.WriteString("| RSA / ECDSA / DSA signatures | ML-DSA-44/65/87 (FIPS 204), SLH-DSA (FIPS 205) |\n")
	b.WriteString("| RSA / ECDH key exchange | ML-KEM-512/768/1024 (FIPS 203) |\n")
	b.WriteString("| Symmetric crypto | AES-256 stays (Grover-resistant); SHA-256/384 stays |\n\n")

	b.WriteString("_Verification: re-run `crypto-audit scan` after migration — this report should show zero VIOLATIONS and zero MIGRATION REQUIRED._\n")
	return b.String()
}

func status(bad bool, fail, pass string) string {
	if bad {
		return "**" + fail + "**"
	}
	return pass
}

func writeTable(b *strings.Builder, title string, items []model.Finding) {
	b.WriteString(title + "\n\n")
	if len(items) == 0 {
		b.WriteString("_none_\n\n")
		return
	}
	// group by algorithm: count + up to 3 sample locations
	type grp struct {
		n      int
		risk   model.Risk
		sample []string
	}
	groups := map[string]*grp{}
	var order []string
	for _, f := range items {
		g, ok := groups[f.Algorithm]
		if !ok {
			g = &grp{risk: f.Risk}
			groups[f.Algorithm] = g
			order = append(order, f.Algorithm)
		}
		g.n++
		loc := fmt.Sprintf("`%s:%d`", f.File, f.Line)
		if f.Container != "" {
			loc = fmt.Sprintf("`%s` %s:%d", f.Container, f.File, f.Line)
		}
		if len(g.sample) < 3 {
			g.sample = append(g.sample, loc)
		}
	}
	sort.Strings(order)
	b.WriteString("| Algorithm | Count | Sample locations |\n|---|---|---|\n")
	for _, a := range order {
		g := groups[a]
		b.WriteString(fmt.Sprintf("| %s | %d | %s |\n", a, g.n, strings.Join(g.sample, ", ")))
	}
	b.WriteString("\n")
}
