<div align="center">

# crypto-audit

**Find every lock before the deadline.**

Post-quantum cryptography migration platform — discover → relate → plan → prove

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.24+-00ADD8.svg?logo=go&logoColor=white)](https://go.dev)
[![GitHub stars](https://img.shields.io/github/stars/rahulbakkatatla/crypto-audit)](https://github.com/rahulbakkatatla/crypto-audit/stargazers)
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-lightgrey)]()
[![CI](https://github.com/rahulbakkatatla/crypto-audit/actions/workflows/ci.yml/badge.svg)](https://github.com/rahulbakkatatla/crypto-audit/actions)

</div>

<p align="center">
<img src="docs/assets/crypto-audit-pipeline.png" width="880" alt="crypto-audit pipeline: scan, probe, plan, comply, gate">
</p>

---

## The problem

Quantum computers running Shor's algorithm will break **RSA, ECC, and Diffie-Hellman**.
NIST has published the replacement standards (FIPS 203/204/205 — ML-KEM, ML-DSA,
SLH-DSA), and governments have set migration deadlines around **2030**.

But the migration is a *coordination problem disguised as a crypto problem*:
most organizations can't answer the basic questions —

- Where is all our cryptography? (code, dependencies, configs, certs, live endpoints)
- If we change this signature, what breaks? (who verifies it, where does the key live)
- In what order do we migrate, and what do we migrate *to*?

`crypto-audit` answers all three.

## What it does

| Command | Purpose |
|---|---|
| `crypto-audit scan` | Multi-language source scan → **crypto-BOM** (JSON) + interactive **HTML report** |
| `crypto-audit probe` | Live TLS probe — accepted version floor→ceiling, cipher, cert signature algorithm |
| `crypto-audit plan` | Generates an ordered `MIGRATION_PLAN.md` worklist from a crypto-BOM |
| `crypto-audit comply` | Compliance mapping — NIST SP 800-131A, CNSA 2.0, FIPS 203/204/205 → `COMPLIANCE.md` |
| `crypto-audit scaffold` | Interop test plan — per-site dual-run matrix → `MIGRATION_TESTS.md` |
| `crypto-audit gate` | CI regression gate — exit 1 on findings ≥ threshold, baseline-aware |
| `cbom-server` | Ingest/query API — collects crypto-BOMs from many repos, CI, or agents |

**Detection coverage**

- **Languages:** Java, Python, JavaScript/TypeScript, Go (rule packs)
- **Dependencies:** Maven, Gradle, `package.json`, `requirements.txt`, `Pipfile`,
  `pyproject.toml`, `go.mod`, `go.sum`, vendored trees — with a crypto-library registry
- **Key material:** `.jks` / `.p12` / `.pem` / `.key` files, inline
  `BEGIN PRIVATE KEY` blocks, AWS access-key IDs — in *any* file type
- **Config keys:** `jwtPrivateKey:`, keystore paths, cipher strings in YAML/JSON/env
  (names only — **values are never collected**)
- **Context:** enclosing method per finding (AST-lite), call-graph edges
  (who calls the signing code), contract edges (shared key material across
  repos), and **finding context labels** — `source` / `test` / `fixture` /
  `example` / `generated` so placeholders don't inflate production counts

## Risk model

| Level | Meaning | Examples |
|---|---|---|
| 🔴 CRITICAL | Broken today | MD5, DES, TLS1.0 floor, hardcoded private keys |
| 🟠 HIGH | Shor-vulnerable | RSA, ECC, DH/DSA — must migrate by ~2030 |
| 🟡 MEDIUM | Weak or misuse | SHA-1, AES-CBC/ECB patterns |
| 🟢 LOW/INFO | Quantum-safe or context | AES-256, SHA-256, TLS1.3 |

## Install

```bash
git clone https://github.com/rahulbakkatatla/crypto-audit.git
cd crypto-audit
go build -o crypto-audit ./cmd/crypto-audit   # single static binary, zero dependencies
```

## How a team uses this

**Day 1 — get the map.** Scan your repo and open `report.html` in a browser.
Every crypto call gets file:line, the enclosing method, a risk level, and its
post-quantum replacement. The JSON (`crypto-bom.json`) is the same data in a
schema'd format ([spec](schema/crypto-bom.schema.json)) for tooling.

**Day 2 — share the worklist.** `plan` turns the BOM into `MIGRATION_PLAN.md` —
a phased markdown checklist (broken-today → quantum-vulnerable → deps → shared
keys → verify). Paste items into JIRA/tickets as-is.

**Week 1 — stop the bleeding.** Put `gate` in your CI so no *new* vulnerable
crypto gets merged — even before you fix the existing debt. Baseline once,
then the gate only fails on new findings:

```yaml
# .github/workflows/crypto-audit.yml — drop into YOUR repo
name: crypto-audit
on: [pull_request]
jobs:
  audit:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: "1.24" }
      - run: go install github.com/rahulbakkatatla/crypto-audit/cmd/crypto-audit@v0.3.0
      - run: crypto-audit scan -target . -out bom.json
      - run: crypto-audit gate -in bom.json -max-risk high -baseline baseline-bom.json
```

**Quarterly — prove it to auditors.** `comply` emits `COMPLIANCE.md` mapping
findings to NIST SP 800-131A, CNSA 2.0, and FIPS 203/204/205 — the document a
security review actually asks for. `scaffold` emits the interop test matrix
your QA team runs during the migration.

**Live endpoints** — point `probe` at your domains to check the deployed
truth: which TLS versions are still accepted, which weak ciphers and
RSA-key-exchange suites your load balancers negotiate, and whether cert
chains validate.

## Usage

```bash
# Scan a repo → crypto-BOM + HTML report
./crypto-audit scan -target /path/to/repo -out crypto-bom.json -html report.html

# Multi-repo scan → also derives contract edges (shared key/config material)
./crypto-audit scan -target svc-a,svc-b,svc-c -out bom.json -html report.html

# Probe live endpoints → TLS floor/ceiling, cipher, cert signature
./crypto-audit probe -host github.com:443,google.com:443

# Cipher-suite sweep — which weak/RSA-key-exchange suites are still accepted
./crypto-audit probe -host github.com:443 -ciphers

# STARTTLS endpoints (mail servers etc.)
./crypto-audit probe -host smtp.gmail.com:587 -starttls smtp

# Generate an ordered migration worklist
./crypto-audit plan -in crypto-bom.json -out MIGRATION_PLAN.md

# Gate in CI — fail the build on new vulnerable crypto
./crypto-audit gate -in crypto-bom.json -max-risk high                    # any HIGH+ fails
./crypto-audit gate -in crypto-bom.json -max-risk high -baseline main.json # only NEW findings fail

# Run the ingest API (collect reports from CI / agents)
go run ./cmd/cbom-server -addr :8080 &
curl -X POST localhost:8080/v1/scans -d @crypto-bom.json
```

## Demo — real output, real targets

<p align="center">
<img src="docs/assets/crypto-audit-card.png" width="880" alt="crypto-audit probe results — TLS 1.0 still accepted on major endpoints">
</p>

Scanning [`hashicorp/vault`](https://github.com/hashicorp/vault) — the secrets
management platform itself:

```
2,440 findings — CRITICAL:101  HIGH:470  MEDIUM:153  LOW:190  INFO:1512
context-aware: 1,108 production-source vs 1,271 test / 47 fixture
private keys + AWS key IDs found (test fixtures), ECC x494, RSA x71,
DES/3DES, MD5, TLS-verify-off sites
84,691 call edges — true who-calls-the-crypto-code map, AST-derived
```

Scanning [`jwtk/jjwt`](https://github.com/jwtk/jjwt) — the JWT library itself:

```
165 findings — HIGH:88  MEDIUM:2  LOW:33  INFO:40
vulnerable algorithms: RSA (54x), ECC (31x), DH/DSA, SHA-1
3,163 call edges
```

Probing live endpoints — *actual output, verified against real cert chains*:

```
google.com:443      accepts=TLS1.0→1.3   risk=CRITICAL — TLS1.0 floor still accepted
cloudflare.com:443  accepts=TLS1.0→1.3   risk=CRITICAL — TLS1.0 floor still accepted
github.com:443      accepts=TLS1.2,1.3   cert-sig=ECDSA  rsa-kx-suites=3  → HIGH
api.stripe.com:443  accepts=TLS1.2,1.3   cert-sig=RSA    rsa-kx-suites=4  → HIGH
amazon.com:443      accepts=TLS1.2,1.3   cert-sig=RSA    rsa-kx-suites=3  → HIGH
```

> Even the biggest names haven't finished migrating. That's the gap this tool maps.

Full artifacts in [`demo/`](demo/): [`demo/vault/`](demo/vault/) and
[`demo/jjwt/`](demo/jjwt/) each hold `crypto-bom.json` · `report.html` ·
`MIGRATION_PLAN.md` (+ `COMPLIANCE.md` for vault); `probe-output.txt` holds the
live-endpoint data — all from public repos/hosts.

## Architecture

```
┌─────────────┐   ┌──────────────┐   ┌────────────────┐   ┌─────────────┐
│   SCANNER   │──▶│  CRYPTO-BOM  │──▶│  CONTRACT+CALL │──▶│  REPORTS    │
│ rules + AST │   │  (schema'd)  │   │  GRAPH EDGES   │   │ HTML · JSON │
└─────────────┘   └──────────────┘   └────────────────┘   └──────┬──────┘
       │                                                         │
       │              ┌──────────────┐   ┌────────────────┐      ▼
       └─────────────▶│  TLS PROBE   │──▶│    PLANNER     │──▶ cbom-server
                      │ (ground truth)│  │ ordered worklist│    (HTTP API)
                      └──────────────┘   └────────────────┘
```

- [`schema/crypto-bom.schema.json`](schema/crypto-bom.schema.json) — vendor-neutral
  crypto-BOM format
- [`db/migrations/`](db/migrations/) — Postgres schema for the platform tier
- [`docs/architecture.md`](docs/architecture.md) — design deep-dive

## Roadmap

- [x] **v0** — Java scanning, crypto-BOM, HTML report, contract edges
- [x] **v0.5** — Python/JS/Go packs, key-material scan, all-ecosystem deps,
      call-graph-lite, TLS floor probe, migration planner
- [x] **v1** — real Go AST via `go/parser` (stdlib): crypto imports + calls with
      enclosing function, `tls.Config` literal analysis, true call-graph edges;
      hardened Java structural parser (comment/string-aware brace tracking)
- [x] **v1.5** — structural call graphs for **all** languages: Java (class-aware
      type resolution — `var.method()` resolves to the right declaring class),
      Python (indentation-scoped), JS/TS (functions, arrows, class methods);
      containers on every finding; comment/string-aware parsing throughout
- [x] **v2** — cipher-suite sweep (weak + RSA-key-exchange detection),
      STARTTLS probing (smtp/imap/pop3/ftp), compliance export
      (NIST SP 800-131A / CNSA 2.0 / FIPS 203-205), interop test scaffolds,
      multi-line Java signature parsing
- [x] **v2.5** — parser edge-case hardening: Java generics bounds (`<T extends A & B>`),
      init-block scopes, JS generators/private/object methods; `probe -verify`
      cert-chain validation
- [ ] **future** — tree-sitter WASM grammars: needs a wasm runtime dep +
      compiled grammar blobs; deferred deliberately (zero-dep brand)
- [x] **v3** — CI regression gate (`crypto-audit gate`): threshold + baseline
      modes, exit codes for pipelines — "don't let vulnerable crypto creep back in"

## Contributing

Issues and PRs welcome. The scanner is stdlib-only Go — `go build ./...`,
`go test ./...`, zero dependency hell. Good first contributions: rule packs for
more languages, crypto-library registry entries, report improvements.

## License

[Apache-2.0](LICENSE) — free for commercial use, modification, and distribution.
Patent grant included. See the file for details.
