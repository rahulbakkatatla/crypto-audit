// Package probe inspects live TLS endpoints — the ground truth that source
// code can't show: which versions a server still accepts (the floor), what
// it negotiates at its ceiling, and what algorithm signed its certificate.
package probe

import (
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

type Result struct {
	Host             string        `json:"host"`
	Via              string        `json:"via,omitempty"` // "smtp"/"imap"/"pop3"/"ftp" for STARTTLS
	AcceptedVersions []string      `json:"acceptedVersions"`
	MinAccepted      string        `json:"minAccepted"`
	MaxAccepted      string        `json:"maxAccepted"`
	CipherSuite      string        `json:"cipherSuite"` // negotiated at max version
	Ciphers          *CipherResult `json:"ciphers,omitempty"`
	CertSigAlg       string        `json:"certSignatureAlgorithm"`
	CertExpiry       string        `json:"certExpiry"`
	Issuer           string        `json:"issuer"`
	Risk             string        `json:"risk"`
	Note             string        `json:"note"`
	Error            string        `json:"error,omitempty"`
}

var versionByID = map[uint16]string{
	tls.VersionTLS10: "TLS1.0",
	tls.VersionTLS11: "TLS1.1",
	tls.VersionTLS12: "TLS1.2",
	tls.VersionTLS13: "TLS1.3",
}

// Host probes addr ("example.com:443") across TLS 1.0–1.3.
func Host(addr string) Result {
	r := Result{Host: addr}
	versions := []uint16{tls.VersionTLS10, tls.VersionTLS11, tls.VersionTLS12, tls.VersionTLS13}

	var lastConn *tls.Conn
	for _, v := range versions {
		conn, err := dial(addr, v)
		if err == nil {
			r.AcceptedVersions = append(r.AcceptedVersions, versionByID[v])
			if lastConn != nil {
				lastConn.Close()
			}
			lastConn = conn
		}
	}
	if lastConn == nil {
		r.Error = "no TLS version 1.0-1.3 accepted"
		return r
	}
	defer lastConn.Close()

	r.MinAccepted = r.AcceptedVersions[0]
	r.MaxAccepted = r.AcceptedVersions[len(r.AcceptedVersions)-1]

	fillFromConn(&r, lastConn)
	r.Risk, r.Note = assess(r, r.Note)
	return r
}

func fillFromConn(r *Result, conn *tls.Conn) {
	st := conn.ConnectionState()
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
}

func dial(addr string, version uint16) (*tls.Conn, error) {
	return tls.DialWithDialer(&net.Dialer{Timeout: 8 * time.Second}, "tcp", addr, &tls.Config{
		MinVersion:         version,
		MaxVersion:         version,
		InsecureSkipVerify: true, // we report cert details ourselves; don't fail on bad certs
	})
}

// VerifyChain performs a REAL verified handshake — system roots, hostname
// check, expiry, chain building. Returns "" on success, the error otherwise.
// (The main probe skips verification deliberately; this is the trust check.)
func VerifyChain(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return "bad host:port: " + err.Error()
	}
	conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host})
	if err != nil {
		return err.Error()
	}
	conn.Close()
	return ""
}

func assess(r Result, note string) (string, string) {
	// floor first: an old accepted version is exposure even if ceiling is modern
	switch r.MinAccepted {
	case "TLS1.0", "TLS1.1":
		note += fmt.Sprintf("floor %s still accepted - deprecated protocol exposure (RFC 8996); ", r.MinAccepted)
		if r.MaxAccepted == "TLS1.3" {
			note += "ceiling fine (1.3) but floor needs closing; "
		}
		return string(model.RiskCritical), note
	}

	// cert signature = the PQC exposure even on modern transport
	if r.CertSigAlg != "" {
		name, risk, repl, n := model.Classify(r.CertSigAlg)
		if risk == model.RiskHigh || risk == model.RiskCritical {
			return string(risk), note + fmt.Sprintf("cert signature %s -> %s. %s", name, repl, n)
		}
	}
	if r.MaxAccepted == "TLS1.2" {
		return string(model.RiskMedium), note + "TLS1.2-only ceiling; enable TLS1.3, plan hybrid ML-KEM"
	}
	return string(model.RiskLow), note + "TLS1.3 fine; hybrid ML-KEM group support is the PQC question"
}

// assessCiphers folds cipher-sweep findings into the risk verdict.
func assessCiphers(r *Result) {
	if r.Ciphers == nil {
		return
	}
	if len(r.Ciphers.Weak) > 0 {
		r.Note += "weak ciphers accepted: " + strings.Join(r.Ciphers.Weak, ",") + "; "
		if r.Risk != string(model.RiskCritical) {
			r.Risk = string(model.RiskHigh)
		}
	}
	if len(r.Ciphers.RSAKeyEx) > 0 {
		r.Note += fmt.Sprintf("%d RSA-key-exchange suites accepted - no PFS + Shor-vulnerable kx; ", len(r.Ciphers.RSAKeyEx))
	}
}
