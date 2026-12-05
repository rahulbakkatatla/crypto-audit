# crypto-audit architecture

The product answers one question end-to-end:
**"If we must migrate cryptography to post-quantum algorithms, what exactly must change, in what order, and how do we prove it?"**

## Modules

### 1. crypto-audit (CLI agent) — DISCOVER
Runs inside the customer's VPC/CI. Never exfiltrates code — only findings.
- `internal/scanner/java.go` — crypto API usage + algorithm literals + key material
- `internal/scanner/deps.go` — crypto libraries in build files
- `internal/scanner/config.go` — key/cert/secret config references (names only, never values)
- `internal/model/registry.go` — algorithm risk registry (Shor-vulnerable vs safe)

### 2. Contract graph — RELATE
`internal/contract/` — services sharing config-key names share key material:
one signs, the other verifies. Migration order depends on these edges.
v0: shared-config-key edges. v2+: call-graph + endpoint/protocol correlation.

### 3. cbom-server — STORE/QUERY
`internal/server/` — ingest API for crypto-BOMs. FileStore today, Postgres
schema in `db/migrations/` for the deployment build.

### 4. Report — PLAN/PROVE (roadmap)
- Migration planner: topological sort of contract graph → ordered worklist
- Size-impact: signature/key size deltas (RSA 256B → ML-DSA ~2.4KB) vs header/DB limits
- Interop test scaffolds: sign-new/verify-old matrices
- Compliance export: FIPS 203/204/205 mapping, auditor reports

## Data contract
`schema/crypto-bom.schema.json` — the vendor-neutral interchange format.
Everything else is downstream of this artifact.

## Design rules
- stdlib only (v0) — zero-dependency single binary
- scanner never records secret values — key names + placeholder detection only
- every finding carries file:line evidence — no black-box verdicts
