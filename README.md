# quantum-ready

Post-quantum crypto migration platform — **discover → relate → plan → prove**.

Quantum computers will break RSA/ECC. Deadlines (NIST FIPS 203/204/205, CNSA 2.0)
force every enterprise to migrate — but nobody knows *where their crypto is*.
We find it, map who verifies whom, and order the migration.

## Quickstart

```bash
# scan a repo -> crypto-BOM + HTML report
go run ./cmd/qrscan scan -target /path/to/repo -out crypto-bom.json -html report.html

# multi-repo scan -> also derives contract edges (shared key/config material)
go run ./cmd/qrscan scan -target svc-a,svc-b,svc-c -out bom.json -html report.html

# run the ingest API and submit reports
go run ./cmd/qrserver -addr :8080 &
curl -X POST localhost:8080/v1/scans -d @crypto-bom.json
curl localhost:8080/v1/scans
```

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
- [ ] v1: tree-sitter AST for Java + call-graph edges (who calls the signer)
- [ ] v2: multi-language (JS/TS, Python, Go), TLS runtime probing
- [ ] v3: migration planner (ordered worklist, size-impact flags, ticket generation)
- [ ] v4: interop test scaffolds + compliance export + CI regression gate

## License

Apache-2.0 (scanner/SDK) — see LICENSE.
