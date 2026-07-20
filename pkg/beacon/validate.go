package beacon

import (
	"os"

	"go.rtnl.ai/endeavor/pkg/horizon/archive"
	"go.rtnl.ai/endeavor/pkg/server/horizon"
)

// zipOK reports whether path points to a non-empty file that validates as a
// Horizon task archive.
func zipOK(path string) (ok bool, err error) {
	// Check if the file exists and obtain its info.
	var st os.FileInfo
	if st, err = os.Stat(path); err != nil {
		// If the file does not exist, consider it not OK (but not an error).
		if os.IsNotExist(err) {
			return false, nil
		}
		// For all other stat errors, return error.
		return false, err
	}

	// Must be a regular file and not empty.
	if st.IsDir() || st.Size() == 0 {
		return false, nil
	}

	// Try to open the archive in read mode.
	var loader *archive.File
	if loader, err = archive.Open(path, archive.ModeRead); err != nil {
		return false, &ArchiveError{Op: "open", Err: err}
	}
	defer loader.Close()

	// Attempt to load handlers from the archive (validates structure/content).
	// TODO: don't use the handlers for validation.
	if _, err = horizon.Handlers(loader); err != nil {
		return false, &ArchiveError{Op: "handlers", Err: err}
	}

	// If all checks pass, the archive is valid.
	return true, nil
}
