package probe

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"time"
)

// STARTTLS upgrade: plaintext protocol negotiation, then TLS handshake.
// smtp (EHLO+STARTTLS), imap (banner+STARTTLS), pop3 (STLS), ftp (AUTH TLS).

// negotiate exchanges the plaintext preamble, returning a conn ready for TLS.
func negotiate(proto string, conn net.Conn) error {
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	rw := bufio.NewReader(conn)
	readLine := func() (string, error) {
		l, err := rw.ReadString('\n')
		return l, err
	}
	// SMTP/ftp replies can be multiline ("250-..." ... "250 ...")
	readReply := func(code string) error {
		for {
			l, err := readLine()
			if err != nil {
				return err
			}
			if strings.HasPrefix(l, code+" ") {
				return nil
			}
			if !strings.HasPrefix(l, code+"-") && len(l) >= 3 {
				// a different code line — still consume and keep waiting? bail
				return fmt.Errorf("unexpected reply: %s", strings.TrimSpace(l))
			}
		}
	}
	send := func(s string) error {
		_, err := conn.Write([]byte(s + "\r\n"))
		return err
	}

	switch proto {
	case "smtp":
		if err := readReply("220"); err != nil {
			return fmt.Errorf("banner: %w", err)
		}
		if err := send("EHLO crypto-audit"); err != nil {
			return err
		}
		if err := readReply("250"); err != nil {
			return fmt.Errorf("EHLO: %w", err)
		}
		if err := send("STARTTLS"); err != nil {
			return err
		}
		return readReply("220")
	case "imap":
		l, err := readLine() // "* OK ..."
		if err != nil || !strings.Contains(l, "OK") {
			return fmt.Errorf("banner: %s", strings.TrimSpace(l))
		}
		if err := send("a001 STARTTLS"); err != nil {
			return err
		}
		l, err = readLine()
		if err != nil || !strings.Contains(l, "OK") {
			return fmt.Errorf("STARTTLS refused: %s", strings.TrimSpace(l))
		}
		return nil
	case "pop3":
		l, err := readLine() // "+OK ..."
		if err != nil || !strings.HasPrefix(l, "+OK") {
			return fmt.Errorf("banner: %s", strings.TrimSpace(l))
		}
		if err := send("STLS"); err != nil {
			return err
		}
		l, err = readLine()
		if err != nil || !strings.HasPrefix(l, "+OK") {
			return fmt.Errorf("STLS refused: %s", strings.TrimSpace(l))
		}
		return nil
	case "ftp":
		if err := readReply("220"); err != nil {
			return fmt.Errorf("banner: %w", err)
		}
		if err := send("AUTH TLS"); err != nil {
			return err
		}
		return readReply("234")
	default:
		return fmt.Errorf("unknown starttls protocol %q (want smtp|imap|pop3|ftp)", proto)
	}
}

func dialStartTLSCfg(addr, proto string, cfg *tls.Config) (*tls.Conn, error) {
	raw, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return nil, err
	}
	if err := negotiate(proto, raw); err != nil {
		raw.Close()
		return nil, err
	}
	conn := tls.Client(raw, cfg)
	if err := conn.Handshake(); err != nil {
		raw.Close()
		return nil, err
	}
	return conn, nil
}

func dialStartTLS(addr, proto string, version uint16) (*tls.Conn, error) {
	return dialStartTLSCfg(addr, proto, &tls.Config{
		MinVersion:         version,
		MaxVersion:         version,
		InsecureSkipVerify: true,
	})
}

// HostStartTLS probes a STARTTLS endpoint: banner exchange, then the same
// version-floor sweep as a direct TLS host.
func HostStartTLS(addr, proto string) Result {
	r := Result{Host: addr, Via: proto}
	versions := []uint16{tls.VersionTLS10, tls.VersionTLS11, tls.VersionTLS12, tls.VersionTLS13}
	var lastConn *tls.Conn
	for _, v := range versions {
		conn, err := dialStartTLS(addr, proto, v)
		if err == nil {
			r.AcceptedVersions = append(r.AcceptedVersions, versionByID[v])
			if lastConn != nil {
				lastConn.Close()
			}
			lastConn = conn
		}
	}
	if lastConn == nil {
		r.Error = fmt.Sprintf("no TLS version accepted after %s STARTTLS", proto)
		return r
	}
	defer lastConn.Close()
	r.MinAccepted = r.AcceptedVersions[0]
	r.MaxAccepted = r.AcceptedVersions[len(r.AcceptedVersions)-1]
	fillFromConn(&r, lastConn)
	r.Risk, r.Note = assess(r, r.Note)
	return r
}
