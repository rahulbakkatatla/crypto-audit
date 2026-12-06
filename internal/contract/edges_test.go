package contract

import (
	"testing"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

func ref(key string, placeholder bool) model.ConfigRef {
	return model.ConfigRef{Key: key, Canonical: key, Placeholder: placeholder}
}

func TestEdgesRankStrongAboveInfra(t *testing.T) {
	scans := []model.ScanResult{
		{Target: "svcA", ConfigRefs: []model.ConfigRef{
			ref("jwtPrivateKey", false), ref("secrets", false), ref("password", false),
		}},
		{Target: "svcB", ConfigRefs: []model.ConfigRef{
			ref("jwtPrivateKey", false), ref("secrets", false), ref("password", false),
		}},
	}
	edges := BuildEdges(scans)
	if len(edges) == 0 {
		t.Fatal("expected edges")
	}
	if edges[0].Key != "jwtPrivateKey" || edges[0].Confidence != "strong" {
		t.Fatalf("strong edge should rank first, got %+v", edges[0])
	}
	for _, e := range edges {
		if e.Key == "secrets" || e.Key == "password" {
			if e.Confidence != "infra-noise" {
				t.Fatalf("generic key %q should be infra-noise, got %q", e.Key, e.Confidence)
			}
		}
	}
}

func TestPlaceholderKeysProduceNoEdge(t *testing.T) {
	scans := []model.ScanResult{
		{Target: "svcA", ConfigRefs: []model.ConfigRef{ref("jwtPrivateKey", true)}},
		{Target: "svcB", ConfigRefs: []model.ConfigRef{ref("jwtPrivateKey", true)}},
	}
	if edges := BuildEdges(scans); len(edges) != 0 {
		t.Fatalf("placeholder-only keys must not form edges, got %+v", edges)
	}
}
