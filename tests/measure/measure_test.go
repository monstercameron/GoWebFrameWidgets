package measure_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWasmFixturesBuild(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	for _, name := range []string{"shell", "button", "icon", "datatable", "families"} {
		t.Run(name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), name+".wasm")
			cmd := exec.Command("go", "build", "-tags", "production", "-trimpath", "-o", out, "./tests/measure/fixtures/"+name)
			cmd.Dir = root
			cmd.Env = wasmEnvironment()
			if data, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("go build fixture: %v\n%s", err, data)
			}
			data, err := os.ReadFile(out)
			if err != nil {
				t.Fatalf("read Wasm output: %v", err)
			}
			if len(data) < 4 || string(data[:4]) != "\x00asm" {
				t.Fatalf("got %q, want Wasm magic", data[:min(len(data), 4)])
			}
			if name == "icon" {
				if !bytes.Contains(data, []byte("m5 12 4 4L19 6")) {
					t.Fatal("check icon path missing from fixture")
				}
				for _, unused := range []string{"M18 6 6 18 M6 6l12 12", "M19 12H5 M12 19l-7-7 7-7", "M5 12h14 M12 5l7 7-7 7"} {
					if bytes.Contains(data, []byte(unused)) {
						t.Errorf("unused icon path %q in check-only Wasm", unused)
					}
				}
			}
		})
	}
}

func wasmEnvironment() []string {
	env := make([]string, 0, len(os.Environ())+2)
	for _, item := range os.Environ() {
		if strings.HasPrefix(item, "GOOS=") || strings.HasPrefix(item, "GOARCH=") {
			continue
		}
		env = append(env, item)
	}
	return append(env, "GOOS=js", "GOARCH=wasm")
}
