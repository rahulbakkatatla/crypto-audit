package probe

import (
	"crypto/tls"
	"net"
	"strings"
	"time"
)

// CipherSweep dials addr once per candidate cipher suite (TLS<=1.2 —
// TLS1.3 suites aren't configurable) and reports which the server accepts.
// The security question: does it still negotiate RSA key exchange (no PFS,
// harvest-now-decrypt-later exposure) or weak bulk ciphers (3DES/RC4/CBC)?

type CipherResult struct {
	Accepted  []string `json:"accepted"`
	Weak      []string `json:"weak"`       // accepted suites flagged as weak/legacy
	RSAKeyEx  []string `json:"rsaKeyExch"` // accepted TLS_RSA_WITH_* — no PFS, Shor-vulnerable kx
}

// weakSuite marks bulk-crypto weaknesses. RSA key exchange is reported
// separately — it's a PQC migration item, not a today-broken cipher.
func weakSuite(name string) bool {
	n := strings.ToUpper(name)
	for _, w := range []string{"3DES", "RC4", "DES40", "NULL", "EXPORT", "_CBC_"} {
		if strings.Contains(n, w) {
			return true
		}
	}
	return false
}

// SweepCiphers probes each candidate suite; call after Host/HostStartTLS.
func (r *Result) SweepCiphers() {
	suites := append(tls.CipherSuites(), tls.InsecureCipherSuites()...)
	var cr CipherResult
	for _, cs := range suites {
		var conn *tls.Conn
		var err error
		cfg := &tls.Config{
			MinVersion:         tls.VersionTLS10,
			MaxVersion:         tls.VersionTLS12, // 1.3 suites aren't configurable
			CipherSuites:       []uint16{cs.ID},
			InsecureSkipVerify: true,
		}
		if r.Via != "" {
			conn, err = dialStartTLSCfg(r.Host, r.Via, cfg)
		} else {
			conn, err = tls.DialWithDialer(&net.Dialer{Timeout: 8 * time.Second}, "tcp", r.Host, cfg)
		}
		if err != nil {
			continue
		}
		conn.Close()
		name := cs.Name
		cr.Accepted = append(cr.Accepted, name)
		if weakSuite(name) {
			cr.Weak = append(cr.Weak, name)
		}
		if strings.HasPrefix(name, "TLS_RSA_WITH") {
			cr.RSAKeyEx = append(cr.RSAKeyEx, name)
		}
	}
	r.Ciphers = &cr
}
