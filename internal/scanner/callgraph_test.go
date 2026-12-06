package scanner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

func writeFixture(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestJavaCallGraphTypeResolution(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "SignerA.java", `public class SignerA {
	public void sign() { }
	public void run() {
		SignerA a = new SignerA();
		a.sign();
	}
}`)
	writeFixture(t, dir, "SignerB.java", `public class SignerB {
	public void sign() { }
}`)
	edges := buildJavaCallGraph(dir, []string{
		filepath.Join(dir, "SignerA.java"), filepath.Join(dir, "SignerB.java"),
	})
	var found *model.CallEdge
	for i := range edges {
		if edges[i].Caller == "run" && edges[i].Callee == "sign" {
			found = &edges[i]
		}
	}
	if found == nil {
		t.Fatal("expected run->sign edge")
	}
	if found.CalleeFile != "SignerA.java" {
		t.Fatalf("var.method() resolved to wrong class: %s", found.CalleeFile)
	}
}

func TestPythonCallGraphIndentScope(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "worker.py", `def helper():
    return 1

class Pipeline:
    def run(self):
        x = helper()
        return x

def outside():
    return None
`)
	edges := buildPythonCallGraph(dir, []string{filepath.Join(dir, "worker.py")})
	var found bool
	for _, e := range edges {
		if e.Caller == "Pipeline.run" && e.Callee == "helper" {
			found = true
		}
		if e.Caller == "outside" {
			t.Fatalf("module-level-adjacent def leaked scope: %+v", e)
		}
	}
	if !found {
		t.Fatalf("expected Pipeline.run->helper edge, got %+v", edges)
	}
}

func TestJSCallGraphArrowAndMethod(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "app.js", `function verify() {
  return 1;
}

const sign = (data) => {
  const s = "literal } brace";
  return verify() && s;
};
`)
	edges := buildJSCallGraph(dir, []string{filepath.Join(dir, "app.js")})
	var found bool
	for _, e := range edges {
		if e.Caller == "sign" && e.Callee == "verify" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected sign->verify edge, got %+v", edges)
	}
}
