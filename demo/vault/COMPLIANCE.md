# Post-Quantum Compliance Report

_Generated 2026-12-06 — 1 target(s) scanned_

## Summary

| Framework | Requirement | Status | Items |
|---|---|---|---|
| **NIST SP 800-131A** | SHA-1/DES disallowed today | **VIOLATIONS** | 254 findings |
| **CNSA 2.0** | RSA/ECC/DH → migrate by ~2030-2033 | **MIGRATION REQUIRED** | 470 findings |
| **FIPS 203/204/205** | adopt ML-KEM/ML-DSA/SLH-DSA | NOT ADOPTED | 470 sites need upgrade |
| Baseline | already quantum-safe | OK | 1640 findings |

## Violations — disallowed today (NIST SP 800-131A / RFC 8996)

| Algorithm | Count | Sample locations |
|---|---|---|
| AWS access key | 31 | `builtin/credential/aws/backend_test.go:501`, `builtin/credential/aws/path_login.go:1961`, `builtin/credential/aws/path_login_test.go:476` |
| DES/3DES | 6 | `helper/pkcs7/decrypt.go:8`, `decrypt()` helper/pkcs7/decrypt.go:197, `decrypt()` helper/pkcs7/decrypt.go:199 |
| MD5 | 12 | `helper/storagepacker/storagepacker.go:8`, `BucketKey()` helper/storagepacker/storagepacker.go:119, `physical/gcs/gcs.go:8` |
| SHA-1 | 18 | `builtin/credential/cert/backend_test.go:13`, `newMLDSATestCert()` builtin/credential/cert/backend_test.go:4074, `builtin/logical/pki/ocsp/ocsp.go:14` |
| TLS verify off | 7 | `ValidateHTTP01Challenge()` builtin/logical/pki/acme_challenges.go:238, `ValidateTLSALPN01Challenge()` builtin/logical/pki/acme_challenges.go:533, `doAcmeValidationWithGoLibrary()` builtin/logical/pkiext/pkiext_binary/acme_test.go:703 |
| TLS/SSL | 135 | `api/auth/cert/cert_test.go:11`, `api/client.go:10`, `configureTLS()` api/client.go:318 |
| private key | 45 | `api/test-fixtures/keys/pkioutput:47`, `api/test-fixtures/root/pkioutput:46`, `builtin/logical/nomad/backend_test.go:794` |

## Migration required — Shor-vulnerable (CNSA 2.0)

| Algorithm | Count | Sample locations |
|---|---|---|
| DH/DSA | 144 | `builtin/credential/cert/backend_test.go:11`, `TestBackend_RegisteredNonCA_CRL_MLDSA()` builtin/credential/cert/backend_test.go:981, `TestBackend_CertWrites()` builtin/credential/cert/backend_test.go:1355 |
| ECC | 255 | `api/auth/cert/cert_test.go:8`, `createCertificates()` api/auth/cert/cert_test.go:304, `createCertificates()` api/auth/cert/cert_test.go:340 |
| RSA | 71 | `builtin/logical/database/credentials_test.go:9`, `builtin/logical/database/rollback.go:8`, `builtin/logical/database/rollback_test.go:9` |

## Approved replacements (FIPS 203/204/205)

| Vulnerable class | NIST replacement |
|---|---|
| RSA / ECDSA / DSA signatures | ML-DSA-44/65/87 (FIPS 204), SLH-DSA (FIPS 205) |
| RSA / ECDH key exchange | ML-KEM-512/768/1024 (FIPS 203) |
| Symmetric crypto | AES-256 stays (Grover-resistant); SHA-256/384 stays |

_Verification: re-run `crypto-audit scan` after migration — this report should show zero VIOLATIONS and zero MIGRATION REQUIRED._
