// Package scanner walks a source tree and produces a crypto-BOM ScanResult.
package scanner

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

const ToolVersion = "0.1.0"

var skipDirs = map[string]bool{
	".git": true, ".idea": true, ".claude": true, "node_modules": true,
	"target": true, "build": true, "dist": true, "vendor": true,
	"worktrees": true, "__pycache__": true, ".gradle": true,
}

var keystoreExts = map[string]bool{
	".jks": true, ".p12": true, ".pfx": true, ".keystore": true,
	".pem": true, ".crt": true, ".cer": true, ".key": true,
}

var configExts = map[string]bool{
	".yml": true, ".yaml": true, ".properties": true,
	".json": true, ".env": true, ".conf": true, ".toml": true,
}

// ScanTarget walks root and collects all crypto findings.
func ScanTarget(root string) (model.ScanResult, error) {
	res := model.ScanResult{
		Target:       filepath.Clean(root),
		ToolVersion:  ToolVersion,
		Findings:     []model.Finding{},
		Dependencies: []model.Dependency{},
		ConfigRefs:   []model.ConfigRef{},
	}
	res.StartedAt = now()

	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		res.Summary = summarize(res)
		return res, fmt.Errorf("scan target %q: not a readable directory", root)
	}

	var javaFiles, goFiles, pyFiles, jsFiles []string

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries, keep scanning
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return fs.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		base := strings.ToLower(filepath.Base(path))

		switch {
		case keystoreExts[ext]:
			res.Findings = append(res.Findings, model.Finding{
				File: rel(root, path), Line: 0, Kind: model.KindKeyStore,
				Algorithm: "key/cert store", Evidence: filepath.Base(path),
				Risk: model.RiskInfo,
				Note: "key/certificate material on disk - inventory and rotation target",
			})
		case ext == ".java" || ext == ".kt" || ext == ".kts" || ext == ".scala":
			// Kotlin/Scala share the JVM crypto API surface (getInstance,
			// KeyStore, keystores) — Java rules apply; containers/call graph
			// stay Java-only (Kotlin `fun` decls aren't indexed yet)
			if ext == ".java" {
				javaFiles = append(javaFiles, path)
			}
			res.Findings = append(res.Findings, scanJavaFile(root, path)...)
		case ext == ".py":
			pyFiles = append(pyFiles, path)
			res.Findings = append(res.Findings, scanPythonFile(root, path)...)
		case ext == ".js" || ext == ".ts" || ext == ".jsx" || ext == ".tsx" || ext == ".mjs" || ext == ".cjs":
			jsFiles = append(jsFiles, path)
			res.Findings = append(res.Findings, scanJSFile(root, path)...)
		case ext == ".go":
			goFiles = append(goFiles, path)
		case base == "pom.xml" || ext == ".gradle" || base == "build.gradle" || base == "build.gradle.kts" ||
			base == "package.json" || base == "requirements.txt" || base == "pipfile" ||
			base == "pyproject.toml" || base == "go.mod" || base == "go.sum" ||
			base == "modules.txt":
			res.Dependencies = append(res.Dependencies, scanDepsFile(root, path)...)
		case configExts[ext]:
			refs, findings := scanConfigFile(root, path)
			res.ConfigRefs = append(res.ConfigRefs, refs...)
			res.Findings = append(res.Findings, findings...)
		}

		// key material detection is language-agnostic — a PEM block in a
		// .py/.js/.env file is just as dangerous as in .java
		if !keystoreExts[ext] && isTextSource(path) {
			res.Findings = append(res.Findings, scanKeyMaterial(root, path)...)
		}
		return nil
	})

	res.ConfigRefs = dedupeRefs(res.ConfigRefs)
	res.CallEdges = buildJavaCallGraph(root, javaFiles)
	goFindings, goEdges := scanGoAST(root, goFiles)
	res.Findings = append(res.Findings, goFindings...)
	res.CallEdges = append(res.CallEdges, goEdges...)
	res.CallEdges = append(res.CallEdges, buildPythonCallGraph(root, pyFiles)...)
	res.CallEdges = append(res.CallEdges, buildJSCallGraph(root, jsFiles)...)
	for i := range res.Findings {
		res.Findings[i].Context = fileContext(res.Findings[i].File)
	}

	res.Summary = summarize(res)
	return res, err
}

// fileContext classifies where a finding lives — placeholders in test
// fixtures are different signal than production crypto calls.
func fileContext(relPath string) string {
	p := strings.ToLower(strings.ReplaceAll(relPath, "\\", "/"))
	base := filepath.Base(p)
	switch {
	case strings.Contains(p, "testdata/"), strings.Contains(p, "test-fixtures/"),
		strings.Contains(p, "fixtures/"), strings.Contains(p, "fixture/"):
		return "fixture"
	case strings.HasSuffix(base, "_test.go"), strings.HasSuffix(base, "_test.py"),
		strings.HasPrefix(base, "test_"), strings.HasSuffix(base, ".test.js"),
		strings.HasSuffix(base, ".test.ts"), strings.HasSuffix(base, ".spec.js"),
		strings.HasSuffix(base, ".spec.ts"), strings.HasSuffix(base, "test.java"),
		strings.HasSuffix(base, "tests.java"),
		strings.Contains(p, "/test/"), strings.Contains(p, "/tests/"),
		strings.HasPrefix(p, "test/"), strings.HasPrefix(p, "tests/"),
		strings.Contains(p, "__tests__/"), strings.Contains(p, "/spec/"):
		return "test"
	case strings.Contains(p, "example"), strings.Contains(p, "/demo/"),
		strings.Contains(p, "sample"), strings.Contains(p, "tutorial"):
		return "example"
	case strings.HasSuffix(base, ".md"), strings.Contains(p, "/docs/"),
		strings.Contains(p, "/doc/"):
		return "docs"
	case strings.HasSuffix(base, ".pb.go"), strings.Contains(base, "_generated"),
		strings.HasPrefix(base, "zz_"), strings.Contains(base, ".gen."):
		return "generated"
	}
	return "source"
}

func summarize(res model.ScanResult) model.Summary {
	s := model.Summary{ByRisk: map[model.Risk]int{}, ByKind: map[model.Kind]int{},
		ByContext: map[string]int{}}
	seen := map[string]bool{}
	for _, f := range res.Findings {
		s.Total++
		s.ByRisk[f.Risk]++
		s.ByKind[f.Kind]++
		ctx := f.Context
		if ctx == "" {
			ctx = "source"
		}
		s.ByContext[ctx]++
		if (f.Risk == model.RiskCritical || f.Risk == model.RiskHigh || f.Risk == model.RiskMedium) && !seen[f.Algorithm] {
			seen[f.Algorithm] = true
			s.VulnerableAlgorithms = append(s.VulnerableAlgorithms, f.Algorithm)
		}
	}
	for _, d := range res.Dependencies {
		if d.CryptoRelated {
			s.Total++
		}
	}
	return s
}

// isTextSource reports whether a file is worth scanning for key material —
// any plausible text/source file, skipped for binaries and junk dirs.
func isTextSource(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".exe", ".dll", ".jar", ".class", ".png", ".jpg", ".jpeg", ".gif",
		".zip", ".gz", ".tar", ".ico", ".woff", ".woff2", ".ttf", ".pdf",
		".mp4", ".mp3", ".so", ".dylib", ".bin", ".lock":
		return false
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() > 2*1024*1024 { // skip >2MB blobs
		return false
	}
	return true
}

func dedupeRefs(refs []model.ConfigRef) []model.ConfigRef {
	seen := map[string]bool{}
	out := refs[:0]
	for _, r := range refs {
		k := r.File + "|" + r.Key
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, r)
	}
	return out
}

func rel(root, path string) string {
	r, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(r)
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}
