package model

import "strings"

// Classify maps an algorithm string to its post-quantum risk assessment.
// Returns (normalizedName, risk, replacement, note).
func Classify(raw string) (string, Risk, string, string) {
	a := strings.ToUpper(raw)

	switch {
	case strings.Contains(a, "ML-DSA"), strings.Contains(a, "DILITHIUM"):
		return "ML-DSA", RiskLow, "", "post-quantum signature - already migrated"
	case strings.Contains(a, "ML-KEM"), strings.Contains(a, "KYBER"):
		return "ML-KEM", RiskLow, "", "post-quantum key exchange - already migrated"
	case strings.Contains(a, "SLH-DSA"), strings.Contains(a, "SPHINCS"):
		return "SLH-DSA", RiskLow, "", "post-quantum signature - already migrated"

	case strings.Contains(a, "MD5"):
		return "MD5", RiskCritical, "SHA-256+", "collision-broken today; not just a quantum issue"
	case strings.Contains(a, "DESEDE"), strings.Contains(a, "3DES"), a == "DES", strings.HasPrefix(a, "DES/"):
		return "DES/3DES", RiskCritical, "AES-256-GCM", "obsolete block cipher"
	case strings.Contains(a, "RC4"):
		return "RC4", RiskCritical, "AES-256-GCM / ChaCha20", "broken stream cipher"

	case strings.Contains(a, "RSA"):
		return "RSA", RiskHigh, "ML-DSA (sign) / ML-KEM (key exchange)", "broken by Shor's algorithm; also harvest-now-decrypt-later exposure"
	case strings.Contains(a, "ECDSA"), strings.Contains(a, "ECDH"), a == "EC", strings.HasPrefix(a, "EC/"), strings.Contains(a, "CURVE25519"), strings.Contains(a, "ED25519"), strings.Contains(a, "ED448"):
		return "ECC", RiskHigh, "ML-DSA / ML-KEM", "elliptic-curve crypto is quantum-vulnerable"
	case strings.Contains(a, "DIFFIEHELLMAN"), a == "DH", strings.HasPrefix(a, "DH/"), strings.Contains(a, "DSA"):
		return "DH/DSA", RiskHigh, "ML-KEM", "quantum-vulnerable"

	case strings.Contains(a, "SHA-1"), strings.Contains(a, "SHA1"), strings.Contains(a, "SHA1WITH"):
		return "SHA-1", RiskMedium, "SHA-256+", "weak hash - collisions demonstrated (SHAttered)"
	case strings.Contains(a, "SSLV"), strings.Contains(a, "TLSV1.0"), strings.Contains(a, "TLSV1.1"), strings.Contains(a, "SSLCONTEXT"), a == "SSL", a == "TLS":
		return "TLS/SSL", RiskMedium, "TLS 1.3 with hybrid ML-KEM groups", "protocol version needs verification at runtime"

	case strings.Contains(a, "ECB"):
		return "AES-ECB", RiskMedium, "AES-GCM", "ECB mode leaks plaintext structure"
	case strings.Contains(a, "AES"):
		return "AES", RiskLow, "", "quantum-safe at 256-bit; ensure random IV, prefer GCM over CBC"
	case strings.Contains(a, "CHACHA20"):
		return "ChaCha20", RiskLow, "", "quantum-safe symmetric cipher"
	case strings.Contains(a, "HMAC"):
		return "HMAC", RiskLow, "", "quantum-safe; ensure SHA-256+ underlying hash"
	case strings.Contains(a, "PBKDF2"), strings.Contains(a, "BCRYPT"), strings.Contains(a, "ARGON2"):
		return "KDF", RiskLow, "", "password KDFs are quantum-safe; tune work factor"
	case strings.Contains(a, "SHA-256"), strings.Contains(a, "SHA-384"), strings.Contains(a, "SHA-512"), strings.Contains(a, "SHA256"), strings.Contains(a, "SHA512"):
		return "SHA-2", RiskLow, "", "quantum-safe hash family"

	default:
		return raw, RiskInfo, "", "unclassified - needs human review"
	}
}

// LooksLikeAlgorithm reports whether a string literal smells like an
// algorithm/protocol token rather than prose or a field name.
func LooksLikeAlgorithm(lit string) bool {
	u := strings.ToUpper(lit)
	if len(u) < 2 || len(u) > 60 {
		return false
	}
	tokens := []string{
		"RSA", "ECDSA", "ECDH", "DIFFIEHELLMAN", "DSA", "DESEDE", "3DES",
		"MD5", "SHA1", "SHA-1", "SHA-256", "SHA-384", "SHA-512",
		"SHA256WITH", "SHA512WITH", "AES/", "AES_", "CHACHA20", "RC4",
		"SSLV", "TLSV", "PKCS5PADDING", "PKCS1", "ECB", "CBC", "GCM",
		"PBKDF2", "HMACSHA", "BCRYPT", "ML-DSA", "ML-KEM", "DILITHIUM", "KYBER",
	}
	for _, t := range tokens {
		if strings.Contains(u, t) {
			return true
		}
	}
	// exact short algorithm names
	switch u {
	case "AES", "DES", "EC", "DH", "RSA", "MD5", "SSL", "TLS", "SHA", "SHA1", "DSA", "GCM":
		return true
	}
	return false
}
