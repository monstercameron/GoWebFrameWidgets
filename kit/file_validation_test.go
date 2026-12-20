package kit

import (
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/web/device"
)

func TestValidateFilesRejectsWholeBatchByMetadata(t *testing.T) {
	files := []device.File{
		device.NewMemoryFile("same.txt", "text/plain", []byte("ok")),
		device.NewMemoryFile("same.txt", "text/plain", []byte("oversize")),
	}
	rejected := ValidateFiles(files, 0, 4, 0, nil)
	if len(rejected) != 1 || rejected[0].Position != 1 || rejected[0].Code != FileTooLarge {
		t.Fatalf("got %#v, want only position 1 rejected as too large", rejected)
	}
	rejected = ValidateFiles(files, 1, 0, 0, nil)
	if len(rejected) != 2 || rejected[0].Position != 0 || rejected[1].Position != 1 || rejected[0].Code != FileTooMany {
		t.Fatalf("got %#v, want both original positions rejected for count", rejected)
	}
	rejected = ValidateFiles(files, 0, 0, 5, nil)
	if len(rejected) != 2 || rejected[0].Code != FileBatchTooLarge {
		t.Fatalf("got %#v, want batch-size rejection for each file", rejected)
	}
}

func TestValidateFilesPreservesUnicodeDuplicateAndZeroByteFiles(t *testing.T) {
	files := []device.File{
		device.NewMemoryFile("résumé.txt", "text/plain", nil),
		device.NewMemoryFile("résumé.txt", "text/plain", []byte("x")),
	}
	if got := ValidateFiles(files, 2, 1, 1, nil); len(got) != 0 {
		t.Fatalf("got %#v, want both files accepted", got)
	}
}

func TestValidateFilesRejectsOverflow(t *testing.T) {
	files := []device.File{{Size: 1 << 62}, {Size: 1 << 62}}
	got := ValidateFiles(files, 0, 0, 1<<63-1, nil)
	if len(got) != 2 || got[0].Code != FileBatchTooLarge {
		t.Fatalf("got %v, want both files rejected for combined size", got)
	}
}
