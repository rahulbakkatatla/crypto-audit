package report

import (
	"fmt"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

// Gate evaluates a crypto-BOM against a risk threshold for CI regression
// gating. With a baseline BOM, only NEW violations fail the build — lets
// teams adopt the gate without fixing existing debt first.

type GateResult struct {
	Violations []model.Finding `json:"violations"` // findings at/above threshold
	New        []model.Finding `json:"new"`        // violations absent from baseline
	Passed     bool            `json:"passed"`
	Threshold  string          `json:"threshold"`
}

var riskRank = map[model.Risk]int{
	model.RiskInfo: 0, model.RiskLow: 1, model.RiskMedium: 2,
	model.RiskHigh: 3, model.RiskCritical: 4,
}

func riskAtLeast(f model.Finding, min model.Risk) bool {
	return riskRank[f.Risk] >= riskRank[min]
}

func findingKey(f model.Finding) string {
	return f.File + "|" + f.API + "|" + f.Algorithm + "|" + f.Container
}

// ParseThreshold maps a CLI threshold name to a risk level.
func ParseThreshold(s string) (model.Risk, error) {
	switch strings.ToLower(s) {
	case "low":
		return model.RiskLow, nil
	case "medium":
		return model.RiskMedium, nil
	case "high":
		return model.RiskHigh, nil
	case "critical":
		return model.RiskCritical, nil
	}
	return "", fmt.Errorf("unknown threshold %q (want low|medium|high|critical)", s)
}

// Gate evaluates rep at threshold; baseline (may be empty Report) exempts
// findings already known — the "don't let it get worse" CI mode.
func Gate(rep model.Report, threshold model.Risk, baseline model.Report) GateResult {
	res := GateResult{Threshold: string(threshold), Passed: true}
	known := map[string]bool{}
	for _, s := range baseline.Scans {
		for _, f := range s.Findings {
			known[findingKey(f)] = true
		}
	}
	for _, s := range rep.Scans {
		for _, f := range s.Findings {
			if !riskAtLeast(f, threshold) {
				continue
			}
			res.Violations = append(res.Violations, f)
			if !known[findingKey(f)] {
				res.New = append(res.New, f)
			}
		}
	}
	// no baseline -> any violation fails; with baseline -> only new ones fail
	if len(baseline.Scans) == 0 {
		res.Passed = len(res.Violations) == 0
	} else {
		res.Passed = len(res.New) == 0
	}
	return res
}

// FormatGate renders the gate result for CI logs.
func FormatGate(res GateResult) string {
	var b strings.Builder
	if res.Passed {
		fmt.Fprintf(&b, "GATE PASSED — no new findings at >= %s\n", res.Threshold)
	} else {
		fmt.Fprintf(&b, "GATE FAILED — %d finding(s) at >= %s", len(res.New), res.Threshold)
		if len(res.Violations) > len(res.New) {
			fmt.Fprintf(&b, " (%d total including baselined)", len(res.Violations))
		}
		b.WriteString("\n\n")
		list := res.New
		if len(list) == 0 {
			list = res.Violations
		}
		for _, f := range list {
			loc := fmt.Sprintf("%s:%d", f.File, f.Line)
			if f.Container != "" {
				loc += " in " + f.Container + "()"
			}
			fmt.Fprintf(&b, "  [%s] %s — %s\n", f.Risk, loc, f.Algorithm)
		}
	}
	return b.String()
}
