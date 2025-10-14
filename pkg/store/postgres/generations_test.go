package postgres_test

import (
	"context"

	"go.rtnl.ai/ulid"
)

func (s *storeTestSuite) TestRetrieveGeneration() {
	ctx := context.Background()
	firstID := MustParseHexULID("0199ce8b519f9aafa6c0f3a70a058154")
	middleID := MustParseHexULID("0199ce8ca12c1033471a875dfd568357")
	lastID := MustParseHexULID("0199ce8cc2d453a4e6f3037de4a5abec")

	s.Run("FirstGeneration", func() {
		gen, err := s.store.RetrieveGeneration(ctx, firstID)
		s.NoError(err, "could not retrieve generation")
		s.NotNil(gen, "generation is nil")
		s.True(gen.ID.Equals(firstID), "generation ID does not match")
		s.Equal("positive", gen.Name, "generation name does not match")

		s.Nil(gen.PrevID(), "expected no previous generation")
		nextID := gen.NextID()
		s.NotNil(nextID, "expected next generation to be non-nil")
		s.True(nextID.Equals(middleID), "expected next generation to be the middle generation")
	})

	s.Run("MiddleGeneration", func() {
		gen, err := s.store.RetrieveGeneration(ctx, middleID)
		s.NoError(err, "could not retrieve generation")
		s.NotNil(gen, "generation is nil")
		s.True(gen.ID.Equals(middleID), "generation ID does not match")
		s.Equal("negative", gen.Name, "generation name does not match")

		prevID := gen.PrevID()
		s.NotNil(prevID, "expected previous generation to be non-nil")
		s.True(prevID.Equals(firstID), "expected previous generation to be the first generation")

		nextID := gen.NextID()
		s.NotNil(nextID, "expected next generation to be non-nil")
		s.True(nextID.Equals(lastID), "expected next generation to be the last generation")
	})

	s.Run("LastGeneration", func() {
		gen, err := s.store.RetrieveGeneration(ctx, lastID)
		s.NoError(err, "could not retrieve generation")
		s.NotNil(gen, "generation is nil")
		s.True(gen.ID.Equals(lastID), "generation ID does not match")
		s.Equal("neutral", gen.Name, "generation name does not match")

		prevID := gen.PrevID()
		s.NotNil(prevID, "expected previous generation to be non-nil")
		s.True(prevID.Equals(middleID), "expected previous generation to be the middle generation")
		s.Nil(gen.NextID(), "expected no next generation")
	})

	s.Run("NonExistentGeneration", func() {
		gen, err := s.store.RetrieveGeneration(ctx, ulid.Make())
		s.Error(err, "expected error when retrieving non-existent generation")
		s.Nil(gen, "expected nil generation for non-existent ID")
	})
}
