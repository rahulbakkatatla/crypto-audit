# Post-Quantum Migration Plan

_Generated 2026-12-06 — 1 target(s) scanned_

## Phase 0 — Fix broken cryptography TODAY

These are vulnerabilities right now, quantum or not.

_none found_

## Phase 1 — Migrate quantum-vulnerable algorithms

Shor-vulnerable asymmetric crypto. Order: upgrade verifiers to accept BOTH old+new, then flip signers, then retire old.

- [ ] `api/src/main/java/io/jsonwebtoken/Jwts.java:304` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/Jwts.java:690` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/Jwts.java:715` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/Jwts.java:740` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/Jwts.java:781` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/Jwts.java:829` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/Jwts.java:878` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/Jwts.java:927` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:65` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:65` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:65` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:70` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:70` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:70` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:75` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:75` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:75` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:80` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:80` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:80` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:85` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:85` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:85` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:90` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:90` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:90` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:97` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:97` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:97` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:104` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:104` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:104` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:111` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:111` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:111` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:283` in `isRsa()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:294` in `isEllipticCurve()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `api/src/main/java/io/jsonwebtoken/SignatureAlgorithm.java:648` in `forSigningKey()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/DefaultEcPublicJwk.java:32` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/DefaultRsaKeyAlgorithm.java:60` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/DefaultRsaKeyAlgorithm.java:64` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/DefaultRsaKeyAlgorithm.java:73` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/DefaultRsaKeyAlgorithm.java:74` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/DefaultRsaKeyAlgorithm.java:76` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/DefaultRsaKeyAlgorithm.java:87` in `getEncryptionKey()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/DefaultRsaKeyAlgorithm.java:109` in `getDecryptionKey()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/DefaultRsaPublicJwk.java:32` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/ECCurve.java:44` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/EcSignatureAlgorithm.java:56` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/EcSignatureAlgorithm.java:56` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/EcSignatureAlgorithm.java:112` in `findByKey()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/EcSignatureAlgorithm.java:112` in `findByKey()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/EcSignatureAlgorithm.java:128` in `EcSignatureAlgorithm()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/EcSignatureAlgorithm.java:253` in `transcodeDERToConcat()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/EcSignatureAlgorithm.java:262` in `transcodeDERToConcat()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/EcSignatureAlgorithm.java:285` in `transcodeDERToConcat()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/EcSignatureAlgorithm.java:307` in `transcodeConcatToDER()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/EcSignatureAlgorithm.java:351` in `concatToDER()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/EcdhKeyAlgorithm.java:59` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/EdSignatureAlgorithm.java:30` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/EdwardsCurve.java:297` in `isEdwards()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/JwkConverter.java:97` in `typeString()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/JwkConverter.java:99` in `typeString()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/KeyPairs.java:34` in `familyPrefix()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/ProvidedPrivateKeyBuilder.java:50` in `doBuild()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/ProvidedPrivateKeyBuilder.java:50` in `doBuild()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RSAOtherPrimeInfoConverter.java:53` in `applyFrom()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaPrivateJwkFactory.java:63` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaPrivateJwkFactory.java:96` in `apply()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaSignatureAlgorithm.java:48` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaSignatureAlgorithm.java:51` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaSignatureAlgorithm.java:52` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaSignatureAlgorithm.java:55` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaSignatureAlgorithm.java:56` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaSignatureAlgorithm.java:57` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaSignatureAlgorithm.java:62` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaSignatureAlgorithm.java:105` in `RsaSignatureAlgorithm()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaSignatureAlgorithm.java:142` in `findByKey()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaSignatureAlgorithm.java:168` in `keyPair()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaSignatureAlgorithm.java:184` in `validateKey()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaSignatureAlgorithm.java:191` in `validateKey()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/RsaSignatureAlgorithm.java:193` in `validateKey()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/StandardKeyAlgorithms.java:36` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/StandardKeyAlgorithms.java:37` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/StandardKeyAlgorithms.java:38` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/StandardKeyAlgorithms.java:39` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/StandardKeyAlgorithms.java:40` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/StandardKeyAlgorithms.java:41` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure (algorithm via literal)

## Phase 3 — Upgrade crypto dependencies

Libraries must support PQ algorithms before code can use them.

- [ ] `jjwt@0.14.0-SNAPSHOT` (`bom/pom.xml`) — JWT library - algorithm support matrix matters for ML-DSA
- [ ] `jjwt@` (`tdjar/pom.xml`) — JWT library - algorithm support matrix matters for ML-DSA

## Phase 2 — Strengthen weak/misused crypto

SHA-1, ECB mode, legacy protocol pins, static IVs.

- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/AbstractAsymmetricJwk.java:34` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered) (algorithm via literal)
- [ ] `impl/src/main/java/io/jsonwebtoken/impl/security/DefaultHashAlgorithm.java:31` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered) (algorithm via literal)

## Phase 4 — Coordinate shared key material

These keys live in multiple services — change one side and the other breaks.

_no strong contract edges_

## Inventory — key/cert stores & config references

**C:\Projects\demo-targets\jjwt**
- keystores: `ES256.crt.pem`, `ES256.pkcs8.pem`, `ES256.pub.pem`, `ES384.crt.pem`, `ES384.pkcs8.pem`, `ES384.pub.pem`, `ES512.crt.pem`, `ES512.pkcs8.pem`, `ES512.pub.pem`, `Ed25519.crt.pem`, `Ed25519.pkcs8.pem`, `Ed25519.pub.pem`, `Ed448.crt.pem`, `Ed448.pkcs8.pem`, `Ed448.pub.pem`, `PS256.crt.pem`, `PS256.pkcs8.pem`, `PS256.pub.pem`, `PS384.crt.pem`, `PS384.pkcs8.pem`, `PS384.pub.pem`, `PS512.crt.pem`, `PS512.pkcs8.pem`, `PS512.pub.pem`, `RS256.crt.pem`, `RS256.pkcs8.pem`, `RS256.pub.pem`, `RS384.crt.pem`, `RS384.pkcs8.pem`, `RS384.pub.pem`, `RS512.crt.pem`, `RS512.pkcs8.pem`, `RS512.pub.pem`, `X25519.crt.pem`, `X25519.pkcs8.pem`, `X25519.pub.pem`, `X448.crt.pem`, `X448.pkcs8.pem`, `X448.pub.pem`
- config keys: `develocity-access-key`, `develocity-access-key`

## Phase 5 — Verify

- [ ] Interop matrix: sign-new/verify-old and sign-old/verify-new pass in staging
- [ ] Size regression: JWT/cert sizes vs header/DB limits (RSA sig 256B -> ML-DSA ~2.4KB)
- [ ] Re-run `crypto-audit` — HIGH/CRITICAL findings should reach zero
- [ ] CI gate: fail builds that reintroduce vulnerable algorithms
