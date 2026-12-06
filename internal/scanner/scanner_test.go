package scanner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

const sampleJava = `package x;
import javax.crypto.Cipher;
public class A {
  void go() throws Exception {
    Cipher c = Cipher.getInstance("AES/CBC/PKCS5Padding");
    KeyPairGenerator g = KeyPairGenerator.getInstance("RSA");
    Signature s = Signature.getInstance("SHA256WithRSA");
    String t = "AES/CBC/PKCS5Padding";
  }
}`

func TestScanJavaFindsAlgorithms(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "A.java")
	if err := os.WriteFile(path, []byte(sampleJava), 0644); err != nil {
		t.Fatal(err)
	}
	res, err := ScanTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	var gotAES, gotRSA bool
	for _, f := range res.Findings {
		if f.Algorithm == "AES" {
			gotAES = true
		}
		if f.Algorithm == "RSA" && f.Risk != model.RiskHigh && f.Risk != model.RiskLow {
			t.Fatalf("unexpected RSA risk %s", f.Risk)
		}
		if f.Algorithm == "RSA" {
			gotRSA = true
		}
	}
	if !gotAES || !gotRSA {
		t.Fatalf("expected AES and RSA findings, got %+v", res.Findings)
	}
}

func TestConfigKeyExtraction(t *testing.T) {
	dir := t.TempDir()
	yml := "security:\n  jwtPrivateKey: \"test\"\n  dbPassword: s3cr3t\n"
	path := filepath.Join(dir, "app.yml")
	if err := os.WriteFile(path, []byte(yml), 0644); err != nil {
		t.Fatal(err)
	}
	res, err := ScanTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	var sawPrivKey bool
	for _, r := range res.ConfigRefs {
		if r.Key == "jwtPrivateKey" {
			sawPrivKey = true
			if !r.Placeholder {
				t.Fatalf("expected placeholder=true for 'test' value")
			}
		}
	}
	if !sawPrivKey {
		t.Fatal("jwtPrivateKey config ref not captured")
	}
}

func TestPEMInNonJavaFileDetected(t *testing.T) {
	dir := t.TempDir()
	py := "key = \"\"\"\n-----BEGIN RSA PRIVATE KEY-----\nMIIEow...\"\"\"\n"
	path := filepath.Join(dir, "creds.py")
	if err := os.WriteFile(path, []byte(py), 0644); err != nil {
		t.Fatal(err)
	}
	res, err := ScanTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, f := range res.Findings {
		if f.Kind == model.KindKeyMaterial {
			found = true
		}
	}
	if !found {
		t.Fatal("PEM block in .py file not detected")
	}
}
