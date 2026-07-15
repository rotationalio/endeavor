package backup

import (
	"archive/zip"
	"fmt"
	"path"

	"go.rtnl.ai/endeavor/pkg/backup/archivev1"
)

// zipDataJSONL finds a table payload using either data/foo_v1.jsonl or
// data/foo.jsonl. Existing archives use both conventions.
func zipDataJSONL(zr *zip.Reader, table string) (*zip.File, error) {
	for _, name := range archivev1.TableNames(table) {
		zpath := path.Join("data", name+".jsonl")
		for _, file := range zr.File {
			if file.Name == zpath {
				return file, nil
			}
		}
	}
	return nil, fmt.Errorf("%w: data/%s.jsonl", ErrManifestMissingTable, table)
}
