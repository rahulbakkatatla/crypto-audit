# Contributing to crypto-audit

Thanks for your interest. This project aims to be the reference open-source
scanner for post-quantum crypto migration — contributions of every size help.

## Setup

```bash
git clone https://github.com/rahulbakkatatla/crypto-audit.git
cd crypto-audit
go build ./...   # stdlib only — zero dependencies to install
go test ./...
```

## Ways to contribute

**Rule packs** (`internal/scanner/`): add detection for more languages or
crypto APIs. Each language is one file + one dispatch line in `scanner.go`.
Pattern: match a crypto API call → `model.Classify` → emit a `model.Finding`
with file, line, enclosing container, and evidence.

**Crypto-library registry** (`internal/model/registry.go`): add dependency
names from any ecosystem (npm/pip/maven/go) so dep-scanning flags them.

**Reports** (`internal/report/`): HTML report improvements — filtering,
graphs, export formats.

**Probe** (`internal/probe/`): TLS probing features — STARTTLS protocols,
cipher-preference order, cert-chain validation.

**Planner** (`internal/planner/`): smarter migration ordering, per-algorithm
replacement recommendations, size-impact flags.

## Good first issues

- New language rule pack (C#, Ruby, Rust, Kotlin)
- More crypto-library registry entries
- Unit tests for untested packages (`probe`, `planner`, `report`)
- HTML report: client-side risk filtering

## Guidelines

- Stdlib only — no external dependencies (it's a feature, not a limitation)
- `go vet ./...` and `go test ./...` must pass
- Never collect secret *values* — key names and file locations only
- Commit messages: imperative mood, say why not just what

## Recognition

Contributors are listed in GitHub's contributor graph and credited in release
notes. The project is Apache-2.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE).
