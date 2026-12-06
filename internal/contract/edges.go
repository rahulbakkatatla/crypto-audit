// Package contract builds the first slice of the sign/verify contract graph:
// services that reference the same config/secret key probably share key
// material — i.e., one signs and the other verifies.
package contract

import (
	"fmt"
	"regexp"
	"sort"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

// strongKey = names that carry actual crypto material or protocol identity.
var strongKey = regexp.MustCompile(`(?i)(jwt|private.?key|signing|cert|cipher|tls.?key|keystore|truststore|client.?secret|api.?key|hmac|webhook.?secret)`)

// infraKey = k8s/helm plumbing that mentions secrets but carries no crypto
// contract — noise the report should rank last, not amplify.
var infraKey = regexp.MustCompile(`(?i)(imagepull|providerclass|role.?arn|_?path$|mount|^secrets?$|^key$|^password$|secretname|secretkeyref|envfrom)`)

const (
	confStrong = "strong"          // crypto-material key shared across services
	confShared = "shared-config-key" // plausible contract, needs human check
	confInfra  = "infra-noise"       // orchestration plumbing, not a crypto contract
)

func classifyKey(key string) string {
	switch {
	case infraKey.MatchString(key):
		return confInfra
	case strongKey.MatchString(key):
		return confStrong
	default:
		return confShared
	}
}

var confRank = map[string]int{confStrong: 0, confShared: 1, confInfra: 2}

// BuildEdges finds canonical config keys referenced by 2+ scan targets.
func BuildEdges(scans []model.ScanResult) []model.ContractEdge {
	byKey := map[string]map[string]bool{}
	keyDisplay := map[string]string{}

	for _, s := range scans {
		for _, ref := range s.ConfigRefs {
			if ref.Placeholder {
				continue // placeholder values aren't real contract carriers
			}
			if byKey[ref.Canonical] == nil {
				byKey[ref.Canonical] = map[string]bool{}
			}
			byKey[ref.Canonical][s.Target] = true
			keyDisplay[ref.Canonical] = ref.Key
		}
	}

	var edges []model.ContractEdge
	for canonical, targets := range byKey {
		if len(targets) < 2 {
			continue
		}
		var ts []string
		for t := range targets {
			ts = append(ts, t)
		}
		sort.Strings(ts)
		conf := classifyKey(keyDisplay[canonical])
		note := fmt.Sprintf("'%s' referenced by %d services - probable shared key material; migration must be coordinated",
			keyDisplay[canonical], len(ts))
		if conf == confInfra {
			note = fmt.Sprintf("'%s' shared by %d services but looks like infra plumbing, not crypto material",
				keyDisplay[canonical], len(ts))
		}
		edges = append(edges, model.ContractEdge{
			Key:        keyDisplay[canonical],
			Targets:    ts,
			Confidence: conf,
			Note:       note,
		})
	}
	sort.Slice(edges, func(i, j int) bool {
		if confRank[edges[i].Confidence] != confRank[edges[j].Confidence] {
			return confRank[edges[i].Confidence] < confRank[edges[j].Confidence]
		}
		return edges[i].Key < edges[j].Key
	})
	return edges
}
