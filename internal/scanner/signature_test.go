package scanner

import "testing"

func TestSignatureAccMultiLine(t *testing.T) {
	acc := &signatureAcc{}
	feeds := []struct {
		line     string
		wantName string
		wantDecl bool
	}{
		{"    public void caller() {", "caller", true},
		{"        target(1, 2);", "", false},
		{"    public int target(", "", false},
		{"        int a,", "", false},
		{"        int b) {", "target", true},
		{"    // } in a comment doesn't end things", "", false},
		{"    private String nl(", "", false},
		{"        ) {", "nl", true},
	}
	for i, f := range feeds {
		name, ok := acc.feed(f.line)
		if ok != f.wantDecl || name != f.wantName {
			t.Fatalf("line %d %q: got (%q,%v) want (%q,%v)", i, f.line, name, ok, f.wantName, f.wantDecl)
		}
	}
}
