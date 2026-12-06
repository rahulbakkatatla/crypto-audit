# Post-Quantum Migration Plan

_Generated 2026-12-06 — 1 target(s) scanned_

## Phase 0 — Fix broken cryptography TODAY

These are vulnerabilities right now, quantum or not.

- [ ] `api/test-fixtures/keys/pkioutput:47` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `api/test-fixtures/root/pkioutput:46` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/credential/aws/backend_test.go:501` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/credential/aws/path_login.go:1961` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/credential/aws/path_login_test.go:476` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/credential/aws/path_login_test.go:486` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/credential/aws/path_login_test.go:497` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/credential/aws/path_login_test.go:511` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/credential/aws/path_login_test.go:522` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/credential/aws/path_login_test.go:763` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/credential/aws/path_login_test.go:774` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/credential/aws/path_login_test.go:971` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/credential/aws/path_login_test.go:978` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/credential/aws/path_login_test.go:985` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/logical/database/backend_test.go:539` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/logical/database/backend_test.go:552` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `builtin/logical/nomad/backend_test.go:794` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/acme_challenges.go:238` in `ValidateHTTP01Challenge()()` — **TLS verify off**  
      InsecureSkipVerify:true disables cert verification - MITM exposure today
- [ ] `builtin/logical/pki/acme_challenges.go:533` in `ValidateTLSALPN01Challenge()()` — **TLS verify off**  
      InsecureSkipVerify:true disables cert verification - MITM exposure today
- [ ] `builtin/logical/pki/backend_test.go:91` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/backend_test.go:5463` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/backend_test.go:5604` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/backend_test.go:6174` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/crl_test.go:1396` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_issue_sign_test.go:800` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_issue_sign_test.go:853` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_issue_sign_test.go:923` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_issue_sign_test.go:1027` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_issue_sign_test.go:1138` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_issue_sign_test.go:1155` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_issue_sign_test.go:1174` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_issue_sign_test.go:1195` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_issue_sign_test.go:1213` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_issue_sign_test.go:1306` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_issue_sign_test.go:1432` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_issue_sign_test.go:1598` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_secure_export_key_test.go:312` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/path_secure_export_key_test.go:314` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pki/storage_migrations_test.go:915` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pkiext/pkcs12_openssl_validator_test.go:148` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pkiext/pkcs12_openssl_validator_test.go:208` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/pkiext/pkiext_binary/acme_test.go:703` in `doAcmeValidationWithGoLibrary()()` — **TLS verify off**  
      InsecureSkipVerify:true disables cert verification - MITM exposure today
- [ ] `builtin/logical/pkiext/pkiext_binary/acme_test.go:966` in `SubtestACMEStepDownNode()()` — **TLS verify off**  
      InsecureSkipVerify:true disables cert verification - MITM exposure today
- [ ] `builtin/logical/ssh/backend_test.go:48` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/ssh/backend_test.go:86` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/ssh/backend_test.go:118` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/ssh/backend_test.go:1050` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/ssh/backend_test.go:1247` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/transit/path_sign_verify_test.go:109` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `builtin/logical/transit/path_sign_verify_test.go:121` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `command/client/agent/testing.go:58` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `command/client/auth/cert/test-fixtures/keys/pkioutput:47` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `command/client/auth/cert/test-fixtures/root/pkioutput:46` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `command/server/healthcheck/pki_enable_acme_issuance.go:152` in `verifyLocalPathUrl()()` — **TLS verify off**  
      InsecureSkipVerify:true disables cert verification - MITM exposure today
- [ ] `helper/pkcs7/decrypt.go:8` — **DES/3DES** → `AES-256-GCM`  
      obsolete block cipher
- [ ] `helper/pkcs7/decrypt.go:197` in `decrypt()()` — **DES/3DES** → `AES-256-GCM`  
      obsolete block cipher
- [ ] `helper/pkcs7/decrypt.go:199` in `decrypt()()` — **DES/3DES** → `AES-256-GCM`  
      obsolete block cipher
- [ ] `helper/pkcs7/decrypt_test.go:53` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `helper/pkcs7/encrypt.go:7` — **DES/3DES** → `AES-256-GCM`  
      obsolete block cipher
- [ ] `helper/pkcs7/encrypt.go:188` in `encryptDESCBC()()` — **DES/3DES** → `AES-256-GCM`  
      obsolete block cipher
- [ ] `helper/pkcs7/encrypt.go:193` in `encryptDESCBC()()` — **DES/3DES** → `AES-256-GCM`  
      obsolete block cipher
- [ ] `helper/serverconfig/test-fixtures/config3.hcl:49` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `helper/storagepacker/storagepacker.go:8` — **MD5** → `SHA-256+`  
      collision-broken today; not just a quantum issue
- [ ] `helper/storagepacker/storagepacker.go:119` in `BucketKey()()` — **MD5** → `SHA-256+`  
      collision-broken today; not just a quantum issue
- [ ] `helper/testhelpers/fakegcsserver/fake-gcs-server.go:57` in `connectGCS()()` — **TLS verify off**  
      InsecureSkipVerify:true disables cert verification - MITM exposure today
- [ ] `internalshared/configutil/kms_test.go:148` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `internalshared/configutil/kms_test.go:155` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `internalshared/configutil/kms_test.go:165` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `internalshared/configutil/kms_test.go:172` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `internalshared/configutil/kms_test.go:328` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `internalshared/configutil/kms_test.go:336` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `physical/gcs/gcs.go:8` — **MD5** → `SHA-256+`  
      collision-broken today; not just a quantum issue
- [ ] `physical/gcs/gcs.go:197` in `Put()()` — **MD5** → `SHA-256+`  
      collision-broken today; not just a quantum issue
- [ ] `physical/raft/raft_test.go:9` — **MD5** → `SHA-256+`  
      collision-broken today; not just a quantum issue
- [ ] `physical/raft/raft_test.go:1118` in `BenchmarkDB_Puts()()` — **MD5** → `SHA-256+`  
      collision-broken today; not just a quantum issue
- [ ] `physical/raft/raft_test.go:1151` in `BenchmarkDB_Snapshot()()` — **MD5** → `SHA-256+`  
      collision-broken today; not just a quantum issue
- [ ] `physical/raft/raft_test.go:1161` in `BenchmarkDB_Snapshot()()` — **MD5** → `SHA-256+`  
      collision-broken today; not just a quantum issue
- [ ] `sdk/helper/ocsp/ocsp_test.go:655` in `getCert()()` — **TLS verify off**  
      InsecureSkipVerify:true disables cert verification - MITM exposure today
- [ ] `ui/tests/acceptance/pki/external/dns-providers-test.js:77` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `ui/tests/acceptance/pki/external/dns-providers-test.js:198` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `ui/tests/acceptance/pki/external/dns-providers-test.js:218` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `ui/tests/acceptance/secrets/backend/aws/aws-configuration-test.js:51` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `ui/tests/helpers/pki/pki-helpers.ts:82` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `ui/tests/integration/components/encoded-data-card-test.js:91` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `ui/tests/integration/components/generate-credentials-database-test.js:58` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `ui/tests/integration/components/generate-credentials-database-test.js:119` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `ui/tests/integration/components/kmip/details-credentials-test.js:31` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `ui/tests/integration/components/pki/external-pki/page/dns-providers-test.js:47` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `ui/tests/integration/components/pki/external-pki/page/dns-providers-test.js:91` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `ui/tests/integration/components/pki/page/pki-certificate-details-test.js:48` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `ui/tests/integration/components/pki/page/pki-issuer-rotate-root-test.js:172` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `ui/tests/integration/components/pki/pki-generate-csr-test.js:149` — **private key**  
      inline private key material in source - move to secrets manager
- [ ] `ui/tests/unit/lib/console-helpers-test.js:21` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `ui/tests/unit/lib/console-helpers-test.js:29` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `ui/tests/unit/lib/console-helpers-test.js:140` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `ui/tests/unit/lib/console-helpers-test.js:147` — **AWS access key**  
      AWS access key id committed in source - rotate immediately
- [ ] `vault/bench/smoke_bench_test.go:8` — **MD5** → `SHA-256+`  
      collision-broken today; not just a quantum issue
- [ ] `vault/bench/smoke_bench_test.go:58` in `BenchmarkSmoke_KVV2()()` — **MD5** → `SHA-256+`  
      collision-broken today; not just a quantum issue
- [ ] `vault/external_tests/raft/raft_test.go:9` — **MD5** → `SHA-256+`  
      collision-broken today; not just a quantum issue
- [ ] `vault/external_tests/raft/raft_test.go:1311` in `BenchmarkRaft_SingleNode()()` — **MD5** → `SHA-256+`  
      collision-broken today; not just a quantum issue
- [ ] `vault/testing.go:80` — **private key**  
      inline private key material in source - move to secrets manager

## Phase 1 — Migrate quantum-vulnerable algorithms

Shor-vulnerable asymmetric crypto. Order: upgrade verifiers to accept BOTH old+new, then flip signers, then retire old.

- [ ] `api/auth/cert/cert_test.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `api/auth/cert/cert_test.go:304` in `createCertificates()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `api/auth/cert/cert_test.go:340` in `createCertificates()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:11` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:97` in `generateTestCertAndConnState()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:131` in `generateTestCertAndConnState()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:487` in `TestBackend_MetadataBasedACLPolicy()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:520` in `TestBackend_MetadataBasedACLPolicy()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:981` in `TestBackend_RegisteredNonCA_CRL_MLDSA()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:1322` in `TestBackend_CertWrites()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:1355` in `TestBackend_CertWrites()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:1356` in `TestBackend_CertWrites()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:1460` in `TestBackend_Basic_CRLs()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:1495` in `TestBackend_Basic_CRLs()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:1738` in `TestBackend_ext_singleCert()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:1964` in `TestBackend_organizationalUnit_singleCert()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:2047` in `TestBackend_organization_singleCert()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:2194` in `TestBackend_sameKey_differentCN()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:3950` in `createCa()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:3977` in `createCertAndKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:4018` in `createCertAndKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:4065` in `newMLDSATestCert()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:4116` in `newMLDSATestCert()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:4118` in `newMLDSATestCert()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/credential/cert/backend_test.go:4120` in `newMLDSATestCert()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/credential/cert/path_crls_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/path_crls_test.go:11` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/credential/cert/path_crls_test.go:67` in `TestCRLFetch()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/path_crls_test.go:102` in `TestCRLFetch()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/path_crls_test.go:290` in `TestCRLFetch()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/credential/cert/path_crls_test.go:291` in `TestCRLFetch()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/credential/cert/path_login_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/credential/cert/path_login_test.go:625` in `TestCert_OcspCaCertificatesDelegatedResponder()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/database/credentials_test.go:9` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/database/rollback.go:8` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/database/rollback_test.go:9` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/database/rollback_test.go:570` in `generateTestRSAPrivateKeyPEM()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/acme_billing_test.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/acme_billing_test.go:267` in `doACMEForCSRWithDNS()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/acme_billing_test.go:331` in `doACMEForCSRWithDNS()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/acme_challenges_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/acme_challenges_test.go:409` in `TestAcmeValidateTLSALPN01Challenge()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/acme_challenges_test.go:453` in `TestAcmeValidateTLSALPN01Challenge()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/acme_challenges_test.go:480` in `TestAcmeValidateTLSALPN01Challenge()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/acme_challenges_test.go:529` in `TestAcmeValidateTLSALPN01Challenge()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/acme_challenges_test.go:578` in `TestAcmeValidateTLSALPN01Challenge()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/acme_challenges_test.go:627` in `TestAcmeValidateTLSALPN01Challenge()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/acme_challenges_test.go:677` in `TestAcmeValidateTLSALPN01Challenge()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/acme_challenges_test.go:717` in `TestAcmeValidateTLSALPN01Challenge()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/acme_challenges_test.go:750` in `TestAcmeValidateTLSALPN01Challenge()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:11` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:12` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:14` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:16` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/backend_test.go:845` in `generateCSR()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:847` in `generateCSR()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:849` in `generateCSR()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:851` in `generateCSR()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:856` in `generateCSR()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:860` in `generateCSR()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:860` in `generateCSR()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:862` in `generateCSR()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:862` in `generateCSR()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:864` in `generateCSR()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:864` in `generateCSR()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:1353` in `generateRoleSteps()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:1360` in `generateRoleSteps()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:4070` in `setCerts()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:4139` in `setCerts()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/backend_test.go:8109` in `TestBackend_SignIntermediate_IgnoresCSR_BasicConstraint()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/ca_test.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ca_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ca_test.go:11` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ca_test.go:58` in `TestBackend_CA_Steps()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ca_test.go:127` in `TestBackend_CA_Steps()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ca_test.go:157` in `TestBackend_CA_Steps()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ca_test.go:157` in `TestBackend_CA_Steps()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util.go:10` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util.go:11` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/ca_util.go:22` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util_test.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util_test.go:11` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util_test.go:25` in `TestGetKeyTypeAndBitsFromPublicKeyForRole()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util_test.go:30` in `TestGetKeyTypeAndBitsFromPublicKeyForRole()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util_test.go:35` in `TestGetKeyTypeAndBitsFromPublicKeyForRole()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util_test.go:35` in `TestGetKeyTypeAndBitsFromPublicKeyForRole()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util_test.go:40` in `TestGetKeyTypeAndBitsFromPublicKeyForRole()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util_test.go:40` in `TestGetKeyTypeAndBitsFromPublicKeyForRole()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util_test.go:45` in `TestGetKeyTypeAndBitsFromPublicKeyForRole()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ca_util_test.go:45` in `TestGetKeyTypeAndBitsFromPublicKeyForRole()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/cert_util_test.go:10` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/export_crypto.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/export_crypto.go:10` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/export_crypto.go:15` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/export_crypto.go:96` in `generateExportKeypair()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/export_crypto.go:102` in `generateExportKeypair()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/export_crypto.go:108` in `generateExportKeypair()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/export_crypto.go:240` in `wrapWithRSA()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/export_crypto.go:270` in `wrapWithEC()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/export_crypto.go:272` in `wrapWithEC()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/export_crypto.go:274` in `wrapWithEC()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/export_crypto.go:417` in `unwrapCAPrivateKey()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/export_crypto_test.go:7` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/export_crypto_test.go:27` in `TestExportCrypto_ReversibleUnwrap()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/export_crypto_test.go:68` in `TestExportCrypto_TamperedCiphertextRejected()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/integration_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/integration_test.go:10` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/integration_test.go:11` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/issuing/sign_cert.go:7` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/sign_cert.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/sign_cert.go:9` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/sign_cert.go:10` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/issuing/sign_cert.go:235` in `SignCert()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/sign_cert.go:237` in `SignCert()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/sign_cert.go:239` in `SignCert()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/sign_cert.go:285` in `SignCert()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/sign_cert.go:287` in `SignCert()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/sign_cert.go:289` in `SignCert()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/signing_utils.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/signing_utils.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/signing_utils.go:11` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/signing_utils.go:12` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/issuing/signing_utils.go:120` in `SigningParamsForKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/signing_utils.go:122` in `SigningParamsForKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/issuing/signing_utils.go:124` in `SigningParamsForKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/key_util.go:9` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/key_util.go:111` in `getMLDSAParameterSet()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/key_util.go:113` in `getMLDSAParameterSet()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/key_util.go:115` in `getMLDSAParameterSet()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp.go:11` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp.go:13` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/ocsp/ocsp.go:230` in `signingParamsForPublicKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp.go:232` in `signingParamsForPublicKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp.go:234` in `signingParamsForPublicKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:10` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:12` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:14` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:501` in `createMultiResp()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:888` in `TestMLDSA_OCSPResponse()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:888` in `TestMLDSA_OCSPResponse()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:901` in `TestMLDSA_OCSPResponse()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:901` in `TestMLDSA_OCSPResponse()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:914` in `TestMLDSA_OCSPResponse()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:914` in `TestMLDSA_OCSPResponse()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:979` in `TestMLDSA_InvalidSignature()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:979` in `TestMLDSA_InvalidSignature()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:1024` in `TestEd25519_OCSPResponse()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:1082` in `TestEd25519_InvalidSignature()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:1132` in `TestExplicitSignatureAlgorithm()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:1132` in `TestExplicitSignatureAlgorithm()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:1147` in `TestExplicitSignatureAlgorithm()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:1239` in `BenchmarkCreateResponse_RSA2048()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:1269` in `BenchmarkCreateResponse_ECDSAP256()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:1299` in `BenchmarkCreateResponse_MLDSA44()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:1299` in `BenchmarkCreateResponse_MLDSA44()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:1330` in `BenchmarkCreateResponse_MLDSA65()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:1330` in `BenchmarkCreateResponse_MLDSA65()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:1361` in `BenchmarkCreateResponse_MLDSA87()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:1361` in `BenchmarkCreateResponse_MLDSA87()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_order_test.go:7` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_order_test.go:332` in `setupACMEFinalizeTest()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_order_test.go:351` in `setupACMEFinalizeTest()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_order_test.go:532` in `setupACMEFinalizeTestWithCSR()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_test.go:12` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/path_acme_test.go:251` in `TestAcmeBasicWorkflow()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_test.go:386` in `TestAcmeBasicWorkflowWithEab()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_test.go:456` in `TestAcmeBasicWorkflowWithEab()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_test.go:754` in `TestAcmeHonorsAlwaysEnforceErr()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/path_acme_test.go:778` in `TestAcmeHonorsAlwaysEnforceErr()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_test.go:859` in `TestAcmeTruncatesToIssuerExpiry()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_test.go:932` in `TestAcmeRoleExtKeyUsage()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_test.go:1202` in `TestAcmeWithCsrIncludingBasicConstraintExtension()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_test.go:1632` in `TestAcmeRevocationAcrossAccounts()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_test.go:1801` in `TestAcmeMaxTTL()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_test.go:1946` in `doACMEOrderWorkflow()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_acme_test.go:2117` in `TestACMEClientRequestLimits()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:9` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:92` in `TestSetSignedIntermediate()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:93` in `TestSetSignedIntermediate()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:94` in `TestSetSignedIntermediate()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:246` in `TestSetSignedIntermediate_crossParamSet()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:274` in `TestGenerateIntermediate_internal()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:275` in `TestGenerateIntermediate_internal()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:276` in `TestGenerateIntermediate_internal()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:322` in `TestGenerateIntermediate_exported()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:323` in `TestGenerateIntermediate_exported()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:324` in `TestGenerateIntermediate_exported()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:399` in `TestGenerateIntermediate_existing()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:400` in `TestGenerateIntermediate_existing()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:401` in `TestGenerateIntermediate_existing()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_intermediate_test.go:535` in `TestSetSignedIntermediate_classicalAndMLDSA()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_issue_sign.go:9` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_issue_sign_test.go:7` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_manage_issuers_test.go:9` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_manage_keys_test.go:9` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_manage_keys_test.go:240` in `TestPKI_PathManageKeys_GenerateExportedKeys_MLDSA()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_manage_keys_test.go:242` in `TestPKI_PathManageKeys_GenerateExportedKeys_MLDSA()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_manage_keys_test.go:244` in `TestPKI_PathManageKeys_GenerateExportedKeys_MLDSA()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_revoke.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_revoke.go:10` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_revoke.go:11` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/path_root.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_root.go:12` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/path_root.go:30` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_root_test.go:10` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_root_test.go:28` in `TestGenerateRoot_internal()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_root_test.go:29` in `TestGenerateRoot_internal()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_root_test.go:30` in `TestGenerateRoot_internal()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_root_test.go:70` in `TestGenerateRoot_exported()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_root_test.go:71` in `TestGenerateRoot_exported()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_root_test.go:72` in `TestGenerateRoot_exported()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_secure_export_key_test.go:11` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_secure_export_key_test.go:12` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_secure_export_key_test.go:16` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/path_secure_export_key_test.go:37` in `generateRSAWrapKey()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/path_secure_export_key_test.go:48` in `generateECWrapKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_secure_export_key_test.go:73` in `decryptRSABlob()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pki/path_secure_export_key_test.go:466` in `TestSecureExportCAKey_ECDHCurveMismatchFails()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_sign_intermediate_test.go:7` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_sign_intermediate_test.go:384` in `TestSignIntermediate_MLDSA()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_sign_intermediate_test.go:420` in `TestSignIntermediate_MLDSA()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_sign_intermediate_test.go:460` in `TestSignIntermediate_MLDSA()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/pki/path_tidy_test.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/path_tidy_test.go:936` in `TestTidyAcmeWithBackdate()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/test_helpers.go:10` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pki/test_helpers.go:12` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/pkiext/pkiext_binary/acme_test.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pkiext/pkiext_binary/acme_test.go:750` in `doAcmeValidationWithGoLibrary()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/pkiext/pkiext_binary/acme_test.go:1097` in `SubtestACMEStepDownNode()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/ssh/path_config_ca.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/ssh/path_config_ca.go:10` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/ssh/path_config_ca.go:408` in `generateSSHKeyPair()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/ssh/path_config_ca.go:426` in `generateSSHKeyPair()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/ssh/path_issue_sign.go:8` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `builtin/logical/ssh/path_issue_sign.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/ssh/path_issue_sign.go:10` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/ssh/path_issue_sign.go:12` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/transit/backend_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_byok.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_byok.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_byok.go:189` in `getBYOKExportKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_export.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_export_test.go:9` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/transit/path_import.go:8` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/transit/path_import.go:407` in `decryptImportedKey()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/transit/path_import_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_import_test.go:10` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_import_test.go:13` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/transit/path_import_test.go:1104` in `wrapTargetPKCS8ForImport()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/transit/path_import_test.go:1135` in `generateKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_import_test.go:1138` in `generateKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_import_test.go:1140` in `generateKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_import_test.go:1142` in `generateKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_keys.go:23` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_keys.go:539` in `formatAsymmetricKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_sign_verify.go:8` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/transit/path_sign_verify_test.go:20` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_sign_verify_test.go:378` in `validatePublicKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_sign_verify_test.go:378` in `validatePublicKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `builtin/logical/transit/path_wrapping_key.go:8` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `builtin/logical/transit/path_wrapping_key_test.go:8` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `command/client/agent/testing.go:7` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `command/client/auth/spiffe/spiffe_test.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `command/client/auth/spiffe/spiffe_test.go:32` in `generateTestCertAndKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `command/server/client_ssh_exec_unix_test.go:10` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `command/server/client_ssh_exec_unix_test.go:55` in `TestClientCommands_SSHCAExecution()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `command/server/client_ssh_test.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `command/server/client_ssh_test.go:46` in `TestClientCommands_SSHNoExecCA()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `command/server/transit_import_key.go:8` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `command/server/transit_import_key.go:153` in `ImportKey()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `helper/pkcs7/decrypt.go:10` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `helper/pkcs7/decrypt.go:45` in `Decrypt()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `helper/pkcs7/decrypt.go:51` in `Decrypt()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `helper/pkcs7/encrypt.go:9` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `helper/pkcs7/encrypt.go:441` in `encryptKey()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `helper/pkcs7/pkcs7.go:7` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `helper/pkcs7/pkcs7.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `helper/pkcs7/pkcs7.go:9` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `helper/pkcs7/pkcs7_test.go:5` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `helper/pkcs7/pkcs7_test.go:6` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `helper/pkcs7/pkcs7_test.go:9` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `helper/pkcs7/pkcs7_test.go:159` in `createTestCertificateByIssuer()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `helper/pkcs7/pkcs7_test.go:172` in `createTestCertificateByIssuer()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `helper/pkcs7/pkcs7_test.go:185` in `createTestCertificateByIssuer()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `helper/pkcs7/sign.go:6` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `helper/pkcs7/sign.go:220` in `SignWithoutAttr()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `helper/pkcs7/sign.go:366` in `signAttributes()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `helper/pkcs7/sign_test.go:5` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `helper/pkcs7/verify.go:5` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `helper/pkcs7/verify.go:159` in `dsaCheckSignature()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `helper/serverconfig/tls_util.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `helper/serverconfig/tls_util.go:161` in `privateKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `helper/testhelpers/certhelpers/cert_helpers.go:10` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `helper/testhelpers/pki/pkihelper.go:7` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `helper/testhelpers/pki/pkihelper.go:92` in `generateCertAndSign()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `helper/testhelpers/pki/pkihelper.go:183` in `GenerateRootCa()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `internalshared/dhutil/dhutil.go:16` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `internalshared/dhutil/dhutil.go:39` in `GeneratePublicPrivateKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `internalshared/dhutil/dhutil.go:56` in `GenerateSharedSecret()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `physical/raft/streamlayer.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `physical/raft/streamlayer.go:94` in `GenerateTLSKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `plugins/database/mongodb/cert_helpers_test.go:10` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/certutil/cert_verification_test.go:7` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:30` in `buildTestChain()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:48` in `buildTestChain()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:66` in `buildTestChain()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:159` in `TestVerifyCertificateChain_SelfSigned()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:195` in `TestVerifyCertificateChain_DisablePathLenChecks()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:215` in `TestVerifyCertificateChain_DisablePathLenChecks()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:231` in `TestVerifyCertificateChain_DisablePathLenChecks()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:247` in `TestVerifyCertificateChain_DisablePathLenChecks()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:286` in `TestVerifyCertificateChain_DisableNameConstraintChecks()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:305` in `TestVerifyCertificateChain_DisableNameConstraintChecks()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:343` in `TestVerifyCertificateChain_DisableCriticalExtensionChecks()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:361` in `TestVerifyCertificateChain_DisableCriticalExtensionChecks()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:405` in `TestVerifyCertificateChain_DisableNameChecks()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:424` in `TestVerifyCertificateChain_DisableNameChecks()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/cert_verification_test.go:441` in `TestVerifyCertificateChain_DisableNameChecks()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:10` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:12` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:14` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/certutil/certutil_test.go:504` in `TestGetPublicKeySize()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:511` in `TestGetPublicKeySize()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:518` in `TestGetPublicKeySize()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:518` in `TestGetPublicKeySize()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:525` in `TestGetPublicKeySize()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:525` in `TestGetPublicKeySize()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:532` in `TestGetPublicKeySize()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:532` in `TestGetPublicKeySize()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:671` in `setCerts()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:706` in `setCerts()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:743` in `setCerts()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:878` in `setCerts()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:939` in `setCerts()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:939` in `setCerts()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:1159` in `TestIgnoreCSRSigning()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:1255` in `TestSignCertificate_name_constraints()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:1367` in `genEdDSA()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:1375` in `genEd25519Key()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:1383` in `genMLDSAKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/certutil_test.go:1383` in `genMLDSAKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:9` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:10` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:11` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:13` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:15` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/certutil/helpers.go:419` in `generatePrivateKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:429` in `generatePrivateKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:443` in `generatePrivateKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:445` in `generatePrivateKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:447` in `generatePrivateKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:452` in `generatePrivateKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:1211` in `selectSignatureAlgorithmForMLDSA()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:1213` in `selectSignatureAlgorithmForMLDSA()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:1215` in `selectSignatureAlgorithmForMLDSA()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:2332` in `GetMLDSAParameterSet()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:2334` in `GetMLDSAParameterSet()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers.go:2336` in `GetMLDSAParameterSet()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:11` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:13` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/certutil/helpers_test.go:78` in `TestGetMLDSAParameterSet()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:80` in `TestGetMLDSAParameterSet()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/certutil/helpers_test.go:82` in `TestGetMLDSAParameterSet()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:90` in `TestGetMLDSAParameterSet()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:91` in `TestGetMLDSAParameterSet()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:92` in `TestGetMLDSAParameterSet()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:97` in `TestGetMLDSAParameterSet()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:138` in `parseFieldsTestKeys()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:147` in `parseFieldsTestKeys()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:153` in `parseFieldsTestKeys()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:159` in `parseFieldsTestKeys()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:166` in `parseFieldsTestKeys()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/helpers_test.go:176` in `parseFieldsTestKeys()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/certutil/helpers_test.go:186` in `parseFieldsTestKeys()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/types.go:17` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/types.go:18` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/types.go:19` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/types.go:20` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/certutil/types_test.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/types_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/types_test.go:11` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/types_test.go:24` in `TestGetPrivateKeyTypeFromPublicKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/types_test.go:29` in `TestGetPrivateKeyTypeFromPublicKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/types_test.go:34` in `TestGetPrivateKeyTypeFromPublicKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/types_test.go:34` in `TestGetPrivateKeyTypeFromPublicKey()()` — **DH/DSA** → `ML-KEM`  
      quantum-vulnerable
- [ ] `sdk/helper/certutil/x509verify/verify_test.go:12` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/certutil/x509verify/verify_test.go:1809` in `generateCert()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/cryptoutil/rsa.go:7` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/cryptoutil/rsa.go:31` in `GenerateRSAKey()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/keysutil/policy.go:12` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:13` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:17` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/keysutil/policy.go:48` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:1048` in `DeriveKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:1230` in `DecryptWithOptions()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/keysutil/policy.go:1232` in `DecryptWithOptions()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/keysutil/policy.go:1400` in `SignWithOptions()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/keysutil/policy.go:1405` in `SignWithOptions()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/keysutil/policy.go:1447` in `signWithEd25519()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:1488` in `signWithECDSA()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:1625` in `VerifySignatureWithOptions()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/keysutil/policy.go:1631` in `VerifySignatureWithOptions()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/keysutil/policy.go:1684` in `verifyWithECDSA()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:1695` in `verifyEd25519WithOptions()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:1707` in `verifyEd25519WithOptions()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:1721` in `verifyEd25519WithPublicKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:2043` in `generateEd25519Key()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:2393` in `EncryptWithOptions()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/keysutil/policy.go:2395` in `EncryptWithOptions()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/keysutil/policy.go:2641` in `ImportPrivateKeyForVersion()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:2822` in `wrapTargetPKCS8ForImport()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/keysutil/policy.go:2881` in `CreateCsrWithKeyVersion()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:2984` in `ValidateLeafCertKeyMatchWithNativeKeyVersion()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy.go:3063` in `generateECDSAKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy_test.go:12` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `sdk/helper/keysutil/policy_test.go:32` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy_test.go:881` in `generateNonPKCS8FormatKeys()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy_test.go:928` in `generateTestKeys()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/policy_test.go:938` in `generateTestKeys()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/util.go:13` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/keysutil/util.go:121` in `ParsePKCS8Ed25519PrivateKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/ocsp/ocsp_test.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/ocsp/ocsp_test.go:548` in `createCaLeafCerts()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/ocsp/ocsp_test.go:569` in `createCaLeafCerts()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/ocsp/ocsp_test.go:968` in `createIntermediateCaAndLeafCerts()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/ocsp/ocsp_test.go:987` in `createIntermediateCaAndLeafCerts()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/ocsp/ocsp_test.go:1006` in `createIntermediateCaAndLeafCerts()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/pluginutil/tls.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/pluginutil/tls.go:24` in `generateCert()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/testcluster/docker/environment.go:10` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/testcluster/docker/environment.go:283` in `setupCA()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/testcluster/docker/environment.go:347` in `setupCert()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/testcluster/types.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/tpm/attestation_test.go:7` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `sdk/helper/tpm/attestation_test.go:26` in `generateTestCertificate()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/cert_count/cert_count_manager_test.go:8` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `vault/cert_count/cert_count_manager_test.go:26` in `createTestCertificate()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `vault/cluster.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/cluster.go:229` in `setupCluster()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/core.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/external_tests/exactdeny/case_insensitive_bypass_test.go:20` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `vault/external_tests/exactdeny/case_insensitive_bypass_test.go:65` in `generateSelfSignedCertPEM()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `vault/external_tests/exactdeny/case_insensitive_bypass_test.go:97` in `generateSelfSignedCRLPEM()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `vault/external_tests/identity/external_group_duplicate_claim_test.go:8` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `vault/external_tests/identity/external_group_duplicate_claim_test.go:37` in `TestIdentityStore_ExternalGroupMemberDuplication_DuplicateGroupsClaim()()` — **RSA** → `ML-DSA (sign) / ML-KEM (key exchange)`  
      broken by Shor's algorithm; also harvest-now-decrypt-later exposure
- [ ] `vault/ha.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/identity_store_oidc.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/identity_store_oidc.go:37` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/identity_store_oidc.go:1822` in `generateKeys()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/identity_store_oidc.go:1826` in `generateKeys()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/request_forwarding.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/testing.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/testing.go:65` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/testing.go:1256` in `NewTestCluster()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/testing.go:1351` in `NewTestCluster()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/testing_util_stubs_oss.go:9` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/wrapping.go:8` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable
- [ ] `vault/wrapping.go:41` in `ensureWrappingKey()()` — **ECC** → `ML-DSA / ML-KEM`  
      elliptic-curve crypto is quantum-vulnerable

## Phase 3 — Upgrade crypto dependencies

Libraries must support PQ algorithms before code can use them.

- [ ] `golang.org/x/crypto@v0.58.0` (`api/auth/gcp/go.mod`) — extended crypto - ssh/acme/bcrypt surface
- [ ] `golang.org/x/crypto@v0.58.0` (`api/auth/gcp/go.sum`) — extended crypto - ssh/acme/bcrypt surface
- [ ] `golang.org/x/crypto@v0.58.0` (`command/base/go.mod`) — extended crypto - ssh/acme/bcrypt surface
- [ ] `golang.org/x/crypto@v0.0.0-20180904163835-0709b304e793` (`command/base/go.sum`) — extended crypto - ssh/acme/bcrypt surface
- [ ] `golang.org/x/crypto@v0.58.0` (`command/client/go.mod`) — extended crypto - ssh/acme/bcrypt surface
- [ ] `golang.org/x/crypto@v0.0.0-20180904163835-0709b304e793` (`command/client/go.sum`) — extended crypto - ssh/acme/bcrypt surface
- [ ] `golang.org/x/crypto@v0.58.0` (`go.mod`) — extended crypto - ssh/acme/bcrypt surface
- [ ] `golang.org/x/crypto@v0.0.0-20180904163835-0709b304e793` (`go.sum`) — extended crypto - ssh/acme/bcrypt surface
- [ ] `golang.org/x/crypto@v0.58.0` (`internalshared/go.mod`) — extended crypto - ssh/acme/bcrypt surface
- [ ] `golang.org/x/crypto@v0.0.0-20180904163835-0709b304e793` (`internalshared/go.sum`) — extended crypto - ssh/acme/bcrypt surface
- [ ] `golang.org/x/crypto@v0.58.0` (`sdk/go.mod`) — extended crypto - ssh/acme/bcrypt surface
- [ ] `golang.org/x/crypto@v0.0.0-20180904163835-0709b304e793` (`sdk/go.sum`) — extended crypto - ssh/acme/bcrypt surface
- [ ] `golang.org/x/crypto@v0.58.0` (`tools/pipeline/go.mod`) — extended crypto - ssh/acme/bcrypt surface
- [ ] `golang.org/x/crypto@v0.58.0` (`tools/pipeline/go.sum`) — extended crypto - ssh/acme/bcrypt surface

## Phase 2 — Strengthen weak/misused crypto

SHA-1, ECB mode, legacy protocol pins, static IVs.

- [ ] `api/auth/cert/cert_test.go:11` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `api/client.go:10` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `api/client.go:318` in `configureTLS()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `api/client_test.go:9` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `api/plugin_helpers.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `api/ssh_agent.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:13` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `builtin/credential/cert/backend_test.go:14` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:169` in `connectionState()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:179` in `connectionState()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:198` in `connectionState()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:233` in `connectionState()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:1543` in `TestBackend_Basic_CRLs()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:1791` in `TestBackend_ext_singleCert()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:2012` in `TestBackend_organizationalUnit_singleCert()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:2095` in `TestBackend_organization_singleCert()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:3005` in `testConnState()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:3029` in `testConnStateWithCert()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:3067` in `testConnStateWithCert()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:3940` in `loadCerts()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:4013` in `createCertAndKey()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:4055` in `createCertAndKey()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/backend_test.go:4074` in `newMLDSATestCert()()` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `builtin/credential/cert/path_crls_test.go:13` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/path_crls_test.go:136` in `TestCRLFetch()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/path_login.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/cert/path_login_test.go:12` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/credential/userpass/backend_test.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/logical/nomad/backend.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/logical/pki/acme_challenges.go:11` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/logical/pki/acme_challenges.go:585` in `ValidateTLSALPN01Challenge()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/logical/pki/acme_challenges_test.go:13` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/logical/pki/acme_challenges_test.go:359` in `TestAcmeValidateTLSALPN01Challenge()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/logical/pki/acme_challenges_test.go:368` in `TestAcmeValidateTLSALPN01Challenge()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/logical/pki/ocsp/ocsp.go:14` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:15` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `builtin/logical/pki/ocsp/ocsp_test.go:176` in `TestOCSPRequest()()` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `builtin/logical/pkiext/nginx_test.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/logical/pkiext/pkiext_binary/acme_test.go:11` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `builtin/logical/transit/path_import.go:9` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `builtin/logical/transit/path_import.go:472` in `parseHashFn()()` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `command/client/agent.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `command/client/agent_test.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `command/client/agent_test.go:247` in `TestAgent_Config_ReloadTls()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `command/client/auth/cert/cert.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `command/client/auth/cert/cert.go:241` in `hashCert()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `command/client/auth/spiffe/spiffe.go:10` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `command/client/auth/spiffe/spiffe.go:387` in `hashCert()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `command/client/proxy.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `command/client/proxy_test.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `command/client/proxy_test.go:184` in `TestProxy_Config_ReloadTls()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `command/server/healthcheck/pki_enable_acme_issuance.go:9` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `command/server/server_test.go:15` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `command/server/server_test.go:169` in `TestServer_ReloadListener()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `command/server/server_test.go:267` in `TestServer_AutoReloadListener()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `helper/forwarding/util.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `helper/pkcs7/pkcs7.go:10` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `helper/serverconfig/listener_tcp.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `helper/serverconfig/listener_tcp.go:81` in `tcpListenerFactory()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `helper/serverconfig/listener_tcp_test.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `helper/serverconfig/listener_tcp_test.go:60` in `TestTCPListener_tls()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `helper/serverconfig/listener_tcp_test.go:72` in `TestTCPListener_tls()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `helper/serverconfig/listener_tcp_test.go:129` in `TestTCPListener_tls13()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `helper/serverconfig/listener_tcp_test.go:141` in `TestTCPListener_tls13()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `helper/serverconfig/listener_test.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `helper/testhelpers/certhelpers/cert_helpers.go:11` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `helper/testhelpers/certhelpers/cert_helpers.go:12` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `helper/testhelpers/certhelpers/cert_helpers.go:145` in `NewCert()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `helper/testhelpers/certhelpers/cert_helpers.go:242` in `getSubjKeyID()()` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `helper/testhelpers/fakegcsserver/fake-gcs-server.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `helper/testhelpers/logical/testing.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `http/handler.go:10` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `http/handler_test.go:9` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `http/sys_raft.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `internalshared/agentproxyshared/cache/listener.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `internalshared/agentproxyshared/cache/listener.go:73` in `StartListener()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `internalshared/configutil/listener_test.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `internalshared/listenerutil/listener.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `physical/cassandra/cassandra.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `physical/mysql/mysql.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `physical/raft/raft.go:9` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `physical/raft/streamlayer.go:12` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `physical/raft/streamlayer_test.go:9` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `physical/zookeeper/zookeeper.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `physical/zookeeper/zookeeper.go:272` in `customTLSDial()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `physical/zookeeper/zookeeper.go:302` in `customTLSDial()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/cassandra/connection_producer.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/cassandra/connection_producer_test.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/cassandra/tls.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/cassandra/tls.go:94` in `toClientTLSConfig()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/influxdb/connection_producer.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/mongodb/cert_helpers_test.go:11` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `plugins/database/mongodb/cert_helpers_test.go:12` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/mongodb/cert_helpers_test.go:133` in `newCert()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/mongodb/cert_helpers_test.go:226` in `getSubjKeyID()()` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `plugins/database/mongodb/connection_producer.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/mongodb/connection_producer.go:252` in `getTLSAuth()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/mongodb/mongodb_test.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/mysql/connection_producer.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/mysql/connection_producer.go:304` in `getTLSAuth()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/mysql/connection_producer_test.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/postgresql/postgresql.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `plugins/database/postgresql/postgresql.go:131` in `Initialize()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/database/dbplugin/server.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/database/helper/connutil/postgres.go:30` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/database/helper/connutil/postgres.go:289` in `configPostgresTLS()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/database/helper/connutil/sql.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/certutil/helpers.go:16` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `sdk/helper/certutil/helpers.go:17` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/certutil/helpers.go:202` in `GetSubjectKeyID()()` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `sdk/helper/certutil/types.go:21` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/keysutil/consts.go:8` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `sdk/helper/ldaputil/client.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/ldaputil/client.go:743` in `getTLSConfig()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/ldaputil/config.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/ldaputil/config.go:409` in `NewConfigEntry()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/ldaputil/config.go:630` in `Validate()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/ldaputil/connection.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/ocsp/client.go:9` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/ocsp/ocsp_test.go:12` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/ocsp/ocsp_test.go:657` in `getCert()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/pluginutil/run_config.go:9` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/pluginutil/tls.go:11` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/salt/salt.go:9` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `sdk/helper/salt/salt.go:190` in `SHA1Hash()()` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `sdk/helper/salt/salt_test.go:8` — **SHA-1** → `SHA-256+`  
      weak hash - collisions demonstrated (SHAttered)
- [ ] `sdk/helper/testcluster/docker/cert.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/testcluster/docker/cert.go:66` in `Reload()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/testcluster/docker/environment.go:13` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/testcluster/docker/environment.go:402` in `setupCert()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/testcluster/exec.go:9` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/testcluster/types.go:9` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/tlsutil/tlsutil.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/helper/tpm/tlsconfig.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/logical/connection.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/plugin/pb/translation.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/plugin/pb/translation_test.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `sdk/plugin/serve.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `serviceregistration/kubernetes/client/client.go:9` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/cluster/cluster.go:8` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/cluster/cluster.go:295` in `Run()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/cluster/inmem_layer.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/cluster/inmem_layer.go:198` in `Dial()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/cluster/tcp_layer.go:7` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/cluster/tcp_layer.go:93` in `Dial()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/cluster_test.go:9` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/core.go:12` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/diagnose/tls_verification.go:9` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/diagnose/tls_verification.go:109` in `TLSFileChecks()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/request_forwarding.go:10` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/testing.go:12` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/testing.go:1407` in `NewTestCluster()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime
- [ ] `vault/testing.go:1706` in `StartCore()()` — **TLS/SSL** → `TLS 1.3 with hybrid ML-KEM groups`  
      protocol version needs verification at runtime

## Phase 4 — Coordinate shared key material

These keys live in multiple services — change one side and the other breaks.

_no strong contract edges_

## Inventory — key/cert stores & config references

**C:\Projects\demo-targets\vault**
- keystores: `dv-g3b-aaa-emudhra.we-have-a-problem.com.pem`, `dv-g3b-emudhra.we-have-a-problem.com.pem`, `dv-g3c-aaa-emudhra.we-have-a-problem.com.pem`, `dv-g3c-emudhra.we-have-a-problem.com.pem`, `ev-g3b-aaa-emudhra.we-have-a-problem.com.pem`, `ev-g3b-emudhra.we-have-a-problem.com.pem`, `ev-g3c-aaa-emudhra.we-have-a-problem.com.pem`, `ev-g3c-emudhra.we-have-a-problem.com.pem`, `ov-g3b-aaa-emudhra.we-have-a-problem.com.pem`, `ov-g3b-emudhra.we-have-a-problem.com.pem`, `ov-g3c-aaa-emudhra.we-have-a-problem.com.pem`, `ov-g3c-emudhra.we-have-a-problem.com.pem`, `cert.pem`, `key.pem`, `rootcacert.pem`, `rootcakey.pem`, `vault.crt`, `reload_bar.key`, `reload_bar.pem`, `reload_ca.pem`, `reload_foo.key`, `reload_foo.pem`, `cert.pem`, `cert1.pem`, `key.pem`, `key1.pem`, `rootcacert.pem`, `rootcakey.pem`, `reload_bar.key`, `reload_bar.pem`, `reload_ca.pem`, `reload_foo.key`, `reload_foo.pem`, `reload_bar.key`, `reload_bar.pem`, `reload_ca.pem`, `reload_foo.key`, `reload_foo.pem`, `bad_ca.pem`, `ca.pem`, `server.p12`, `ca.crt`, `chain.crt.pem`, `ecdsa.crt`, `ecdsa.key`, `expiredcert.pem`, `expiredprivatekey.pem`, `fakecert.pem`, `goodcertbadroot.pem`, `goodkey.pem`, `intermediateCert.pem`, `selfSignedCert.pem`, `selfSignedCertKey.pem`, `trailingdatacert.pem`, `twoRootCA.pem`
- config keys: `cache-key`, `key`, `web-ui-cache-key`, `key`, `GOPRIVATE`, `GIT_CONFIG_KEY_0`, `key`, `cache_key`, `key`, `caCertificate`, `secrets`, `GOPRIVATE`, `GIT_CONFIG_KEY_0`, `cache-key`, `key`, _(+0 more)_

## Phase 5 — Verify

- [ ] Interop matrix: sign-new/verify-old and sign-old/verify-new pass in staging
- [ ] Size regression: JWT/cert sizes vs header/DB limits (RSA sig 256B -> ML-DSA ~2.4KB)
- [ ] Re-run `crypto-audit` — HIGH/CRITICAL findings should reach zero
- [ ] CI gate: fail builds that reintroduce vulnerable algorithms
