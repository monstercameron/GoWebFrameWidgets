package kit

import "github.com/monstercameron/GoWebFrameWerks/web/device"

// FileRejectionReason identifies why a selected file was rejected.
type FileRejectionReason string

const (
	// FileTooMany is reported for every file in a batch exceeding MaxFiles.
	FileTooMany FileRejectionReason = "too_many_files"
	// FileTooLarge is reported when a file exceeds MaxFileBytes.
	FileTooLarge FileRejectionReason = "file_too_large"
	// FileBatchTooLarge is reported when the batch exceeds MaxTotalBytes.
	FileBatchTooLarge FileRejectionReason = "batch_too_large"
	// FileInvalid is reported when ValidateFile returns a non-zero reason.
	FileInvalid FileRejectionReason = "invalid_file"
)

// FileRejection describes one rejected file. Position is its zero-based
// position in the original selection, including when multiple files fail.
type FileRejection struct {
	Position int
	File     device.File
	Code     FileRejectionReason
	Reason   Text
}

// ValidateFiles applies count, size and custom metadata validation in order.
// A non-empty result means the entire batch must be rejected. It never reads
// file contents; applications must revalidate uploads on the server.
func ValidateFiles(files []device.File, maxFiles int, maxFileBytes, maxTotalBytes int64, validate func(device.File) Text) []FileRejection {
	rejections := make([]FileRejection, 0)
	tooMany := maxFiles > 0 && len(files) > maxFiles
	tooLarge := false
	if maxTotalBytes > 0 {
		remaining := maxTotalBytes
		for _, file := range files {
			if file.Size < 0 || file.Size > remaining {
				tooLarge = true
				break
			}
			remaining -= file.Size
		}
	}
	for i, file := range files {
		switch {
		case tooMany:
			rejections = append(rejections, FileRejection{Position: i, File: file, Code: FileTooMany, Reason: Msg("kit.file.too_many")})
		case tooLarge:
			rejections = append(rejections, FileRejection{Position: i, File: file, Code: FileBatchTooLarge, Reason: Msg("kit.file.batch_large")})
		case file.Size < 0 || (maxFileBytes > 0 && file.Size > maxFileBytes):
			rejections = append(rejections, FileRejection{Position: i, File: file, Code: FileTooLarge, Reason: Msg("kit.file.too_large")})
		case validate != nil:
			if reason := validate(file); !reason.Zero() {
				rejections = append(rejections, FileRejection{Position: i, File: file, Code: FileInvalid, Reason: reason})
			}
		}
	}
	return rejections
}
