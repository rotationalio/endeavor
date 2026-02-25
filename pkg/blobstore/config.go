package blobstore

import "go.rtnl.ai/endeavor/pkg/errors"

type BlobStoreConfig struct {
	URI string `default:"folder:///blobstore" desc:"the URI that blobs will be stored in for the BlobStore interface"`
}

func (c *BlobStoreConfig) Validate() (err error) {
	if c.URI == "" {
		err = errors.ConfigError(err, errors.RequiredConfig("blobstore", "uri"))
	}

	return err
}
