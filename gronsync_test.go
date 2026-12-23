package oneoffhax_test

// gron2shell and gronval share a parser: identifier.go, statements.go,
// token.go and ungron.go must stay byte-identical in both directories.
// Only main.go (formatStatement) intentionally differs:
// gron2shell renders key=value shell assignments, gronval renders values only.

import (
	"os"
	"testing"
)

func TestGronParserFilesInSync(t *testing.T) {
	files := []string{"identifier.go", "statements.go", "token.go", "ungron.go"}
	for _, f := range files {
		a, err := os.ReadFile("gron2shell/" + f)
		if err != nil {
			t.Fatalf("read gron2shell/%s: %s", f, err)
		}
		b, err := os.ReadFile("gronval/" + f)
		if err != nil {
			t.Fatalf("read gronval/%s: %s", f, err)
		}
		if string(a) != string(b) {
			t.Errorf("gron2shell/%s and gronval/%s have diverged; keep the shared parser in sync (only main.go should differ)", f, f)
		}
	}
}
