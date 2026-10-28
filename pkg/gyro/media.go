package gyro

import (
	"bytes"
	"context"
	"crypto/sha256"
	"hash"
	"io"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/attachments"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/x/mime"
)

// Create a media object from a horizon attachment for storage.
func (g *Gyro) createMedia(ctx context.Context, attachment *attachments.Attachment) (media *models.Media, err error) {
	var (
		data   []byte
		stream io.Reader
		h      hash.Hash
	)
	if data, err = attachment.Bytes(ctx); err != nil {
		return nil, err
	}

	h = sha256.New()
	stream = io.TeeReader(bytes.NewReader(data), h)

	media = &models.Media{
		Name:     attachment.Filename,
		FileSize: int64(len(data)),
	}

	if media.URI, err = g.blobs.Put(ctx, stream); err != nil {
		return nil, err
	}
	media.Checksum = h.Sum(nil)

	if media.ContentType, err = mime.ParseMimeType(attachment.ContentType); err != nil {
		return nil, err
	}
	media.Modality = modality.FromMimeType(media.ContentType)

	return media, nil
}
