package report

import (
	"html/template"
	"os"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

const tpl = `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>Crypto-BOM Report - crypto-audit</title>
<style>
 body{font-family:system-ui,sans-serif;margin:2rem;color:#1a1a2e}
 h1{font-size:1.4rem} h2{font-size:1.1rem;margin-top:2rem}
 .card{display:inline-block;padding:0.6rem 1rem;border-radius:8px;margin-right:0.5rem;color:#fff;font-weight:600}
 .CRITICAL{background:#b00020}.HIGH{background:#e65100}.MEDIUM{background:#f9a825;color:#222}
 .LOW{background:#2e7d32}.INFO{background:#546e7a}
 table{border-collapse:collapse;width:100%;font-size:0.85rem}
 th,td{border:1px solid #ddd;padding:0.4rem 0.5rem;text-align:left;vertical-align:top}
 th{background:#f0f0f5} code{background:#f4f4f8;padding:0 3px;border-radius:3px;font-size:0.8rem}
 .risk{font-weight:700;font-size:0.75rem;padding:0.1rem 0.4rem;border-radius:4px;color:#fff}
</style></head><body>
<h1>Crypto-BOM &mdash; post-quantum inventory</h1>
<p>Generated: {{.GeneratedAt.Format "2006-01-02 15:04"}} &middot; {{len .Scans}} target(s) scanned</p>
{{range .Scans}}
<h2>Target: <code>{{.Target}}</code></h2>
<p>{{range $r,$c := .Summary.ByRisk}}<span class="card {{$r}}">{{$r}}: {{$c}}</span>{{end}}</p>
<p><b>Vulnerable algorithms:</b> {{range .Summary.VulnerableAlgorithms}}<code>{{.}}</code> {{end}}</p>
<table>
<tr><th>File:line</th><th>In</th><th>Kind</th><th>Algorithm</th><th>Risk</th><th>Context</th><th>Replacement</th><th>Evidence</th><th>Note</th></tr>
{{range .Findings}}<tr>
<td><code>{{.File}}:{{.Line}}</code></td><td>{{if .Container}}<code>{{.Container}}()</code>{{end}}</td><td>{{.Kind}}</td><td><code>{{.Algorithm}}</code></td>
<td><span class="risk {{.Risk}}">{{.Risk}}</span></td><td>{{if ne .Context "source"}}{{.Context}}{{end}}</td>
<td><span class="risk {{.Risk}}">{{.Risk}}</span></td><td>{{.Replacement}}</td>
<td><code>{{.Evidence}}</code></td><td>{{.Note}}</td></tr>{{end}}
</table>
{{if .Dependencies}}<h3>Crypto-related dependencies</h3><table>
<tr><th>Group</th><th>Artifact</th><th>Version</th><th>Note</th></tr>
{{range .Dependencies}}{{if .CryptoRelated}}<tr><td>{{.GroupID}}</td><td><code>{{.ArtifactID}}</code></td><td>{{.Version}}</td><td>{{.Note}}</td></tr>{{end}}{{end}}
</table>{{end}}
{{end}}
{{if .ContractEdges}}<h2>Contract edges (shared key/config material across targets)</h2>
<table><tr><th>Key</th><th>Shared by</th><th>Note</th></tr>
{{range .ContractEdges}}<tr><td><code>{{.Key}}</code></td><td>{{range .Targets}}<code>{{.}}</code> {{end}}</td><td>{{.Note}}</td></tr>{{end}}
</table>{{end}}
</body></html>`

// WriteHTML renders a self-contained HTML report.
func WriteHTML(r model.Report, path string) error {
	t, err := template.New("report").Parse(tpl)
	if err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return t.Execute(f, r)
}
