package scanner

import "testing"

func TestFileContext(t *testing.T) {
	cases := map[string]string{
		"src/auth/jwt.go":                    "source",
		"builtin/pki/backend_test.go":        "test",
		"api/test-fixtures/keys/pkioutput":   "fixture",
		"vendor/x/testdata/ca.pem":           "fixture",
		"__tests__/sign.test.js":             "test",
		"lib/helper.spec.ts":                 "test",
		"examples/demo/main.py":              "example",
		"docs/algorithms.md":                 "docs",
		"gen/service.pb.go":                  "generated",
	}
	for path, want := range cases {
		if got := fileContext(path); got != want {
			t.Errorf("fileContext(%q) = %q, want %q", path, got, want)
		}
	}
}
