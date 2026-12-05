// Package probe inspects live TLS endpoints — the ground truth that source
// code can't show: what versions/ciphers a server actually negotiates and
// what algorithm signed its certificate.
package probe

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"time"

	"quantumready/internal/model"
)

type Result struct {
	Host        string `json:"host"`
	TLSVersion  string `json:"tlsVersion"`
	CipherSuite string `json:"cipherSuite"`
	CertSigAlg  string `json:"certSignatureAlgorithm"`
	CertExpiry  string `json:"certExpiry"`
	Issuer      string `json:"issuer"`
	Risk        string `json:"risk"`
	Note        string `json:"note"`
	Error       string `json:"error,omitempty"`
}

// Host dials host:port (e.g. "example.com:443") and reports what it negotiates.
func Host(addr string) Result {
	r := Result{Host: addr}
	dialer := &tls.Dialer{}
	dialer.Config = &tls.Config{
		MinVersion: tls.VersionTLS10, // offer old so we see the floor the server accepts
	}
	dialer.NetDialer = nil
	conn, err := tls.Dial("tcp", addr, dialer.Config)
	if err != nil {
		r.Error = err.Error()
		return r
	}
	defer conn.Close()

	st := conn.ConnectionState()
	r.TLSVersion = versionName(st.Version)
	r.CipherSuite = tls.CipherSuiteName(st.CipherSuite)

	if len(st.PeerCertificates) > 0 {
		cert := st.PeerCertificates[0]
		r.CertSigAlg = cert.SignatureAlgorithm.String()
		r.CertExpiry = cert.NotAfter.Format("2006-01-02")
		r.Issuer = cert.Issuer.CommonName
		if time.Until(cert.NotAfter) < 30*24*time.Hour {
			r.Note += "certificate expires <30 days; "
		}
	}
	// x509 parsing kept referenced for future chain analysis
	_ = x509.Certificate{}

	r.Risk, r.Note = assess(r, r.Note)
	return r
}

func versionName(v uint16) string {
	switch v {
	case tls.VersionTLS10:
		return "TLS1.0"
	case tls.VersionTLS11:
		return "TLS1.1"
	case tls.VersionTLS12:
		return "TLS1.2"
	case tls.VersionTLS13:
		return "TLS1.3"
	case tls.VersionSSL30:
		return "SSL3.0"
	}
	return fmt.Sprintf("0x%04x", v)
}

func assess(r Result, note string) (string, string) {
	switch r.TLSVersion {
	case "SSL3.0", "TLS1.0":
		return string(model.RiskCritical), note + "obsolete TLS version negotiated"
	case "TLS1.1":
		return string(model.RiskCritical), note + "TLS1.1 is deprecated (RFC 8996)"
	case "TLS1.2":
		// TLS1.2 itself is fine today; risk comes from cert signature alg
		if sig := r.CertSigAlg; sig != "" {
			name, risk, repl, n := model.Classify(sig)
			return string(risk), note + fmt.Sprintf("TLS1.2 OK; cert signature %s -> %s. %s", name, repl, n)
		}
		return string(model.RiskLow), note + "TLS1.2 acceptable; verify hybrid ML-KEM readiness for PQC"
	case "TLS1.3":
		name, risk, repl, n := model.Classify(r.CertSigAlg)
		if risk == model.RiskHigh {
			return string(model.RiskHigh), note + fmt.Sprintf("TLS1.3 transport fine; but cert signature %s -> %s. %s", name, repl, n)
		}
		return string(model.RiskLow), note + "TLS1.3 fine today; hybrid ML-KEM group support is the PQC question"
	}
	return string(model.RiskInfo), note
}
