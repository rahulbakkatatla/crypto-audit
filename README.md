# crypto-audit

Post-quantum crypto migration platform — **discover → relate → plan → prove**.

Quantum computers will break RSA/ECC. Deadlines (NIST FIPS 203/204/205, CNSA 2.0)
force every enterprise to migrate — but nobody knows *where their crypto is*.
We find it, map who verifies whom, and order the migration.

## Quickstart

```bash
# scan a repo -> crypto-BOM + HTML report
go run ./cmd/crypto-audit scan -target /path/to/repo -out crypto-bom.json -html report.html

# multi-repo scan -> also derives contract edges (shared key/config material)
go run ./cmd/crypto-audit scan -target svc-a,svc-b,svc-c -out bom.json -html report.html

# live TLS check: accepted floor/ceiling, cipher, cert signature algorithm
go run ./cmd/crypto-audit probe -host github.com:443,google.com:443

# ordered migration worklist from a crypto-BOM
go run ./cmd/crypto-audit plan -in crypto-bom.json -out MIGRATION_PLAN.md

# run the ingest API and submit reports
go run ./cmd/cbom-server -addr :8080 &
curl -X POST localhost:8080/v1/scans -d @crypto-bom.json
```

## Demo — scanning a real OSS repo

Scanning [`jwtk/jjwt`](https://github.com/jwtk/jjwt) (the JWT library itself):

```
165 findings — HIGH:88  MEDIUM:2  LOW:33  INFO:40
vulnerable algorithms: RSA (54x), ECC (31x), DH/DSA, SHA-1
3223 call edges (who-calls-whom across the codebase)
```

Probing live endpoints (real output):

```
google.com:443    accepts=TLS1.0,TLS1.1,TLS1.2,TLS1.3   cert-sig=ECDSA-SHA256
                  risk=CRITICAL — TLS1.0 floor still accepted
github.com:443    accepts=TLS1.2,TLS1.3                cert-sig=ECDSA-SHA256
                  risk=HIGH — ECC cert signature is quantum-vulnerable
api.stripe.com:443 accepts=TLS1.2,TLS1.3               cert-sig=SHA256-RSA
                  risk=HIGH — RSA cert signature is quantum-vulnerable
```

Full artifacts in [`demo/`](demo/): `crypto-bom.json`, `report.html`,
`MIGRATION_PLAN.md`, `probe-output.txt` — all from public repos/hosts.


## What it finds

| Finding kind | Examples |
|---|---|
| api_call | `Cipher.getInstance("AES/CBC/PKCS5Padding")`, `Signature.getInstance("SHA256withRSA")` |
| dependency | BouncyCastle, jjwt, nimbus-jose versions |
| config_key | `jwtPrivateKey:`, keystore paths (names only — never values) |
| keystore_file | `.jks`, `.p12`, `.pem` |
| key_material | inline `BEGIN PRIVATE KEY` blocks |

Risk = post-quantum urgency: **CRITICAL** (broken today) → **HIGH** (Shor-vulnerable) →
**MEDIUM** (weak/misuse) → **LOW** (already quantum-safe).

## Roadmap

- [x] v0: Java source + deps + config scanning, crypto-BOM JSON/HTML, contract edges
- [x] v0.5: Python/JS/Go rule packs, language-agnostic key-material scan,
      package.json/requirements/go.mod/go.sum deps, AST-lite enclosing methods,
      call-graph-lite edges, TLS floor probe, migration planner
- [ ] v1: real tree-sitter AST (multi-language call graphs)
- [ ] v2: TLS floor probing hardening (cipher-preference order, STARTTLS)
- [ ] v3: interop test scaffolds + compliance export + CI regression gate

## License

Apache-2.0 (scanner/SDK) — see LICENSE.
