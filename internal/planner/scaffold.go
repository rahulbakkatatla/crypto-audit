package planner

import (
	"fmt"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

// Scaffold renders interop-test scaffolds: for every quantum-vulnerable
// signing/crypto site, the dual-run matrix a migration team must execute
// before flipping algorithms. Turns "inventory" into "verification plan".

func Scaffold(r model.Report) string {
	var b strings.Builder
	b.WriteString("# Migration Interop Test Scaffolds\n\n")
	b.WriteString("_For each crypto site: run sign-old/verify-new AND sign-new/verify-old ")
	b.WriteString("through the dual-run window, then verify size deltas and rollback._\n\n")

	var sites []model.Finding
	for _, s := range r.Scans {
		for _, f := range s.Findings {
			if f.Kind == model.KindAPICall && (f.Risk == model.RiskHigh || f.Risk == model.RiskCritical) {
				sites = append(sites, f)
			}
		}
	}
	if len(sites) == 0 {
		b.WriteString("_no quantum-vulnerable sites — scaffolds not needed_\n")
		return b.String()
	}

	b.WriteString("## Per-site interop matrix\n\n")
	for _, f := range sites {
		name := f.Container
		if name == "" {
			name = f.API
		}
		if name == "" {
			name = f.File
		}
		b.WriteString(fmt.Sprintf("### `%s` — %s (`%s:%d`)\n\n", name, f.Algorithm, f.File, f.Line))
		if f.Replacement != "" {
			b.WriteString(fmt.Sprintf("**Target:** `%s`\n\n", f.Replacement))
		}
		b.WriteString("- [ ] old-algo output verifies under new verifier (staging)\n")
		b.WriteString("- [ ] new-algo output verifies under old verifier (dual-run window)\n")
		b.WriteString("- [ ] size delta vs transport/storage limits (sig 256B→~2.4KB for ML-DSA)\n")
		b.WriteString("- [ ] rollback path: old algorithm still accepted until flag-off\n\n")
	}

	var strong []model.ContractEdge
	for _, e := range r.ContractEdges {
		if e.Confidence == "strong" {
			strong = append(strong, e)
		}
	}
	if len(strong) > 0 {
		b.WriteString("## Coordinated-rollout tests (shared key material)\n\n")
		for _, e := range strong {
			b.WriteString(fmt.Sprintf("### `%s` — services: %s\n\n", e.Key, strings.Join(e.Targets, ", ")))
			b.WriteString("- [ ] deploy dual-verify (accept old+new) on ALL consumers first\n")
			b.WriteString("- [ ] flip issuer to new algorithm; confirm zero consumer rejects\n")
			b.WriteString("- [ ] soak window: monitor for fallback traffic on old algorithm\n")
			b.WriteString("- [ ] retire old algorithm; remove dual-verify\n\n")
		}
	}

	b.WriteString("## Regression gates (CI)\n\n")
	b.WriteString("- [ ] `crypto-audit scan` in pipeline — fail on new HIGH/CRITICAL findings\n")
	b.WriteString("- [ ] TLS floor probe in staging — `crypto-audit probe` rejects TLS<1.2\n")
	b.WriteString("- [ ] BOM diff vs baseline — no new vulnerable algorithms added\n")
	return b.String()
}
