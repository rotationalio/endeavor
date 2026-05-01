package postgres_test

import (
	"context"
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

func (s *storeTestSuite) TestListMedia() {
	ctx := context.Background()
	userID := MustParseHexULID("0199ce7f000100000000000000000001")

	s.Run("NoFilters", func() {
		page, err := s.store.ListMedia(ctx, nil)
		s.NoError(err)
		s.NotNil(page)
		s.NotNil(page.Media)
		s.GreaterOrEqual(len(page.Media), 3, "expected at least 3 media from testdata")
	})

	s.Run("FilterByContentType", func() {
		ct := "application/pdf"
		page, err := s.store.ListMedia(ctx, &models.MediaCursor{ContentType: &ct})
		s.NoError(err)
		s.NotNil(page)
		s.NotNil(page.Media)
		s.GreaterOrEqual(len(page.Media), 2)
		for _, m := range page.Media {
			s.Equal("application/pdf", m.ContentType)
		}
	})

	s.Run("FilterByCreatedBy", func() {
		page, err := s.store.ListMedia(ctx, &models.MediaCursor{CreatedBy: &userID})
		s.NoError(err)
		s.NotNil(page)
		s.NotNil(page.Media)
		s.GreaterOrEqual(len(page.Media), 3)
		for _, m := range page.Media {
			s.True(m.CreatedBy.Valid)
			s.Equal(userID, m.CreatedBy.ULID)
		}
	})

	s.Run("FilterByContentTypeAndCreatedBy", func() {
		ct := "image/png"
		page, err := s.store.ListMedia(ctx, &models.MediaCursor{ContentType: &ct, CreatedBy: &userID})
		s.NoError(err)
		s.NotNil(page)
		s.NotNil(page.Media)
		s.GreaterOrEqual(len(page.Media), 1)
		for _, m := range page.Media {
			s.Equal("image/png", m.ContentType)
			s.True(m.CreatedBy.Valid)
			s.Equal(userID, m.CreatedBy.ULID)
		}
	})

	s.Run("NoMatchReturnsEmpty", func() {
		ct := "application/nonexistent"
		page, err := s.store.ListMedia(ctx, &models.MediaCursor{ContentType: &ct})
		s.NoError(err)
		s.NotNil(page)
		s.NotNil(page.Media)
		s.Empty(page.Media)
	})
}

func (s *storeTestSuite) TestCreateMedia() {
	ctx := context.Background()
	userID := MustParseHexULID("0199ce7f000100000000000000000001")

	s.Run("Success", func() {
		in := &models.Media{
			Name:        "create-test.txt",
			URI:         "s3://bucket/create-test.txt",
			ContentType: "text/plain",
			FileSize:    10,
			Checksum:    []byte("sha256-test-abc"),
			CreatedBy:   ulid.NullULID{ULID: userID, Valid: true},
		}
		err := s.store.CreateMedia(ctx, in)
		s.NoError(err)
		s.False(in.ID.IsZero(), "expected ID to be set after create")

		got, err := s.store.RetrieveMedia(ctx, in.ID)
		s.NoError(err)
		s.NotNil(got)
		s.True(got.ID.Equals(in.ID))
		s.Equal("create-test.txt", got.Name)
		s.Equal("s3://bucket/create-test.txt", got.URI)
		s.True(got.CreatedBy.Valid)
		s.True(got.CreatedBy.ULID.Equals(userID))
	})

	s.Run("ErrNoIDOnCreate", func() {
		in := &models.Media{
			BaseModel:   models.BaseModel{ID: ulid.Make()},
			Name:        "x",
			URI:         "s3://b/k",
			ContentType: "application/octet-stream",
			FileSize:    0,
			Checksum:    []byte("sha256-test-def"),
			CreatedBy:   ulid.NullULID{ULID: userID, Valid: true},
		}
		err := s.store.CreateMedia(ctx, in)
		s.Error(err)
		s.True(errors.Is(err, errors.ErrNoIDOnCreate))
	})

	s.Run("EmptyNameDefaultsToIDBin", func() {
		in := &models.Media{
			Name:        "",
			URI:         "s3://bucket/unnamed.bin",
			ContentType: "application/octet-stream",
			FileSize:    10,
			Checksum:    []byte("sha256-test-ghi"),
			CreatedBy:   ulid.NullULID{ULID: userID, Valid: true},
		}
		err := s.store.CreateMedia(ctx, in)
		s.NoError(err)
		s.False(in.ID.IsZero())
		want := strings.ToLower(in.ID.String()) + ".bin"
		s.Equal(want, in.Name)

		got, err := s.store.RetrieveMedia(ctx, in.ID)
		s.NoError(err)
		s.Equal(want, got.Name)
	})
}

func (s *storeTestSuite) TestRetrieveMedia() {
	ctx := context.Background()
	existingID := MustParseHexULID("0199ce8d000100000000000000000001")

	s.Run("Existing", func() {
		m, err := s.store.RetrieveMedia(ctx, existingID)
		s.NoError(err)
		s.NotNil(m)
		s.True(m.ID.Equals(existingID))
		s.Equal("doc.pdf", m.Name)
		s.Equal("application/pdf", m.ContentType)
	})

	s.Run("NonExistent", func() {
		m, err := s.store.RetrieveMedia(ctx, ulid.Make())
		s.Error(err)
		s.True(errors.Is(err, errors.ErrNotFound))
		s.Nil(m)
	})

	s.Run("ZeroID", func() {
		m, err := s.store.RetrieveMedia(ctx, ulid.ULID{})
		s.Error(err)
		s.True(errors.Is(err, errors.ErrMissingID))
		s.Nil(m)
	})
}

func (s *storeTestSuite) TestUpdateMedia() {
	ctx := context.Background()
	userID := MustParseHexULID("0199ce7f000100000000000000000001")

	s.Run("Success", func() {
		in := &models.Media{
			Name:        "update-test.txt",
			URI:         "s3://bucket/update-test.txt",
			ContentType: "text/plain",
			FileSize:    0,
			Checksum:    []byte("sha256-test-ghi"),
			CreatedBy:   ulid.NullULID{ULID: userID, Valid: true},
		}
		err := s.store.CreateMedia(ctx, in)
		s.NoError(err)

		in.Name = "update-test-renamed.txt"
		in.Description = sql.NullString{String: "Updated desc", Valid: true}
		err = s.store.UpdateMedia(ctx, in)
		s.NoError(err)

		got, err := s.store.RetrieveMedia(ctx, in.ID)
		s.NoError(err)
		s.Equal("update-test-renamed.txt", got.Name)
		s.True(got.Description.Valid)
		s.Equal("Updated desc", got.Description.String)
	})

	s.Run("ErrMissingID", func() {
		err := s.store.UpdateMedia(ctx, &models.Media{Name: "x", URI: "s3://b/k", ContentType: "application/octet-stream"})
		s.Error(err)
		s.True(errors.Is(err, errors.ErrMissingID))
	})

	s.Run("ErrNotFound", func() {
		in := &models.Media{
			BaseModel:   models.BaseModel{ID: ulid.Make()},
			Name:        "x",
			URI:         "s3://b/k",
			ContentType: "application/octet-stream",
		}
		err := s.store.UpdateMedia(ctx, in)
		s.Error(err)
		s.True(errors.Is(err, errors.ErrNotFound))
	})
}

func (s *storeTestSuite) TestDeleteMedia() {
	ctx := context.Background()
	userID := MustParseHexULID("0199ce7f000100000000000000000001")

	s.Run("Success", func() {
		in := &models.Media{
			Name:        "delete-test.txt",
			URI:         "s3://bucket/delete-test.txt",
			ContentType: "text/plain",
			FileSize:    0,
			Checksum:    []byte("sha256-test-jkl"),
			CreatedBy:   ulid.NullULID{ULID: userID, Valid: true},
		}
		err := s.store.CreateMedia(ctx, in)
		s.NoError(err)
		id := in.ID

		err = s.store.DeleteMedia(ctx, id)
		s.NoError(err)

		_, err = s.store.RetrieveMedia(ctx, id)
		s.Error(err)
		s.True(errors.Is(err, errors.ErrNotFound))
	})

	s.Run("ErrMissingID", func() {
		err := s.store.DeleteMedia(ctx, ulid.ULID{})
		s.Error(err)
		s.True(errors.Is(err, errors.ErrMissingID))
	})

	s.Run("ErrNotFound", func() {
		err := s.store.DeleteMedia(ctx, ulid.Make())
		s.Error(err)
		s.True(errors.Is(err, errors.ErrNotFound))
	})
}
