package mock

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	ListReleases        = "ListReleases"
	ListReleasesForTask = "ListReleasesForTask"
	ListModelReleases   = "ListModelReleases"
	CreateRelease       = "CreateRelease"
	RetrieveRelease     = "RetrieveRelease"
	UpdateRelease       = "UpdateRelease"
	DeleteRelease       = "DeleteRelease"
	LatestRelease       = "LatestRelease"
	CloneRelease        = "CloneRelease"
)

func (s *Store) ListReleases(f filter.ListFilter) (tidal.Cursor[*models.Release], error) {
	if s.OnListReleases != nil {
		s.calls[ListReleases]++
		return s.OnListReleases(f)
	}
	panic(errors.Fmt("%s callback is not mocked", ListReleases))
}

func (s *Store) ListReleasesForTask(id sql.NamedArg, f *filter.Filter) (tidal.Cursor[*models.Release], error) {
	if s.OnListReleasesForTask != nil {
		s.calls[ListReleasesForTask]++
		return s.OnListReleasesForTask(id, f)
	}
	panic(errors.Fmt("%s callback is not mocked", ListReleasesForTask))
}

func (s *Store) ListModelReleases(modelID ulid.ULID, f *filter.Filter) (tidal.Cursor[*models.Release], error) {
	if s.OnListModelReleases != nil {
		s.calls[ListModelReleases]++
		return s.OnListModelReleases(modelID, f)
	}
	panic(errors.Fmt("%s callback is not mocked", ListModelReleases))
}

func (s *Store) CreateRelease(r *models.Release) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnCreateRelease != nil {
		s.calls[CreateRelease]++
		return s.OnCreateRelease(r)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateRelease))
}

func (s *Store) RetrieveRelease(id ulid.ULID) (*models.Release, error) {
	if s.OnRetrieveRelease != nil {
		s.calls[RetrieveRelease]++
		return s.OnRetrieveRelease(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveRelease))
}

func (s *Store) UpdateRelease(r *models.Release) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateRelease != nil {
		s.calls[UpdateRelease]++
		return s.OnUpdateRelease(r)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateRelease))
}

func (s *Store) DeleteRelease(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteRelease != nil {
		s.calls[DeleteRelease]++
		return s.OnDeleteRelease(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteRelease))
}

func (s *Store) LatestRelease(id sql.NamedArg, environmentID ulid.ULID) (*models.Release, error) {
	if s.OnLatestRelease != nil {
		s.calls[LatestRelease]++
		return s.OnLatestRelease(id, environmentID)
	}
	panic(errors.Fmt("%s callback is not mocked", LatestRelease))
}

func (s *Store) CloneRelease(r *models.Release, environmentID ulid.ULID) (*models.Release, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCloneRelease != nil {
		s.calls[CloneRelease]++
		return s.OnCloneRelease(r, environmentID)
	}
	panic(errors.Fmt("%s callback is not mocked", CloneRelease))
}
