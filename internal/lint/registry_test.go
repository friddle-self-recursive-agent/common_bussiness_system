package lint

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDocTypeRegistry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scheme.yaml")
	write := func(doc string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(doc), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("kind: Scheme\nspec:\n  docTypes:\n    - name: order\n      other: retained\n    - name: receipt\n")
	got, err := LoadDocTypeRegistry(path)
	if err != nil || len(got) != 2 || !got["order"] || !got["receipt"] {
		t.Fatalf("%v %v", got, err)
	}
	for _, doc := range []string{"spec: {docTypes: []}", "spec: {docTypes: wrong}"} {
		write(doc)
		if _, err := LoadDocTypeRegistry(path); err == nil {
			t.Fatal("invalid registry accepted")
		}
	}
}
