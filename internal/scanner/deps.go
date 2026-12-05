package scanner

import (
	"os"
	"regexp"

	"quantumready/internal/model"
)

// cryptoLibs maps dependency artifact names to notes. Presence = finding,
// version freshness determines migration readiness.
var cryptoLibs = map[string]string{
	"bcprov":           "BouncyCastle provider - check version supports ML-DSA/ML-KEM (>=1.79)",
	"bcpkix":           "BouncyCastle PKIX/cert handling",
	"bctls":            "BouncyCastle TLS implementation",
	"jjwt":             "JWT library - algorithm support matrix matters for ML-DSA",
	"nimbus-jose-jwt":  "Nimbus JOSE/JWT - signature alg support",
	"java-jwt":         "Auth0 JWT - verify alg coverage",
	"commons-codec":    "codec utilities (not crypto itself, often adjacent)",
	"spring-security":  "framework crypto surface",
	"keycloak":         "OIDC provider - signature verification",
	"google-api-client":"OAuth/JWT handling",
	"jose4j":           "JOSE/JWT library",
}

var (
	rePomDep     = regexp.MustCompile(`<artifactId>([a-zA-Z0-9._-]+)</artifactId>`)
	rePomGroup   = regexp.MustCompile(`<groupId>([a-zA-Z0-9._-]+)</groupId>`)
	rePomVersion = regexp.MustCompile(`<version>([^<]+)</version>`)
	reGradleDep  = regexp.MustCompile(`['"]([a-zA-Z0-9._-]+):([a-zA-Z0-9._-]+):([^'"]+)['"]`)
)

func scanDepsFile(root, path string) []model.Dependency {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	src := string(data)
	relPath := rel(root, path)
	var deps []model.Dependency

	// Gradle-style 'group:artifact:version' coordinates
	for _, m := range reGradleDep.FindAllStringSubmatch(src, -1) {
		note, crypto := cryptoLibs[m[2]]
		deps = append(deps, model.Dependency{
			GroupID: m[1], ArtifactID: m[2], Version: m[3],
			SourceFile: relPath, CryptoRelated: crypto, Note: note,
		})
	}
	if len(deps) > 0 {
		return deps
	}

	// Maven-style: artifactId + nearest version (rough but effective for v0)
	artifacts := rePomDep.FindAllStringSubmatchIndex(src, -1)
	groups := rePomGroup.FindAllStringSubmatchIndex(src, -1)
	versions := rePomVersion.FindAllStringSubmatchIndex(src, -1)

	for i, a := range artifacts {
		art := src[a[2]:a[3]]
		dep := model.Dependency{ArtifactID: art, SourceFile: relPath}
		// nearest preceding groupId, nearest following version
		for j := len(groups) - 1; j >= 0; j-- {
			if groups[j][0] < a[0] {
				dep.GroupID = src[groups[j][2]:groups[j][3]]
				break
			}
		}
		_ = i
		for _, v := range versions {
			if v[0] > a[1] && v[0]-a[1] < 400 {
				dep.Version = src[v[2]:v[3]]
				break
			}
		}
		if note, ok := cryptoLibs[dep.ArtifactID]; ok {
			dep.CryptoRelated = true
			dep.Note = note
		}
		deps = append(deps, dep)
	}
	return deps
}
