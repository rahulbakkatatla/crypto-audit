package scanner

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

// cryptoLibs maps dependency artifact names to notes. Presence = finding,
// version freshness determines migration readiness.
var cryptoLibs = map[string]string{
	// Java/JVM
	"bcprov":            "BouncyCastle provider - check version supports ML-DSA/ML-KEM (>=1.79)",
	"bcpkix":            "BouncyCastle PKIX/cert handling",
	"bctls":             "BouncyCastle TLS implementation",
	"jjwt":              "JWT library - algorithm support matrix matters for ML-DSA",
	"nimbus-jose-jwt":   "Nimbus JOSE/JWT - signature alg support",
	"java-jwt":          "Auth0 JWT - verify alg coverage",
	"commons-codec":     "codec utilities (not crypto itself, often adjacent)",
	"spring-security":   "framework crypto surface",
	"keycloak":          "OIDC provider - signature verification",
	"google-api-client": "OAuth/JWT handling",
	"jose4j":            "JOSE/JWT library",
	// JS/TS
	"jsonwebtoken": "JWT library - HS/RS alg matrix; ML-DSA needs library support",
	"jose":         "JOSE library - modern, likely first to support PQ algs",
	"node-forge":   "RSA/EC primitives",
	"crypto-js":    "deprecated crypto lib - recommend node:crypto migration",
	"jsrsasign":    "RSA/ECDSA signing",
	"openpgp":      "OpenPGP implementation - PQ roadmap active upstream",
	"bcrypt":       "password hashing - quantum-safe, keep",
	// Python
	"pycryptodome":  "PyCryptodome - RSA/ECC prim migration needed",
	"cryptography":  "pyca/cryptography - PQ support landing in recent releases",
	"pyjwt":         "JWT - alg matrix depends on cryptography",
	"pynacl":        "libsodium bindings - ed25519 is quantum-vulnerable",
	"passlib":       "password hashing - quantum-safe",
	"pyopenssl":     "TLS bindings",
	"m2crypto":      "OpenSSL bindings",
	"paramiko":      "SSH - RSA/ECDSA key exchange",
	// Go
	"golang.org/x/crypto": "extended crypto - ssh/acme/bcrypt surface",
	"dgrijalva/jwt-go":    "DEPRECATED jwt lib - unmaintained, migrate to golang-jwt",
	"golang-jwt/jwt":      "JWT - alg matrix",
	"lestrrat-go/jwx":     "JOSE implementation",
	"glauth":              "LDAP/crypto surface",
}

var (
	rePomDep     = regexp.MustCompile(`<artifactId>([a-zA-Z0-9._-]+)</artifactId>`)
	rePomGroup   = regexp.MustCompile(`<groupId>([a-zA-Z0-9._-]+)</groupId>`)
	rePomVersion = regexp.MustCompile(`<version>([^<]+)</version>`)
	reGradleDep  = regexp.MustCompile(`['"]([a-zA-Z0-9._-]+):([a-zA-Z0-9._-]+):([^'"]+)['"]`)
	// package.json dependencies: "name": "^1.2.3"
	rePkgJSONDep = regexp.MustCompile(`"([a-zA-Z0-9._/@-]+)"\s*:\s*"[~^>=\s]*([0-9][0-9a-zA-Z.\-]*)"`)
	// requirements.txt / Pipfile: name==1.2.3 or name>=1.2.3 or name = "==1.2.3"
	rePyDep      = regexp.MustCompile(`^\s*([a-zA-Z0-9._-]+)\s*(?:={2,3}|>=|<=|~=|\[)`)
	rePyDepVer   = regexp.MustCompile(`^\s*[a-zA-Z0-9._-]+\s*={2,3}\s*([0-9][0-9a-zA-Z.\-]*)`)
	// go.mod requires: module v1.2.3  (also matches go.sum lines)
	reGoModDep = regexp.MustCompile(`^\s*([a-zA-Z0-9._/~@-]+)\s+(v[0-9][0-9a-zA-Z.\-]*)`)
	// vendor/modules.txt: "# module v1.2.3"
	reVendorDep = regexp.MustCompile(`^#\s+([a-zA-Z0-9._/~@-]+)\s+(v[0-9][0-9a-zA-Z.\-]*)`)
)

func scanDepsFile(root, path string) []model.Dependency {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	src := string(data)
	relPath := rel(root, path)
	base := strings.ToLower(filepath.Base(path))

	switch {
	case base == "package.json":
		return parsePackageJSON(src, relPath)
	case base == "requirements.txt" || base == "pipfile" || base == "pyproject.toml":
		return parsePyDeps(src, relPath)
	case base == "go.mod":
		return parseGoMod(src, relPath)
	case base == "go.sum" || base == "modules.txt":
		return parseGoSum(src, relPath)
	}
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

func parsePackageJSON(src, relPath string) []model.Dependency {
	var deps []model.Dependency
	for _, m := range rePkgJSONDep.FindAllStringSubmatch(src, -1) {
		name := m[1]
		if note, ok := cryptoLibs[name]; ok {
			deps = append(deps, model.Dependency{
				ArtifactID: name, Version: m[2], SourceFile: relPath,
				CryptoRelated: true, Note: note,
			})
		}
	}
	return deps
}

func parsePyDeps(src, relPath string) []model.Dependency {
	var deps []model.Dependency
	for _, line := range strings.Split(src, "\n") {
		m := rePyDep.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		name := strings.ToLower(m[1])
		note, ok := cryptoLibs[name]
		if !ok {
			continue
		}
		ver := ""
		if v := rePyDepVer.FindStringSubmatch(line); v != nil {
			ver = v[1]
		}
		deps = append(deps, model.Dependency{
			ArtifactID: name, Version: ver, SourceFile: relPath,
			CryptoRelated: true, Note: note,
		})
	}
	return deps
}

func parseGoMod(src, relPath string) []model.Dependency {
	var deps []model.Dependency
	for _, line := range strings.Split(src, "\n") {
		m := reGoModDep.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		// cryptoLibs lookup by full module path first, then leaf name
		name := m[1]
		note, ok := cryptoLibs[name]
		if !ok {
			leaf := name[strings.LastIndex(name, "/")+1:]
			note, ok = cryptoLibs[leaf]
		}
		if !ok {
			continue
		}
		deps = append(deps, model.Dependency{
			GroupID: "", ArtifactID: name, Version: m[2], SourceFile: relPath,
			CryptoRelated: true, Note: note,
		})
	}
	return deps
}

// parseGoSum handles go.sum (module v1.2.3 h1:...) and vendor/modules.txt
// (# module v1.2.3) — both give version-pinned dependency evidence.
func parseGoSum(src, relPath string) []model.Dependency {
	var deps []model.Dependency
	seen := map[string]bool{}
	for _, line := range strings.Split(src, "\n") {
		m := reGoModDep.FindStringSubmatch(line)
		if m == nil {
			m = reVendorDep.FindStringSubmatch(line)
		}
		if m == nil {
			continue
		}
		name, ver := m[1], m[2]
		note, ok := cryptoLibs[name]
		if !ok {
			leaf := name[strings.LastIndex(name, "/")+1:]
			note, ok = cryptoLibs[leaf]
		}
		if !ok || seen[name] {
			continue
		}
		seen[name] = true
		deps = append(deps, model.Dependency{
			ArtifactID: name, Version: ver, SourceFile: relPath,
			CryptoRelated: true, Note: note,
		})
	}
	return deps
}
