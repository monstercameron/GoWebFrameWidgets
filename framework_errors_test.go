package assets_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Reaching past the framework's API must be recorded in FRAMEWORK_ERRORS.md.
func TestFrameworkWorkaroundsAreLogged(t *testing.T) {
	log, err := os.ReadFile("FRAMEWORK_ERRORS.md")
	if err != nil {
		t.Fatal(err)
	}
	escape := regexp.MustCompile(`"syscall/js"|\.Raw\(\)|\.JS\(\)|\.RawHTML\(|css\.RawDecl\(|css\.UnsafeExternalClass\(`)
	err = filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "dist") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if found := escape.Find(src); found != nil && !strings.Contains(string(log), "`"+filepath.ToSlash(path)+"`") {
			t.Errorf("%s uses %s: add an entry to FRAMEWORK_ERRORS.md, or use the framework's API", filepath.ToSlash(path), found)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// An entry that names a file which is gone is out of date.
	for _, m := range regexp.MustCompile("`([a-z_/]+\\.go)`").FindAllStringSubmatch(string(log), -1) {
		if _, err := os.Stat(filepath.FromSlash(m[1])); err != nil {
			t.Errorf("FRAMEWORK_ERRORS.md names %s, which does not exist", m[1])
		}
	}
}
