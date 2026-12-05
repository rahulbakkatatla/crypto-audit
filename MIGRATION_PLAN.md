# Post-Quantum Migration Plan

_Generated 2026-12-06 — 2 target(s) scanned_

## Phase 0 — Fix broken cryptography TODAY

These are vulnerabilities right now, quantum or not.

_none found_

## Phase 1 — Migrate quantum-vulnerable algorithms

Shor-vulnerable asymmetric crypto. Order: upgrade verifiers to accept BOTH old+new, then flip signers, then retire old.

- [ ] `src/main/java/com/entreda/portal/utils/GenerateKeys.java:29` in `GenerateKeys()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `src/main/java/com/entreda/portal/utils/GenerateKeys.java:105` in `getPrivate()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `src/main/java/com/entreda/portal/utils/GenerateKeys.java:121` in `getPublic()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `src/main/java/com/entreda/portal/utils/JWTUtils.java:51` in `signJWT()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `src/main/java/com/entreda/portal/utils/JWTUtils.java:77` in `getPrivateKey()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `src/main/java/com/entreda/portal/utils/JWTUtilsNGP.java:49` in `getPrivateKey()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `src/main/java/com/entreda/portal/utils/JWTUtilsNGP.java:81` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure

## Phase 3 — Upgrade crypto dependencies

Libraries must support PQ algorithms before code can use them.

- [ ] `commons-codec@1.17.1` (`pom.xml`) — codec utilities (not crypto itself, often adjacent)
- [ ] `jjwt@0.7.0` (`pom.xml`) — JWT library - algorithm support matrix matters for ML-DSA
- [ ] `google-api-client@1.22.0` (`pom.xml`) — OAuth/JWT handling

## Phase 2 — Strengthen weak/misused crypto

SHA-1, ECB mode, legacy protocol pins, static IVs.

_none found_

## Phase 4 — Coordinate shared key material

These keys live in multiple services — change one side and the other breaks.

- [ ] **`jwtPrivateKey`** — coordinated rollout across: `C:\Projects\cyber-helm-configs`, `C:\Projects\webauth-validator`

## Inventory — key/cert stores & config references

**C:\Projects\webauth-validator**
- keystores: `device.key`, `entreda.keystore.jks`, `localhost.keystore.p12`, `rootCA.key`, `rootCA.pem`
- config keys: `secrets`, `secrets`, `password`, `tenantBypassKeyMapping`, `jwtPrivateKey`, `ajv-keywords`, `path-key`, `fs-monkey`, `no-var-keyword`, `object-literal-sort-keys`, `generatekeys.sh`, `secrets`, `secrets_read_role_arn`, `password`, `tenantBypassKeyMapping`, _(+0 more)_
**C:\Projects\cyber-helm-configs**
- config keys: `imagePullSecrets`, `secretProviderClass`, `secretObjects`, `key`, `imagePullSecrets`, `secrets`, `secrets_path`, `secrets_read_role_arn`, `es-password`, `hmac-key`, `secrets`, `secrets_read_role_arn`, `es-password`, `hmac-key`, `secrets`, _(+0 more)_

## Phase 5 — Verify

- [ ] Interop matrix: sign-new/verify-old and sign-old/verify-new pass in staging
- [ ] Size regression: JWT/cert sizes vs header/DB limits (RSA sig 256B -> ML-DSA ~2.4KB)
- [ ] Re-run `crypto-audit` — HIGH/CRITICAL findings should reach zero
- [ ] CI gate: fail builds that reintroduce vulnerable algorithms
