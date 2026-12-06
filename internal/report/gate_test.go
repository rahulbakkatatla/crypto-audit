package report

import (
	"testing"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

func bomWith(findings ...model.Finding) model.Report {
	return model.Report{Scans: []model.ScanResult{{Findings: findings}}}
}

func f(risk model.Risk, api string) model.Finding {
	return model.Finding{File: "a.java", Line: 1, Kind: model.KindAPICall,
		API: api, Algorithm: "RSA", Risk: risk}
}

func TestGateThreshold(t *testing.T) {
	rep := bomWith(f(model.RiskHigh, "x.sign"), f(model.RiskLow, "hash"))
	res := Gate(rep, model.RiskHigh, model.Report{})
	if res.Passed || len(res.Violations) != 1 {
		t.Fatalf("expected fail with 1 violation, got %+v", res)
	}
	res = Gate(rep, model.RiskCritical, model.Report{})
	if !res.Passed {
		t.Fatal("HIGH finding should pass CRITICAL threshold")
	}
}

func TestGateBaseline(t *testing.T) {
	rep := bomWith(f(model.RiskHigh, "x.sign"))
	base := bomWith(f(model.RiskHigh, "x.sign"))
	res := Gate(rep, model.RiskHigh, base)
	if !res.Passed || len(res.New) != 0 {
		t.Fatalf("baselined finding should pass, got %+v", res)
	}
	// a new violation on top of the baseline fails
	rep2 := bomWith(f(model.RiskHigh, "x.sign"), f(model.RiskHigh, "y.sign"))
	res = Gate(rep2, model.RiskHigh, base)
	if res.Passed || len(res.New) != 1 {
		t.Fatalf("new finding should fail, got %+v", res)
	}
}
