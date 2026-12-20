package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadManifestTracksGenericFieldsMethodsAndTokens(t *testing.T) {
	root := t.TempDir()
	write := func(path, contents string) {
		t.Helper()
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("widgets/options.go", "package widgets\ntype Options[T any] struct { Value T; Key string }\nfunc (o Options[T]) Read() T { return o.Value }\nfunc Build[T comparable](x T) T { return x }\n")
	write("ds/tables.go", "package ds\nconst themedTable = `--fw-bg|white|black\n--fw-space-sm|1rem`\n")
	got, err := readManifest(root, map[string]bool{"widgets": true, "ds": true})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"api:widgets.Options", "field:widgets.Options.Key", "field:widgets.Options.Value", "api:widgets.Options[T].Read", "api:widgets.Build", "token:--fw-bg", "token:--fw-space-sm"} {
		if _, ok := got[key]; !ok {
			t.Errorf("manifest missing %q; got keys %v", key, got)
		}
	}
}

func TestDiffRejectsUndocumentedBreakAndAllowsExplicitMigration(t *testing.T) {
	base := map[string]string{"api:kit.Options": "Options struct{ Label string }", "field:kit.Options.Label": "string", "token:--fw-focus": "blue"}
	head := map[string]string{"api:kit.Options": "Options struct{ Title string }", "field:kit.Options.Title": "string", "token:--fw-focus": "navy"}
	_, breaking := diff(base, head, map[string]bool{})
	if len(breaking) != 3 {
		t.Fatalf("got %d undocumented breaks, want 3: %v", len(breaking), breaking)
	}
	_, breaking = diff(base, head, map[string]bool{"api:kit.Options": true, "field:kit.Options.Label": true, "token:--fw-focus": true})
	if len(breaking) != 0 {
		t.Fatalf("got undocumented breaks after migration entries: %v", breaking)
	}
}

func TestReadManifestTracksStructComparability(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "kit", "value.go")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("package kit\ntype Value struct { Count int }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	comparable, err := readManifest(root, map[string]bool{"kit": true})
	if err != nil {
		t.Fatal(err)
	}
	if comparable["comparable:kit.Value"] != "true" {
		t.Fatalf("got comparability %q, want true", comparable["comparable:kit.Value"])
	}
	if err := os.WriteFile(path, []byte("package kit\ntype Value struct { Count int; Tags []string }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	nonComparable, err := readManifest(root, map[string]bool{"kit": true})
	if err != nil {
		t.Fatal(err)
	}
	if nonComparable["comparable:kit.Value"] != "false" {
		t.Fatalf("got comparability %q, want false", nonComparable["comparable:kit.Value"])
	}
}

func TestReadManifestIgnoresUnexportedAndTests(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "x.go"), []byte("package sample\ntype Public struct { hidden int }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "x_test.go"), []byte("package sample\ntype TestOnly struct{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := readManifest(root, map[string]bool{"x.go": true})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got["field:Public.hidden"]; ok {
		t.Fatal("unexported field was included")
	}
	if _, ok := got["api:TestOnly"]; ok {
		t.Fatal("test declaration was included")
	}
}
