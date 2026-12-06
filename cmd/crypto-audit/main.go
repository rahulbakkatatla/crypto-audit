// crypto-audit - post-quantum crypto inventory CLI.
//
//	crypto-audit scan -target /path/to/repo[,/path2,...] [-out crypto-bom.json] [-html report.html]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rahulbakkatatla/crypto-audit/internal/contract"
	"github.com/rahulbakkatatla/crypto-audit/internal/model"
	"github.com/rahulbakkatatla/crypto-audit/internal/planner"
	"github.com/rahulbakkatatla/crypto-audit/internal/probe"
	"github.com/rahulbakkatatla/crypto-audit/internal/report"
	"github.com/rahulbakkatatla/crypto-audit/internal/scanner"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "scan":
		scanCmd()
	case "probe":
		probeCmd()
	case "plan":
		planCmd()
	case "comply":
		complyCmd()
	case "scaffold":
		scaffoldCmd()
	case "gate":
		gateCmd()
	case "version":
		fmt.Println("crypto-audit", scanner.ToolVersion)
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `crypto-audit - post-quantum crypto inventory scanner

Usage:
  crypto-audit scan -target <path>[,<path2>,...] [-out crypto-bom.json] [-html report.html]
  crypto-audit probe -host <host:port>[,<host:port>,...]   live TLS/cipher/cert check
  crypto-audit plan -in crypto-bom.json [-out MIGRATION_PLAN.md]   ordered worklist
  crypto-audit comply -in crypto-bom.json [-out COMPLIANCE.md]    NIST/CNSA 2.0 mapping
  crypto-audit scaffold -in crypto-bom.json [-out MIGRATION_TESTS.md]   interop test plan
  crypto-audit gate -in crypto-bom.json -max-risk high [-baseline old-bom.json]   CI gate (exit 1 on fail)
  crypto-audit version
`)
}

func probeCmd() {
	fs := flag.NewFlagSet("probe", flag.ExitOnError)
	hosts := fs.String("host", "", "comma-separated host:port list")
	starttls := fs.String("starttls", "", "STARTTLS protocol: smtp|imap|pop3|ftp")
	ciphers := fs.Bool("ciphers", false, "sweep accepted cipher suites (slower)")
	verify := fs.Bool("verify", false, "verify cert chain against system roots")
	if err := fs.Parse(os.Args[2:]); err != nil || *hosts == "" {
		fmt.Fprintln(os.Stderr, "error: -host is required")
		os.Exit(2)
	}
	for _, h := range strings.Split(*hosts, ",") {
		h = strings.TrimSpace(h)
		var r probe.Result
		if *starttls != "" {
			r = probe.HostStartTLS(h, *starttls)
		} else {
			r = probe.Host(h)
		}
		if r.Error != "" {
			fmt.Printf("%-40s ERROR: %s\n", h, r.Error)
			continue
		}
		if *ciphers {
			r.SweepCiphers()
		}
		fmt.Printf("%-40s accepts=%-22s cipher=%-28s cert-sig=%-18s exp=%s\n",
			h, strings.Join(r.AcceptedVersions, ","), r.CipherSuite, r.CertSigAlg, r.CertExpiry)
		fmt.Printf("%-40s risk=%s | %s\n", "", r.Risk, r.Note)
		if *verify {
			if verr := probe.VerifyChain(h); verr != "" {
				fmt.Printf("%-40s chain=INVALID: %s\n", "", verr)
			} else {
				fmt.Printf("%-40s chain=valid (system roots)\n", "")
			}
		}
		if r.Ciphers != nil {
			fmt.Printf("%-40s ciphers-accepted=%d weak=%s\n", "", len(r.Ciphers.Accepted), strings.Join(r.Ciphers.Weak, ","))
			fmt.Printf("%-40s rsa-key-exchange=%d\n", "", len(r.Ciphers.RSAKeyEx))
		}
	}
}

func planCmd() {
	fs := flag.NewFlagSet("plan", flag.ExitOnError)
	in := fs.String("in", "crypto-bom.json", "input crypto-BOM path")
	out := fs.String("out", "MIGRATION_PLAN.md", "output plan path")
	fs.Parse(os.Args[2:])

	data, err := os.ReadFile(*in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read failed:", err)
		os.Exit(1)
	}
	var rep model.Report
	if err := json.Unmarshal(data, &rep); err != nil {
		fmt.Fprintln(os.Stderr, "parse failed:", err)
		os.Exit(1)
	}
	md := planner.Build(rep)
	if err := os.WriteFile(*out, []byte(md), 0644); err != nil {
		fmt.Fprintln(os.Stderr, "write failed:", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "wrote", *out)
}

// loadReport reads a crypto-BOM produced by `scan`.
func loadReport(path string) model.Report {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read failed:", err)
		os.Exit(1)
	}
	var rep model.Report
	if err := json.Unmarshal(data, &rep); err != nil {
		fmt.Fprintln(os.Stderr, "parse failed:", err)
		os.Exit(1)
	}
	return rep
}

func writeOut(path, content string) {
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		fmt.Fprintln(os.Stderr, "write failed:", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "wrote", path)
}

func complyCmd() {
	fs := flag.NewFlagSet("comply", flag.ExitOnError)
	in := fs.String("in", "crypto-bom.json", "input crypto-BOM path")
	out := fs.String("out", "COMPLIANCE.md", "output compliance report path")
	fs.Parse(os.Args[2:])
	writeOut(*out, report.ComplianceMarkdown(loadReport(*in)))
}

func scaffoldCmd() {
	fs := flag.NewFlagSet("scaffold", flag.ExitOnError)
	in := fs.String("in", "crypto-bom.json", "input crypto-BOM path")
	out := fs.String("out", "MIGRATION_TESTS.md", "output test scaffold path")
	fs.Parse(os.Args[2:])
	writeOut(*out, planner.Scaffold(loadReport(*in)))
}

func gateCmd() {
	fs := flag.NewFlagSet("gate", flag.ExitOnError)
	in := fs.String("in", "crypto-bom.json", "input crypto-BOM path")
	maxRisk := fs.String("max-risk", "high", "fail threshold: low|medium|high|critical")
	baseline := fs.String("baseline", "", "previous BOM — only NEW findings fail")
	fs.Parse(os.Args[2:])

	threshold, err := report.ParseThreshold(*maxRisk)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	var base model.Report
	if *baseline != "" {
		base = loadReport(*baseline)
	}
	res := report.Gate(loadReport(*in), threshold, base)
	fmt.Print(report.FormatGate(res))
	if !res.Passed {
		os.Exit(1)
	}
}

func scanCmd() {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	targets := fs.String("target", "", "comma-separated repo paths to scan")
	out := fs.String("out", "crypto-bom.json", "output JSON path")
	html := fs.String("html", "", "optional HTML report path")
	if err := fs.Parse(os.Args[2:]); err != nil {
		os.Exit(2)
	}
	if *targets == "" {
		fmt.Fprintln(os.Stderr, "error: -target is required")
		os.Exit(2)
	}

	var rep model.Report
	rep.GeneratedAt = time.Now()

	for _, t := range strings.Split(*targets, ",") {
		t = strings.TrimSpace(t)
		fmt.Fprintf(os.Stderr, "scanning %s ...\n", t)
		res, err := scanner.ScanTarget(t)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  warning: %v\n", err)
		}
		rep.Scans = append(rep.Scans, res)
		fmt.Fprintf(os.Stderr, "  %d findings (%s)\n",
			res.Summary.Total, strings.Join(res.Summary.VulnerableAlgorithms, ", "))
	}

	rep.ContractEdges = contract.BuildEdges(rep.Scans)
	if len(rep.ContractEdges) > 0 {
		fmt.Fprintf(os.Stderr, "contract edges: %d shared key/config refs across targets\n", len(rep.ContractEdges))
	}

	if err := report.WriteJSON(rep, *out); err != nil {
		fmt.Fprintln(os.Stderr, "write failed:", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "wrote", *out)
	if *html != "" {
		if err := report.WriteHTML(rep, *html); err != nil {
			fmt.Fprintln(os.Stderr, "html failed:", err)
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, "wrote", *html)
	}
}
