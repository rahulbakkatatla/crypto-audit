// Package planner turns a crypto-BOM into an ordered migration worklist.
// Ordering rule: broken-today first, then quantum-vulnerable (verifiers
// before signers), then dependency upgrades, then inventory/audit work.
package planner

import (
	"fmt"
	"sort"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

// Build renders a markdown migration plan from a report.
func Build(r model.Report) string {
	var b strings.Builder
	b.WriteString("# Post-Quantum Migration Plan\n\n")
	b.WriteString(fmt.Sprintf("_Generated %s — %d target(s) scanned_\n\n",
		r.GeneratedAt.Format("2006-01-02"), len(r.Scans)))

	writePhase(&b, "Phase 0 — Fix broken cryptography TODAY",
		"These are vulnerabilities right now, quantum or not.",
		collect(r, model.RiskCritical), itemLine)

	writePhase(&b, "Phase 1 — Migrate quantum-vulnerable algorithms",
		"Shor-vulnerable asymmetric crypto. Order: upgrade verifiers to accept BOTH old+new, then flip signers, then retire old.",
		collect(r, model.RiskHigh), itemLine)

	writeDepsPhase(&b, r)

	writePhase(&b, "Phase 2 — Strengthen weak/misused crypto",
		"SHA-1, ECB mode, legacy protocol pins, static IVs.",
		collect(r, model.RiskMedium), itemLine)

	writeEdgesPhase(&b, r)
	writeInventoryPhase(&b, r)

	b.WriteString("## Phase 5 — Verify\n\n")
	b.WriteString("- [ ] Interop matrix: sign-new/verify-old and sign-old/verify-new pass in staging\n")
	b.WriteString("- [ ] Size regression: JWT/cert sizes vs header/DB limits (RSA sig 256B -> ML-DSA ~2.4KB)\n")
	b.WriteString("- [ ] Re-run `crypto-audit` — HIGH/CRITICAL findings should reach zero\n")
	b.WriteString("- [ ] CI gate: fail builds that reintroduce vulnerable algorithms\n")
	return b.String()
}

func collect(r model.Report, risk model.Risk) []model.Finding {
	var out []model.Finding
	for _, s := range r.Scans {
		for _, f := range s.Findings {
			if f.Risk == risk {
				out = append(out, f)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Line < out[j].Line
	})
	return out
}

func itemLine(f model.Finding) string {
	loc := fmt.Sprintf("`%s:%d`", f.File, f.Line)
	if f.Container != "" {
		loc += fmt.Sprintf(" in `%s()`", f.Container)
	}
	task := fmt.Sprintf("- [ ] %s — **%s**", loc, f.Algorithm)
	if f.Replacement != "" {
		task += fmt.Sprintf(" → `%s`", f.Replacement)
	}
	if f.Note != "" {
		task += "  \n      " + f.Note
	}
	return task
}

func writePhase(b *strings.Builder, title, intro string, items []model.Finding, render func(model.Finding) string) {
	b.WriteString("## " + title + "\n\n" + intro + "\n\n")
	if len(items) == 0 {
		b.WriteString("_none found_\n\n")
		return
	}
	for _, f := range items {
		b.WriteString(render(f) + "\n")
	}
	b.WriteString("\n")
}

func writeDepsPhase(b *strings.Builder, r model.Report) {
	b.WriteString("## Phase 3 — Upgrade crypto dependencies\n\n")
	b.WriteString("Libraries must support PQ algorithms before code can use them.\n\n")
	seen := map[string]bool{}
	any := false
	for _, s := range r.Scans {
		for _, d := range s.Dependencies {
			if !d.CryptoRelated || seen[d.ArtifactID+"@"+d.SourceFile] {
				continue
			}
			seen[d.ArtifactID+"@"+d.SourceFile] = true
			any = true
			b.WriteString(fmt.Sprintf("- [ ] `%s@%s` (`%s`) — %s\n",
				d.ArtifactID, d.Version, d.SourceFile, d.Note))
		}
	}
	if !any {
		b.WriteString("_none found_\n")
	}
	b.WriteString("\n")
}

func writeEdgesPhase(b *strings.Builder, r model.Report) {
	b.WriteString("## Phase 4 — Coordinate shared key material\n\n")
	b.WriteString("These keys live in multiple services — change one side and the other breaks.\n\n")
	var strong []model.ContractEdge
	for _, e := range r.ContractEdges {
		if e.Confidence == "strong" {
			strong = append(strong, e)
		}
	}
	if len(strong) == 0 {
		b.WriteString("_no strong contract edges_\n\n")
		return
	}
	for _, e := range strong {
		b.WriteString(fmt.Sprintf("- [ ] **`%s`** — coordinated rollout across: `%s`\n",
			e.Key, strings.Join(e.Targets, "`, `")))
	}
	b.WriteString("\n")
}

func writeInventoryPhase(b *strings.Builder, r model.Report) {
	b.WriteString("## Inventory — key/cert stores & config references\n\n")
	for _, s := range r.Scans {
		var stores, keys []string
		for _, f := range s.Findings {
			if f.Kind == model.KindKeyStore {
				stores = append(stores, "`"+f.Evidence+"`")
			}
		}
		for _, c := range s.ConfigRefs {
			keys = append(keys, "`"+c.Key+"`")
		}
		if len(stores) == 0 && len(keys) == 0 {
			continue
		}
		b.WriteString("**" + s.Target + "**\n")
		if len(stores) > 0 {
			b.WriteString("- keystores: " + strings.Join(stores, ", ") + "\n")
		}
		if len(keys) > 0 {
			// cap the noise
			if len(keys) > 15 {
				keys = keys[:15]
				keys = append(keys, fmt.Sprintf("_(+%d more)_", len(keys)-15))
			}
			b.WriteString("- config keys: " + strings.Join(keys, ", ") + "\n")
		}
	}
	b.WriteString("\n")
}
